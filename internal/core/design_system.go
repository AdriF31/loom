package core

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"loom/internal/vault"
)

const designSystemRelPath = "30-design/DESIGN_SYSTEM.md"

var (
	rootBlockRe = regexp.MustCompile(`(?is):root\s*\{([^}]*)\}`)
	fontLinkRe  = regexp.MustCompile(`(?i)<link[^>]+fonts\.googleapis\.com[^>]+>`)
)

// HasDesignSystem returns true when the project already has a locked vault/30-design/DESIGN_SYSTEM.md.
func HasDesignSystem(vaultPath string) bool {
	if vaultPath == "" {
		return false
	}
	info, err := os.Stat(filepath.Join(vaultPath, designSystemRelPath))
	return err == nil && !info.IsDir() && info.Size() > 40
}

// ExportDesignSystemFromHTML deterministically locks the project's visual foundation (0 tokens)
// into vault/30-design/DESIGN_SYSTEM.md from the finalized HTML deliverable of the foundation mission.
func ExportDesignSystemFromHTML(vaultPath, missionID string) bool {
	if vaultPath == "" || missionID == "" || HasDesignSystem(vaultPath) {
		return false
	}
	candidates := []string{
		filepath.Join(vaultPath, "30-design", missionID+"-polished.html"),
		filepath.Join(vaultPath, "30-design", missionID+"-prototype.html"),
	}
	var htmlPath string
	var raw []byte
	for _, p := range candidates {
		if b, err := os.ReadFile(p); err == nil && len(b) > 0 {
			htmlPath = p
			raw = b
			break
		}
	}
	if htmlPath == "" {
		return false
	}
	html := string(raw)
	rootCSS := ""
	if m := rootBlockRe.FindStringSubmatch(html); len(m) == 2 {
		lines := make([]string, 0, 16)
		for _, ln := range strings.Split(m[1], "\n") {
			t := strings.TrimSpace(ln)
			if t == "" || strings.HasPrefix(t, "/*") {
				continue
			}
			lines = append(lines, "  "+t)
			if len(lines) >= 24 {
				break
			}
		}
		rootCSS = strings.Join(lines, "\n")
	}
	fontLink := strings.TrimSpace(fontLinkRe.FindString(html))
	briefRaw, _ := os.ReadFile(filepath.Join(vaultPath, "30-design", missionID+"-brief.md"))
	dir := vault.ExtractDirection(briefRaw)

	var sb strings.Builder
	sb.WriteString("---\n")
	sb.WriteString("id: DESIGN_SYSTEM\n")
	sb.WriteString("type: spec\n")
	fmt.Fprintf(&sb, "mission: %s\n", missionID)
	sb.WriteString("status: approved\n")
	fmt.Fprintf(&sb, "summary: \"Locked design system foundation exported from %s for BL-002+ screens.\"\n", filepath.Base(htmlPath))
	fmt.Fprintf(&sb, "links: [\"[[%s]]\"]\n", missionID)
	sb.WriteString("tags: [design-system, locked]\n")
	sb.WriteString("---\n\n")
	fmt.Fprintf(&sb, "# Locked Design System (from %s)\n\n", missionID)
	if dir.SurfaceMode != "" {
		fmt.Fprintf(&sb, "Surface Mode: %s\n", dir.SurfaceMode)
	}
	if dir.StyleDials != "" {
		fmt.Fprintf(&sb, "Style Dials: %s\n", dir.StyleDials)
	}
	if fontLink != "" {
		fmt.Fprintf(&sb, "\n## Google Fonts\n```html\n%s\n```\n", fontLink)
	}
	if rootCSS != "" {
		fmt.Fprintf(&sb, "\n## Locked :root Tokens\n```css\n:root {\n%s\n}\n```\n", rootCSS)
	}
	sb.WriteString("\n## Inheritance Rule\n")
	sb.WriteString("- All subsequent backlog screens (`BL-002+`) MUST reuse these exact fonts, `:root` palette tokens, spacing rhythm, and single elevation layer.\n")
	sb.WriteString("- Skip re-exploring visual variants unless the user explicitly asks to change the design direction.\n")

	outPath := filepath.Join(vaultPath, designSystemRelPath)
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return false
	}
	return os.WriteFile(outPath, []byte(sb.String()), 0o644) == nil
}
