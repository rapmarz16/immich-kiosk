# Birthdays: feature spec

Status: ready to build. Target: personal fork only, off by default.
Written against upstream `main` at `527ab9b7`.

## 1. What it does

On someone's English or Hebrew birthday, the frame shows **a banner, all day**, with their name, the age they are turning and which birthday it is.

It uses the names and birth dates already in Immich.

The same banner also shows **wedding anniversaries**, English and Hebrew. Immich has no anniversary dates, so they are listed in each frame's `config.yaml` (section 5).

### Not included

- Changing which photos are shown, or how often
- Balloons or other decorations on the photos. Balloons beside the birthday person were built and tried on the test frame, then removed as too much.
- Animation, confetti or sound
- The retired zmanim overlay
- A pull request to upstream

## 2. Whose birthdays

A person counts on a frame when all of these are true:

1. They have a name and a birth date in Immich.
2. They appear in at least `min_photos` (default 3) photos or videos in that frame's album(s).
3. They are not on that frame's exclude list.

The albums are the ones in effect for the request, whether they come from the container settings or the URL. If no specific album is set, nobody qualifies and a warning is logged. This avoids announcing strangers.

Immich does not record deaths. Use the exclude list for anyone who should not be announced.

### Birthday log

At startup and once a day, log everyone with a birthday in the next 30 days, based on the albums in the container settings:

- name, person ID, date, and English or Hebrew
- number of photos found, up to the minimum
- whether they will show, or why not (`excluded`, `too few photos`)

The person ID is there so it can be copied into the exclude list.

## 3. Dates and ages

All times use the container's `TZ`.

| | English | Hebrew |
|---|---|---|
| Starts | Midnight | Sunset the evening before |
| Ends | Midnight | Sunset |
| Age | This year minus birth year | This Hebrew year minus Hebrew birth year |

- **29 February:** shown on 28 February in non-leap years.
- **Hebrew conversion:** convert the Immich birth date with `hebcal-go/hdate`. Use `BirthdayOrAnniversary` for Adar, leap years and 30 Cheshvan/Kislev.
- **Born after sunset:** people on the `born_after_sunset` list have their Hebrew birth date moved one day later. Their English birthday does not change.
- **Sunset:** calculate it with `hebcal-go/zmanim` from the default weather location, or the first one if there is no default. With no valid location, show English birthdays only and log a warning.
- **Age below 1:** do not show a birthday.

`hebcal-go` is GPL-2.0-or-later, which is compatible with Kiosk's AGPL-3.0.

## 4. Banner

![Early mock-up; the banner is now the plain pill without decorations](birthdays-mockup.png)

**Plain pill:** soft dark pill with white text, and nothing else. Style A4's cake, party hat and bunting were built, then removed as too much.

### Wording

| Case | Text |
|---|---|
| English | Happy 7th Birthday, Sarah! (English) |
| Hebrew | Happy 7th Birthday, Sarah! (Hebrew) |
| Both on one day | Happy 7th Birthday, Sarah! (English & Hebrew) |
| Two people | Happy Birthday, Sarah (7, English) and Moshe (12, Hebrew)! |
| Three or more | Happy Birthday, A (7, English), B (12, Hebrew) and C (40, English)! |

- Names appear exactly as they are in Immich.
- Ordinals must be right: 1st, 2nd, 3rd, 11th, 12th, 13th, 21st, 112th.
- People are ordered by name so the text does not change between refreshes.

### Anniversaries

| Case | Text |
|---|---|
| One | Happy 25th Anniversary, Moshe & Sarah! (English & Hebrew) |
| Two or more | Happy Anniversary, Moshe & Sarah (25, English) and Dina & Avi (40, Hebrew)! |
| Own wording | The entry's `message`, with `{years}` (25), `{nth}` (25th) and `{calendar}` (English & Hebrew) filled in |

When birthdays and anniversaries fall on the same day, the pill has a line for each: birthdays, then anniversaries in the standard wording, then each one with its own wording.

### Layout

- Top centre, between the clock and the weather, above the photo and below menus.
- It must never overlap the clock, date, weather or progress bar, including at `font_size: 200`.
- If it does not fit, wrap each line onto two, then shrink the text. If it still does not fit, as on a narrow portrait screen, move it below the clock.
- Hidden when `disable_ui` is on and during sleep mode. It dims with the other elements for burn-in protection.

## 5. Settings

```yaml
birthdays:
  enabled: false
  min_photos: 3
  excluded_people: []     # Immich person IDs
  born_after_sunset: []   # Immich person IDs
  anniversaries: []       # see below
  test_date: ""           # e.g. 2027-03-14T19:30; works only when kiosk.debug is on
```

### Anniversaries

Each frame lists its own, in its `config.yaml`. They are not available as environment variables.

```yaml
birthdays:
  anniversaries:
    - names: Moshe & Sarah    # shown exactly as written
      date: 2001-06-24        # English wedding date; quotes are optional
      after_sunset: true      # optional; the wedding was after sunset, so the Hebrew date is a day later
      calendar: both          # optional; both (default), english or hebrew
      message: "Mazel tov on your {nth} anniversary!"   # optional; replaces the standard wording
```

