package runner

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const DefaultIdleTimeout = 3 * time.Minute

type RunEvent struct {
	Kind   string
	Tool   string
	Detail string
	TS     time.Time
}

type RunRequest struct {
	MissionID    string
	TaskID       string
	Role         string
	ModelTier    string // fast | standard | deep
	WorkDir      string
	Packet       string
	CLISessionID string // non-empty triggers resume when supported
	OnEvent      func(RunEvent)
}

type RunResponse struct {
	OK           bool
	ExitCode     int
	CLISessionID string
	Resumed      bool
	Output       string
	EstTokensOut int
	Duration     time.Duration
	Err          string
}

type Runner interface {
	Kind() string
	Run(ctx context.Context, req RunRequest) RunResponse
}

type CLIRunner struct {
	kind       string
	bin        string
	tierModels map[string]string
}

func NewCLIRunner(kind, bin string, tierModels map[string]string) *CLIRunner {
	return &CLIRunner{
		kind:       kind,
		bin:        bin,
		tierModels: tierModels,
	}
}

func (r *CLIRunner) Kind() string { return r.kind }

var toolLineRe = regexp.MustCompile(`(?i)(\[tool\]|tool:|calling\s+|@figcraft|read_file|write_file|edit_file|run_command|fs_read|fs_write|agent_folders|save_file|export_assets)`)

func (r *CLIRunner) Run(ctx context.Context, req RunRequest) RunResponse {
	start := time.Now()
	args := r.buildArgs(req)
	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	cmd := exec.CommandContext(runCtx, r.bin, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if req.WorkDir != "" {
		cmd.Dir = req.WorkDir
	}
	stdout, err1 := cmd.StdoutPipe()
	stderr, err2 := cmd.StderrPipe()
	if err1 != nil || err2 != nil {
		return RunResponse{OK: false, ExitCode: 1, Duration: time.Since(start), Err: "failed to attach output pipes"}
	}
	if err := cmd.Start(); err != nil {
		return RunResponse{OK: false, ExitCode: 1, Duration: time.Since(start), Err: err.Error()}
	}

	var lastActivity atomic.Int64
	lastActivity.Store(time.Now().UnixNano())
	var timedOutIdle atomic.Bool

	// Idle watchdog: stops finished CLI runs held open by lingering MCP child processes.
	// agy emits stream-json events only between tool calls, so give it a wider quiet window.
	idleTimeout := DefaultIdleTimeout
	if r.kind == "agy" {
		idleTimeout = 5 * time.Minute
	}
	watchDone := make(chan struct{})
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-watchDone:
				return
			case <-runCtx.Done():
				return
			case <-ticker.C:
				idleFor := time.Since(time.Unix(0, lastActivity.Load()))
				if idleFor >= idleTimeout {
					timedOutIdle.Store(true)
					if cmd.Process != nil {
						_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
					}
					cancelRun()
					return
				}
			}
		}
	}()

	var mu sync.Mutex
	var outLines []string
	var detectedSessionID string
	consume := func(rc io.ReadCloser) {
		scanner := bufio.NewScanner(rc)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for scanner.Scan() {
			lastActivity.Store(time.Now().UnixNano())
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			if detectedSessionID == "" && strings.Contains(line, `"conversation_id"`) {
				if id := extractJSONString(line, "conversation_id"); id != "" {
					mu.Lock()
					detectedSessionID = id
					mu.Unlock()
				}
			}
			mu.Lock()
			outLines = append(outLines, line)
			mu.Unlock()
			if req.OnEvent != nil && toolLineRe.MatchString(line) {
				req.OnEvent(RunEvent{
					Kind:   "tool_call",
					Tool:   detectToolName(line),
					Detail: truncateLine(line, 220),
					TS:     time.Now().UTC(),
				})
			}
		}
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); consume(stdout) }()
	go func() { defer wg.Done(); consume(stderr) }()
	wg.Wait()
	close(watchDone)

	err := cmd.Wait()
	out := strings.TrimSpace(strings.Join(outLines, "\n"))
	if timedOutIdle.Load() {
		if len(out) < 400 {
			err = fmt.Errorf("idle timeout after %s with minimal output (%d bytes)", idleTimeout, len(out))
		} else {
			// Real activity happened before a lingering MCP stdio child held the CLI open; let post-gates verify saved artifacts.
			err = nil
		}
	}
	dur := time.Since(start)
	resp := RunResponse{
		OK:           err == nil,
		ExitCode:     0,
		CLISessionID: req.CLISessionID,
		Resumed:      req.CLISessionID != "",
		Output:       out,
		EstTokensOut: (len(out) + 3) / 4,
		Duration:     dur,
	}
	if err != nil {
		resp.Err = err.Error()
		if cmd.ProcessState != nil {
			resp.ExitCode = cmd.ProcessState.ExitCode()
		} else {
			resp.ExitCode = 1
		}
	}
	if detectedSessionID != "" && !timedOutIdle.Load() {
		resp.CLISessionID = detectedSessionID
	} else if timedOutIdle.Load() {
		// Never resume a timed-out conversation on retry; start fresh.
		resp.CLISessionID = ""
	} else if resp.CLISessionID == "" && r.kind != "kiro" && r.kind != "agy" {
		resp.CLISessionID = fmt.Sprintf("%s-%s-%d", req.MissionID, req.Role, start.UnixNano())
	}
	return resp
}

