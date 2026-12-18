package serpmeta

import (
	"fmt"
	"strings"
	"testing"
)

func TestWidth(t *testing.T) {
	if got := Width("WWW", 20); got < 56 || got > 57 {
		t.Fatalf("WWW width = %v", got)
	}
	if Width("iii", 20) >= Width("MMM", 20) {
		t.Fatal("narrow letters should be narrower than wide ones")
	}
}

func TestTruncate(t *testing.T) {
	long := strings.Repeat("Brake pad replacement cost ", 6)
	out, cut := Truncate(long, TitleFontPx, TitleMaxPx)
	if !cut || !strings.HasSuffix(out, "...") || Width(out, TitleFontPx) > TitleMaxPx {
		t.Fatalf("bad truncation %q cut=%v", out, cut)
	}
	if _, cut := Truncate("Short title", TitleFontPx, TitleMaxPx); cut {
		t.Fatal("short title should not be cut")
	}
}

func TestCheckGood(t *testing.T) {
	r := Check("Brake pad replacement: cost, time and doing it yourself",
		"How much a brake pad replacement costs at a shop versus at home, how long it takes and the tools you need.",
		"brake pad replacement")
	if !r.OK() {
		t.Fatalf("unexpected issues: %+v", r.Issues)
	}
}

func TestCheckProblems(t *testing.T) {
	r := Check("Cheap shoes", "", "running shoes")
	want := map[string]bool{"title-short": true, "description-missing": true, "keyword-not-in-title": true}
	for _, is := range r.Issues {
		delete(want, is.Code)
	}
	if len(want) != 0 {
		t.Fatalf("missing issues %v in %+v", want, r.Issues)
	}
	r = Check("Shoes shoes shoes and more shoes for everyone today", "x", "")
	found := false
	for _, is := range r.Issues {
		if is.Code == "repeated-word" {
			found = true
		}
	}
	if !found {
		t.Fatal("repeated word not found")
	}
}

func ExampleCheck() {
	r := Check("Title tag checker", "Check how long your title is.", "")
	for _, is := range r.Issues {
		fmt.Println(is.Code)
	}
	// Output:
	// title-short
	// description-short
}
