package immich

import (
	"net/http"
	"testing"

	"github.com/damongolding/immich-kiosk/internal/config"
)

func TestPersonAlbumAssetCount(t *testing.T) {
	tests := []struct {
		name     string
		response string
		want     int
	}{
		{"none", `{"assets":{"items":[]}}`, 0},
		{"some", `{"assets":{"items":[{"id":"1"},{"id":"2"}]}}`, 2},
		{"never more than the limit", `{"assets":{"items":[{"id":"1"},{"id":"2"},{"id":"3"},{"id":"4"}]}}`, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newFakeImmich(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(tt.response))
			})

			a := New(t.Context(), config.Config{ImmichURL: server.URL, ImmichAPIKey: "key", ShowArchived: true})

			got, err := a.PersonAlbumAssetCount("person", []string{"album"}, 3)
			if err != nil {
				t.Fatalf("PersonAlbumAssetCount() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("PersonAlbumAssetCount() = %d, want %d", got, tt.want)
			}

			req := onlyRequest(t, server)
			if req.Method != http.MethodPost || req.Path != "/"+SearchMetadataEndpoint {
				t.Errorf("request = %s %s, want POST /%s", req.Method, req.Path, SearchMetadataEndpoint)
			}
			assertJSONEq(t, `{
				"filter": {
					"albumIds": {"any": ["album"]},
					"personIds": {"all": ["person"]},
					"type": {"in": ["IMAGE", "VIDEO"]},
					"visibility": {"in": ["timeline", "archive"]}
				},
				"size": 3
			}`, string(req.Body))
		})
	}
}

func TestPersonAlbumAssetCountError(t *testing.T) {
	server := newFakeImmich(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	a := New(t.Context(), config.Config{ImmichURL: server.URL, ImmichAPIKey: "key"})
	if _, err := a.PersonAlbumAssetCount("person", []string{"album"}, 3); err == nil {
		t.Error("PersonAlbumAssetCount() error = nil, want an error")
	}
}
