package setup

import (
	"context"
	"fmt"
	"image"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// DefaultUI runs the setup's window: a frameless window styled by
// i.Info.Style - its background, logo, colors and buttons - with the
// pages i.Info.Order lists, which installs the app on its install page.
func DefaultUI(i *Installer) error {
	w := newWizard(i)
	cfg := giode.Config{
		Title: "Install " + i.Info.Name, Size: w.size(),
		Frameless: true, Draggable: true,
		Background: ifEmpty(i.Info.Style.Background, "theme.background"),
	}
	if w.radius() > 0 {
		// The window is the rounded box; around it, clear.
		cfg.Transparent, cfg.Background = true, ""
	}
	app := giode.New(cfg)
	w.app = app
	w.post = app.Post
	w.quit = app.Close
	return app.Run(w.view)
}

// wizard is DefaultUI's state.
type wizard struct {
	i       *Installer
	app     *giode.App
	st      Style
	pages   []string
	at      int
	choices Choices

	// post runs a function on the UI goroutine, background one on a
	// goroutine of its own; quit closes the window.
	post       func(func())
	background func(func())
	quit       func()

	progress   float64
	installing bool
	installed  bool
	err        error

	bg, logo   giode.Element
	pageImages map[string]giode.Element

	next, back, cancel, browse, close  *giode.PressableElement
	accept, startMenu, desktop, launch *giode.CheckboxElement
	options                            []*giode.CheckboxElement
	dir                                *giode.InputElement
	license                            *giode.ScrollElement
}

func newWizard(i *Installer) *wizard {
	st := i.Info.Style
	w := &wizard{i: i, st: st, choices: i.DefaultChoices(), pageImages: map[string]giode.Element{},
		background: func(f func()) { go f() }}
	if st.Dark {
		giode.SetMode(giode.ModeDark)
	} else {
		giode.SetMode(giode.ModeLight)
	}
	if st.Accent != "" {
		p := giode.CurrentPalette()
		p.Primary = giode.Color(st.Accent)
		giode.SetPalette(giode.CurrentMode(), p)
	}
	w.pages = w.resolvePages()
	if img := i.Image(st.Logo); img != nil {
		w.logo = giode.Image(img, giode.Styles{Height: properties.Height(ifZero(st.LogoHeight, 48)), Fit: giode.FitContain})
	}
	for _, p := range i.Info.Pages {
		if img := i.Image(p.Image); img != nil {
			w.pageImages[p.ID] = giode.Image(img, giode.Styles{Width: -1, Height: 140, Fit: giode.FitContain})
		}
	}

	w.next = w.button(st.Button, true, func() string { return w.nextLabel() }, w.forward)
	w.back = w.button(st.SecondaryButton, false, func() string { return "Back" }, func() {
		if w.at > 0 && !w.installing {
			w.at--
		}
	})
	w.cancel = w.button(st.SecondaryButton, false, func() string { return "Cancel" }, func() { w.quit() })
	w.browse = w.button(st.SecondaryButton, false, func() string { return "Browse…" }, func() {
		go func() {
			dir, err := files.PickFolder(context.Background(), w.app, files.FolderOptions{Title: "Install " + i.Info.Name + " in", Directory: w.dir.Text()})
			if err == nil && dir != "" {
				w.post(func() { w.dir.SetText(strings.TrimRight(dir, `\/`) + `\` + safeName(i.Info.Name)) })
			}
		}()
	})
	w.close = giode.Pressable(func(p giode.PressState) giode.Element {
		bg := giode.Color("")
		if p.Hovered {
			bg = "rgba(127,127,127,0.25)"
		}
		return giode.Box(giode.Styles{Width: 32, Height: 32, BorderRadius: 8, Background: bg, Align: giode.AlignCenter, Justify: giode.JustifyCenter},
			giode.Text("✕", giode.Styles{Color: w.textColor(), FontSize: 14}))
	}).Label("Close").OnClick(func(giode.ClickEvent) {
		if !w.installing {
			w.quit()
		}
	})

	label := giode.Styles{Color: w.textColor(), Background: w.accent(), FontFamily: properties.FontFamily(st.FontFamily)}
	w.accept = giode.Input.Checkbox("I accept the license", label)
	w.startMenu = giode.Input.Checkbox("Add a shortcut to the Start menu", label)
	w.startMenu.SetChecked(w.choices.StartMenu)
	w.desktop = giode.Input.Checkbox("Add a shortcut to the desktop", label)
	w.desktop.SetChecked(w.choices.Desktop)
	w.launch = giode.Input.Checkbox("Launch "+i.Info.Name, label)
	w.launch.SetChecked(true)
	for _, o := range i.Info.Options {
		cb := giode.Input.Checkbox(o.Label, label)
		cb.SetChecked(w.choices.Options[o.ID])
		w.options = append(w.options, cb)
	}
	w.dir = giode.Input.Text("Folder", giode.Styles{Width: -1})
	w.dir.SetText(w.choices.Dir)
	w.license = giode.Scroll(func() giode.Element {
		return giode.Text(i.Info.License, giode.Styles{Color: w.textColor(), FontSize: 12, Width: -1})
	}, giode.Styles{Width: -1, Height: -1})
	return w
}

// resolvePages is the order, without pages there's nothing for.
func (w *wizard) resolvePages() []string {
	order := w.i.Info.Order
	if len(order) == 0 {
		order = []string{"welcome", "directory", "install", "finish"}
	}
	var out []string
	for _, p := range order {
		switch {
		case p == "license" && w.i.Info.License == "":
		case p == "options" && len(w.i.Info.Options) == 0:
		default:
			out = append(out, p)
		}
	}
	return out
}

func (w *wizard) page() string {
	if w.at < len(w.pages) {
		return w.pages[w.at]
	}
	return "finish"
}

// nextLabel is the primary button's label on this page.
func (w *wizard) nextLabel() string {
	switch {
	case w.page() == "finish" && w.i.Info.RunAfterInstall && w.launch.Checked():
		return "Launch"
	case w.page() == "finish":
		return "Finish"
	case w.page() == "install" && w.err != nil:
		return "Try again"
	case w.at+1 < len(w.pages) && w.pages[w.at+1] == "install":
		return "Install"
	}
	return "Next"
}

// forward moves on: past a page, into the installation, or out.
func (w *wizard) forward() {
	switch w.page() {
	case "license":
		if !w.accept.Checked() {
			return
		}
	case "install":
		if w.err != nil {
			w.start()
		}
		return
	case "finish":
		if w.i.Info.RunAfterInstall && w.launch.Checked() {
			w.i.Launch(w.choices.Dir)
		}
		w.quit()
		return
	}
	if w.at+1 >= len(w.pages) {
		w.quit()
		return
	}
	w.at++
	if w.page() == "install" {
		w.start()
	}
}

// start installs with the choices made, on a goroutine.
func (w *wizard) start() {
	w.choices.Dir = strings.TrimSpace(w.dir.Text())
	w.choices.StartMenu, w.choices.Desktop = w.startMenu.Checked(), w.desktop.Checked()
	for n, o := range w.i.Info.Options {
		w.choices.Options[o.ID] = w.options[n].Checked()
	}
	w.installing, w.err, w.progress = true, nil, 0
	c := w.choices
	w.background(func() {
		err := w.i.Install(c, func(p float64) { w.post(func() { w.progress = p }) })
		w.post(func() {
			w.installing, w.err = false, err
			if err == nil {
				w.installed, w.progress = true, 1
				if w.at+1 < len(w.pages) {
					w.at++
				}
			}
		})
	})
}

// button is a styled button whose label label gives.
func (w *wizard) button(bs ButtonStyle, primary bool, label func() string, click func()) *giode.PressableElement {
	return giode.Pressable(func(p giode.PressState) giode.Element {
		st := giode.Styles{
			Height: properties.Height(ifZero(bs.Height, 40)), Padding: giode.SymmetricInset(20, 0),
			Align: giode.AlignCenter, Justify: giode.JustifyCenter, BorderRadius: properties.BorderRadius(ifZero(bs.Radius, 8)),
			BorderWidth: properties.BorderWidth(bs.BorderWidth), BorderColor: giode.Color(bs.BorderColor),
		}
		switch {
		case len(bs.Gradient) >= 2:
			colors := make([]giode.Color, len(bs.Gradient))
			for n, c := range bs.Gradient {
				colors[n] = giode.Color(c)
			}
			st.BackgroundGradient = giode.Linear(90, colors...)
		case bs.Background != "":
			st.Background = giode.Color(bs.Background)
		case primary:
			st.Background = "theme.primary"
		default:
			st.Background = "rgba(127,127,127,0.15)"
		}
		if p.Hovered && !p.Disabled {
			if bs.HoverBackground != "" {
				st.Background, st.BackgroundGradient = giode.Color(bs.HoverBackground), nil
			} else {
				st.Opacity = 0.88
			}
		}
		if p.Disabled {
			st.Opacity = 0.45
		}
		color := giode.Color(bs.Color)
		if color == "" {
			color = w.textColor()
			if primary {
				color = "#ffffff"
			}
		}
		weight := giode.FontWeightNormal
		if bs.Bold {
			weight = giode.FontWeightBold
		}
		return giode.Box(st, giode.Text(label(), giode.Styles{Color: color, FontSize: 14, FontWeight: weight, FontFamily: properties.FontFamily(w.st.FontFamily)}))
	}).Label(label()).OnClick(func(giode.ClickEvent) { click() })
}

// accent colors the checkboxes and the progress bar.
func (w *wizard) accent() giode.Color { return giode.Color(ifEmpty(w.st.Accent, "theme.primary")) }

func (w *wizard) textColor() giode.Color { return giode.Color(ifEmpty(w.st.Text, "theme.text")) }
func (w *wizard) mutedColor() giode.Color {
	return giode.Color(ifEmpty(w.st.Muted, "theme.muted"))
}

// size is the window's size in dp.
func (w *wizard) size() image.Point {
	return image.Pt(ifZero(w.st.Width, 640), ifZero(w.st.Height, 420))
}

func (w *wizard) radius() int {
	switch {
	case w.st.Radius < 0:
		return 0
	case w.st.Radius == 0:
		return 12
	}
	return w.st.Radius
}

// view is the window: the background, a header with the logo and the
// close button, the page, and the buttons.
func (w *wizard) view() giode.Element {
	st := w.st
	root := giode.Styles{
		Width: -1, Height: -1, FlexDirection: giode.FlexDirectionColumn, Gap: 16,
		Padding: giode.UniformInset(24), BorderRadius: properties.BorderRadius(w.radius()),
		Background: giode.Color(ifEmpty(st.Background, "theme.background")),
	}
	if len(st.BackgroundGradient) >= 2 {
		colors := make([]giode.Color, len(st.BackgroundGradient))
		for n, c := range st.BackgroundGradient {
			colors[n] = giode.Color(c)
		}
		root.BackgroundGradient = giode.Linear(180, colors...)
	}
	if img := w.i.Image(st.BackgroundImage); img != nil {
		root.BackgroundImage = img
		root.BackgroundFit = giode.FitCover
	}
	panel := giode.Styles{Width: -1, FlexGrow: 1, FlexDirection: giode.FlexDirectionColumn, Gap: 10}
	if st.Panel != "" {
		panel.Background = giode.Color(st.Panel)
		panel.BorderRadius = properties.BorderRadius(ifZero(st.PanelRadius, 10))
		panel.Padding = giode.UniformInset(20)
	}
	return giode.Box(root,
		w.header(),
		giode.Box(panel, w.pageContent()...),
		w.footer(),
	)
}

func (w *wizard) header() giode.Element {
	var left []giode.Element
	if w.logo != nil {
		left = append(left, w.logo)
	} else {
		left = append(left, giode.Text(w.i.Info.Name, giode.Styles{Color: w.textColor(), FontSize: 15, FontWeight: giode.FontWeightBold, FontFamily: properties.FontFamily(w.st.FontFamily)}))
	}
	row := append(left, giode.Box(giode.Styles{FlexGrow: 1}), w.close)
	return giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 12, Wrap: giode.WrapNoWrap}, row...)
}

func (w *wizard) title(s string) giode.Element {
	return giode.Text(s, giode.Styles{Color: w.textColor(), FontSize: 24, FontWeight: giode.FontWeightBold, FontFamily: properties.FontFamily(w.st.FontFamily)})
}

func (w *wizard) text(s string) giode.Element {
	return giode.Text(s, giode.Styles{Color: w.mutedColor(), FontSize: 14, Width: -1, FontFamily: properties.FontFamily(w.st.FontFamily)})
}

// pageContent is the current page.
func (w *wizard) pageContent() []giode.Element {
	info := w.i.Info
	switch p := w.page(); p {
	case "welcome":
		text := info.WelcomeText
		if text == "" {
			text = fmt.Sprintf("This installs %s %s on your computer.", info.Name, info.Version)
			if info.Publisher != "" {
				text += "\nFrom " + info.Publisher + "."
			}
		}
		return []giode.Element{w.title(ifEmpty(info.WelcomeTitle, "Install "+info.Name)), w.text(text)}
	case "license":
		return []giode.Element{w.title("License"),
			giode.Box(giode.Styles{Width: -1, FlexGrow: 1, Background: "rgba(127,127,127,0.08)", BorderRadius: 8, Padding: giode.UniformInset(10)}, w.license),
			w.accept}
	case "shortcuts":
		return []giode.Element{w.title("Shortcuts"), w.text("Where would you like to find " + info.Name + "?"), w.startMenu, w.desktop}
	case "directory":
		size := ""
		if info.SizeKB > 0 {
			size = fmt.Sprintf(" It needs %.1f MB.", float64(info.SizeKB)/1024)
		}
		return []giode.Element{w.title("Where should " + info.Name + " go?"),
			w.text("Install it in this folder, or choose another." + size),
			giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
				giode.Box(giode.Styles{FlexGrow: 1}, w.dir), w.browse)}
	case "options":
		out := []giode.Element{w.title("Options")}
		for _, cb := range w.options {
			out = append(out, cb)
		}
		return out
	case "install":
		if w.err != nil {
			return []giode.Element{w.title("The installation failed"), w.text(w.err.Error())}
		}
		return []giode.Element{w.title("Installing " + info.Name + "…"),
			giode.Progress(float32(w.progress), giode.Styles{Width: -1, Height: 8, BorderRadius: 4, Color: w.accent(), Background: "rgba(127,127,127,0.25)"}),
			w.text(fmt.Sprintf("%d%%", int(w.progress*100+0.5)))}
	case "finish":
		out := []giode.Element{w.title(ifEmpty(info.FinishTitle, info.Name+" is installed")),
			w.text(ifEmpty(info.FinishText, "You'll find it in the Start menu."))}
		if info.RunAfterInstall {
			out = append(out, w.launch)
		}
		return out
	default:
		for _, cp := range info.Pages {
			if cp.ID != p {
				continue
			}
			out := []giode.Element{w.title(cp.Title)}
			if cp.Subtitle != "" {
				out = append(out, giode.Text(cp.Subtitle, giode.Styles{Color: w.textColor(), FontSize: 15}))
			}
			if img, ok := w.pageImages[cp.ID]; ok {
				out = append(out, img)
			}
			return append(out, w.text(cp.Text))
		}
	}
	return nil
}

// footer is the buttons: Back and Cancel, and the primary one.
func (w *wizard) footer() giode.Element {
	page := w.page()
	var left []giode.Element
	if w.at > 0 && page != "install" && page != "finish" {
		left = append(left, w.back)
	}
	right := []giode.Element{}
	if page != "install" && page != "finish" {
		right = append(right, w.cancel)
	}
	w.next.Label(w.nextLabel()).Disabled(w.installing || page == "license" && !w.accept.Checked())
	if !w.installing && !(page == "install" && w.err == nil) {
		right = append(right, w.next)
	}
	row := append(left, giode.Box(giode.Styles{FlexGrow: 1}))
	return giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, append(row, right...)...)
}

func ifEmpty(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func ifZero(v, def int) int {
	if v == 0 {
		return def
	}
	return v
}
