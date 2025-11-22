package posts

import (
	"github.com/labstack/echo/v4"
	"github.com/vcokltfre/social-tree/src/data"
)

func GetRootPost(c echo.Context) error {
	db := c.Get("db").(*data.DB)
	post, err := db.GetRootPost(c.Request().Context())
	if err != nil {
		return c.String(500, "failed to get root post: "+err.Error())
	}
	return c.HTML(200, renderPost(&post))
}
