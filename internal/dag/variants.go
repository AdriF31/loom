package dag

import (
	"bytes"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	gridW = 8
	gridH = 16
)

var (
	cssLayoutRe = regexp.MustCompile(`(?i)(display\s*:\s*(?:grid|flex)|grid-template-columns\s*:[^;}]+|flex-direction\s*:[^;}]+|max-width\s*:[^;}]+)`)
	htmlTagRe   = regexp.MustCompile(`(?i)<(section|article|header|nav|div|button)\b`)
)

// variantLayoutFingerprint produces a coarse 0-token structural signature so
// recolored clones of the same wireframe do not satisfy distinct_variants.
func variantLayoutFingerprint(raw []byte, ext string) string {
	if ext == ".png" {
		return pngLayoutFingerprint(raw)
	}
	return htmlLayoutFingerprint(raw)
}

func pngLayoutFingerprint(raw []byte) string {
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return ""
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return ""
	}
	var grid [gridW * gridH]float64
	for gy := 0; gy < gridH; gy++ {
		for gx := 0; gx < gridW; gx++ {
			x0 := b.Min.X + gx*b.Dx()/gridW
			x1 := b.Min.X + (gx+1)*b.Dx()/gridW
			y0 := b.Min.Y + gy*b.Dy()/gridH
			y1 := b.Min.Y + (gy+1)*b.Dy()/gridH
			var sum float64
			n := 0
			for y := y0; y < y1; y += 2 {
				for x := x0; x < x1; x += 2 {
					r, g, bl, _ := img.At(x, y).RGBA()
					sum += 0.299*float64(r>>8) + 0.587*float64(g>>8) + 0.114*float64(bl>>8)
					n++
				}
			}
			if n > 0 {
				grid[gy*gridW+gx] = sum / float64(n)
			}
		}
	}
	// Normalize away uniform brightness/hue shifts so recolored clones collapse
	// to the same structural signature.
	var mean float64
	for _, v := range grid {
		mean += v
	}
	mean /= float64(len(grid))
	var variance float64
	for _, v := range grid {
		variance += (v - mean) * (v - mean)
	}
	std := math.Sqrt(variance / float64(len(grid)))
	var sb strings.Builder
	sb.WriteString("p:")
	for _, v := range grid {
		switch {
		case std < 3:
			sb.WriteByte('1')
		case v < mean-0.5*std:
			sb.WriteByte('0')
		case v > mean+0.5*std:
			sb.WriteByte('2')
		default:
			sb.WriteByte('1')
		}
	}
	return sb.String()
}

func htmlLayoutFingerprint(raw []byte) string {
	s := string(raw)
	props := cssLayoutRe.FindAllString(s, -1)
	tags := htmlTagRe.FindAllStringSubmatch(s, -1)
	if len(props) == 0 && len(tags) == 0 {
		return ""
	}
	norm := make([]string, 0, len(props))
	for _, p := range props {
		norm = append(norm, strings.Join(strings.Fields(strings.ToLower(p)), ""))
	}
	sort.Strings(norm)
	tagCounts := make(map[string]int)
	for _, m := range tags {
		tagCounts[strings.ToLower(m[1])]++
	}
	var parts []string
	for k, v := range tagCounts {
		parts = append(parts, k)
		// Structural density bucket, not exact markup count.
		parts = append(parts, string(rune('0'+minInt(v/3, 9))))
	}
	sort.Strings(parts)
	return "h:" + strings.Join(norm, "|") + "#" + strings.Join(parts, ",")
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func fingerprintsSimilar(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if strings.HasPrefix(a, "p:") && strings.HasPrefix(b, "p:") && len(a) == len(b) {
		diff := 0
		for i := range a {
			if a[i] != b[i] {
				diff++
			}
		}
		return diff <= len(a)*6/100
	}
	return a == b
}

func collectVariantFingerprints(ec EvalContext) (distinct, files int, roots []string) {
	seen := make([]string, 0, 4)
	for _, rel := range ec.Writes {
		p := resolveTarget(ec, rel)
		roots = append(roots, p)
		_ = filepath.Walk(p, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(info.Name()))
			if ext != ".png" && ext != ".html" {
				return nil
			}
			raw, rerr := os.ReadFile(path)
			if rerr != nil {
				return nil
			}
			sig := variantLayoutFingerprint(raw, ext)
			if sig == "" {
				return nil
			}
			files++
			similar := false
			for _, prev := range seen {
				if fingerprintsSimilar(sig, prev) {
					similar = true
					break
				}
			}
			if !similar {
				seen = append(seen, sig)
			}
			return nil
		})
	}
	return len(seen), files, roots
}
