package giode

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/xmhrnx/giode/v2/system/files"
)

// FileControl opens a native picker without blocking the frame loop.
type FileControl struct {
	app       *App
	button    *ButtonElement
	showNames bool
	options   files.PickOptions
	picked    func([]PickedFile)
	failed    func(error)
	names     []string
	busy      bool
}

// FileButton hands the selected readers to OnChange on the UI goroutine.
// The recipient owns the readers and must close them.
func FileButton(app *App, label string, st ...Styles) *FileControl {
	f := &FileControl{app: app, button: Button(label, st...)}
	f.button.OnClick(f.Pick)
	return f
}

// FileInput displays the names returned by a FileButton.
func FileInput(app *App, label string, st ...Styles) *FileControl {
	f := FileButton(app, label, st...)
	f.showNames = true
	return f
}
func (f *FileControl) Multiple(on bool) *FileControl               { f.options.Multiple = on; return f }
func (f *FileControl) Accept(types ...string) *FileControl         { f.options.Types = types; return f }
func (f *FileControl) OnChange(fn func([]PickedFile)) *FileControl { f.picked = fn; return f }
func (f *FileControl) OnError(fn func(error)) *FileControl         { f.failed = fn; return f }
func (f *FileControl) Pick() {
	if f.busy || f.app == nil {
		return
	}
	opts := f.options
	f.busy = true
	go func() {
		picked, err := files.Pick(context.Background(), f.app, opts)
		f.app.Post(func() {
			f.busy = false
			if err == nil {
				f.names = nil
				for _, file := range picked {
					f.names = append(f.names, file.Name)
				}
				if f.picked != nil {
					f.picked(picked)
					return
				}
			} else if !errors.Is(err, files.ErrCanceled) && f.failed != nil {
				f.failed(err)
			}
			for _, file := range picked {
				file.Close()
			}
		})
	}()
}
func (f *FileControl) Layout(gtx Context) Dimensions {
	f.button.Loading(f.busy)
	if !f.showNames || len(f.names) == 0 {
		return f.button.Layout(gtx)
	}
	return Row(Styles{Gap: 8}, f.button, Text(strings.Join(f.names, ", "))).Layout(gtx)
}

// DownloadTrigger writes the data to a destination chosen by the user.
// The completion callback runs on the UI goroutine.
func DownloadTrigger(app *App, name string, data []byte, done func(error), label string, st ...Styles) *ButtonElement {
	b := Button(label, st...)
	return b.OnClick(func() {
		if app == nil || b.IsLoading() {
			return
		}
		b.Loading(true)
		go func() {
			out, err := files.Save(context.Background(), app, name)
			if err == nil {
				n, e := out.Write(data)
				if n != len(data) && e == nil {
					e = io.ErrShortWrite
				}
				err = errors.Join(e, out.Close())
			}
			app.Post(func() {
				b.Loading(false)
				if done != nil {
					done(err)
				}
			})
		}()
	})
}
