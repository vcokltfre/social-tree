package users

import (
	"github.com/labstack/echo/v4"
	"github.com/vcokltfre/social-tree/src/api/auth"
)

func GetSelf(c echo.Context) error {
	as := c.Get("auth").(*auth.AuthenticatedState)
	return c.JSON(200, as.GetUser())
}
