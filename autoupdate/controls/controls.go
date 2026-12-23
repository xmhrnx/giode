// Package controls connects a single app update service to Settings and
// the main window. All widget state belongs to the UI thread.
package controls

import (
	"sync/atomic"
	"time"

	"gioui.org/op"
	"github.com/xmhrnx/giode/autoupdate"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/giode/v2/system/settings"
)

type Controls struct {
	*autoupdate.Service
	window    atomic.Pointer[giode.App]
	key       string
	open      bool
	pref      giode.Element
	saveError string
	panel     giode.Element
}

// New creates one controller for this app and its saved preference.
func New(cfg autoupdate.Config, title string) *Controls {
	c := &Controls{key: cfg.Repo + ".checkForAppUpdates"}

	cfg.Notify = func(message string) {
		if app := c.window.Load(); app != nil {
			app.Post(func() {
				c.open = true
				if !app.Focused() {
					go notification.Notify(app, title, message)
				}
			})
		}
	}
	c.Service = cfg.NewService()
	return c
}

// Run attaches the availability prompt to the main window. The prompt and
// the settings panel have separate click targets but share one service.
func (c *Controls) Run(app *giode.App, view func() giode.Element) error {
	c.window.Store(app)
	defer c.window.Store(nil)
	defer c.Stop()
	c.SetEnabled(settings.Value(c.key, true))
	dismiss := giode.Button("Later").Variant(giode.VariantOutlined).OnClick(func() { c.open = false })
	body := c.content(true)
	prompt := giode.Dialog(&c.open, func() giode.Element {
		state := c.Status()
		label := "Later"
		if state.Action == autoupdate.Done || state.Action == autoupdate.Check {
			label = "OK"
		}
		return giode.Stack(giode.Styles{Width: 300, Gap: 12}, body, dismiss.Label(label))
	})
	var wasOpen bool
	return app.Run(func() giode.Element {
		root := view()
		if !c.open && !wasOpen {
			return root
		}
		wasOpen = c.open
		return giode.Raw(func(gtx giode.Context) giode.Dimensions {
			dims := root.Layout(gtx)
			prompt.Layout(gtx)
			return dims
		})
	})
}

func (c *Controls) preference() giode.Element {
	if c.pref == nil {
		sw := giode.Input.Switch("Check for updates automatically", giode.Styles{FontSize: 14})
		sw.SetChecked(settings.Value(c.key, true))
		sw.OnChange(func(on bool) {
			if err := settings.Save(c.key, on); err != nil {
				sw.SetChecked(!on)
				c.saveError = "Couldn’t save your preference."
				return
			}
			c.saveError = ""
			c.SetEnabled(on)
		})
		c.pref = sw
	}
	return c.pref
}

func (c *Controls) Panel() giode.Element {
	if c.panel == nil {
		c.panel = c.content(false)
	}
	return c.panel
}

func (c *Controls) buttons() map[autoupdate.Action]giode.Element {
	actions := map[autoupdate.Action]giode.Element{}
	for _, a := range []autoupdate.Action{autoupdate.Check, autoupdate.Download, autoupdate.Install} {
		actions[a] = giode.Button(a.Label(), giode.Styles{FontSize: 14}).OnClick(func() { c.Begin(a) })
	}
	return actions
}

func (c *Controls) content(prompt bool) giode.Element {
	actions := c.buttons()
	return giode.Raw(func(gtx giode.Context) giode.Dimensions {
		state := c.Status()
		return c.render(gtx, state, prompt, actions)
	})
}

func (c *Controls) render(gtx giode.Context, state autoupdate.Status, prompt bool, actions map[autoupdate.Action]giode.Element) giode.Dimensions {
	title := "App updates"
	if prompt && state.Action != autoupdate.Done {
		title = "Update available"
	}
	rows := []giode.Element{
		giode.Text(title, giode.Styles{FontSize: 15, FontWeight: giode.FontWeightSemiBold}),
		giode.Text(state.Message, giode.Styles{FontSize: 13}),
	}
	if state.Busy {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(150 * time.Millisecond)})
	} else if button := actions[state.Action]; button != nil && !(prompt && state.Action == autoupdate.Check) {
		rows = append(rows, button)
	}
	if !prompt {
		rows = append(rows, c.preference())
		if c.saveError != "" {
			rows = append(rows, giode.Text(c.saveError))
		}
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 8, Padding: giode.SymmetricInset(0, 8)}, rows...).Layout(gtx)
}
