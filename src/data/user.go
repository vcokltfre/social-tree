package data

import (
	"fmt"

	"github.com/vcokltfre/social-tree/src/data/database"
)

type User struct {
	ID        string  `json:"id"`
	Username  string  `json:"username"`
	AvatarUrl *string `json:"avatar_url,omitempty"`
	Pronouns  *string `json:"pronouns,omitempty"`
	About     *string `json:"about,omitempty"`
	CreatedAt int64   `json:"created_at"`
}

func UserFromDB(u database.User) *User {
	var avatarUrl *string
	if u.AvatarUrl.Valid {
		avatarUrl = &u.AvatarUrl.String
	}

	var pronouns *string
	if u.Pronouns.Valid {
		pronouns = &u.Pronouns.String
	}

	var about *string
	if u.About.Valid {
		about = &u.About.String
	}

	return &User{
		ID:        fmt.Sprintf("%d", u.ID),
		Username:  u.Username,
		AvatarUrl: avatarUrl,
		Pronouns:  pronouns,
		About:     about,
		CreatedAt: u.CreatedAt.Time.Unix(),
	}
}
