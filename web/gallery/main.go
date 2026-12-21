// Command gallery renders each preview as an independent HTML island.
package main

import (
	"log"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/web"
)

func main() {
	demos := []struct {
		id   string
		view func() giode.Element
	}{
		{"dialog", dialogView()},
		{"filters", filtersView()},
		{"breakdown", breakdownView()},
		{"themes", themesView()},
		{"autocomplete", autocompleteView()},
		{"datagrid", datagridView()},
	}
	if err := web.Run("Live Giode component", func() []web.Element {
		parts := make([]web.Element, 0, len(demos))
		for _, demo := range demos {
			parts = append(parts, web.Island(demo.id, demo.view()))
		}
		return parts
	}); err != nil {
		log.Fatal(err)
	}
}
