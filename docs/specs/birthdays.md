# Birthdays: feature spec

Status: ready to build. Target: personal fork only, off by default.
Written against upstream `main` at `527ab9b7`.

## 1. What it does

On someone's English or Hebrew birthday, the frame shows:

- **A banner, all day**, with their name, the age they are turning and which birthday it is.
- **A balloon with their name** beside them in any still photo they appear in.

It uses the faces, names and birth dates already in Immich. Kiosk does no face recognition itself.

### Not included

- Changing which photos are shown, or how often
- Balloons on videos or live photos (the banner still shows)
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

![Mock-up; A4 is the chosen style](birthdays-mockup.png)

**Style A4:** soft dark pill, white text, cake inside the left end, party hat on the top right corner, bunting hanging underneath. The artwork is inline SVG and does not move.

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

### Layout

- Top centre, between the clock and the weather, above the photo and below menus.
- It must never overlap the clock, date, weather or progress bar, including at `font_size: 200`.
- If it does not fit, wrap to two lines, then shrink the text. If it still does not fit, as on a narrow portrait screen, move it below the clock.
- Hidden when `disable_ui` is on and during sleep mode. It dims with the other elements for burn-in protection.

## 5. Balloons

One balloon for each birthday person, in every still photo on screen, including both halves of split view. It carries their name and a string leading towards their head. Colours are assigned in a fixed order, so people in the same photo differ.

### Placement

1. Map Immich's face boxes to screen positions, allowing for image size, `image_fit` and the crop.
2. Skip the balloon if the person's face is cropped out of view.
3. Try a full-size balloon above the head, then up and to the right, then up and to the left.
4. Try beside the head, on the right and then the left.
   Then try level with the face, on the right and then the left, with the string down to the shoulder. This is for faces near the top of the screen.
5. Try the same seven spots with a smaller balloon. It has the name only if the name can be at least as big as the photo details (people and date) would be at the default text size of 100%.
A spot is skipped if the end of the string is not clearly closer to the birthday person than to anyone else.
6. If nothing fits, show no balloon.

A spot is valid only if the balloon **and its string**:

- stay inside that photo's part of the screen
- do not cover any detected face, named or not
- do not overlap the banner, clock, weather, photo details or another balloon

Balloon size follows face size, with a minimum and maximum. If a name does not fit at a readable size, leave it off. If a person has more than one face box in a photo, use the largest.

Recalculate when the image loads and when the screen is resized.

### When there are no balloons

- Videos
- Photos that play as live photos (`live_photos` is on and the photo has a motion clip)
- Zoom effects (`zoom`, `smart-zoom`), because the photo would move away from the balloon

## 6. Settings

```yaml
birthdays:
  enabled: false
  min_photos: 3
  excluded_people: []     # Immich person IDs
  born_after_sunset: []   # Immich person IDs
  test_date: ""           # e.g. 2027-03-14T19:30; works only when kiosk.debug is on
```

| Variable | Example |
|---|---|
| `KIOSK_BIRTHDAYS_ENABLED` | `true` |
| `KIOSK_BIRTHDAYS_MIN_PHOTOS` | `3` |
| `KIOSK_BIRTHDAYS_EXCLUDED_PEOPLE` | `id1,id2` |
| `KIOSK_BIRTHDAYS_BORN_AFTER_SUNSET` | `id3` |
| `KIOSK_BIRTHDAYS_TEST_DATE` | `2027-03-14T19:30` |

These cannot be changed through the URL. With `enabled: false`, there are no extra Immich requests and no change to the page.

## 7. How to build it

Keep the code in new files with few edits to existing ones, so upstream updates merge easily.

### New

| File | Purpose |
|---|---|
| `internal/birthday/` | Date rules, ages, wording, who qualifies, caching |
| `internal/routes/routes_birthday.go` | `/birthday` endpoint |
| `internal/templates/partials/birthday.templ` | Banner |
| `frontend/src/ts/birthday.ts` | Banner placement |
| `frontend/src/ts/birthday-balloons.ts` | Balloon placement |
| `frontend/src/ts/birthday-utils.ts` | Shared helpers |
| `frontend/src/css/birthday.css` | Styling |

