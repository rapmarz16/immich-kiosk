package birthday

import (
	"slices"
	"testing"

	"github.com/damongolding/immich-kiosk/internal/config"
)

func TestAnniversaries(t *testing.T) {
	// 1 January 2000 was 23 Tevet 5760. That falls on 12 January 2026, and
	// starts at sunset the evening before.
	wedding := config.Anniversary{Names: "Moshe & Sarah", Date: "2000-01-01", Calendar: config.AnniversaryBoth}
	afterSunset := wedding
	afterSunset.AfterSunset = true
	englishOnly := wedding
	englishOnly.Calendar = config.AnniversaryEnglish
	hebrewOnly := wedding
	hebrewOnly.Calendar = config.AnniversaryHebrew
	thisYear := wedding
	thisYear.Date = "2026-01-01"

	tests := []struct {
		name        string
		anniversary config.Anniversary
		now         string
		want        []Anniversary
	}{
		{"English", wedding, "2026-01-01 12:00:00", []Anniversary{{Names: "Moshe & Sarah", Years: 26, English: true}}},
		{"Hebrew", wedding, "2026-01-12 12:00:00", []Anniversary{{Names: "Moshe & Sarah", Years: 26, Hebrew: true}}},
		{"Hebrew starts at sunset", wedding, "2026-01-11 20:00:00", []Anniversary{{Names: "Moshe & Sarah", Years: 26, Hebrew: true}}},
		{"not before sunset", wedding, "2026-01-11 12:00:00", nil},
		{"after sunset moves the Hebrew date", afterSunset, "2026-01-13 12:00:00", []Anniversary{{Names: "Moshe & Sarah", Years: 26, Hebrew: true}}},
		{"after sunset is not the day before", afterSunset, "2026-01-12 12:00:00", nil},
		{"after sunset leaves the English date", afterSunset, "2026-01-01 12:00:00", []Anniversary{{Names: "Moshe & Sarah", Years: 26, English: true}}},
		{"English only skips Hebrew", englishOnly, "2026-01-12 12:00:00", nil},
		{"Hebrew only skips English", hebrewOnly, "2026-01-01 12:00:00", nil},
		{"Hebrew only", hebrewOnly, "2026-01-12 12:00:00", []Anniversary{{Names: "Moshe & Sarah", Years: 26, Hebrew: true}}},
		{"wedding day", thisYear, "2026-01-01 12:00:00", nil},
		{"other day", wedding, "2026-03-01 12:00:00", nil},
	}

	calendar := NewCalendar(config.Birthdays{}, torontoWeather())

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calendar.Anniversaries(at(t, tt.now), []config.Anniversary{tt.anniversary})
			if !slices.Equal(got, tt.want) {
				t.Errorf("Anniversaries() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAnniversariesWithoutLocation(t *testing.T) {
	calendar := NewCalendar(config.Birthdays{}, config.WeatherConfig{})
	wedding := config.Anniversary{Names: "Moshe & Sarah", Date: "2000-01-01", Calendar: config.AnniversaryBoth}

	if got := calendar.Anniversaries(at(t, "2026-01-12 12:00:00"), []config.Anniversary{wedding}); got != nil {
		t.Errorf("Hebrew anniversary without a location = %+v, want none", got)
	}
	if got := calendar.Anniversaries(at(t, "2026-01-01 12:00:00"), []config.Anniversary{wedding}); len(got) != 1 {
		t.Errorf("English anniversary without a location = %+v, want one", got)
	}
}

func TestAnniversariesOrderAndMessage(t *testing.T) {
	calendar := NewCalendar(config.Birthdays{}, torontoWeather())
	got := calendar.Anniversaries(at(t, "2026-06-24 12:00:00"), []config.Anniversary{
		{Names: "dina & Avi", Date: "1990-06-24", Calendar: config.AnniversaryEnglish, Message: "Mazel tov!"},
		{Names: "Chana & Yosef", Date: "2001-06-24", Calendar: config.AnniversaryEnglish},
	})

	want := []Anniversary{
		{Names: "Chana & Yosef", Years: 25, English: true},
		{Names: "dina & Avi", Years: 36, English: true, Message: "Mazel tov!"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Anniversaries() = %+v, want %+v", got, want)
	}
}

func TestUpcomingAnniversaries(t *testing.T) {
	cfg := config.Config{Weather: torontoWeather()}
	cfg.Kiosk.Debug = true
	cfg.Birthdays.TestDate = "2025-12-25T12:00"
	cfg.Birthdays.Anniversaries = []config.Anniversary{{Names: "Moshe & Sarah", Date: "2000-01-01", Calendar: config.AnniversaryBoth}}

	got := UpcomingAnniversaries(cfg)

	var dates []string
	for _, u := range got {
		dates = append(dates, u.Date.Format("2006-01-02")+" "+u.calendars())
	}
	if want := []string{"2026-01-01 English", "2026-01-12 Hebrew"}; !slices.Equal(dates, want) {
		t.Errorf("UpcomingAnniversaries() = %v, want %v", dates, want)
	}
}
