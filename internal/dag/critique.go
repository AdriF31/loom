package dag

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var critiqueFailRe = regexp.MustCompile(`(?i)(?:❌\s*)?\bFAIL\b\s*[:\-–]\s*(.+)`)

var critiqueStopwords = map[string]bool{
	"with": true, "from": true, "that": true, "this": true, "into": true,
	"missing": true, "not": true, "the": true, "and": true, "for": true,
	"critical": true, "states": true, "items": true, "violations": true,
	"ensure": true, "enforced": true, "complete": true, "incomplete": true,
}

// checkCritiqueFixes is a 0-token gate ensuring the polish report references
// every FAIL item recorded by the critic instead of cosmetic-only edits.
func checkCritiqueFixes(ec EvalContext, arg string) GateResult {
	critiqueRel := arg
	if critiqueRel == "" {
		critiqueRel = "vault/30-design/{{mission}}-critique.md"
	}
	critiquePath := resolveTarget(ec, critiqueRel)
	raw, err := os.ReadFile(critiquePath)
	if err != nil {
		return GateResult{Passed: false, Reason: fmt.Sprintf("read critique %s: %v", critiqueRel, err)}
	}
	var fails []string
	for _, line := range strings.Split(string(raw), "\n") {
		m := critiqueFailRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		title := strings.TrimSpace(m[1])
		title = strings.TrimRight(title, "*` ")
		if title != "" {
			fails = append(fails, title)
		}
	}
	if len(fails) == 0 {
		return GateResult{Passed: true}
	}

	polishRel := "vault/30-design/{{mission}}-polish.md"
	for _, w := range ec.Writes {
		if strings.HasSuffix(strings.ToLower(w), "-polish.md") {
			polishRel = w
			break
		}
	}
	polishPath := resolveTarget(ec, polishRel)
	pRaw, err := os.ReadFile(polishPath)
	if err != nil {
		return GateResult{Passed: false, Reason: fmt.Sprintf("read polish report %s: %v", polishRel, err)}
	}
	polish := normalizeWords(string(pRaw))

	for _, title := range fails {
		terms := critiqueKeywords(title)
		if len(terms) == 0 {
			continue
		}
		hits := 0
		for _, t := range terms {
			if strings.Contains(polish, t) {
				hits++
			}
		}
		need := 1
		if len(terms) >= 3 {
			need = 2
		}
		if hits < need {
			return GateResult{
				Passed: false,
				Reason: fmt.Sprintf("polish report %s does not address critique FAIL %q (expected terms %v)", polishRel, title, terms),
			}
		}
	}
	return GateResult{Passed: true}
}

var wordSplitRe = regexp.MustCompile(`[^a-z0-9]+`)

func normalizeWords(s string) string {
	return " " + strings.TrimSpace(wordSplitRe.ReplaceAllString(strings.ToLower(s), " ")) + " "
}

func critiqueKeywords(title string) []string {
	var out []string
	seen := make(map[string]bool)
	for _, w := range wordSplitRe.Split(strings.ToLower(title), -1) {
		if len(w) < 4 || critiqueStopwords[w] || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, w)
		if len(out) == 6 {
			break
		}
	}
	return out
}
