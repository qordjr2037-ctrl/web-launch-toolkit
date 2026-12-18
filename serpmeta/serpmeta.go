// Package serpmeta estimates how a page title and meta description will look
// on a desktop Google results page: pixel width, truncation point and common
// problems (too short, too long, missing keyword, repeated words).
//
// Widths use Arial metrics, the font Google uses for result titles (20px) and
// snippets (14px). Google truncates by pixel width, not by character count.
//
// A browser version of the same checks is at
// https://qordjr2037-ctrl.github.io/web-launch-toolkit/title-meta-checker/
package serpmeta

import (
	"strings"
	"unicode"
)

const (
	TitleFontPx       = 20.0
	TitleMaxPx        = 580.0
	TitleMinChars     = 30
	TitleMaxChars     = 60
	DescriptionFontPx = 14.0
	DescriptionMaxPx  = 920.0
	DescriptionMinLen = 70
	DescriptionMaxLen = 160
	ellipsis          = "..."
)

var asciiWidths = [95]int{278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278, 556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556, 1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778, 667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556, 333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556, 556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584}

func runeWidth(r rune) int {
	if r >= 32 && r <= 126 {
		return asciiWidths[r-32]
	}
	if unicode.In(r, unicode.Hangul, unicode.Han, unicode.Hiragana, unicode.Katakana) {
		return 1000
	}
	if unicode.IsSpace(r) {
		return 278
	}
	return 556
}

// Width returns the rendered width in pixels of s in Arial at sizePx.
func Width(s string, sizePx float64) float64 {
	total := 0
	for _, r := range s {
		total += runeWidth(r)
	}
	return float64(total) * sizePx / 1000
}

// Truncate cuts s so that s plus "..." fits in maxPx at sizePx, breaking at a
// word boundary when possible. It reports whether s was cut.
func Truncate(s string, sizePx, maxPx float64) (string, bool) {
	if Width(s, sizePx) <= maxPx {
		return s, false
	}
	limit := maxPx - Width(ellipsis, sizePx)
	var b strings.Builder
	used := 0.0
	for _, r := range s {
		w := float64(runeWidth(r)) * sizePx / 1000
		if used+w > limit {
			break
		}
		b.WriteRune(r)
		used += w
	}
	out := b.String()
	if i := strings.LastIndexByte(out, ' '); i > len(out)/2 {
		out = out[:i]
	}
	return strings.TrimRight(out, " ,;:-") + ellipsis, true
}

// Issue is one problem found by Check.
type Issue struct {
	Field   string // "title" or "description"
	Code    string // short machine-readable code
	Message string
}

// Report is the result of Check.
type Report struct {
	TitleChars       int
	TitlePx          float64
	TitleShown       string
	TitleCut         bool
	DescriptionChars int
	DescriptionPx    float64
	DescriptionShown string
	DescriptionCut   bool
	Issues           []Issue
}

// OK reports whether Check found no issues.
func (r Report) OK() bool { return len(r.Issues) == 0 }

// Check measures title and description and lists problems. keyword may be empty.
func Check(title, description, keyword string) Report {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	r := Report{
		TitleChars:       len([]rune(title)),
		TitlePx:          Width(title, TitleFontPx),
		DescriptionChars: len([]rune(description)),
		DescriptionPx:    Width(description, DescriptionFontPx),
	}
	r.TitleShown, r.TitleCut = Truncate(title, TitleFontPx, TitleMaxPx)
	r.DescriptionShown, r.DescriptionCut = Truncate(description, DescriptionFontPx, DescriptionMaxPx)
	add := func(field, code, msg string) { r.Issues = append(r.Issues, Issue{field, code, msg}) }

	switch {
	case title == "":
		add("title", "title-missing", "title is empty")
	case r.TitleChars < TitleMinChars:
		add("title", "title-short", "title is under 30 characters and wastes the space Google gives it")
	}
	if r.TitleCut {
		add("title", "title-cut", "title is wider than about 580px and will be cut with ...")
	} else if r.TitleChars > TitleMaxChars {
		add("title", "title-long", "title is over 60 characters and is often cut or rewritten")
	}
	switch {
	case description == "":
		add("description", "description-missing", "meta description is empty; Google will write its own snippet")
	case r.DescriptionChars < DescriptionMinLen:
		add("description", "description-short", "meta description is under 70 characters")
	}
	if r.DescriptionCut {
		add("description", "description-cut", "meta description is wider than about 920px and will be cut")
	}
	if kw := strings.ToLower(strings.TrimSpace(keyword)); kw != "" {
		lt := strings.ToLower(title)
		if i := strings.Index(lt, kw); i < 0 {
			add("title", "keyword-not-in-title", "keyword does not appear in the title")
		} else if i > len(lt)/2 {
			add("title", "keyword-late-in-title", "keyword appears in the second half of the title")
		}
		if !strings.Contains(strings.ToLower(description), kw) {
			add("description", "keyword-not-in-description", "keyword does not appear in the meta description")
		}
	}
	for _, f := range []struct{ field, text string }{{"title", title}, {"description", description}} {
		if w := repeatedWord(f.text, 3); w != "" {
			add(f.field, "repeated-word", "the word \""+w+"\" is repeated 3 or more times")
		}
	}
	return r
}

func repeatedWord(s string, n int) string {
	counts := map[string]int{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len([]rune(w)) < 3 {
			continue
		}
		counts[w]++
		if counts[w] == n {
			return w
		}
	}
	return ""
}
