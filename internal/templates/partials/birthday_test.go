package partials

import (
	"strings"
	"testing"

	"github.com/damongolding/immich-kiosk/internal/birthday"
)

func TestBirthdayBannerEscapesNames(t *testing.T) {
	var b strings.Builder
	err := BirthdayBanner([]birthday.Celebrant{{ID: "id", Name: `<b>Sarah</b>`, Age: 7, English: true}}).Render(t.Context(), &b)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if strings.Contains(b.String(), "<b>") || !strings.Contains(b.String(), "&lt;b&gt;Sarah&lt;/b&gt;") {
		t.Errorf("banner = %s, want the name escaped", b.String())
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
