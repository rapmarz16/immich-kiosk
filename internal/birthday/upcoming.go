package birthday

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"charm.land/log/v2"

	"github.com/damongolding/immich-kiosk/internal/config"
)

const (
	// upcomingDays is how far ahead the birthday log looks.
	upcomingDays = 30
	// logRetryInterval is how soon the birthday log is retried after an error.
	logRetryInterval = 5 * time.Minute
)

// Upcoming is a birthday in the next few weeks.
type Upcoming struct {
	Celebrant

	Date    time.Time // Hebrew birthdays start at sunset the evening before
	Photos  int       // counted no further than the minimum needed
	Skipped string    // why it won't be shown, or "" if it will
}

// Upcoming returns the birthdays from today until upcomingDays from now for the
// configured albums, including the ones that won't be shown.
func (f *Finder) Upcoming(ctx context.Context, cfg config.Config) ([]Upcoming, error) {
	sources := albumSources(cfg)
	if len(sources) == 0 {
		return nil, errNoAlbum
	}

	calendar := NewCalendar(cfg.Birthdays, cfg.Weather)
	now := calendar.Now()

	var upcoming []Upcoming
	var errs []error

	for _, source := range sources {
		people, err := f.people(ctx, cfg, source.user)
		if err != nil {
			errs = append(errs, fmt.Errorf("getting people: %w", err))
			continue
		}

		for day := range upcomingDays + 1 {
			noon := time.Date(now.Year(), now.Month(), now.Day()+day, 12, 0, 0, 0, now.Location())

			for _, celebrant := range calendar.On(noon, people) {
				u := Upcoming{Celebrant: celebrant, Date: noon}

				u.Photos, err = f.photoCount(ctx, cfg, source, celebrant.ID)
				if err != nil {
					errs = append(errs, fmt.Errorf("counting photos of %s: %w", celebrant.ID, err))
					continue
				}

				switch {
				case isExcluded(cfg, celebrant.ID):
					u.Skipped = "excluded"
				case u.Photos < cfg.Birthdays.MinPhotos:
					u.Skipped = "too few photos"
				}

				upcoming = append(upcoming, u)
			}
		}
	}

	slices.SortStableFunc(upcoming, func(a, b Upcoming) int { return a.Date.Compare(b.Date) })

	return upcoming, errors.Join(errs...)
}

// UpcomingAnniversary is an anniversary in the next few weeks.
type UpcomingAnniversary struct {
	Anniversary

	Date time.Time // Hebrew anniversaries start at sunset the evening before
}

// UpcomingAnniversaries returns the anniversaries from today until upcomingDays
// from now.
func UpcomingAnniversaries(cfg config.Config) []UpcomingAnniversary {
	calendar := NewCalendar(cfg.Birthdays, cfg.Weather)
	now := calendar.Now()

	var upcoming []UpcomingAnniversary

	for day := range upcomingDays + 1 {
		noon := time.Date(now.Year(), now.Month(), now.Day()+day, 12, 0, 0, 0, now.Location())

		for _, a := range calendar.Anniversaries(noon, cfg.Birthdays.Anniversaries) {
			upcoming = append(upcoming, UpcomingAnniversary{Anniversary: a, Date: noon})
		}
	}

	return upcoming
}

// LogUpcoming logs the upcoming birthdays and whether each will be shown, then
// the upcoming anniversaries. It uses log.Print so they appear at every log level.
func (f *Finder) LogUpcoming(ctx context.Context, cfg config.Config) error {
	if sunsetLocation(cfg.Weather.Locations) == nil {
		log.Warn("Hebrew birthdays and anniversaries are off. They need a weather location with lat and lon to calculate sunset")
	}

	if len(cfg.Birthdays.Anniversaries) > 0 {
		defer logUpcomingAnniversaries(cfg)
	}

	upcoming, err := f.Upcoming(ctx, cfg)
	if errors.Is(err, errNoAlbum) {
		log.Warn("No birthdays will be shown, as no specific album is set")
		return nil
	}

	log.Print("Upcoming birthdays", "days", upcomingDays, "found", len(upcoming))

	for _, u := range upcoming {
		shown := "yes"
		if u.Skipped != "" {
			shown = "no, " + u.Skipped
		}

		photos := fmt.Sprintf("%d", u.Photos)
		if u.Photos >= cfg.Birthdays.MinPhotos {
			photos += "+"
		}

		log.Print("Birthday",
			"date", u.Date.Format("Mon 2 Jan 2006"),
			"name", u.Name,
			"turning", u.Age,
			"calendar", u.calendars(),
			"photos", photos,
			"shown", shown,
			"id", u.ID,
		)
	}

	return err
}

func logUpcomingAnniversaries(cfg config.Config) {
	upcoming := UpcomingAnniversaries(cfg)

	log.Print("Upcoming anniversaries", "days", upcomingDays, "found", len(upcoming), "listed", len(cfg.Birthdays.Anniversaries))

	for _, u := range upcoming {
		wording := "standard"
		if u.Message != "" {
			wording = "own"
		}

		log.Print("Anniversary",
			"date", u.Date.Format("Mon 2 Jan 2006"),
			"names", u.Names,
			"years", u.Years,
			"calendar", u.calendars(),
			"wording", wording,
		)
	}
}

// RunLog logs the upcoming birthdays now and just after each midnight, until
// ctx ends. getConfig is called each time, so config changes are picked up.
func (f *Finder) RunLog(ctx context.Context, getConfig func() config.Config) {
	for {
		wait := untilNextDay(time.Now())

		if cfg := getConfig(); cfg.Birthdays.Enabled {
			if err := f.LogUpcoming(ctx, cfg); err != nil {
				log.Error("getting upcoming birthdays", "err", err)
				wait = min(wait, logRetryInterval)
			}
		}

		if !sleep(ctx, wait) {
			return
		}
	}
}

// untilNextDay returns how long it is until one minute past midnight tomorrow.
func untilNextDay(now time.Time) time.Duration {
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 1, 0, 0, now.Location()).Sub(now)
}
