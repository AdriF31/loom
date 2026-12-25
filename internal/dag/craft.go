package dag

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	interPrimaryRe  = regexp.MustCompile(`(?i)font-family\s*:\s*['"]?Inter['"]?\s*[,;}]`)
	emptyIconDivRe  = regexp.MustCompile(`(?is)<(div|span)\b[^>]*class\s*=\s*["'][^"']*\b(icon|avatar|placeholder)[a-z0-9_-]*\b[^"']*["'][^>]*>\s*</(div|span)>`)
	cssBlockRe      = regexp.MustCompile(`(?is)\.(panel|card)\s*\{([^}]*)\}`)
	borderedPropRe  = regexp.MustCompile(`(?i)border\s*:\s*1px\s+solid\b`)
	nestedCardTagRe = regexp.MustCompile(`(?is)<div\b[^>]*class\s*=\s*["'][^"']*\bpanel\b[^"']*["'][^>]*>.*?<div\b[^>]*class\s*=\s*["'][^"']*\bcard\b`)
	slopEmojiRe     = regexp.MustCompile(`[👋📊💬⏰🚀✨🔥💡]`)
)

// checkHTMLCraft runs deterministic 0-token anti-slop checks on exported HTML files.
// It rejects the exact failure modes seen in real ui-ux-design runs:
//   - primary font-family: Inter default
//   - bare empty icon/avatar/placeholder divs with no <svg> or content
//   - generic #10B981 + (#F5F5F5|#FAFAF9) slop palette pair
//   - nested bordered .panel -> .card containers
func checkHTMLCraft(ec EvalContext) GateResult {
	var htmlFiles []string
	for _, rel := range ec.Writes {
		p := resolveTarget(ec, rel)
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			if strings.HasSuffix(strings.ToLower(p), ".html") {
				htmlFiles = append(htmlFiles, p)
			}
			continue
		}
		_ = filepath.Walk(p, func(path string, fi os.FileInfo, werr error) error {
			if werr != nil || fi.IsDir() {
				return nil
			}
			if strings.HasSuffix(strings.ToLower(fi.Name()), ".html") {
				htmlFiles = append(htmlFiles, path)
			}
			return nil
		})
	}
	if len(htmlFiles) == 0 {
		return GateResult{Gate: "html_craft", Passed: true}
	}

	var issues []string
	for _, f := range htmlFiles {
		raw, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		name := filepath.Base(f)
		for _, msg := range InspectHTMLCraft(string(raw)) {
			issues = append(issues, fmt.Sprintf("%s: %s", name, msg))
		}
	}
	if len(issues) > 0 {
		return GateResult{
			Gate:   "html_craft",
			Passed: false,
			Reason: strings.Join(issues, "; "),
		}
	}
	return GateResult{Gate: "html_craft", Passed: true}
}

// InspectHTMLCraft checks a single HTML document for concrete anti-slop violations.
func InspectHTMLCraft(html string) []string {
	var issues []string
	low := strings.ToLower(html)

	if interPrimaryRe.MatchString(html) {
		issues = append(issues, "uses Inter as primary font-family — use the brief's non-Inter font pairing")
	}
	if m := emptyIconDivRe.FindString(html); m != "" {
		issues = append(issues, "contains empty icon/avatar placeholder box without inline <svg> or label")
	}
	if strings.Contains(low, "#10b981") && (strings.Contains(low, "#f5f5f5") || strings.Contains(low, "#fafaf9")) {
		issues = append(issues, "uses generic slop palette (#10B981 + #F5F5F5/#FAFAF9) — apply brief Design Tokens")
	}
	bordered := make(map[string]bool)
	for _, m := range cssBlockRe.FindAllStringSubmatch(html, -1) {
		if borderedPropRe.MatchString(m[2]) {
			bordered[strings.ToLower(m[1])] = true
		}
	}
	if bordered["panel"] && bordered["card"] && nestedCardTagRe.MatchString(html) {
		issues = append(issues, "contains nested bordered .panel > .card containers — flatten elevation to one layer")
	}
	if slopEmojiRe.MatchString(html) {
		issues = append(issues, "uses emoji glyph as UI icon/decoration — replace with crisp inline <svg> icon")
	}
	return issues
}
