package ui

import (
	"os"
	"strings"

	"github.com/labstack/echo/v4"

	_ "embed"
)

//go:embed index.html
var indexHTML []byte

//go:embed style.css
var stylesCSS []byte

func ServeUI(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		isApi := strings.HasPrefix(c.Request().URL.Path, "/api/")
		if isApi {
			return next(c)
		}

		if c.Request().URL.Path == "/style.css" {
			if os.Getenv("DEV") == "1" {
				data, err := os.ReadFile("src/ui/style.css")
				if err != nil {
					return c.String(500, "failed to read index.html: "+err.Error())
				}
				return c.Blob(200, "text/css", data)
			}

			return c.Blob(200, "text/css", stylesCSS)
		}

		if os.Getenv("DEV") == "1" {
			data, err := os.ReadFile("src/ui/index.html")
			if err != nil {
				return c.String(500, "failed to read index.html: "+err.Error())
			}
			return c.HTMLBlob(200, data)
		}

		return c.HTMLBlob(200, indexHTML)
	}
}
