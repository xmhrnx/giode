package main

import (
	"fmt"
	"image"

	"github.com/xmhrnx/giode/v2"
)

// framePage styles the window's native frame with giode.NativeFrame:
// light or dark, the title bar's color, a backdrop material and the
// corners, applied as each button cycles its setting. Windows 11 shows
// all of them, macOS the appearance, title bar color and backdrop, and
// Linux (X11) the appearance; elsewhere the frame stays as it is.
type framePage struct {
	app   *giode.App
	frame giode.NativeFrame
	bar   int

	appearance, titleBar, backdrop, corners, portal *giode.ButtonElement
}

var (
	frameAppearances = []giode.FrameAppearance{giode.FrameAppearanceTheme, giode.FrameAppearanceSystem, giode.FrameAppearanceLight, giode.FrameAppearanceDark}
	appearanceNames  = map[giode.FrameAppearance]string{
		giode.FrameAppearanceSystem: "system", giode.FrameAppearanceLight: "light",
		giode.FrameAppearanceDark: "dark", giode.FrameAppearanceTheme: "app theme",
	}
	frameBars     = []giode.Color{"#0f172a", "theme.primary", "#7c3aed", ""}
	frameBackdrop = []giode.FrameBackdrop{giode.FrameBackdropNone, giode.FrameBackdropMica, giode.FrameBackdropAcrylic, giode.FrameBackdropTabbed}
	backdropNames = []string{"none", "Mica", "Acrylic", "tabbed"}
	frameCorners  = []giode.FrameCorners{giode.FrameCornersDefault, giode.FrameCornersRound, giode.FrameCornersRoundSmall, giode.FrameCornersSquare}
	cornerNames   = []string{"default", "round", "small", "square"}
)

// initialFrame is the showcase's frame at startup: dark with the app's
// theme, its title bar the gallery's color.
var initialFrame = giode.NativeFrame{Appearance: giode.FrameAppearanceTheme, TitleBar: frameBars[0]}

func NewFramePage(app *giode.App) *framePage {
	p := &framePage{app: app, frame: app.NativeFrame()}
	btn := giode.Styles{Background: "theme.primary", Color: "white", BorderRadius: 8, Width: -1}
	cycle := func(i, n int) int { return (i + 1) % n }
	index := func(n int, eq func(i int) bool) int {
		for i := range n {
			if eq(i) {
				return i
			}
		}
		return 0
	}
	p.appearance = giode.Button("", btn).OnClick(func() {
		i := index(len(frameAppearances), func(i int) bool { return frameAppearances[i] == p.frame.Appearance })
		p.frame.Appearance = frameAppearances[cycle(i, len(frameAppearances))]
		p.apply()
	})
	p.titleBar = giode.Button("", btn).OnClick(func() {
		p.bar = cycle(p.bar, len(frameBars))
		p.frame.TitleBar = frameBars[p.bar]
		p.apply()
	})
	p.backdrop = giode.Button("", btn).OnClick(func() {
		p.frame.Backdrop = frameBackdrop[cycle(int(p.frame.Backdrop), len(frameBackdrop))]
		p.apply()
	})
	p.corners = giode.Button("", btn).OnClick(func() {
		p.frame.Corners = frameCorners[cycle(int(p.frame.Corners), len(frameCorners))]
		p.apply()
	})
	p.portal = giode.Button("Open a styled portal", giode.Styles{Background: "theme.surface", Color: "theme.text", BorderRadius: 8, BorderWidth: 1, BorderColor: "theme.border", Width: -1}).
		OnClick(func() {
			// A window of its own frame: dark, Acrylic, square corners.
			app.OpenPortal(giode.PortalOptions{
				Title: "Inspector",
				Size:  image.Pt(320, 220),
				Frame: giode.PortalFrameOS,
				NativeFrame: &giode.NativeFrame{
					Appearance: giode.FrameAppearanceDark,
					Backdrop:   giode.FrameBackdropAcrylic,
					Corners:    giode.FrameCornersSquare,
				},
				Background: "",
			}, func() giode.Element {
				return giode.Stack(giode.Styles{Width: -1, Height: -1, Align: giode.AlignCenter, Justify: giode.JustifyCenter, Background: "#0f172a66"},
					giode.Text("A portal window with a frame of its own", giode.Styles{Color: "white", FontSize: 14}))
			})
		})
	return p
}

// apply hands the frame to the window.
func (p *framePage) apply() { p.app.SetNativeFrame(p.frame) }

// Background is the gallery's background: translucent while a backdrop
// shows through it.
func (p *framePage) Background() giode.Color {
	if p.frame.Backdrop != giode.FrameBackdropNone {
		return "#0f172a99"
	}
	return "#0f172a"
}

func (p *framePage) View() giode.Element {
	bar := string(p.frame.TitleBar)
	if bar == "" {
		bar = "system"
	}
	return giode.Stack(
		giode.Styles{
			Padding: giode.SymmetricInset(10, 10), Background: "theme.surface",
			BorderWidth: 1, BorderColor: "theme.border", BorderRadius: 5, Gap: 8, Width: 220,
		},
		giode.Text("Window frame", giode.Styles{Color: "theme.text", FontSize: 20}),
		giode.Text("The OS frame, styled through NativeFrame. Windows 11 shows all of it; macOS the appearance, title bar and backdrop.", giode.Styles{
			Color: "theme.secondary", FontSize: 12,
		}),
		p.appearance.Label("Appearance: "+appearanceNames[p.frame.Appearance]),
		p.titleBar.Label("Title bar: "+bar),
		p.backdrop.Label("Backdrop: "+backdropNames[p.frame.Backdrop]),
		p.corners.Label(fmt.Sprint("Corners: ", cornerNames[p.frame.Corners])),
		p.portal,
	)
}
