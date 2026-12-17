package birthday

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"charm.land/log/v2"

	"github.com/damongolding/immich-kiosk/internal/config"
	"github.com/damongolding/immich-kiosk/internal/immich"
	"github.com/damongolding/immich-kiosk/internal/kiosk"
	"github.com/damongolding/immich-kiosk/internal/utils"
)

const (
	// refreshInterval is how long people and photo counts are kept.
	refreshInterval = time.Hour
	// retryInterval is how long to wait before asking Immich again after an error.
	retryInterval = time.Minute
	// maxCachedItems stops URL overrides from growing a cache forever.
	maxCachedItems = 1000
)

// lookup gets the birthday data from Immich. user is empty for the default user.
type lookup interface {
	people(ctx context.Context, cfg config.Config, user string) ([]Person, error)
	photoCount(ctx context.Context, cfg config.Config, user, personID string, albumIDs []string) (int, error)
}

// Finder finds the people whose birthdays can be shown. A person needs enough
// photos in the album(s) being shown, and must not be excluded.
type Finder struct {
	lookup      lookup
	peopleCache *cache[[]Person]
	countCache  *cache[int]
}

// NewFinder returns a Finder that asks Immich for people and photo counts.
func NewFinder() *Finder {
	return newFinder(immichLookup{})
}

func newFinder(l lookup) *Finder {
	return &Finder{
		lookup:      l,
		peopleCache: newCache[[]Person](),
		countCache:  newCache[int](),
	}
}

// Today returns the people whose birthday can be shown now. Errors are logged
// and leave out the people they affect.
func (f *Finder) Today(ctx context.Context, cfg config.Config) []Celebrant {
	if !cfg.Birthdays.Enabled {
		return nil
	}

	calendar := NewCalendar(cfg.Birthdays, cfg.Weather)
	now := calendar.Now()

	var found []Celebrant

	for _, source := range albumSources(cfg) {
		people, err := f.people(ctx, cfg, source.user)
		if err != nil {
			log.Error("getting people for birthdays", "err", err)
			continue
		}

		for _, celebrant := range calendar.On(now, people) {
			if isExcluded(cfg, celebrant.ID) || containsID(found, celebrant.ID) {
				continue
			}

			count, countErr := f.photoCount(ctx, cfg, source, celebrant.ID)
			if countErr != nil {
				log.Error("counting photos for birthdays", "personID", celebrant.ID, "err", countErr)
				continue
			}

			if count >= cfg.Birthdays.MinPhotos {
				found = append(found, celebrant)
			}
		}
	}

	sortCelebrants(found)

	return found
}

func (f *Finder) people(ctx context.Context, cfg config.Config, user string) ([]Person, error) {
	return f.peopleCache.get(user, func() ([]Person, error) {
		return f.lookup.people(ctx, cfg, user)
	})
}

func (f *Finder) photoCount(ctx context.Context, cfg config.Config, source albumSource, personID string) (int, error) {
	key := fmt.Sprintf("%s|%s|%s|%d|%t", source.user, personID, strings.Join(source.albumIDs, ","), cfg.Birthdays.MinPhotos, cfg.ShowArchived)

	return f.countCache.get(key, func() (int, error) {
		return f.lookup.photoCount(ctx, cfg, source.user, personID, source.albumIDs)
	})
}

// isExcluded reports whether a person is left out of birthdays or the slideshow.
func isExcluded(cfg config.Config, personID string) bool {
	return slices.Contains(cfg.Birthdays.ExcludedPeople, personID) || slices.Contains(cfg.ExcludedPeople, personID)
}

func containsID(celebrants []Celebrant, id string) bool {
	return slices.ContainsFunc(celebrants, func(c Celebrant) bool { return c.ID == id })
}

// albumSource is the albums shown using one Immich user's API key.
type albumSource struct {
	user     string
	albumIDs []string
}

