package runner

import (
	"fmt"
	"os"
	"os/exec"
)

type RunnerInfo struct {
	Kind      string `json:"kind"`
	Bin       string `json:"bin"`
	Available bool   `json:"available"`
}

var defaultDefs = []struct {
	kind   string
	envBin string
	defBin string
}{
	{kind: "agy", envBin: "LOOM_AGY_BIN", defBin: "agy"},
	{kind: "kiro", envBin: "LOOM_KIRO_BIN", defBin: "kiro-cli"},
	{kind: "claude", envBin: "LOOM_CLAUDE_BIN", defBin: "claude"},
	{kind: "fake", envBin: "", defBin: "fake"},
}

func resolveBin(kind, override string) string {
	if override != "" {
		return override
	}
	for _, d := range defaultDefs {
		if d.kind != kind {
			continue
		}
		if d.envBin != "" {
			if v := os.Getenv(d.envBin); v != "" {
				return v
			}
		}
		return d.defBin
	}
	return kind
}

// ListAvailable reports installation status for agy, kiro, claude, and fake runners.
func ListAvailable() []RunnerInfo {
	out := make([]RunnerInfo, 0, len(defaultDefs))
	for _, d := range defaultDefs {
		if d.kind == "fake" {
			out = append(out, RunnerInfo{Kind: "fake", Bin: "built-in", Available: true})
			continue
		}
		bin := resolveBin(d.kind, "")
		path, err := exec.LookPath(bin)
		out = append(out, RunnerInfo{
			Kind:      d.kind,
			Bin:       firstNonEmpty(path, bin),
			Available: err == nil,
		})
	}
	return out
}

// NewByKind constructs a runner instance for seamless hot-swapping.
func NewByKind(kind, binOverride string) (Runner, error) {
	if kind == "fake" {
		return &FakeRunner{}, nil
	}
	for _, d := range defaultDefs {
		if d.kind != kind {
			continue
		}
		bin := resolveBin(kind, binOverride)
		resolved, err := exec.LookPath(bin)
		if err != nil {
			return nil, fmt.Errorf("runner %q binary %q not found in PATH", kind, bin)
		}
		return NewCLIRunner(kind, resolved, nil), nil
	}
	return nil, fmt.Errorf("unknown runner %q (supported: agy, kiro, claude, fake)", kind)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
