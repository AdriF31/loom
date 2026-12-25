package dag

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"loom/internal/store"
	"loom/internal/vault"
)

type GateResult struct {
	Gate   string `json:"gate"`
	Passed bool   `json:"passed"`
	Reason string `json:"reason,omitempty"`
}

type EvalContext struct {
	WorkspacePath string
	VaultPath     string
	MissionID     string
	Writes        []string
	Store         *store.Store
}

var blockedCmdSubstrings = []string{
	"rm -rf",
	"git push --force",
	"git reset --hard",
	"sudo ",
}

// ReadyNodes returns pending node IDs whose upstream dependencies are all done or skipped.
func ReadyNodes(tasks []store.Task, edges []store.Edge) []store.Task {
	statusByNode := make(map[string]string, len(tasks))
	for _, t := range tasks {
		statusByNode[t.NodeID] = t.Status
	}
	depsByNode := make(map[string][]string)
	for _, e := range edges {
		depsByNode[e.ToNode] = append(depsByNode[e.ToNode], e.FromNode)
	}
	var ready []store.Task
	for _, t := range tasks {
		if t.Status != "pending" && t.Status != "ready" {
			continue
		}
		allDone := true
		for _, dep := range depsByNode[t.NodeID] {
			st := statusByNode[dep]
			if st != "done" && st != "skipped" {
				allDone = false
				break
			}
		}
		if allDone {
			ready = append(ready, t)
		}
	}
	return ready
}

// RunGates executes deterministic 0-token gates without spawning any LLM CLI process.
func RunGates(ctx context.Context, gates []string, ec EvalContext) ([]GateResult, bool) {
	results := make([]GateResult, 0, len(gates))
	allPassed := true
	for _, g := range gates {
		res := evalSingleGate(ctx, g, ec)
		results = append(results, res)
		if !res.Passed {
			allPassed = false
		}
	}
	return results, allPassed
}

