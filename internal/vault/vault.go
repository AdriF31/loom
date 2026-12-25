package vault

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"loom/internal/pack"
	"loom/internal/store"
)

var wikiLinkRe = regexp.MustCompile(`\[\[([^\]|#]+)(?:[|#][^\]]+)?\]\]`)

const DefaultMaxPacketBytes = 4096

type Frontmatter struct {
	ID      string   `yaml:"id"`
	Type    string   `yaml:"type"`
	Mission string   `yaml:"mission"`
	Status  string   `yaml:"status"`
	Summary string   `yaml:"summary"`
	Links   []string `yaml:"links"`
	Tags    []string `yaml:"tags"`
}

type PacketRequest struct {
	MissionID   string
	MissionGoal string
	RootDir     string
	VaultPath   string
	RunnerKind  string
	Node        pack.Node
	RolePrompt  string
	Skills      []*pack.Skill
	SeedNoteIDs []string
	LastError   string
	UserPick    string
	MaxBytes    int
}

// Direction holds the binding surface mode, Style Dials, and concrete Design Tokens from a brief.
type Direction struct {
	SurfaceMode  string
	StyleDials   string
	DesignTokens string
}

// ExtractDirection reads Surface Mode, ## Style Dials, and ## Design Tokens bullets from a brief.
func ExtractDirection(raw []byte) Direction {
	var d Direction
	var dials []string
	var tokens []string
	section := ""
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## ") {
			h := strings.TrimSpace(strings.TrimPrefix(line, "## "))
			switch {
			case strings.EqualFold(h, "Style Dials"):
				section = "dials"
			case strings.EqualFold(h, "Design Tokens"):
				section = "tokens"
			default:
				section = ""
			}
			continue
		}
		if strings.HasPrefix(line, "Surface Mode:") && d.SurfaceMode == "" {
			d.SurfaceMode = strings.TrimSpace(strings.TrimPrefix(line, "Surface Mode:"))
		}
		if strings.HasPrefix(line, "- ") {
			item := strings.TrimSpace(strings.TrimPrefix(line, "- "))
			switch section {
			case "dials":
				dials = append(dials, item)
			case "tokens":
				tokens = append(tokens, item)
			}
		}
	}
	d.StyleDials = strings.Join(dials, "; ")
	if len(d.StyleDials) > 360 {
		d.StyleDials = d.StyleDials[:357] + "..."
	}
	d.DesignTokens = strings.Join(tokens, "; ")
	if len(d.DesignTokens) > 480 {
		d.DesignTokens = d.DesignTokens[:477] + "..."
	}
	return d
}

type PacketResult struct {
	Markdown    string
	Bytes       int
	EstTokens   int
	SkillsUsed  []string
	LinkedNotes []string
}

