package oauth2

import (
	"net/http"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/oauth2"
	"github.com/labstack/echo/v4"
)

func Login(redirectUrl string) echo.HandlerFunc {
	return func(c echo.Context) error {
		params := oauth2.AuthorizationURLParams{
			RedirectURI: redirectUrl,
			Scopes: []discord.OAuth2Scope{
				discord.OAuth2ScopeIdentify,
				discord.OAuth2ScopeEmail,
			},
		}
		return c.Redirect(http.StatusSeeOther, client.GenerateAuthorizationURL(params))
	}
}
