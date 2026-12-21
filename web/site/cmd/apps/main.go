// Command apps prints the release workflow's input from the website catalog.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2/web/site/catalog"
)

func main() {
	asJSON := flag.Bool("json", false, "write the complete site catalog as JSON")
	flag.Parse()
	if *asJSON {
		if err := json.NewEncoder(os.Stdout).Encode(map[string]any{
			"Projects": catalog.Projects, "Platforms": catalog.Platforms,
			"Install": catalog.Install, "Features": catalog.Features, "Samples": catalog.Samples,
			"Gallery": catalog.Gallery, "Navigation": catalog.Navigation,
		}); err != nil {
			log.Fatal(err)
		}
		return
	}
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
