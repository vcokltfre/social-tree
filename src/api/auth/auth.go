package auth

import (
	"os"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/vcokltfre/social-tree/src/data"
	"github.com/vcokltfre/social-tree/src/data/database"
)

type AuthenticatedState struct {
	User  *database.User
	Admin bool
}

func (as *AuthenticatedState) GetUser() *data.User {
	return data.UserFromDB(*as.User)
}

func Authenticated(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		token, err := c.Cookie("session")
		if err != nil {
			return c.String(401, "unauthenticated: missing session cookie")
		}

		tok, err := jwt.Parse(token.Value, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenMalformed
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		})
		if err != nil {
			return c.String(401, "unauthenticated: invalid session token")
		}

		if claims, ok := tok.Claims.(jwt.MapClaims); ok && tok.Valid {
			sid := claims["sid"].(string)
			sessionId, err := strconv.ParseInt(sid, 10, 64)
			if err != nil {
				return c.String(401, "unauthenticated: invalid session id")
			}

			db := c.Get("db").(*data.DB)
			session, err := db.GetSessionByID(c.Request().Context(), sessionId)
			if err != nil {
				return c.String(401, "unauthenticated: session not found")
			}

			user, err := db.GetUserByID(c.Request().Context(), session.UserID.Int64)
			if err != nil {
				return c.String(401, "unauthenticated: user not found")
			}

			c.Set("auth", &AuthenticatedState{
				User:  &user,
				Admin: false,
			})
		} else {
			return c.String(401, "unauthenticated: invalid token claims")
		}

		return next(c)
	}
}
