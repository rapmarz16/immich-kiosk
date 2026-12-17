package immich

import (
	"encoding/json"
	"net/http"
	"net/url"
)

// NamedPeople returns everyone with a name, without using the API cache.
func (a *Asset) NamedPeople(requestID, deviceID string) ([]Person, error) {
	return a.people(requestID, deviceID, true, true)
}

// PersonAlbumAssetCount returns how many assets a person has in any of the
// albums, counting no further than limit. It doesn't use the API cache, which
// also hands out slideshow assets.
func (a *Asset) PersonAlbumAssetCount(personID string, albumIDs []string, limit int) (int, error) {
	u, err := url.Parse(a.requestConfig.ImmichURL)
	if err != nil {
		return 0, err
	}

	apiURL := url.URL{
		Scheme: u.Scheme,
		Host:   u.Host,
		Path:   SearchMetadataEndpoint,
	}

	body, err := json.Marshal(SearchRandomBody{
		Filter: NewSearchFilterBuilder().
			WithAlbumsAny(albumIDs...).
			WithPeopleAll(personID).
			WithVideos(true).
			WithArchived(a.requestConfig.ShowArchived).
			Build(),
		Size: limit,
	})
	if err != nil {
		return 0, err
	}

	apiBody, _, _, err := a.immichAPICall(a.ctx, http.MethodPost, apiURL.String(), body)
	if err != nil {
		return 0, err
	}

	var response SearchMetadataResponse
	if err = json.Unmarshal(apiBody, &response); err != nil {
		return 0, err
	}

	return min(len(response.Assets.Items), limit), nil
}
