package birthday

import (
	"bytes"
	"context"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"charm.land/log/v2"

	"github.com/damongolding/immich-kiosk/internal/config"
)

const testAlbum = "album"

// fakeLookup holds each user's people, and photo counts by person ID.
type fakeLookup struct {
	byUser      map[string][]Person
	counts      map[string]int
	err         error
	peopleCalls int
	countCalls  int
	lastAlbums  []string
}

func (f *fakeLookup) people(_ context.Context, _ config.Config, user string) ([]Person, error) {
	f.peopleCalls++
	return f.byUser[user], f.err
}

func (f *fakeLookup) photoCount(_ context.Context, _ config.Config, _, personID string, albumIDs []string) (int, error) {
	f.countCalls++
	f.lastAlbums = albumIDs
	return f.counts[personID], f.err
}

func testConfig(albums ...string) config.Config {
	return config.Config{
		Albums:  albums,
		Weather: torontoWeather(),
		Birthdays: config.Birthdays{
			Enabled:   true,
			MinPhotos: 3,
			TestDate:  "2026-06-15T12:00",
		},
	}
}

func person(t *testing.T, id, name, birthDate string) Person {
	t.Helper()
	p := born(t, birthDate)
	p.ID, p.Name = id, name
	return p
}

func ids(celebrants []Celebrant) []string {
	got := make([]string, 0, len(celebrants))
	for _, c := range celebrants {
		got = append(got, c.ID)
	}
	return got
}