### Small edits

- `internal/config/config.go`, `config.schema.json`, `config.example.yaml`: settings and environment variables
- `main.go`: route and daily log
- `views_home.templ`: banner placeholder
- `layout.templ`: face data on still photos
- `routes_asset_helpers.go` (`handleFaceProcessing`): also fetch faces when birthdays are on
- `kiosk.ts`, `kiosk.css`: load the new files

### Flow

1. The page requests `/birthday` on load and every 60 seconds, as the weather does. The request includes the page's album settings.
2. The response holds the banner and today's birthday person IDs. It is empty when there are none.
3. Each still photo carries its face boxes and person IDs.
4. The browser matches the two and draws the balloons.

Matching in the browser matters. Photos are prepared ahead of time and can be revisited from history, so deciding on the server could leave a balloon up after midnight or sunset.

### Who qualifies

- Fetch named people with `AllNamedPeople` and work out today's birthdays first.
- Only for those people, search Immich for assets matching both the person and the album, limited to `min_photos` results. Use the existing `SearchFilter` (`AlbumIDs`, `PersonIDs`).
- Cache results for an hour, keyed by album set and Immich user. Do not use the cache that hands out slideshow photos, as that would change photo selection.

### Failures

- Immich unavailable: use the last good result for the rest of that birthday. Otherwise show nothing.
- A bad birth date or ID: skip that person and log it.
- Birthday errors must never stop or delay the slideshow.
- Escape names wherever they are shown.

## 8. Checks during the build

**Settled: one Immich account.** All album photos, including those added through upload links, belong to the same Immich user, and the frames use that user's API key. Every face is therefore in one list of people. If another Immich user ever adds photos to a frame's album, revisit this, because Immich keeps people separately for each user.

Both were checked against Immich:

1. **Combined search:** settled. Immich 3.4.3 combines person and album in one search. Sampled results had the right person and the right album.
2. **Face positions:** settled. Face boxes match the shape of Immich's preview images, including rotated phone photos. Some go slightly past the edge, so they are trimmed.

## 9. Tests

**Automated**

- English: ordinary day, 29 February, just before and after midnight
- Hebrew: before and after sunset, born after sunset, Adar in leap and non-leap years, 30 Cheshvan and 30 Kislev, checked against hebcal's own results
- Clock changes, and a sunset calculation for the configured location
- Every wording case and ordinal
- Who qualifies: 2 and 3 photos, excluded, no name, no birth date, no album
- Settings from YAML and from environment variables
- Placement: `cover` and `contain`, split view, face near an edge, crowded photo, cropped-out person
- Feature off: no extra requests and unchanged page

**On the test container, using `test_date`**

- [ ] English, Hebrew, both, and two-person banners
- [ ] Banner clears the clock and weather at the real frames' font sizes
- [ ] Balloons sit beside the right person in 20 or more real photos, with no face covered
- [ ] No balloons on videos or live photos
- [ ] Banner changes at sunset and midnight without reloading
- [ ] Birthday log lists the expected people
- [ ] Runs for 24 hours without errors

## 10. Build order

1. Settings
2. Date rules and wording, with tests
3. Who qualifies, and the birthday log
4. Banner
5. Balloons
6. Test container, then one frame, then the rest

Each step should be a small change that can be reviewed on its own.

## 11. Release and upkeep

- Work on `feature/birthdays`, branched from an up-to-date `main`.
- Keep the fork's `main` identical to upstream. To update, merge `main` into the feature branch, run the tests, and build a new image.
- Publish the image from the fork with fixed version tags, so a frame never updates by surprise.
- Before switching frames, review the birthday log for each one and fill in its exclude list.
- To undo, set `KIOSK_BIRTHDAYS_ENABLED=false` or switch the container back to the official image.
- The fork is public. Never commit real names, person IDs, locations or container settings.

## 12. Done when

- Each frame announces only people who meet section 2.
- English and Hebrew birthdays start and end at the right times with the right ages.
- No balloon covers a detected face.
- The slideshow behaves as before on every other day.