var convIDRe = regexp.MustCompile(`"conversation_id"\s*:\s*"([^"]+)"`)

func extractJSONString(line, key string) string {
	if key == "conversation_id" {
		if m := convIDRe.FindStringSubmatch(line); len(m) == 2 {
			return m[1]
		}
	}
	return ""
}

func detectToolName(line string) string {
	low := strings.ToLower(line)
	for _, kw := range []string{"agent_folders", "save_file", "export_assets", "figcraft", "read_file", "write_file", "edit_file", "run_command", "fs_read", "fs_write"} {
		if strings.Contains(low, kw) {
			return kw
		}
	}
	return "cli_tool"
}

func truncateLine(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func (r *CLIRunner) buildArgs(req RunRequest) []string {
	var args []string
	switch r.kind {
	case "claude":
		args = append(args, "-p", req.Packet)
		if req.CLISessionID != "" {
			args = append(args, "--resume", req.CLISessionID)
		}
	case "agy":
		args = append(args, "--mode", "auto", "--dangerously-skip-permissions", "--output-format", "stream-json")
		if req.CLISessionID != "" {
			args = append(args, "--conversation", req.CLISessionID)
		}
		args = append(args, "-p", req.Packet)
	case "kiro":
		args = append(args, "chat", "--no-interactive", "--trust-all-tools")
		if req.CLISessionID != "" {
			args = append(args, "--resume-id", req.CLISessionID)
		}
		args = append(args, req.Packet)
	default:
		args = append(args, "-p", req.Packet)
	}
	if model := r.tierModels[req.ModelTier]; model != "" {
		args = append(args, "--model", model)
	}
	return args
}

// FakeRunner is a deterministic runner for unit tests and dry runs (0 external calls).
type FakeRunner struct {
	Fn func(ctx context.Context, req RunRequest) RunResponse
}

func (f *FakeRunner) Kind() string { return "fake" }

func (f *FakeRunner) Run(ctx context.Context, req RunRequest) RunResponse {
	if f.Fn != nil {
		return f.Fn(ctx, req)
	}
	sessID := req.CLISessionID
	resumed := sessID != ""
	if sessID == "" {
		sessID = fmt.Sprintf("fake-%s-%s", req.MissionID, req.Role)
	}
	out := fmt.Sprintf("ok:%s:%s", req.TaskID, req.Role)
	return RunResponse{
		OK:           true,
		ExitCode:     0,
		CLISessionID: sessID,
		Resumed:      resumed,
		Output:       out,
		EstTokensOut: (len(out) + 3) / 4,
		Duration:     5 * time.Millisecond,
	}
}
