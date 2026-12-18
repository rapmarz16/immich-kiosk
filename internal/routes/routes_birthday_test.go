package routes

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/damongolding/immich-kiosk/internal/birthday"
	"github.com/damongolding/immich-kiosk/internal/common"
	"github.com/damongolding/immich-kiosk/internal/config"
	"github.com/damongolding/immich-kiosk/internal/templates/views"
)

func TestBirthday(t *testing.T) {
	const album = "11111111-1111-1111-1111-111111111111"

	tests := []struct {
		name     string
		person   string
		testDate string
		want     string
	}{
		{"birthday", "Sarah", "2026-06-15T12:00", "Happy 7th Birthday, Sarah! (English)"},
		{"name is escaped", "<b>Sarah</b>", "2026-06-15T12:00", "Happy 7th Birthday, &lt;b&gt;Sarah&lt;/b&gt;! (English)"},
		{"no birthday clears the banner", "Sarah", "2026-06-16T12:00", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rt := newRouteTest(t)
			rt.cfg.Birthdays = config.Birthdays{Enabled: true, MinPhotos: 3, TestDate: tt.testDate}
			rt.immich.Handle("GET /api/people", respondJSON(http.StatusOK,
				`{"people":[{"id":"person","name":"`+tt.person+`","birthDate":"2019-06-15"}]}`))
			rt.immich.Handle("POST /api/search/metadata", respondJSON(http.StatusOK,
				`{"assets":{"items":[{"id":"1"},{"id":"2"},{"id":"3"}]}}`))

			// The album comes from the page, as it does when it is set in the URL.
			rec, err := rt.servePost(Birthday(rt.cfg, common.New(), birthday.NewFinder()), "/birthday", url.Values{"album": {album}})
			if err != nil {
				t.Fatalf("Birthday() error = %v", err)
			}

			// htmx doesn't swap a 204, which would leave yesterday's banner up.
			if rec.Code != http.StatusOK {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
			}

			body := rec.Body.String()
			if tt.want == "" {
				if strings.TrimSpace(body) != "" {
					t.Errorf("body = %q, want it empty", body)
				}
				return
			}
			if !strings.Contains(body, tt.want) {
				t.Errorf("body = %q, want it to contain %q", body, tt.want)
			}
		})
	}
}

func TestBirthdayWithAnniversary(t *testing.T) {
	anniversary := config.Anniversary{Names: "Moshe & Sarah", Date: "2001-06-15", Calendar: config.AnniversaryEnglish}

	t.Run("on a second line", func(t *testing.T) {
		rt := newRouteTest(t)
		rt.cfg.Birthdays = config.Birthdays{Enabled: true, MinPhotos: 3, TestDate: "2026-06-15T12:00", Anniversaries: []config.Anniversary{anniversary}}
		rt.immich.Handle("GET /api/people", respondJSON(http.StatusOK,
			`{"people":[{"id":"person","name":"Sarah","birthDate":"2019-06-15"}]}`))
		rt.immich.Handle("POST /api/search/metadata", respondJSON(http.StatusOK,
			`{"assets":{"items":[{"id":"1"},{"id":"2"},{"id":"3"}]}}`))

		rec, err := rt.servePost(Birthday(rt.cfg, common.New(), birthday.NewFinder()), "/birthday", url.Values{"album": {"11111111-1111-1111-1111-111111111111"}})
		if err != nil {
			t.Fatalf("Birthday() error = %v", err)
		}

		want := "Happy 7th Birthday, Sarah! (English)<br> Happy 25th Anniversary, Moshe &amp; Sarah! (English)"
		if body := strings.Join(strings.Fields(rec.Body.String()), " "); !strings.Contains(body, want) {
			t.Errorf("body = %q, want it to contain %q", body, want)
		}
	})

	t.Run("without an album", func(t *testing.T) {
		rt := newRouteTest(t)
		rt.cfg.Birthdays = config.Birthdays{Enabled: true, MinPhotos: 3, TestDate: "2026-06-15T12:00", Anniversaries: []config.Anniversary{anniversary}}

		rec, err := rt.servePost(Birthday(rt.cfg, common.New(), birthday.NewFinder()), "/birthday", url.Values{})
		if err != nil {
			t.Fatalf("Birthday() error = %v", err)
		}
		if want := "Happy 25th Anniversary, Moshe &amp; Sarah! (English)"; !strings.Contains(rec.Body.String(), want) {
			t.Errorf("body = %q, want it to contain %q", rec.Body.String(), want)
		}
	})
}

func TestHomeBirthdayPlaceholder(t *testing.T) {
	tests := []struct {
		name      string
		enabled   bool
		disableUI bool
		want      bool
	}{
		{"enabled", true, false, true},
		{"off by default", false, false, false},
		{"UI disabled", true, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rt := newRouteTest(t)
			rt.cfg.Birthdays.Enabled = tt.enabled
			rt.cfg.DisableUI = tt.disableUI

			var b strings.Builder
			if err := views.Home(common.ViewData{Config: *rt.cfg}, "").Render(context.Background(), &b); err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if got := strings.Contains(b.String(), `id="birthday-container"`); got != tt.want {
				t.Errorf("has the banner placeholder = %t, want %t", got, tt.want)
			}
		})
	}
}
