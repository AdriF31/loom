package core

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"loom/internal/dag"
	"loom/internal/runner"
	"loom/internal/store"
	"loom/internal/vault"
)

type variantCandidate struct {
	Name   string
	Stem   string
	Ext    string
	Score  int
	Fonts  string
	BG     string
	Accent string
	Title  string
	SVGs   int
	Issues int
}

var (
	hexColorRe     = regexp.MustCompile(`#[0-9a-fA-F]{6}\b`)
	svgTagRe       = regexp.MustCompile(`(?i)<svg\b`)
	titleTagRe     = regexp.MustCompile(`(?is)<title>\s*([^<]+?)\s*</title>`)
	googleFontRe   = regexp.MustCompile(`(?i)family=([^:&"']+)`)
	cssBgVarRe     = regexp.MustCompile(`(?i)--bg\s*:\s*(#[0-9a-fA-F]{3,8})`)
	cssAccentVarRe = regexp.MustCompile(`(?i)--accent\s*:\s*(#[0-9a-fA-F]{3,8})`)
	juryJSONRe     = regexp.MustCompile(`\{[^{}]*"pick"\s*:\s*"[^"]+"[^{}]*\}`)
)

// autoPickDirectionSmart runs:
//  1. Enhanced 0-token craft + token + TASTE.md scoring across exported variants.
//  2. Micro Taste Jury (fast tier, compact metadata only) when top candidates tie/near-tie.
//  3. Records the chosen file, short reason, brief Style Dials, and Design Tokens.
func (c *Core) autoPickDirectionSmart(ctx context.Context, m store.Mission) string {
	vaultDir := m.VaultPath
	if vaultDir == "" {
		vaultDir = filepath.Join(m.WorkspacePath, "vault")
	}
	dir := filepath.Join(vaultDir, "30-design", m.ID+"-variants")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	briefRaw, _ := os.ReadFile(filepath.Join(filepath.Dir(dir), m.ID+"-brief.md"))
	d := vault.ExtractDirection(briefRaw)
	tasteRaw, _ := os.ReadFile(filepath.Join(vaultDir, "50-decisions", "TASTE.md"))
	briefHexes := uniqueLowerHexes(d.DesignTokens)
	preferredWorld := extractPreferredWorld(string(tasteRaw))

	hasExt := make(map[string]map[string]bool)
	var fileNames []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext != ".png" && ext != ".html" {
			continue
		}
		stem := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		if hasExt[stem] == nil {
			hasExt[stem] = make(map[string]bool)
		}
		hasExt[stem][ext] = true
		fileNames = append(fileNames, e.Name())
	}
	if len(fileNames) == 0 {
		return ""
	}

	cands := make([]variantCandidate, 0, len(fileNames))
	for _, fn := range fileNames {
		ext := strings.ToLower(filepath.Ext(fn))
		stem := strings.TrimSuffix(fn, filepath.Ext(fn))
		vc := variantCandidate{Name: fn, Stem: stem, Ext: ext}
		if strings.HasPrefix(fn, "variant-") {
			vc.Score += 2
		}
		if hasExt[stem][".html"] && hasExt[stem][".png"] {
			vc.Score += 4
		}
		if ext == ".html" {
			vc.Score += 2
		}
		if hasExt[stem][".html"] {
			if raw, rerr := os.ReadFile(filepath.Join(dir, stem+".html")); rerr == nil {
				html := string(raw)
				issues := dag.InspectHTMLCraft(html)
				vc.Issues = len(issues)
				if len(issues) == 0 {
					vc.Score += 6
				} else {
					vc.Score -= len(issues) * 3
				}
				scoreHTMLTaste(&vc, html, briefHexes, preferredWorld)
			}
		}
		cands = append(cands, vc)
	}

	sort.Slice(cands, func(i, j int) bool {
		if cands[i].Score != cands[j].Score {
			return cands[i].Score > cands[j].Score
		}
		return cands[i].Name < cands[j].Name
	})

	best := cands[0]
	reason := fmt.Sprintf("0-token score=%d", best.Score)

	// Invoke Micro Taste Jury only when top HTML variants are tied or within 1 point.
	var finalists []variantCandidate
	for _, vc := range cands {
		if vc.Ext != ".html" || vc.Issues > 0 {
			continue
		}
		if best.Score-vc.Score <= 1 {
			finalists = append(finalists, vc)
		}
	}
	if len(finalists) >= 2 && c.GetRunner().Kind() != "fake" {
		if pick, why := c.runMicroTasteJury(ctx, m, finalists, string(tasteRaw)); pick != "" {
			for _, f := range finalists {
				if f.Name == pick {
					best = f
					if why != "" {
						reason = why
					} else {
						reason = "micro-taste-jury"
					}
					break
				}
			}
		}
	}

	dials := d.StyleDials
	if dials == "" && d.SurfaceMode != "" {
		dials = "surface:" + d.SurfaceMode
	}
	if dials == "" {
		dials = "committed-variant"
	}
	parts := []string{
		fmt.Sprintf("picked=%s", best.Name),
		fmt.Sprintf("reason=%s", sanitizeReason(reason)),
		fmt.Sprintf("dials=%s", dials),
	}
	if d.DesignTokens != "" {
		parts = append(parts, fmt.Sprintf("tokens=%s", d.DesignTokens))
	}
	return strings.Join(parts, "; ")
}

