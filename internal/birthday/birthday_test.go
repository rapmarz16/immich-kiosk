package birthday

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/damongolding/immich-kiosk/internal/config"
)

const personID = "person"

func torontoWeather() config.WeatherConfig {
	return config.WeatherConfig{Locations: []config.WeatherLocation{{Name: "Toronto", Lat: "43.65", Lon: "-79.38"}}}
}

func toronto(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatalf("loading time zone: %v", err)
	}
	return loc
}

func at(t *testing.T, value string) time.Time {
	t.Helper()
	got, err := time.ParseInLocation("2006-01-02 15:04:05", value, toronto(t))
	if err != nil {
		t.Fatalf("parsing time: %v", err)
	}
	return got
}

func born(t *testing.T, date string) Person {
	t.Helper()
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		t.Fatalf("parsing birth date: %v", err)
	}
	return Person{ID: personID, Name: "Sarah", BirthDate: d}
}

func TestEnglishBirthday(t *testing.T) {
	tests := []struct {
		name    string
		birth   string
		now     string
		wantAge int
	}{
		{"start of the day", "2019-06-15", "2026-06-15 00:00:00", 7},
		{"end of the day", "2019-06-15", "2026-06-15 23:59:59", 7},
		{"just before", "2019-06-15", "2026-06-14 23:59:59", 0},
		{"just after", "2019-06-15", "2026-06-16 00:00:00", 0},
		{"day of birth", "2026-06-15", "2026-06-15 12:00:00", 0},
		{"not born yet", "2027-06-15", "2026-06-15 12:00:00", 0},
		{"leap day in a common year", "2020-02-29", "2027-02-28 12:00:00", 7},
		{"leap day is not also 1 March", "2020-02-29", "2027-03-01 12:00:00", 0},
		{"leap day in a leap year", "2020-02-29", "2028-02-29 12:00:00", 8},
		{"leap day is not early in a leap year", "2020-02-29", "2028-02-28 12:00:00", 0},
		{"leap day in 2100", "2020-02-29", "2100-02-28 12:00:00", 80},
	}

	// No location, so only English birthdays are found.
	c := NewCalendar(config.Birthdays{}, config.WeatherConfig{})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := c.On(at(t, tt.now), []Person{born(t, tt.birth)})
			if tt.wantAge == 0 {
				if len(got) != 0 {
					t.Fatalf("On() = %+v, want nobody", got)
				}
				return
			}
			if len(got) != 1 || !got[0].English || got[0].Hebrew || got[0].Age != tt.wantAge {
				t.Errorf("On() = %+v, want an English birthday, age %d", got, tt.wantAge)
			}
		})
	}
}

// TestHebrewBirthdayKnownDates uses the dates in hebcal's own tests, which
// cover Adar in leap and common years and the 30th of Cheshvan and Kislev.
func TestHebrewBirthdayKnownDates(t *testing.T) {
	const firstYear = 5753

	tests := []struct {
		name      string
		birth     string
		birthYear int
		dates     string
	}{
		{"30 Adar I", "1948-03-11", 5708, "3/23/1993 3/13/1994 3/2/1995 3/21/1996 3/9/1997 3/28/1998 3/18/1999 3/7/2000 3/25/2001 3/14/2002 3/4/2003 3/23/2004 3/11/2005"},
		{"22 Adar I", "1951-02-28", 5711, "3/15/1993 3/5/1994 2/22/1995 3/13/1996 3/1/1997 3/20/1998 3/10/1999 2/28/2000 3/17/2001 3/6/2002 2/24/2003 3/15/2004 3/3/2005"},
		{"22 Adar II", "1951-03-30", 5711, "3/15/1993 3/5/1994 3/24/1995 3/13/1996 3/31/1997 3/20/1998 3/10/1999 3/29/2000 3/17/2001 3/6/2002 3/26/2003 3/15/2004 4/2/2005"},
		{"9 Adar", "1947-03-01", 5707, "3/2/1993 2/20/1994 3/11/1995 2/29/1996 3/18/1997 3/7/1998 2/25/1999 3/16/2000 3/4/2001 2/21/2002 3/13/2003 3/2/2004 3/20/2005"},
		{"30 Kislev", "1939-12-12", 5700, "12/25/1992 12/14/1993 12/3/1994 12/23/1995 12/11/1996 12/29/1997 12/19/1998 12/9/1999 12/27/2000 12/15/2001 12/5/2002 12/25/2003 12/13/2004"},
		{"30 Cheshvan", "1944-11-16", 5705, "11/26/1992 11/14/1993 11/4/1994 11/23/1995 11/12/1996 11/30/1997 11/19/1998 11/9/1999 11/28/2000 11/16/2001 11/5/2002 11/25/2003 11/14/2004"},
	}

	c := NewCalendar(config.Birthdays{}, torontoWeather())
	loc := toronto(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			people := []Person{born(t, tt.birth)}

			for i, date := range strings.Fields(tt.dates) {
				day, err := time.ParseInLocation("1/2/2006", date, loc)
				if err != nil {
					t.Fatalf("parsing date: %v", err)
				}

				noon := day.Add(12 * time.Hour)
				wantAge := firstYear + i - tt.birthYear

				got := c.On(noon, people)
				if len(got) != 1 || !got[0].Hebrew || got[0].Age != wantAge {
					t.Errorf("On(%s) = %+v, want a Hebrew birthday, age %d", date, got, wantAge)
				}

				for _, other := range []time.Time{noon.AddDate(0, 0, -1), noon.AddDate(0, 0, 1)} {
					for _, celebrant := range c.On(other, people) {
						if celebrant.Hebrew {
							t.Errorf("On(%s) found a Hebrew birthday, want it only on %s", other, date)
						}
					}
				}
			}
		})
	}
}

