package perf

import (
	"strconv"
	"testing"

	"github.com/xmhrnx/giode/v2/ui"
	"github.com/xmhrnx/giode/v2/ui/form"
)

// BenchmarkForm lays out the persistent rows built by a GOX form. Keep the
// submitted and editing cases separate from a form with no visible errors.
func BenchmarkForm(b *testing.B) {
	for _, mode := range []string{"Ready", "Errors", "Editing"} {
		b.Run(mode, func(b *testing.B) {
			f := form.New()
			controls := []ui.Element{f.ErrorSummary()}
			var editor *ui.InputElement
			for i := range 12 {
				name := strconv.Itoa(i)
				editor = ui.Input.Text("Email address")
				row := f.InputRow(
					name,
					"Contact "+name,
					editor,
					form.Required(),
					form.Email(),
				)
				controls = append(controls, row)
			}
			controls = append(controls, ui.Button("Save").OnClick(f.Submit))
			view := ui.Stack(ui.Styles{Gap: 8}, controls...)
			h := newHost(1200, 3000, func() ui.Element { return view })
			if mode != "Ready" {
				f.Submit()
			}
			for range 5 {
				h.frame()
			}
			b.ReportAllocs()
			valid := false
			for b.Loop() {
				if mode == "Editing" {
					if valid {
						editor.SetText("ada@example.org")
					} else {
						editor.SetText("ada@")
					}
					valid = !valid
				}
				h.frame()
			}
		})
	}
}