func TestTodayQualifies(t *testing.T) {
	people := []Person{
		person(t, "enough", "Sarah", "2019-06-15"),
		person(t, "two", "Moshe", "2014-06-15"),
		person(t, "other day", "Dina", "2014-07-20"),
	}
	counts := map[string]int{"enough": 3, "two": 2, "other day": 3}

	tests := []struct {
		name   string
		change func(*config.Config)
		want   []string
	}{
		{"three photos but not two", func(*config.Config) {}, []string{"enough"}},
		{"lower minimum", func(c *config.Config) { c.Birthdays.MinPhotos = 2 }, []string{"two", "enough"}},
		{"excluded from birthdays", func(c *config.Config) { c.Birthdays.ExcludedPeople = []string{"enough"} }, nil},
		{"excluded from the slideshow", func(c *config.Config) { c.ExcludedPeople = []string{"enough"} }, nil},
		{"no album", func(c *config.Config) { c.Albums = nil }, nil},
		{"only an album keyword", func(c *config.Config) { c.Albums = []string{"all"} }, nil},
		{"disabled", func(c *config.Config) { c.Birthdays.Enabled = false }, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeLookup{byUser: map[string][]Person{"": people}, counts: counts}
			cfg := testConfig(testAlbum)
			tt.change(&cfg)

			got := ids(newFinder(fake).Today(t.Context(), cfg))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Today() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTodayDisabledMakesNoRequests(t *testing.T) {
	fake := &fakeLookup{}
	cfg := testConfig(testAlbum)
	cfg.Birthdays.Enabled = false

	newFinder(fake).Today(t.Context(), cfg)
	if fake.peopleCalls != 0 || fake.countCalls != 0 {
		t.Errorf("made %d people and %d count requests, want none", fake.peopleCalls, fake.countCalls)
	}
}

func TestTodayOnlyCountsPhotosForCelebrants(t *testing.T) {
	fake := &fakeLookup{
		byUser: map[string][]Person{"": {
			person(t, "today", "Sarah", "2019-06-15"),
			person(t, "other day", "Dina", "2014-07-20"),
		}},
		counts: map[string]int{"today": 3},
	}
	finder := newFinder(fake)

	for range 3 {
		finder.Today(t.Context(), testConfig(testAlbum))
	}

	if fake.peopleCalls != 1 || fake.countCalls != 1 {
		t.Errorf("made %d people and %d count requests, want 1 of each", fake.peopleCalls, fake.countCalls)
	}
}

func TestTodaySeveralUsers(t *testing.T) {
	sarah := person(t, "sarah", "Sarah", "2019-06-15")
	fake := &fakeLookup{
		byUser: map[string][]Person{
			"":     {sarah},
			"anna": {person(t, "moshe", "Moshe", "2014-06-15"), sarah},
		},
		counts: map[string]int{"sarah": 3, "moshe": 3},
	}

	got := ids(newFinder(fake).Today(t.Context(), testConfig("one", "two@anna")))
	if want := []string{"moshe", "sarah"}; !slices.Equal(got, want) {
		t.Errorf("Today() = %v, want %v", got, want)
	}
}

func TestAlbumSources(t *testing.T) {
	cfg := config.Config{Albums: []string{"b", "", "none", "a", "a", "shared", "c@anna", "favourites@anna"}}
	want := []albumSource{{albumIDs: []string{"a", "b"}}, {user: "anna", albumIDs: []string{"c"}}}
	if got := albumSources(cfg); !reflect.DeepEqual(got, want) {
		t.Errorf("albumSources() = %+v, want %+v", got, want)
	}

	cfg = config.Config{Albums: []string{"a"}, URLParamUsers: []string{"anna"}}
	want = []albumSource{{user: "anna", albumIDs: []string{"a"}}}
	if got := albumSources(cfg); !reflect.DeepEqual(got, want) {
		t.Errorf("albumSources() = %+v, want %+v", got, want)
	}
}

func TestCacheKeepsLastValueOnError(t *testing.T) {
	c := newCache[int]()
	errImmich := errors.New("immich is down")

	if _, err := c.get("new", func() (int, error) { return 0, errImmich }); !errors.Is(err, errImmich) {
		t.Errorf("get() error = %v, want %v", err, errImmich)
	}

	if _, err := c.get("key", func() (int, error) { return 5, nil }); err != nil {
		t.Fatalf("get() error = %v", err)
	}

	// Make the value due for a refresh, which then fails.
	item := c.items["key"]
	item.refreshAt = time.Now().Add(-time.Second)
	c.items["key"] = item

	got, err := c.get("key", func() (int, error) { return 0, errImmich })
	if got != 5 || err != nil {
		t.Errorf("get() = %d, %v, want the earlier value 5", got, err)
	}

	// It waits before asking again.
	got, err = c.get("key", func() (int, error) {
		t.Error("fetched again straight after an error")
		return 0, nil
	})
	if got != 5 || err != nil {
		t.Errorf("get() = %d, %v, want the earlier value 5", got, err)
	}
}

func TestUpcoming(t *testing.T) {
	fake := &fakeLookup{
		byUser: map[string][]Person{"": {
			person(t, "today", "Sarah", "2019-06-15"),
			person(t, "few", "Moshe", "2014-06-20"),
			person(t, "excluded", "Dina", "2014-07-15"),
			person(t, "too far", "Leah", "2014-07-16"),
		}},
		counts: map[string]int{"today": 3, "few": 1, "excluded": 3, "too far": 3},
	}
	cfg := testConfig(testAlbum)
	cfg.Weather = config.WeatherConfig{} // English only
	cfg.Birthdays.ExcludedPeople = []string{"excluded"}

	upcoming, err := newFinder(fake).Upcoming(t.Context(), cfg)
	if err != nil {
		t.Fatalf("Upcoming() error = %v", err)
	}

	var got []string
	for _, u := range upcoming {
		got = append(got, strings.Join([]string{u.Date.Format(time.DateOnly), u.ID, u.Skipped}, "|"))
	}

	want := []string{"2026-06-15|today|", "2026-06-20|few|too few photos", "2026-07-15|excluded|excluded"}
	if !slices.Equal(got, want) {
		t.Errorf("Upcoming() = %v, want %v", got, want)
	}
}

func TestLogUpcoming(t *testing.T) {
	var out bytes.Buffer
	level := log.GetLevel()
	log.SetOutput(&out)
	log.SetLevel(log.WarnLevel) // Kiosk's default
	t.Cleanup(func() {
		log.SetOutput(os.Stderr)
		log.SetLevel(level)
	})

	fake := &fakeLookup{
		byUser: map[string][]Person{"": {person(t, "person-id", "Sarah", "2019-06-15")}},
		counts: map[string]int{"person-id": 3},
	}
	finder := newFinder(fake)

	if err := finder.LogUpcoming(t.Context(), testConfig(testAlbum)); err != nil {
		t.Fatalf("LogUpcoming() error = %v", err)
	}
	for _, want := range []string{"Mon 15 Jun 2026", "Sarah", "turning=7", "English", "3+", "shown=yes", "person-id"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("log is missing %q:\n%s", want, out.String())
		}
	}

	out.Reset()
	if err := finder.LogUpcoming(t.Context(), testConfig()); err != nil {
		t.Fatalf("LogUpcoming() error = %v", err)
	}
	if !strings.Contains(out.String(), "no specific album is set") {
		t.Errorf("log doesn't mention the missing album:\n%s", out.String())
	}

	fake.err = errors.New("immich is down")
	if err := newFinder(fake).LogUpcoming(t.Context(), testConfig(testAlbum)); err == nil {
		t.Error("LogUpcoming() error = nil, want an error so it is retried")
	}
}

func TestUntilNextDay(t *testing.T) {
	if got, want := untilNextDay(at(t, "2026-06-15 23:00:00")), 61*time.Minute; got != want {
		t.Errorf("untilNextDay() = %v, want %v", got, want)
	}
	// The clocks go back on 1 November 2026, so that day has 25 hours.
	if got, want := untilNextDay(at(t, "2026-11-01 00:00:00")), 25*time.Hour+time.Minute; got != want {
		t.Errorf("untilNextDay() = %v, want %v", got, want)
	}
}
