// Command apps prints the release workflow's input from the website catalog.
package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2/web/site/catalog"
)

func main() {
	for _, app := range catalog.Projects {
		var names []string
		for _, platform := range catalog.Platforms {
			if platform.ID != "web" && slices.Contains(app.Platforms, platform.ID) {
				names = append(names, platform.Name)
			}
		}
		fmt.Printf("%s\t%s\t%s\t%s\n", app.Slug, app.Name, app.Repo, strings.Join(names, ", "))
	}
}
