package posts

import (
	_ "embed"
	"html/template"
	"strings"

	"github.com/vcokltfre/social-tree/src/data/database"
)

//go:embed post.html
var postHTML string

func renderPost(p *database.Post) string {
	tmpl := template.Must(template.New("post").Parse(postHTML))
	var rendered strings.Builder
	if err := tmpl.Execute(&rendered, p); err != nil {
		panic("failed to render post template: " + err.Error())
	}
	return rendered.String()
}
