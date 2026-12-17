package birthday

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/damongolding/immich-kiosk/internal/immich"
)

// TestTodayWithImmich runs the real lookup against a fake Immich server with
// two pages of people.
func TestTodayWithImmich(t *testing.T) {
	pages := map[string]string{
		"1": `{"hasNextPage":true,"people":[
			{"id":"enough","name":"Sarah","birthDate":"2019-06-15"},
			{"id":"no date","name":"Dina","birthDate":null},
			{"id":"no name","name":"","birthDate":"2019-06-15"}]}`,
		"2": `{"hasNextPage":false,"people":[
			{"id":"page two","name":"Moshe","birthDate":"2014-06-15"},
			{"id":"too few","name":"Leah","birthDate":"2014-06-15"}]}`,
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("x-api-key"); got != "anna-key" {
			t.Errorf("x-api-key = %q, want the album user's key", got)
		}

		if r.URL.Path != "/"+immich.SearchMetadataEndpoint {
			page := r.URL.Query().Get("page")
			if page == "" {
				page = "1"
			}
			_, _ = w.Write([]byte(pages[page]))
			return
		}

		var body struct {
			Filter struct {
				PersonIDs struct {
					All []string `json:"all"`
				} `json:"personIds"`
			} `json:"filter"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decoding the search: %v", err)
		}
		if slices.Equal(body.Filter.PersonIDs.All, []string{"too few"}) {
			_, _ = w.Write([]byte(`{"assets":{"items":[{"id":"1"}]}}`))
			return
		}
		_, _ = w.Write([]byte(`{"assets":{"items":[{"id":"1"},{"id":"2"},{"id":"3"}]}}`))
	}))
	t.Cleanup(server.Close)

	cfg := testConfig("album@anna")
	cfg.ImmichURL = server.URL
	cfg.ImmichUsersAPIKeys = map[string]string{"default": "default-key", "anna": "anna-key"}

	got := ids(NewFinder().Today(t.Context(), cfg))
	if want := []string{"page two", "enough"}; !slices.Equal(got, want) {
		t.Errorf("Today() = %v, want %v", got, want)
	}

	// An unknown user must not fall back to the default user's key.
	cfg.Albums = []string{"album@nobody"}
	if got = ids(NewFinder().Today(t.Context(), cfg)); len(got) != 0 {
		t.Errorf("Today() for an unknown user = %v, want nobody", got)
	}
}
