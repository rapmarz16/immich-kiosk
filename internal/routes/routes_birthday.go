package routes

import (
	"net/http"

	"charm.land/log/v2"
	"github.com/labstack/echo/v5"

	"github.com/damongolding/immich-kiosk/internal/birthday"
	"github.com/damongolding/immich-kiosk/internal/common"
	"github.com/damongolding/immich-kiosk/internal/config"
	"github.com/damongolding/immich-kiosk/internal/templates/partials"
)

// Birthday returns the banner for today's birthdays and anniversaries. With none, the body
// is empty, but the status is still 200 as htmx wouldn't clear the banner on a 204.
func Birthday(baseConfig *config.Config, com *common.Common, finder *birthday.Finder) echo.HandlerFunc {
	return func(c *echo.Context) error {
		requestData, err := InitializeRequestData(c, baseConfig)
		if err != nil {
			return err
		}

		if requestData == nil {
			log.Info("Refreshing clients")
			return nil
		}

		log.Debug(
			requestData.RequestID,
			"method", c.Request().Method,
			"path", c.Request().URL.String(),
		)

		// The results are shared between clients, so a client that disconnects
		// must not cancel the lookup.
		celebrants := finder.Today(com.Context(), requestData.RequestConfig)
		anniversaries := birthday.AnniversariesToday(requestData.RequestConfig)

		return Render(c, http.StatusOK, partials.BirthdayBanner(birthday.Lines(celebrants, anniversaries)))
	}
}