- The Hebrew date is worked out from the English date, with the same rules as birthdays: sunset to sunset, `after_sunset` moves it a day later, and Adar follows hebcal's anniversary rules.
- 29 February shows on 28 February in common years.
- There is no photo rule: every listed anniversary is shown.
- An entry with no names, a bad date or an unknown calendar is skipped with a warning that gives its number, not its names. The rest still work.
- The daily log lists the anniversaries in the next 30 days.

| Variable | Example |
|---|---|
| `KIOSK_BIRTHDAYS_ENABLED` | `true` |
| `KIOSK_BIRTHDAYS_MIN_PHOTOS` | `3` |
| `KIOSK_BIRTHDAYS_EXCLUDED_PEOPLE` | `id1,id2` |
| `KIOSK_BIRTHDAYS_BORN_AFTER_SUNSET` | `id3` |
| `KIOSK_BIRTHDAYS_TEST_DATE` | `2027-03-14T19:30` |

These cannot be changed through the URL. With `enabled: false`, there are no extra Immich requests and no change to the page.

## 6. How to build it

Keep the code in new files with few edits to existing ones, so upstream updates merge easily.

### New

| File | Purpose |
|---|---|
| `internal/birthday/` | Date rules, ages, wording, who qualifies, caching, anniversaries |
| `internal/routes/routes_birthday.go` | `/birthday` endpoint |
| `internal/templates/partials/birthday.templ` | Banner |
| `frontend/src/ts/birthday.ts` | Banner placement |
| `frontend/src/css/birthday.css` | Styling |

### Small edits

- `internal/config/config.go`, `config.schema.json`, `config.example.yaml`: settings and environment variables. The config also accepts YAML dates without quotes, which YAML would otherwise read as times.
- `main.go`: route and daily log
- `views_home.templ`: banner placeholder
- `kiosk.ts`, `kiosk.css`: load the new files

### Flow

1. The page requests `/birthday` on load and every 60 seconds, as the weather does. The request includes the page's album settings.
2. The response holds the banner, with today's birthdays and anniversaries. It is empty when there are none.

### Who qualifies

- Fetch named people with `AllNamedPeople` and work out today's birthdays first.
- Only for those people, search Immich for assets matching both the person and the album, limited to `min_photos` results. Use the existing `SearchFilter` (`AlbumIDs`, `PersonIDs`).
- Cache results for an hour, keyed by album set and Immich user. Do not use the cache that hands out slideshow photos, as that would change photo selection.

### Failures

- Immich unavailable: use the last good result for the rest of that birthday. Otherwise show nothing.
- A bad birth date or ID: skip that person and log it.
- Birthday errors must never stop or delay the slideshow.
- Escape names wherever they are shown.

## 7. Checks during the build

**Settled: one Immich account.** All album photos, including those added through upload links, belong to the same Immich user, and the frames use that user's API key. Every face is therefore in one list of people. If another Immich user ever adds photos to a frame's album, revisit this, because Immich keeps people separately for each user.

**Combined search:** settled. Immich 3.4.3 combines person and album in one search. Sampled results had the right person and the right album.

## 8. Tests

**Automated**

- English: ordinary day, 29 February, just before and after midnight
- Hebrew: before and after sunset, born after sunset, Adar in leap and non-leap years, 30 Cheshvan and 30 Kislev, checked against hebcal's own results
- Clock changes, and a sunset calculation for the configured location
- Every wording case and ordinal
- Who qualifies: 2 and 3 photos, excluded, no name, no birth date, no album
- Settings from YAML and from environment variables
- Anniversaries: English, Hebrew, after sunset, each calendar setting, the wedding year, no location, own wording, invalid entries, dates with and without quotes
- Feature off: no extra requests and unchanged page

**On the test container, using `test_date`**

- [ ] English, Hebrew, both, and two-person banners
- [ ] Banner clears the clock and weather at the real frames' font sizes
- [ ] A birthday and an anniversary on the same day, on two lines
- [ ] Banner changes at sunset and midnight without reloading
- [ ] Birthday log lists the expected people
- [ ] Runs for 24 hours without errors

## 9. Build order

1. Settings
2. Date rules and wording, with tests
3. Who qualifies, and the birthday log
4. Banner
5. Test container, then one frame, then the rest

Each step should be a small change that can be reviewed on its own.

## 10. Release and upkeep

- Work on `feature/birthdays`, branched from an up-to-date `main`.
- Keep the fork's `main` identical to upstream. To update, merge `main` into the feature branch, run the tests, and build a new image.
- Publish the image from the fork with fixed version tags, so a frame never updates by surprise.
- Before switching frames, review the birthday log for each one and fill in its exclude list.
- To undo, set `KIOSK_BIRTHDAYS_ENABLED=false` or switch the container back to the official image.
- The fork is public. Never commit real names, person IDs, locations or container settings.

## 11. Done when

- Each frame announces only people who meet section 2.
- English and Hebrew birthdays start and end at the right times with the right ages.
- The slideshow behaves as before on every other day.