// albumSources groups the albums being shown by Immich user. Keywords such as
// "all" are skipped, as they don't limit who the people are.
func albumSources(cfg config.Config) []albumSource {
	defaultUser := ""
	if len(cfg.URLParamUsers) > 0 {
		defaultUser = cfg.URLParamUsers[0]
	}

	var sources []albumSource

	for _, album := range cfg.Albums {
		id, user, hasUser := strings.Cut(strings.TrimSpace(album), kiosk.MultipleUserIndicator)
		if !hasUser {
			user = defaultUser
		}

		switch strings.ToLower(id) {
		case "", "none", kiosk.AlbumKeywordAll, kiosk.AlbumKeywordOwned, kiosk.AlbumKeywordShared,
			kiosk.AlbumKeywordFavourites, kiosk.AlbumKeywordFavorites:
			continue
		}

		i := slices.IndexFunc(sources, func(s albumSource) bool { return s.user == user })
		if i == -1 {
			sources = append(sources, albumSource{user: user})
			i = len(sources) - 1
		}

		if !slices.Contains(sources[i].albumIDs, id) {
			sources[i].albumIDs = append(sources[i].albumIDs, id)
		}
	}

	for _, s := range sources {
		slices.Sort(s.albumIDs)
	}

	return sources
}

// immichLookup is the lookup that uses the Immich API.
type immichLookup struct{}

func assetForUser(ctx context.Context, cfg config.Config, user string) (immich.Asset, error) {
	asset := immich.New(ctx, cfg)
	if user == "" {
		return asset, nil
	}
	if asset.ApplyUser(user) != user {
		return asset, fmt.Errorf("no API key found for user %q", user)
	}
	return asset, nil
}

func (immichLookup) people(ctx context.Context, cfg config.Config, user string) ([]Person, error) {
	asset, err := assetForUser(ctx, cfg, user)
	if err != nil {
		return nil, err
	}

	named, err := asset.NamedPeople("", "")
	if err != nil {
		return nil, err
	}

	var people []Person

	for _, p := range named {
		if p.BirthDate == "" {
			continue
		}

		birthDate, dateErr := p.BirthDate.Time()
		if dateErr != nil {
			log.Warn("Ignoring an invalid birth date", "personID", p.ID, "err", dateErr)
			continue
		}

		people = append(people, Person{ID: p.ID, Name: p.Name, BirthDate: birthDate})
	}

	return people, nil
}

func (immichLookup) photoCount(ctx context.Context, cfg config.Config, user, personID string, albumIDs []string) (int, error) {
	asset, err := assetForUser(ctx, cfg, user)
	if err != nil {
		return 0, err
	}
	return asset.PersonAlbumAssetCount(personID, albumIDs, cfg.Birthdays.MinPhotos)
}

// cache keeps values for refreshInterval. If a value can't be refreshed, the
// last one is used until it can.
type cache[T any] struct {
	mu    sync.Mutex
	items map[string]cacheItem[T]
}

type cacheItem[T any] struct {
	value     T
	err       error
	hasValue  bool
	refreshAt time.Time
}

func newCache[T any]() *cache[T] {
	return &cache[T]{items: make(map[string]cacheItem[T])}
}

func (c *cache[T]) get(key string, fetch func() (T, error)) (T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, found := c.items[key]
	if !found || !time.Now().Before(item.refreshAt) {
		value, err := fetch()
		if err != nil {
			if item.hasValue {
				log.Warn("Using earlier birthday data, as Immich could not be reached", "err", err)
			}
			item.err = err
			item.refreshAt = time.Now().Add(retryInterval)
		} else {
			item = cacheItem[T]{value: value, hasValue: true, refreshAt: time.Now().Add(refreshInterval)}
		}

		if !found && len(c.items) >= maxCachedItems {
			clear(c.items)
		}
		c.items[key] = item
	}

	if item.hasValue {
		return item.value, nil
	}

	return item.value, item.err
}

var errNoAlbum = errors.New("no specific album is set")

// sleep waits for d and returns false if ctx ends first.
func sleep(ctx context.Context, d time.Duration) bool {
	return utils.SleepWithContext(ctx, d) == nil
}
