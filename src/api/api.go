package api

import (
	"os"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
	"github.com/vcokltfre/social-tree/src/api/auth"
	"github.com/vcokltfre/social-tree/src/api/oauth2"
	"github.com/vcokltfre/social-tree/src/api/posts"
	"github.com/vcokltfre/social-tree/src/api/users"
	"github.com/vcokltfre/social-tree/src/data"
	"github.com/vcokltfre/social-tree/src/ui"
)

func Start(bind string, db *data.DB) error {
	e := echo.New()

	e.HideBanner = true
	e.HidePort = true

	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set("db", db)
			return next(c)
		}
	})

	e.Use(ui.ServeUI)

	e.GET("/api/oauth2/login", oauth2.Login(os.Getenv("OAUTH2_REDIRECT_URL")))
	e.GET("/api/oauth2/callback", oauth2.Callback)

	e.GET("/api/users/me", users.GetSelf, auth.Authenticated)

	e.GET("/api/posts/root", posts.GetRootPost)

	logrus.Info("Starting API server on ", bind)

	return e.Start(bind)
}