func scoreHTMLTaste(vc *variantCandidate, html string, briefHexes []string, preferredWorld string) {
	low := strings.ToLower(html)
	if strings.Contains(low, "prefers-reduced-motion") {
		vc.Score += 2
	}
	if strings.Contains(low, "tabular-nums") {
		vc.Score += 2
	}
	if strings.Contains(low, "::selection") {
		vc.Score += 1
	}
	if strings.Contains(low, "caret-color") {
		vc.Score += 1
	}
	if strings.Contains(low, "<main") && (strings.Contains(low, "<nav") || strings.Contains(low, "<header")) {
		vc.Score += 1
	}
	vc.SVGs = len(svgTagRe.FindAllString(html, -1))
	if vc.SVGs >= 6 {
		vc.Score += 2
	} else if vc.SVGs >= 3 {
		vc.Score += 1
	}
	hexHits := 0
	for _, hx := range briefHexes {
		if strings.Contains(low, hx) {
			hexHits++
		}
	}
	if hexHits > 3 {
		hexHits = 3
	}
	vc.Score += hexHits

	if preferredWorld != "" && (strings.Contains(strings.ToLower(vc.Name), preferredWorld) || strings.Contains(low, preferredWorld)) {
		vc.Score += 2
	}

	if m := titleTagRe.FindStringSubmatch(html); len(m) == 2 {
		vc.Title = strings.TrimSpace(m[1])
	}
	if m := cssBgVarRe.FindStringSubmatch(html); len(m) == 2 {
		vc.BG = m[1]
	}
	if m := cssAccentVarRe.FindStringSubmatch(html); len(m) == 2 {
		vc.Accent = m[1]
	}
	var fonts []string
	for _, fm := range googleFontRe.FindAllStringSubmatch(html, 4) {
		fonts = append(fonts, strings.ReplaceAll(fm[1], "+", " "))
	}
	vc.Fonts = strings.Join(fonts, " + ")
}

func (c *Core) runMicroTasteJury(ctx context.Context, m store.Mission, finalists []variantCandidate, taste string) (string, string) {
	var sb strings.Builder
	sb.WriteString("Pick the single best UI variant for this mission. Return ONLY one JSON line: {\"pick\":\"<filename>\",\"reason\":\"<max 18 words>\"}.\n")
	fmt.Fprintf(&sb, "Mission goal: %s\n", truncate(m.Goal, 200))
	if strings.TrimSpace(taste) != "" {
		fmt.Fprintf(&sb, "User TASTE.md:\n%s\n", truncate(taste, 700))
	}
	sb.WriteString("Finalists:\n")
	for _, f := range finalists {
		fmt.Fprintf(&sb, "- %s | title=%q | fonts=%s | bg=%s | accent=%s | svgs=%d | score=%d\n",
			f.Name, f.Title, f.Fonts, f.BG, f.Accent, f.SVGs, f.Score)
	}
	resp := c.GetRunner().Run(ctx, runner.RunRequest{
		MissionID: m.ID,
		TaskID:    m.ID + ":taste-jury",
		Role:      "critic",
		ModelTier: "fast",
		WorkDir:   m.WorkspacePath,
		Packet:    sb.String(),
	})
	if !resp.OK || strings.TrimSpace(resp.Output) == "" {
		return "", ""
	}
	rawJSON := juryJSONRe.FindString(resp.Output)
	if rawJSON == "" {
		return "", ""
	}
	var out struct {
		Pick   string `json:"pick"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(rawJSON), &out); err != nil {
		return "", ""
	}
	return strings.TrimSpace(out.Pick), strings.TrimSpace(out.Reason)
}

func uniqueLowerHexes(s string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, m := range hexColorRe.FindAllString(s, -1) {
		lw := strings.ToLower(m)
		if !seen[lw] {
			seen[lw] = true
			out = append(out, lw)
		}
	}
	return out
}

func extractPreferredWorld(taste string) string {
	for _, line := range strings.Split(taste, "\n") {
		lw := strings.ToLower(strings.TrimSpace(line))
		if strings.Contains(lw, "default_world:") || strings.Contains(lw, "preferred_world:") {
			_, val, ok := strings.Cut(lw, ":")
			if ok {
				return strings.TrimSpace(val)
			}
		}
	}
	return ""
}

func sanitizeReason(s string) string {
	s = strings.ReplaceAll(s, ";", ",")
	s = strings.Join(strings.Fields(s), " ")
	return truncate(s, 140)
}

// recordTasteFeedback appends a concise learned preference line to vault/50-decisions/TASTE.md
// so future design briefs, variants, and auto-picks reflect the user's real choices.
func recordTasteFeedback(vaultPath, missionID, kind, note string) {
	if vaultPath == "" || strings.TrimSpace(note) == "" {
		return
	}
	path := filepath.Join(vaultPath, "50-decisions", "TASTE.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	entry := fmt.Sprintf("- [%s %s] %s", missionID, kind, sanitizeReason(note))
	content := string(raw)
	if strings.Contains(content, entry) {
		return
	}
	if !strings.Contains(content, "## Learned") {
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += "\n## Learned\n"
	}
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += entry + "\n"
	_ = os.WriteFile(path, []byte(content), 0o644)
}