// ParseNote extracts YAML frontmatter and deduplicated [[wikilinks]] from markdown bytes.
func ParseNote(path string, raw []byte) (store.NoteIndex, string, error) {
	fmBytes, body := splitFrontmatter(raw)
	var fm Frontmatter
	if len(fmBytes) > 0 {
		if err := yaml.Unmarshal(fmBytes, &fm); err != nil {
			// Repair common agent output: unquoted Obsidian links like `links: [[A]], [[B]]`
			repaired := sanitizeFrontmatterLinks(string(fmBytes))
			if err2 := yaml.Unmarshal([]byte(repaired), &fm); err2 != nil {
				return store.NoteIndex{}, "", fmt.Errorf("parse frontmatter %s: %w", path, err)
			}
		}
	}
	noteID := fm.ID
	if noteID == "" {
		noteID = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	summary := strings.TrimSpace(fm.Summary)
	if len(summary) > 160 {
		summary = summary[:157] + "..."
	}
	linkSet := make(map[string]bool)
	var links []string
	for _, rawLink := range append(fm.Links, extractWikiLinks(string(body))...) {
		for _, m := range wikiLinkRe.FindAllStringSubmatch(rawLink, -1) {
			id := strings.TrimSpace(m[1])
			if id != "" && !linkSet[id] {
				linkSet[id] = true
				links = append(links, id)
			}
		}
		if !strings.Contains(rawLink, "[[") {
			id := strings.TrimSpace(rawLink)
			if id != "" && !linkSet[id] {
				linkSet[id] = true
				links = append(links, id)
			}
		}
	}
	return store.NoteIndex{
		Path:      path,
		NoteID:    noteID,
		Type:      fm.Type,
		MissionID: fm.Mission,
		Status:    fm.Status,
		Summary:   summary,
		Links:     links,
		Tags:      fm.Tags,
	}, string(body), nil
}

// IndexVault scans markdown files under vaultDir and upserts their frontmatter into SQLite.
func IndexVault(ctx context.Context, st *store.Store, vaultDir string) (int, error) {
	count := 0
	err := filepath.WalkDir(vaultDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read note %s: %w", path, err)
		}
		n, _, err := ParseNote(path, raw)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err == nil {
			n.ModTime = info.ModTime()
		}
		if err := st.UpsertNoteIndex(ctx, n); err != nil {
			return fmt.Errorf("index note %s: %w", path, err)
		}
		count++
		return nil
	})
	return count, err
}