func evalSingleGate(ctx context.Context, gate string, ec EvalContext) GateResult {
	name, arg, _ := strings.Cut(strings.TrimSpace(gate), ":")
	switch name {
	case "file_exists":
		targets := ec.Writes
		if arg != "" {
			targets = []string{arg}
		}
		if len(targets) == 0 {
			return GateResult{Gate: gate, Passed: true}
		}
		for _, rel := range targets {
			display := strings.ReplaceAll(rel, "{{mission}}", ec.MissionID)
			p := resolveTarget(ec, rel)
			info, err := os.Stat(p)
			if err != nil {
				return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("missing %s", display)}
			}
			if !info.IsDir() && info.Size() == 0 {
				return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("empty file %s", display)}
			}
		}
		return GateResult{Gate: gate, Passed: true}

	case "frontmatter_valid":
		for _, rel := range ec.Writes {
			if !strings.HasSuffix(strings.ToLower(rel), ".md") {
				continue
			}
			display := strings.ReplaceAll(rel, "{{mission}}", ec.MissionID)
			p := resolveTarget(ec, rel)
			raw, err := os.ReadFile(p)
			if err != nil {
				return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("read %s: %v", display, err)}
			}
			n, _, err := vault.ParseNote(p, raw)
			if err != nil {
				return GateResult{Gate: gate, Passed: false, Reason: err.Error()}
			}
			if n.Type == "" || n.Summary == "" {
				return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("%s missing type or summary in frontmatter", display)}
			}
		}
		return GateResult{Gate: gate, Passed: true}

	case "sections_valid":
		for _, rel := range ec.Writes {
			if !strings.HasSuffix(strings.ToLower(rel), ".md") {
				continue
			}
			display := strings.ReplaceAll(rel, "{{mission}}", ec.MissionID)
			p := resolveTarget(ec, rel)
			raw, err := os.ReadFile(p)
			if err != nil {
				return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("read %s: %v", display, err)}
			}
			n, body, err := vault.ParseNote(p, raw)
			if err != nil {
				return GateResult{Gate: gate, Passed: false, Reason: err.Error()}
			}
			req := requiredSections(n.Type, filepath.Base(rel))
			lowerBody := strings.ToLower(body)
			for _, heading := range req {
				if !strings.Contains(lowerBody, strings.ToLower(heading)) {
					return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("%s missing required section %q", display, heading)}
				}
			}
		}
		return GateResult{Gate: gate, Passed: true}

	case "not_identical":
		if arg == "" {
			return GateResult{Gate: gate, Passed: false, Reason: "missing baseline path"}
		}
		basePath := resolveTarget(ec, arg)
		baseBytes, err := os.ReadFile(basePath)
		if err != nil {
			// If baseline doesn't exist, nothing to compare against.
			return GateResult{Gate: gate, Passed: true}
		}
		for _, rel := range ec.Writes {
			if strings.HasSuffix(strings.ToLower(rel), ".md") {
				continue
			}
			p := resolveTarget(ec, rel)
			curBytes, err := os.ReadFile(p)
			if err != nil {
				return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("read %s: %v", rel, err)}
			}
			if bytes.Equal(bytes.TrimSpace(baseBytes), bytes.TrimSpace(curBytes)) {
				return GateResult{
					Gate:   gate,
					Passed: false,
					Reason: fmt.Sprintf("%s is byte-identical to baseline %s — apply real fixes instead of copying", rel, arg),
				}
			}
		}
		return GateResult{Gate: gate, Passed: true}

	case "wikilinks_valid":
		if ec.Store == nil {
			return GateResult{Gate: gate, Passed: false, Reason: "store unavailable"}
		}
		notes, err := ec.Store.ListNotes(ctx, "")
		if err != nil {
			return GateResult{Gate: gate, Passed: false, Reason: err.Error()}
		}
		known := make(map[string]bool, len(notes))
		for _, n := range notes {
			known[n.NoteID] = true
		}
		for _, n := range notes {
			if ec.MissionID != "" && n.MissionID != ec.MissionID {
				continue
			}
			for _, link := range n.Links {
				if !known[link] {
					return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("broken wikilink [[%s]] in %s", link, n.NoteID)}
				}
			}
		}
		return GateResult{Gate: gate, Passed: true}

	case "min_variants":
		minCount := 2
		if arg != "" {
			if n, err := strconv.Atoi(strings.TrimSpace(arg)); err == nil && n > 0 {
				minCount = n
			}
		}
		found := 0
		var roots []string
		for _, rel := range ec.Writes {
			p := resolveTarget(ec, rel)
			roots = append(roots, p)
			_ = filepath.Walk(p, func(_ string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return nil
				}
				ext := strings.ToLower(filepath.Ext(info.Name()))
				if ext == ".html" || ext == ".png" {
					found++
				}
				return nil
			})
		}
		if found < minCount {
			return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("found %d html/png variants under %s, need >= %d", found, strings.Join(roots, ", "), minCount)}
		}
		return GateResult{Gate: gate, Passed: true}

	case "distinct_variants":
		minCount := 2
		if arg != "" {
			if n, err := strconv.Atoi(strings.TrimSpace(arg)); err == nil && n > 0 {
				minCount = n
			}
		}
		distinct, files, roots := collectVariantFingerprints(ec)
		if distinct < minCount {
			return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("found %d distinct variant layouts (%d files) under %s, need >= %d (recolored clones do not count)", distinct, files, strings.Join(roots, ", "), minCount)}
		}
		return GateResult{Gate: gate, Passed: true}

	case "critique_fixes":
		return checkCritiqueFixes(ec, arg)

	case "html_craft":
		return checkHTMLCraft(ec)

	case "cmd_exit_zero":
		if strings.TrimSpace(arg) == "" {
			return GateResult{Gate: gate, Passed: false, Reason: "missing command"}
		}
		for _, banned := range blockedCmdSubstrings {
			if strings.Contains(arg, banned) {
				return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("blocked unsafe command containing %q", banned)}
			}
		}
		parts := strings.Fields(arg)
		cctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(cctx, parts[0], parts[1:]...)
		cmd.Dir = ec.WorkspacePath
		out, err := cmd.CombinedOutput()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if len(msg) > 240 {
				msg = msg[:240]
			}
			return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("%v: %s", err, msg)}
		}
		return GateResult{Gate: gate, Passed: true}

	default:
		return GateResult{Gate: gate, Passed: false, Reason: fmt.Sprintf("unknown gate %q", gate)}
	}
}

func resolveTarget(ec EvalContext, rel string) string {
	rel = strings.ReplaceAll(rel, "{{mission}}", ec.MissionID)
	if filepath.IsAbs(rel) {
		return rel
	}
	if strings.HasPrefix(rel, "vault/") && ec.VaultPath != "" {
		trimmed := strings.TrimPrefix(rel, "vault/")
		return filepath.Join(ec.VaultPath, trimmed)
	}
	return filepath.Join(ec.WorkspacePath, rel)
}

func requiredSections(noteType, baseName string) []string {
	low := strings.ToLower(baseName)
	switch {
	case noteType == "brief" || strings.Contains(low, "brief"):
		// Surface Mode, Style Dials, Signature Element, and Anti-Patterns are
		// the minimum required to prevent generic slop output downstream.
		return []string{"## Audience", "## User Flows", "## Style Dials", "## Signature Element", "## Anti-Patterns"}
	case noteType == "decision" || strings.Contains(low, "decision"):
		return []string{"## Context", "## Options Considered", "## Chosen Option"}
	case noteType == "spec" && strings.Contains(low, "spec"):
		return []string{"## Scope", "## Contract"}
	case noteType == "report" || strings.Contains(low, "report"):
		return []string{"## Observed Facts", "## Comparison Matrix", "## Strategic Recommendation"}
	case strings.Contains(low, "-qa.md"):
		return []string{"## Commands Run", "## Verdict"}
	case strings.Contains(low, "critique"):
		// Each section maps to a distinct quality dimension so critic cannot
		// collapse all findings into one generic PASS/FAIL block.
		return []string{"## Accessibility", "## Responsive", "## Motion", "## Copy", "## Craft"}
	default:
		return nil
	}
}
