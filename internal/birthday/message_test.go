package birthday

import (
	"slices"
	"testing"
)

func TestMessage(t *testing.T) {
	sarah := Celebrant{Name: "Sarah", Age: 7, English: true}
	moshe := Celebrant{Name: "Moshe", Age: 12, Hebrew: true}
	both := Celebrant{Name: "Sarah", Age: 7, English: true, Hebrew: true}
	dina := Celebrant{Name: "Dina", Age: 40, English: true}

	tests := []struct {
		name string
		in   []Celebrant
		want string
	}{
		{"nobody", nil, ""},
		{"English", []Celebrant{sarah}, "Happy 7th Birthday, Sarah! (English)"},
		{"Hebrew", []Celebrant{moshe}, "Happy 12th Birthday, Moshe! (Hebrew)"},
		{"both calendars", []Celebrant{both}, "Happy 7th Birthday, Sarah! (English & Hebrew)"},
		{"two people", []Celebrant{sarah, moshe}, "Happy Birthday, Sarah\u00a0(7,\u00a0English) and Moshe\u00a0(12,\u00a0Hebrew)!"},
		{"three people", []Celebrant{dina, moshe, both}, "Happy Birthday, Dina\u00a0(40,\u00a0English), Moshe\u00a0(12,\u00a0Hebrew) and Sarah\u00a0(7,\u00a0English & Hebrew)!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Message(tt.in); got != tt.want {
				t.Errorf("Message() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMessageIsolatesHebrewNames(t *testing.T) {
	got := Message([]Celebrant{{Name: "שרה", Age: 7, Hebrew: true}})
	if want := "Happy 7th Birthday, \u2068שרה\u2069! (Hebrew)"; got != want {
		t.Errorf("Message() = %q, want %q", got, want)
	}
}

func TestOrdinal(t *testing.T) {
	tests := map[int]string{
		1: "1st", 2: "2nd", 3: "3rd", 4: "4th", 10: "10th",
		11: "11th", 12: "12th", 13: "13th", 20: "20th",
		21: "21st", 22: "22nd", 23: "23rd", 100: "100th",
		101: "101st", 111: "111th", 112: "112th", 113: "113th",
	}

	for n, want := range tests {
		if got := ordinal(n); got != want {
			t.Errorf("ordinal(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestLines(t *testing.T) {
	sarah := Celebrant{Name: "Sarah", Age: 7, English: true}
	moshe := Anniversary{Names: "Moshe & Sarah", Years: 25, English: true, Hebrew: true}
	dina := Anniversary{Names: "Dina & Avi", Years: 1, Hebrew: true}
	custom := Anniversary{Names: "Chana & Yosef", Years: 22, English: true, Message: "Mazel tov on your {nth} ({years} years, {calendar})!"}

	tests := []struct {
		name          string
		celebrants    []Celebrant
		anniversaries []Anniversary
		want          []string
	}{
		{"nothing", nil, nil, nil},
		{"birthday", []Celebrant{sarah}, nil, []string{"Happy 7th Birthday, Sarah! (English)"}},
		{"anniversary", nil, []Anniversary{moshe}, []string{"Happy 25th Anniversary, Moshe & Sarah! (English & Hebrew)"}},
		{"two anniversaries", nil, []Anniversary{dina, moshe}, []string{"Happy Anniversary, Dina & Avi\u00a0(1,\u00a0Hebrew) and Moshe & Sarah\u00a0(25,\u00a0English & Hebrew)!"}},
		{"own wording", nil, []Anniversary{custom}, []string{"Mazel tov on your 22nd (22 years, English)!"}},
		{
			"birthday first, then anniversaries, then own wording",
			[]Celebrant{sarah},
			[]Anniversary{custom, moshe},
			[]string{
				"Happy 7th Birthday, Sarah! (English)",
				"Happy 25th Anniversary, Moshe & Sarah! (English & Hebrew)",
				"Mazel tov on your 22nd (22 years, English)!",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Lines(tt.celebrants, tt.anniversaries); !slices.Equal(got, tt.want) {
				t.Errorf("Lines() = %q, want %q", got, tt.want)
			}
		})
	}
}