// BuildContextPacket compiles a compact 1-hop context packet (target <= MaxBytes).
func BuildContextPacket(ctx context.Context, st *store.Store, req PacketRequest) (PacketResult, error) {
	maxBytes := req.MaxBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxPacketBytes
	}

	notes, err := st.ListNotes(ctx, "")
	if err != nil {
		return PacketResult{}, fmt.Errorf("list notes for packet: %w", err)
	}
	byID := make(map[string]store.NoteIndex, len(notes))
	incoming := make(map[string][]string)
	for _, n := range notes {
		byID[n.NoteID] = n
		for _, target := range n.Links {
			incoming[target] = append(incoming[target], n.NoteID)
		}
	}

	// 1-hop neighborhood around seed notes (defaults to the mission index note).
	seeds := req.SeedNoteIDs
	if len(seeds) == 0 && req.MissionID != "" {
		seeds = []string{req.MissionID}
	}
	selected := make(map[string]bool)
	var linkedOrder []string
	add := func(id string) {
		if id == "" || selected[id] {
			return
		}
		if _, ok := byID[id]; !ok {
			return
		}
		selected[id] = true
		linkedOrder = append(linkedOrder, id)
	}
	for _, s := range seeds {
		add(s)
		if n, ok := byID[s]; ok {
			for _, out := range n.Links {
				add(out)
			}
		}
		for _, in := range incoming[s] {
			add(in)
		}
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "# Task: %s (%s)\n", req.Node.ID, req.Node.Role)
	fmt.Fprintf(&sb, "Mission: %s — %s\n\n", req.MissionID, strings.TrimSpace(req.MissionGoal))

	if rp := strings.TrimSpace(req.RolePrompt); rp != "" {
		sb.WriteString("## Role Contract\n")
		sb.WriteString(rp)
		sb.WriteString("\n\n")
	}

	if up := strings.TrimSpace(req.UserPick); up != "" {
		sb.WriteString("## Approved Direction & Style Dials\n")
		sb.WriteString(up)
		sb.WriteString("\n\n")
	}

	if dir := briefDirection(req); dir.SurfaceMode != "" || dir.StyleDials != "" || dir.DesignTokens != "" {
		sb.WriteString("## Committed Visual World (from Brief)\n")
		if dir.SurfaceMode != "" {
			fmt.Fprintf(&sb, "- Surface mode: %s\n", dir.SurfaceMode)
		}
		if dir.StyleDials != "" {
			fmt.Fprintf(&sb, "- Style Dials: %s\n", dir.StyleDials)
		}
		if dir.DesignTokens != "" {
			fmt.Fprintf(&sb, "- Design Tokens: %s\n", dir.DesignTokens)
		}
		sb.WriteString("- Binding across variants, prototype, and polish; never fall back to generic defaults.\n\n")
	}

	if taste := tasteMemory(req); taste != "" {
		sb.WriteString("## Personal Taste Memory (from TASTE.md)\n")
		sb.WriteString(taste)
		sb.WriteString("\n\n")
	}

	if ds := designSystemLock(req); ds != "" {
		sb.WriteString("## Locked Design System (from DESIGN_SYSTEM.md — BL-002+ Must Inherit)\n")
		sb.WriteString(ds)
		sb.WriteString("\n\n")
	}

	if shots := screenshotHints(req); len(shots) > 0 {
		sb.WriteString("## Rendered Screenshots (Inspect Visually)\n")
		for _, sp := range shots {
			fmt.Fprintf(&sb, "- %s\n", sp)
		}
		sb.WriteString("\n")
	}

	if le := strings.TrimSpace(req.LastError); le != "" {
		sb.WriteString("## Previous Failure (Fix This)\n")
		sb.WriteString(le)
		sb.WriteString("\n\n")
	}

	if len(linkedOrder) > 0 {
		sb.WriteString("## Linked Context (1-Hop)\n")
		for _, id := range linkedOrder {
			n := byID[id]
			line := fmt.Sprintf("- [[%s]] (%s): %s\n", n.NoteID, n.Type, n.Summary)
			if sb.Len()+len(line) > maxBytes-512 {
				break
			}
			sb.WriteString(line)
		}
		sb.WriteString("\n")
	}

	expand := func(list []string) []string {
		out := make([]string, len(list))
		for i, p := range list {
			out[i] = strings.ReplaceAll(p, "{{mission}}", req.MissionID)
		}
		return out
	}
	expandedWrites := expand(req.Node.Writes)
	if len(req.Node.Reads) > 0 || len(expandedWrites) > 0 {
		sb.WriteString("## Target Files\n")
		if len(req.Node.Reads) > 0 {
			fmt.Fprintf(&sb, "- Read: %s\n", strings.Join(expand(req.Node.Reads), ", "))
		}
		if len(expandedWrites) > 0 {
			fmt.Fprintf(&sb, "- Write: %s\n", strings.Join(expandedWrites, ", "))
			for _, w := range expandedWrites {
				if tpl := templateForWrite(w); tpl != "" {
					fmt.Fprintf(&sb, "- Template: %s\n", tpl)
					break
				}
			}
		}
		sb.WriteString("\n")
	}

	// Deterministic output contract: agents using in-memory MCP documents often
	// finish with zero files on disk unless the target path is spelled out.
	if len(expandedWrites) > 0 {
		sb.WriteString("## Output Contract (Save to Disk Before Finishing)\n")
		for _, w := range expandedWrites {
			if filepath.Ext(w) == "" {
				fmt.Fprintf(&sb, "- %s is a DIRECTORY: create it and save output files directly inside it.\n", w)
			} else {
				fmt.Fprintf(&sb, "- %s is a FILE: write it with that exact path.\n", w)
			}
		}
		sb.WriteString("- Persist artifacts with file/save/export tools; in-memory documents alone fail post-gates.\n\n")
	}

	// Always inline explicit inline skills (e.g. impeccable craft floor) so they are
	// never silently dropped on retries or long role contracts.
	const maxInlineSkillBytes = 1800
	var skillsUsed []string
	if len(req.Skills) > 0 {
		sb.WriteString("## Active Skills\n")
		for _, sk := range req.Skills {
			skillsUsed = append(skillsUsed, sk.ID)
			resolvedPath := pack.ResolveSkillPath(req.RootDir, req.RunnerKind, sk)
			line := fmt.Sprintf("- %s: %s\n", sk.ID, resolvedPath)
			if sk.Inline && sk.Body != "" && len(sk.Body) <= maxInlineSkillBytes {
				line = fmt.Sprintf("### %s (%s)\n%s\n", sk.ID, resolvedPath, sk.Body)
			} else if sk.Source == "local" && sk.Body != "" && sb.Len()+len(sk.Body)+64 < maxBytes {
				line = fmt.Sprintf("### %s (%s)\n%s\n", sk.ID, resolvedPath, sk.Body)
			}
			sb.WriteString(line)
		}
		sb.WriteString("\n")
	}

	if len(req.Node.PostGates) > 0 {
		sb.WriteString("## Done Criteria (0-Token Gates)\n")
		for _, g := range req.Node.PostGates {
			fmt.Fprintf(&sb, "- %s\n", g)
			if g == "frontmatter_valid" {
				sb.WriteString("  (YAML frontmatter required: id, type, mission, status, summary <= 160 chars, links)\n")
			}
			if g == "sections_valid" {
				sb.WriteString("  (brief requires: ## Audience, ## User Flows, ## Style Dials, ## Signature Element, ## Anti-Patterns)\n")
				sb.WriteString("  (critique requires: ## Accessibility, ## Responsive, ## Motion, ## Copy, ## Craft)\n")
			}
			if strings.HasPrefix(g, "min_variants") {
				sb.WriteString("  (at least N .html/.png files under the Write directory)\n")
			}
			if strings.HasPrefix(g, "distinct_variants") {
				sb.WriteString("  (at least N structurally distinct layouts; recolored clones fail)\n")
			}
			if g == "html_craft" {
				sb.WriteString("  (no Inter default, no empty icon-* divs/placeholder boxes, no nested bordered cards, no banned #10B981/#F5F5F5 slop defaults)\n")
			}
			if g == "critique_fixes" {
				sb.WriteString("  (polish report must address every FAIL item from the critique)\n")
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Blocked? (Max 1 Ask)\n")
	sb.WriteString("Only if truly blocked, emit one line: `LOOM_ASK: {\"to\":\"<role>\",\"question\":\"...\",\"options\":[\"A\",\"B\"]}`\n")

	md := sb.String()
	b := len(md)
	return PacketResult{
		Markdown:    md,
		Bytes:       b,
		EstTokens:   (b + 3) / 4,
		SkillsUsed:  skillsUsed,
		LinkedNotes: linkedOrder,
	}, nil
}

func briefDirection(req PacketRequest) Direction {
	for _, rel := range req.Node.Reads {
		rel = strings.ReplaceAll(rel, "{{mission}}", req.MissionID)
		low := strings.ToLower(rel)
		if !strings.HasSuffix(low, ".md") || (!strings.Contains(low, "brief") && !strings.Contains(low, "30-design")) {
			continue
		}
		resolved := filepath.Join(req.RootDir, rel)
		if strings.HasPrefix(rel, "vault/") && req.VaultPath != "" {
			resolved = filepath.Join(req.VaultPath, strings.TrimPrefix(rel, "vault/"))
		}
		raw, err := os.ReadFile(resolved)
		if err != nil {
			continue
		}
		if d := ExtractDirection(raw); d.SurfaceMode != "" || d.StyleDials != "" || d.DesignTokens != "" {
			return d
		}
	}
	return Direction{}
}

// tasteMemory extracts compact Like/Avoid bullets from vault/50-decisions/TASTE.md
// so the designer adapts to the user's personal preferences across missions.
func tasteMemory(req PacketRequest) string {
	switch req.Node.ID {
	case "brief", "variants", "design_variants", "prototype", "critique", "polish":
	default:
		return ""
	}
	vaultDir := req.VaultPath
	if vaultDir == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(vaultDir, "50-decisions", "TASTE.md"))
	if err != nil {
		return ""
	}
	var lines []string
	section := ""
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## ") {
			h := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(line, "## ")))
			if h == "like" || h == "avoid" || h == "anchors" || h == "learned" {
				section = h
			} else {
				section = ""
			}
			continue
		}
		if section != "" && strings.HasPrefix(line, "- ") {
			lines = append(lines, fmt.Sprintf("- [%s] %s", strings.ToUpper(section), strings.TrimSpace(strings.TrimPrefix(line, "- "))))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	out := strings.Join(lines, "\n")
	if len(out) > 2000 {
		out = out[:1997] + "..."
	}
	return out
}

