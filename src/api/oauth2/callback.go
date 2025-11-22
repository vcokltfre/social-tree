package oauth2

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

func Callback(c echo.Context) error {
	code := c.QueryParam("code")
	state := c.QueryParam("state")
	if code == "" || state == "" {
		return c.String(http.StatusBadRequest, "code and state are required")
	}

	session, _, err := client.StartSession(code, state)
	if err != nil {
		return c.String(http.StatusInternalServerError, "failed to start session: "+err.Error())
	}

	user, err := client.GetUser(session)
	if err != nil {
		return c.String(http.StatusInternalServerError, "failed to get current user: "+err.Error())
	}

	var avatar string
	if user.Avatar != nil {
		avatar = *user.Avatar
	}

	fmt.Println("User logged in:", user.Username, "ID:", user.ID.String(), "Avatar:", avatar, "Email:", user.Email)

	return c.Redirect(http.StatusFound, "/")
}
