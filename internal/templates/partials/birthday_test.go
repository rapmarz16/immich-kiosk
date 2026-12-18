package partials

import (
	"strings"
	"testing"
)

func TestBirthdayBannerEscapesNames(t *testing.T) {
	var b strings.Builder
	err := BirthdayBanner([]string{`Happy 7th Birthday, <b>Sarah</b>! (English)`}).Render(t.Context(), &b)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if strings.Contains(b.String(), "<b>") || !strings.Contains(b.String(), "&lt;b&gt;Sarah&lt;/b&gt;") {
		t.Errorf("banner = %s, want the name escaped", b.String())
	}
}

func TestBirthdayBannerLines(t *testing.T) {
	var b strings.Builder
	if err := BirthdayBanner([]string{"one", "two", "three"}).Render(t.Context(), &b); err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := strings.Count(b.String(), "<br>"); got != 2 {
		t.Errorf("banner = %s, want 2 line breaks, got %d", b.String(), got)
	}
}

func TestBirthdayBannerEmpty(t *testing.T) {
	var b strings.Builder
	if err := BirthdayBanner(nil).Render(t.Context(), &b); err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if b.Len() != 0 {
		t.Errorf("banner = %q, want nothing", b.String())
	}
}
