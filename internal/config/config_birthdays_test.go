package config

import (
	"os"
	"slices"
	"testing"

	"github.com/damongolding/immich-kiosk/internal/kiosk"
)

const (
	testPersonOne = "11111111-1111-4111-8111-111111111111"
	testPersonTwo = "22222222-2222-4222-8222-222222222222"
)

func loadBirthdays(t *testing.T, env map[string]string) Birthdays {
	t.Helper()
	t.Setenv("KIOSK_IMMICH_URL", "http://immich.local")
	t.Setenv("KIOSK_IMMICH_API_KEY", "12345")
	for k, v := range env {
		t.Setenv(k, v)
	}

	c := New()
	if err := c.Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	return c.Birthdays
}

func TestBirthdaysDefaults(t *testing.T) {
	got := loadBirthdays(t, nil)
	if got.Enabled || got.MinPhotos != 3 || len(got.ExcludedPeople) != 0 || len(got.BornAfterSunset) != 0 || got.TestDate != "" {
		t.Errorf("Birthdays = %+v, want defaults", got)
	}
}

func TestBirthdaysFromEnvironment(t *testing.T) {
	got := loadBirthdays(t, map[string]string{
		"KIOSK_BIRTHDAYS_ENABLED":           "true",
		"KIOSK_BIRTHDAYS_MIN_PHOTOS":        "5",
		"KIOSK_BIRTHDAYS_EXCLUDED_PEOPLE":   testPersonOne + ", " + testPersonTwo,
		"KIOSK_BIRTHDAYS_BORN_AFTER_SUNSET": testPersonTwo,
	})

	if !got.Enabled || got.MinPhotos != 5 {
		t.Errorf("Enabled = %v, MinPhotos = %d, want true, 5", got.Enabled, got.MinPhotos)
	}
	if want := []string{testPersonOne, testPersonTwo}; !slices.Equal(got.ExcludedPeople, want) {
		t.Errorf("ExcludedPeople = %v, want %v", got.ExcludedPeople, want)
	}
	if want := []string{testPersonTwo}; !slices.Equal(got.BornAfterSunset, want) {
		t.Errorf("BornAfterSunset = %v, want %v", got.BornAfterSunset, want)
	}
}

func TestBirthdaysInvalidMinPhotosUsesDefault(t *testing.T) {
	for _, value := range []string{"0", "-2"} {
		t.Run(value, func(t *testing.T) {
			got := loadBirthdays(t, map[string]string{"KIOSK_BIRTHDAYS_MIN_PHOTOS": value})
			if got.MinPhotos != 3 {
				t.Errorf("MinPhotos = %d, want 3", got.MinPhotos)
			}
		})
	}
}

func TestBirthdaysTestDate(t *testing.T) {
	const date = "2027-03-14T19:30"

	tests := []struct {
		name  string
		value string
		debug string
		want  string
	}{
		{"debug on", date, "true", date},
		{"debug off", date, "false", ""},
		{"malformed", "14 March", "true", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := loadBirthdays(t, map[string]string{
				"KIOSK_BIRTHDAYS_TEST_DATE": tt.value,
				"KIOSK_DEBUG":               tt.debug,
			})
			if got.TestDate != tt.want {
				t.Errorf("TestDate = %q, want %q", got.TestDate, tt.want)
			}
		})
	}
}

func TestCheckSchemaBirthdays(t *testing.T) {
	schema, err := os.ReadFile("../../config.schema.json")
	if err != nil {
		t.Fatalf("reading schema: %v", err)
	}
	prev := SchemaJSON
	SchemaJSON = string(schema)
	t.Cleanup(func() { SchemaJSON = prev })

	tests := []struct {
		name      string
		birthdays map[string]any
		want      bool
	}{
		{"YAML", map[string]any{"enabled": true, "min_photos": 3, "excluded_people": []any{testPersonOne}, "born_after_sunset": []any{}, "test_date": ""}, true},
		{"environment", map[string]any{"enabled": "true", "min_photos": "3", "excluded_people": testPersonOne + "," + testPersonTwo}, true},
		{"wrong type", map[string]any{"excluded_people": 5}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := map[string]any{
				"immich_api_key": "key",
				"immich_url":     "http://immich.local",
				"birthdays":      tt.birthdays,
			}
			if got := checkSchema(settings, kiosk.ConfigValidationError); got != tt.want {
				t.Errorf("checkSchema() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBirthdaysAnniversariesFromYAML(t *testing.T) {
	dir := t.TempDir()
	yaml := `birthdays:
  anniversaries:
    - names: " Moshe & Sarah "
      date: 2001-06-24
      after_sunset: true
    - names: Dina & Avi
      date: "1999-03-02"
      calendar: Hebrew
      message: "Happy {nth}!"
    - names: ""
      date: 2001-01-01
    - names: Bad date
      date: 24/06/2001
    - names: Bad calendar
      date: 2001-06-24
      calendar: julian
`
	if err := os.WriteFile(dir+"/config.yaml", []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	got := loadBirthdays(t, nil).Anniversaries

	want := []Anniversary{
		{Names: "Moshe & Sarah", Date: "2001-06-24", AfterSunset: true, Calendar: AnniversaryBoth},
		{Names: "Dina & Avi", Date: "1999-03-02", Calendar: AnniversaryHebrew, Message: "Happy {nth}!"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Anniversaries = %+v, want %+v", got, want)
	}
}
