package main

import "github.com/xmhrnx/giode/v2"

func autocompleteView() func() giode.Element {
	cities := []string{"Barcelona", "Berlin", "Bern", "Kyoto", "Paris", "Tokyo"}
	city := giode.Input.AutoComplete("Search cities", cities)
	return func() giode.Element {
		return giode.Stack(giode.Styles{Padding: giode.UniformInset(20)}, city)
	}
}
