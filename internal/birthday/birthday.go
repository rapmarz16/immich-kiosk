// Package birthday works out whose English or Hebrew birthday it is, and the
// text used to announce it.
package birthday

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/log/v2"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/hebcal-go/zmanim"

	"github.com/damongolding/immich-kiosk/internal/config"
)

// Person is someone whose birthday may be shown.
type Person struct {
	ID        string
	Name      string
	BirthDate time.Time // only the year, month and day are used
}

// Celebrant is a person whose birthday it is.
type Celebrant struct {
	ID      string
	Name    string
	Age     int
	English bool
	Hebrew  bool
}

// Calendar decides when birthdays start and end.
type Calendar struct {
	bornAfterSunset map[string]struct{}
	location        *zmanim.Location // nil turns Hebrew birthdays off
	testTime        time.Time        // zero unless a test date is set
}

// NewCalendar returns a Calendar using the birthday settings. Sunset is
// calculated for the default weather location, or else the first one with valid
// coordinates. Without any, only English birthdays are found.
func NewCalendar(settings config.Birthdays, weather config.WeatherConfig) *Calendar {
	c := &Calendar{
		bornAfterSunset: make(map[string]struct{}, len(settings.BornAfterSunset)),
		location:        sunsetLocation(weather.Locations),
	}

	for _, id := range settings.BornAfterSunset {
		c.bornAfterSunset[id] = struct{}{}
	}

	if settings.TestDate != "" {
		t, err := time.ParseInLocation(config.BirthdayTestDateLayout, settings.TestDate, time.Local)
		if err != nil {
			log.Error("parsing birthdays test_date", "err", err)
		} else {
			c.testTime = t
		}
	}

	return c
}

// Now returns the current time, or the test date if one is set.
func (c *Calendar) Now() time.Time {
	if !c.testTime.IsZero() {
		return c.testTime
	}
	return time.Now()
}

// On returns the people whose birthday it is at now, ordered by name.
// now must be in the time zone the birthdays are shown in.
func (c *Calendar) On(now time.Time, people []Person) []Celebrant {
	var celebrants []Celebrant

	today, hebrewOK := c.hebrewDate(now)

	for _, p := range people {
		celebrant := Celebrant{ID: p.ID, Name: p.Name}

		if age, ok := englishBirthday(now, p.BirthDate); ok {
			celebrant.English = true
			celebrant.Age = age
		}

		if hebrewOK {
			_, afterSunset := c.bornAfterSunset[p.ID]
			if age, ok := hebrewAnniversary(today, p.BirthDate, afterSunset, "personID", p.ID); ok {
				celebrant.Hebrew = true
				// Both ages are the same when both birthdays share a day.
				celebrant.Age = age
			}
		}

		if celebrant.English || celebrant.Hebrew {
			celebrants = append(celebrants, celebrant)
		}
	}

	sortCelebrants(celebrants)

	return celebrants
}

// sortCelebrants orders by name, so the banner doesn't change between refreshes.
func sortCelebrants(celebrants []Celebrant) {
	slices.SortFunc(celebrants, func(a, b Celebrant) int {
		return cmp.Or(
			strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
			strings.Compare(a.ID, b.ID),
		)
	})
}

// englishBirthday returns the age turned today, and false if it isn't their
// birthday. 29 February is celebrated on the 28th in common years.
func englishBirthday(now, birth time.Time) (int, bool) {
	age := now.Year() - birth.Year()
	if age < 1 {
		return 0, false
	}

	month, day := birth.Month(), birth.Day()
	if month == time.February && day == 29 && !isLeapYear(now.Year()) {
		day = 28
	}

	return age, now.Month() == month && now.Day() == day
}

func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// hebrewAnniversary returns the Hebrew years since date, and false if today
// isn't its Hebrew anniversary. afterSunset moves the Hebrew date a day later.
// logKey and logValue say whose date it is in warnings.
func hebrewAnniversary(today hdate.HDate, date time.Time, afterSunset bool, logKey, logValue string) (int, bool) {
	start, err := hdate.FromTime(date)
	if err != nil {
		log.Warn("converting date to a Hebrew date", logKey, logValue, "err", err)
		return 0, false
	}

	if afterSunset {
		start = start.Next()
	}

	years := today.Year() - start.Year()
	if years < 1 {
		return 0, false
	}

	anniversary, err := hdate.BirthdayOrAnniversary(today.Year(), start)
	if err != nil {
		log.Warn("calculating Hebrew anniversary", logKey, logValue, "err", err)
		return 0, false
	}

	return years, anniversary.Abs() == today.Abs()
}

// hebrewDate returns the Hebrew date at now, which changes at sunset.
// It returns false if there is no location to calculate sunset for.
func (c *Calendar) hebrewDate(now time.Time) (hdate.HDate, bool) {
	if c.location == nil {
		return hdate.HDate{}, false
	}

	today, err := hdate.FromTime(now)
	if err != nil {
		log.Error("converting today to a Hebrew date", "err", err)
		return hdate.HDate{}, false
	}

	location := *c.location
	location.TimeZoneID = now.Location().String()

	times, err := zmanim.New(&location, now)
	if err != nil {
		log.Error("calculating sunset", "err", err)
		return hdate.HDate{}, false
	}

	// Sunset is zero where the sun doesn't set, which leaves the date as it is.
	sunset := times.Sunset()
	if !sunset.IsZero() && !now.Before(sunset) {
		today = today.Next()
	}

	return today, true
}

// sunsetLocation returns the default location, or else the first one, that has
// valid coordinates. It returns nil if none do.
func sunsetLocation(locations []config.WeatherLocation) *zmanim.Location {
	ordered := slices.Clone(locations)
	slices.SortStableFunc(ordered, func(a, b config.WeatherLocation) int {
		switch {
		case a.Default == b.Default:
			return 0
		case a.Default:
			return -1
		default:
			return 1
		}
	})

	for _, l := range ordered {
		lat, latErr := strconv.ParseFloat(strings.TrimSpace(l.Lat), 64)
		lon, lonErr := strconv.ParseFloat(strings.TrimSpace(l.Lon), 64)
		if latErr != nil || lonErr != nil {
			continue
		}

		location, err := zmanim.NewLocation(l.Name, "", lat, lon, 0, "")
		if err != nil {
			continue
		}

		return &location
	}

	return nil
}
