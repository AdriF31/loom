package runner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

// lookupBin resolves override/env/PATH and falls back to common user install paths
// (e.g. ~/.gemini/bin/agy) when a runner isn't on the daemon's PATH.
func lookupBin(kind, override string) (string, bool) {
	bin := resolveBin(kind, override)
	if p, err := exec.LookPath(bin); err == nil {
		return p, true
	}
	if override == "" {
		if home, err := os.UserHomeDir(); err == nil {
			for _, dir := range []string{
				filepath.Join(home, ".gemini", "bin"),
				filepath.Join(home, ".local", "bin"),
				"/opt/homebrew/bin",
				"/usr/local/bin",
			} {
				cand := filepath.Join(dir, bin)
				if info, err := os.Stat(cand); err == nil && !info.IsDir() {
					return cand, true
				}
			}
		}
	}
	return bin, false
}

// ListAvailable reports installation status for agy, kiro, claude, and fake runners.
func ListAvailable() []RunnerInfo {
	out := make([]RunnerInfo, 0, len(defaultDefs))
	for _, d := range defaultDefs {
		if d.kind == "fake" {
			out = append(out, RunnerInfo{Kind: "fake", Bin: "built-in", Available: true})
			continue
		}
		path, ok := lookupBin(d.kind, "")
		out = append(out, RunnerInfo{
			Kind:      d.kind,
			Bin:       path,
			Available: ok,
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
		resolved, ok := lookupBin(kind, binOverride)
		if !ok {
			return nil, fmt.Errorf("runner %q binary %q not found in PATH or common install dirs", kind, resolved)
		}
		return NewCLIRunner(kind, resolved, nil), nil
	}
	return nil, fmt.Errorf("unknown runner %q (supported: agy, kiro, claude, fake)", kind)
}
