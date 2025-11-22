package oauth2

import (
	"fmt"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
	"github.com/vcokltfre/social-tree/src/data"
	"github.com/vcokltfre/social-tree/src/data/database"
	"github.com/vcokltfre/social-tree/src/id"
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

	db := c.Get("db").(*data.DB)

	dbUser, err := db.GetUserByID(c.Request().Context(), int64(user.ID))
	if err != nil {
		dbUser, err = db.CreateUser(c.Request().Context(), database.CreateUserParams{
			ID:       int64(user.ID),
			Username: user.Username,
			Email:    user.Email,
			AvatarUrl: pgtype.Text{
				String: avatar,
				Valid:  avatar != "",
			},
		})
		if err != nil {
			return c.String(http.StatusInternalServerError, "failed to create user: "+err.Error())
		}
	}

	sessionId := id.Next()
	if err := db.CreateSession(c.Request().Context(), database.CreateSessionParams{
		ID: int64(sessionId),
		UserID: pgtype.Int8{
			Int64: dbUser.ID,
			Valid: true,
		},
	}); err != nil {
		return c.String(http.StatusInternalServerError, "failed to create session: "+err.Error())
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sid": fmt.Sprintf("%d", sessionId),
		"uid": fmt.Sprintf("%d", dbUser.ID),
	}).SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return c.String(http.StatusInternalServerError, "failed to create jwt: "+err.Error())
	}

	c.SetCookie(&http.Cookie{
		Name:  "session",
		Value: token,
		Path:  "/",
	})

	return c.Redirect(http.StatusFound, "/")
}
