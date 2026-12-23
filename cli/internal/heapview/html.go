package heapview

import (
	_ "embed"
	"html/template"
	"io"
)

//go:embed report.html
var page string

// HTML exports one self-contained snapshot. No project source, external
// scripts, network listener or app data are needed to view it.
func (r Report) HTML(path string) error {
	t, err := template.New("heap").Parse(page)
	if err != nil {
		return err
	}
	return save(path, func(w io.Writer) error { return t.Execute(w, r) })
}