// TestHebrewBirthdaySunset uses 22 Adar 5764, which was 15 March 2004.
// Sunset in Toronto was about 18:20 on both the 14th and the 15th.
func TestHebrewBirthdaySunset(t *testing.T) {
	tests := []struct {
		name            string
		now             string
		bornAfterSunset bool
		want            bool
	}{
		{"before sunset the evening before", "2004-03-14 18:00:00", false, false},
		{"after sunset the evening before", "2004-03-14 18:40:00", false, true},
		{"after midnight", "2004-03-15 00:30:00", false, true},
		{"before sunset on the day", "2004-03-15 18:00:00", false, true},
		{"after sunset on the day", "2004-03-15 18:40:00", false, false},
		{"born after sunset, a day early", "2004-03-15 12:00:00", true, false},
		{"born after sunset, evening before", "2004-03-15 18:40:00", true, true},
		{"born after sunset, on the day", "2004-03-16 12:00:00", true, true},
		{"born after sunset, over", "2004-03-16 18:40:00", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var settings config.Birthdays
			if tt.bornAfterSunset {
				settings.BornAfterSunset = []string{personID}
			}

			c := NewCalendar(settings, torontoWeather())
			got := c.On(at(t, tt.now), []Person{born(t, "1951-03-30")})
			if (len(got) == 1 && got[0].Hebrew) != tt.want {
				t.Errorf("On() = %+v, want Hebrew birthday %v", got, tt.want)
			}
		})
	}
}

// TestHebrewBirthdayLocalTime checks that time.Local, which the server uses,
// works as the time zone for sunset.
func TestHebrewBirthdayLocalTime(t *testing.T) {
	prev := time.Local
	time.Local = toronto(t)
	t.Cleanup(func() { time.Local = prev })

	c := NewCalendar(config.Birthdays{TestDate: "2004-03-14T18:40"}, torontoWeather())
	got := c.On(c.Now(), []Person{born(t, "1951-03-30")})
	if len(got) != 1 || !got[0].Hebrew {
		t.Errorf("On() = %+v, want a Hebrew birthday after sunset", got)
	}
}

// TestBothCalendars relies on the two calendars lining up every 19 years.
func TestBothCalendars(t *testing.T) {
	c := NewCalendar(config.Birthdays{}, torontoWeather())

	// 22 Adar II 5711 and 22 Adar II 5730 were both 30 March.
	got := c.On(at(t, "1970-03-30 12:00:00"), []Person{born(t, "1951-03-30")})
	want := []Celebrant{{ID: personID, Name: "Sarah", Age: 19, English: true, Hebrew: true}}
	if !slices.Equal(got, want) {
		t.Errorf("On() = %+v, want %+v", got, want)
	}
}

func TestBornAfterSunsetKeepsEnglishBirthday(t *testing.T) {
	c := NewCalendar(config.Birthdays{BornAfterSunset: []string{personID}}, torontoWeather())

	got := c.On(at(t, "2004-03-30 12:00:00"), []Person{born(t, "1951-03-30")})
	if len(got) != 1 || !got[0].English || got[0].Age != 53 {
		t.Errorf("On() = %+v, want an English birthday, age 53", got)
	}
}

func TestCelebrantsAreOrderedByName(t *testing.T) {
	c := NewCalendar(config.Birthdays{}, config.WeatherConfig{})

	sarah := born(t, "2019-06-15")
	moshe := Person{ID: "2", Name: "moshe", BirthDate: sarah.BirthDate}
	dina := Person{ID: "3", Name: "Dina", BirthDate: sarah.BirthDate}

	got := c.On(at(t, "2026-06-15 12:00:00"), []Person{sarah, moshe, dina})
	names := make([]string, len(got))
	for i, celebrant := range got {
		names[i] = celebrant.Name
	}

	if want := []string{"Dina", "moshe", "Sarah"}; !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
}

func TestSunsetLocation(t *testing.T) {
	missing := config.WeatherLocation{Name: "missing"}
	invalid := config.WeatherLocation{Name: "invalid", Lat: "143", Lon: "0"}
	first := config.WeatherLocation{Name: "first", Lat: "43.65", Lon: "-79.38"}
	preferred := config.WeatherLocation{Name: "default", Lat: "51.5", Lon: "-0.12", Default: true}

	tests := []struct {
		name string
		in   []config.WeatherLocation
		want string
	}{
		{"none", nil, ""},
		{"no coordinates", []config.WeatherLocation{missing, invalid}, ""},
		{"first valid", []config.WeatherLocation{missing, invalid, first}, "first"},
		{"default wins", []config.WeatherLocation{first, preferred}, "default"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var name string
			if got := sunsetLocation(tt.in); got != nil {
				name = got.Name
			}
			if name != tt.want {
				t.Errorf("sunsetLocation() = %q, want %q", name, tt.want)
			}
		})
	}
}

func TestNow(t *testing.T) {
	c := NewCalendar(config.Birthdays{TestDate: "2027-03-14T19:30"}, torontoWeather())
	want := time.Date(2027, time.March, 14, 19, 30, 0, 0, time.Local)
	if got := c.Now(); !got.Equal(want) {
		t.Errorf("Now() = %v, want %v", got, want)
	}

	c = NewCalendar(config.Birthdays{}, torontoWeather())
	if got := c.Now(); time.Since(got).Abs() > time.Minute {
		t.Errorf("Now() = %v, want the current time", got)
	}
}
