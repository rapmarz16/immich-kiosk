package birthday

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/log/v2"

	"github.com/damongolding/immich-kiosk/internal/config"
)

// Anniversary is a wedding anniversary that falls today.
type Anniversary struct {
	Names   string
	Years   int
	English bool
	Hebrew  bool
	Message string // the wording from the config, or "" for the standard text
}

// Anniversaries returns the anniversaries at now, ordered by names. now must be
// in the time zone the banner is shown in. The config must have checked the
// anniversaries, so their dates and calendars are valid.
func (c *Calendar) Anniversaries(now time.Time, anniversaries []config.Anniversary) []Anniversary {
	var found []Anniversary

	today, hebrewOK := c.hebrewDate(now)

	for i, a := range anniversaries {
		// Entries are numbered in warnings, as names may be private.
		entry := "entry " + strconv.Itoa(i+1)

		date, err := time.Parse(config.AnniversaryDateLayout, a.Date)
		if err != nil {
			log.Warn("parsing anniversary date", "anniversary", entry, "err", err)
			continue
		}

		match := Anniversary{Names: a.Names, Message: a.Message}

		if a.Calendar != config.AnniversaryHebrew {
			if years, ok := englishBirthday(now, date); ok {
				match.English = true
				match.Years = years
			}
		}

		if hebrewOK && a.Calendar != config.AnniversaryEnglish {
			if years, ok := hebrewAnniversary(today, date, a.AfterSunset, "anniversary", entry); ok {
				match.Hebrew = true
				// Both counts are the same when both anniversaries share a day.
				match.Years = years
			}
		}

		if match.English || match.Hebrew {
			found = append(found, match)
		}
	}

	// By names, so the banner doesn't change between refreshes.
	slices.SortStableFunc(found, func(a, b Anniversary) int {
		return strings.Compare(strings.ToLower(a.Names), strings.ToLower(b.Names))
	})

	return found
}

// AnniversariesToday returns today's anniversaries from the config.
func AnniversariesToday(cfg config.Config) []Anniversary {
	if len(cfg.Birthdays.Anniversaries) == 0 {
		return nil
	}

	calendar := NewCalendar(cfg.Birthdays, cfg.Weather)

	return calendar.Anniversaries(calendar.Now(), cfg.Birthdays.Anniversaries)
}