// designSystemLock injects the locked vault/30-design/DESIGN_SYSTEM.md into subsequent
// ui-ux-design missions so BL-002+ screens inherit exact fonts, palette, and elevation rules.
func designSystemLock(req PacketRequest) string {
	switch req.Node.ID {
	case "brief", "prototype", "critique", "polish":
	default:
		return ""
	}
	if req.VaultPath == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(req.VaultPath, "30-design", "DESIGN_SYSTEM.md"))
	if err != nil {
		return ""
	}
	_, body := splitFrontmatter(raw)
	text := strings.TrimSpace(string(body))
	if len(text) > 1200 {
		text = text[:1197] + "..."
	}
	return text
}

// screenshotHints lists rendered prototype screenshots generated for critique.
func screenshotHints(req PacketRequest) []string {
	if req.Node.ID != "critique" || req.VaultPath == "" || req.MissionID == "" {
		return nil
	}
	dir := filepath.Join(req.VaultPath, "30-design", req.MissionID+"-screenshots")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".png") {
			continue
		}
		out = append(out, filepath.Join("vault", "30-design", req.MissionID+"-screenshots", e.Name()))
	}
	return out
}

func templateForWrite(path string) string {
	low := strings.ToLower(path)
	switch {
	case strings.Contains(low, "-brief.md"):
		return "vault/90-templates/brief.md"
	case strings.Contains(low, "-spec.md"):
		return "vault/90-templates/spec.md"
	case strings.Contains(low, "-qa.md"):
		return "vault/90-templates/qa-report.md"
	case strings.Contains(low, "-critique.md"):
		return "vault/90-templates/critique.md"
	case strings.Contains(low, "-report.md"):
		return "vault/90-templates/market-report.md"
	case strings.Contains(low, "decision"):
		return "vault/90-templates/decision.md"
	case strings.Contains(low, "-primary.md"), strings.Contains(low, "-counterpoints.md"), strings.Contains(low, "-competitors.md"), strings.Contains(low, "-pricing.md"), strings.Contains(low, "-audience.md"):
		return "vault/90-templates/research.md"
	default:
		return ""
	}
}

