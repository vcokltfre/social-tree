package oauth2

import (
	"net/http"

	"github.com/disgoorg/disgo/oauth2"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
)

var client oauth2.Client

func Setup(clientId, clientSecret string) {
	client = oauth2.New(
		snowflake.MustParse(clientId),
		clientSecret,
		oauth2.WithRestClientConfigOpts(rest.WithHTTPClient(http.DefaultClient)),
	)
}
