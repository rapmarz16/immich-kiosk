package partials

import (
	"slices"
	"strings"
	"testing"

	"github.com/damongolding/immich-kiosk/internal/birthday"
	"github.com/damongolding/immich-kiosk/internal/common"
	"github.com/damongolding/immich-kiosk/internal/config"
	"github.com/damongolding/immich-kiosk/internal/immich"
)

func TestBirthdayFaces(t *testing.T) {
	face := func(x1, y1, x2, y2 int) immich.Face {
		return immich.Face{ImageWidth: 1000, ImageHeight: 500, BoundingBoxX1: x1, BoundingBoxY1: y1, BoundingBoxX2: x2, BoundingBoxY2: y2}
	}

	got := birthdayFaces(immich.Asset{
		People: []immich.Person{
			{ID: "sarah", Faces: []immich.Face{face(100, 100, 200, 200)}},
			{ID: "past the edge", Faces: []immich.Face{face(-20, -10, 100, 100)}},
			{ID: "empty", Faces: []immich.Face{face(0, 0, 0, 0)}},
			{ID: "no size", Faces: []immich.Face{{BoundingBoxX2: 10, BoundingBoxY2: 10}}},
		},
		UnassignedFaces: []immich.Face{face(500, 0, 1000, 500)},
	})

	want := []birthdayFace{
		{ID: "sarah", X1: 0.1, Y1: 0.2, X2: 0.2, Y2: 0.4},
		{ID: "past the edge", X2: 0.1, Y2: 0.2},
		{X1: 0.5, X2: 1, Y2: 1},
	}
	if !slices.Equal(got, want) {
		t.Errorf("birthdayFaces() = %+v, want %+v", got, want)
	}
}

func TestShowBirthdayBalloons(t *testing.T) {
	enabled := config.Birthdays{Enabled: true}

	tests := []struct {
		name   string
		config config.Config
		asset  immich.Asset
		want   bool
	}{
		{"photo", config.Config{Birthdays: enabled}, immich.Asset{}, true},
		{"birthdays off", config.Config{}, immich.Asset{}, false},
		{"UI disabled", config.Config{Birthdays: enabled, DisableUI: true}, immich.Asset{}, false},
		{"live photo", config.Config{Birthdays: enabled, LivePhotos: true}, immich.Asset{LivePhotoVideoID: "id"}, false},
		{"live photo shown as a still", config.Config{Birthdays: enabled}, immich.Asset{LivePhotoVideoID: "id"}, true},
		{"live photos on, ordinary photo", config.Config{Birthdays: enabled, LivePhotos: true}, immich.Asset{}, true},
		{"zoom", config.Config{Birthdays: enabled, ImageEffect: "zoom"}, immich.Asset{}, false},
		{"smart zoom", config.Config{Birthdays: enabled, ImageEffect: "smart-zoom"}, immich.Asset{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := showBirthdayBalloons(common.ViewData{Config: tt.config}, tt.asset); got != tt.want {
				t.Errorf("showBirthdayBalloons() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestBirthdayBannerPeople(t *testing.T) {
	var b strings.Builder
	err := BirthdayBanner([]birthday.Celebrant{{ID: "id", Name: `"Sarah"`, Age: 7, English: true}}).Render(t.Context(), &b)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if want := `data-people="[{&#34;id&#34;:&#34;id&#34;,&#34;name&#34;:&#34;\&#34;Sarah\&#34;&#34;}]"`; !strings.Contains(b.String(), want) {
		t.Errorf("banner = %s, want it to contain %s", b.String(), want)
	}
}