var linksLineRe = regexp.MustCompile(`(?m)^links:\s*(.+)$`)

func sanitizeFrontmatterLinks(raw string) string {
	return linksLineRe.ReplaceAllStringFunc(raw, func(line string) string {
		if !strings.Contains(line, "[[") {
			return line
		}
		matches := wikiLinkRe.FindAllStringSubmatch(line, -1)
		if len(matches) == 0 {
			return line
		}
		quoted := make([]string, 0, len(matches))
		for _, m := range matches {
			quoted = append(quoted, fmt.Sprintf("%q", "[["+strings.TrimSpace(m[1])+"]]"))
		}
		return "links: [" + strings.Join(quoted, ", ") + "]"
	})
}

func extractWikiLinks(body string) []string {
	matches := wikiLinkRe.FindAllStringSubmatch(body, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	return out
}

func splitFrontmatter(raw []byte) ([]byte, []byte) {
	trimmed := bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
	if !bytes.HasPrefix(trimmed, []byte("---\n")) && !bytes.HasPrefix(trimmed, []byte("---\r\n")) {
		return nil, trimmed
	}
	rest := trimmed[4:]
	if bytes.HasPrefix(trimmed, []byte("---\r\n")) {
		rest = trimmed[5:]
	}
	idx := bytes.Index(rest, []byte("\n---\n"))
	endLen := 5
	if idx < 0 {
		idx = bytes.Index(rest, []byte("\n---\r\n"))
		endLen = 6
	}
	if idx < 0 {
		return nil, trimmed
	}
	return rest[:idx], rest[idx+endLen:]
}
