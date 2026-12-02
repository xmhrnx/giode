// Package setup is the Windows setup program of a Giode app, as a
// Giode app itself: a window styled as the app likes - its background,
// logo, colors and buttons - that installs the app. The giode CLI
// builds it (giode build windows-installer with [windows.installer.ui]
// in giode.toml): a small program embedding the app's NSIS setup,
// which does the installing silently - files, shortcuts, file types,
// the uninstaller - and this package's window in front of it.
//
// The window is DefaultUI, styled from giode.toml. For one of your own,
// write a package with
//
//	func Run(i *setup.Installer) error
//
// laying out a Giode app with whatever pages and look you want, calling
// i.Install with the user's Choices and showing its progress, and set
// windows.installer.ui_package to it.
//
// Install runs the setup only on Windows. Elsewhere it pretends - it
// reports progress for a couple of seconds and succeeds - so the window
// can be designed with giode installer-preview on any computer.
package setup

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	_ "image/jpeg"
	_ "image/png"
)

// Info describes the app to install and the setup's window: what
// giode.toml says, which the giode CLI writes as setup.json beside the
// setup it embeds.
type Info struct {
	// Name, ID, Version, Publisher and Website are the app's.
	Name, ID, Version, Publisher, Website string
	// Exe is the app's program's file name, which Launch starts.
	Exe string
	// PerMachine installs for every user into Program Files, asking for
	// administrator rights; otherwise for the current user.
	PerMachine bool
	// SizeKB is the installed size, which progress is measured against.
	SizeKB int64
	// License is the license text to accept, if any.
	License string
	// StartMenu and Desktop are the shortcuts made by default;
	// ChooseShortcuts lets the user choose them.
	StartMenu, Desktop, ChooseShortcuts bool
	// RunAfterInstall offers to start the app when it's installed.
	RunAfterInstall bool
	// Options are checkboxes whose states the app reads from
	// installer-options.json after install.
	Options []Option
	// Pages are the app's own pages; Order the pages' order: "welcome",
	// "license", "shortcuts", "directory", "options", "install",
	// "finish" and the pages' ids.
	Pages []Page
	Order []string
	// WelcomeTitle, WelcomeText, FinishTitle and FinishText replace the
	// welcome and finish pages' texts.
	WelcomeTitle, WelcomeText, FinishTitle, FinishText string
	// Style is how the window looks.
	Style Style
}

// Option is a checkbox on the options page.
type Option struct {
	ID, Label string
	Default   bool
}

// Page is a page of the app's own: a title, a subtitle, text and an
// optional picture (a file in the setup's payload).
type Page struct {
	ID, Title, Subtitle, Text, Image string
}

// Style is how DefaultUI's window looks. Colors are any Giode color:
// "#7c3aed", "rgba(0,0,0,.4)", theme tokens. Pictures are files in the
// setup's payload, which the CLI copies from the project.
type Style struct {
	// Width and Height are the window's size in dp: 640x420 when 0.
	Width, Height int
	// Background fills the window, or BackgroundGradient's colors from
	// top to bottom when it has two or more, and BackgroundImage covers
	// it (cropped to fill).
	Background         string
	BackgroundGradient []string
	BackgroundImage    string
	// Logo shows above the page's title; LogoHeight its height in dp
	// (48 when 0).
	Logo       string
	LogoHeight int
	// Text, Muted and Accent color the titles and text, the secondary
	// text, and the checkboxes, progress bar and links.
	Text, Muted, Accent string
	// Panel is the box the page's content sits on ("" for none), with
	// PanelRadius corners.
	Panel       string
	PanelRadius int
	// FontFamily is the text's font, one registered with the app (Giode
	// bundles Go's fonts).
	FontFamily string
	// Radius rounds the window's corners, in dp (12 when 0; -1 for
	// square ones).
	Radius int
	// Button is the primary button (Next, Install, Finish) and
	// SecondaryButton the others (Back, Cancel, Browse).
	Button, SecondaryButton ButtonStyle
	// Dark uses Giode's dark theme for the controls.
	Dark bool
}

// ButtonStyle is how a button looks.
type ButtonStyle struct {
	// Background and Color are its fill and label; HoverBackground its
	// fill under the pointer; BorderColor and BorderWidth its outline;
	// Radius its corners in dp; Height its height in dp (40 when 0);
	// Gradient two or more colors across it instead of Background.
	Background, Color, HoverBackground, BorderColor string
	BorderWidth, Radius, Height                     int
	Gradient                                        []string
	// Bold sets its label in bold.
	Bold bool
}

// Choices are what the user chose: where to install, the shortcuts and
// the options' states, by id.
type Choices struct {
	Dir                string
	StartMenu, Desktop bool
	Options            map[string]bool
}

// Installer installs the app from the setup's payload.
type Installer struct {
	Info    Info
	payload fs.FS
	// install runs the setup; replaced in tests.
	install func(dir string, c Choices, progress func(float64)) error
}

// Open reads the setup's payload: setup.json, the app's NSIS setup
// (setup.exe) and the pictures setup.json names.
func Open(payload fs.FS) (*Installer, error) {
	b, err := fs.ReadFile(payload, "setup.json")
	if err != nil {
		return nil, fmt.Errorf("setup: %w", err)
	}
	i := &Installer{payload: payload}
	if err := json.Unmarshal(b, &i.Info); err != nil {
		return nil, fmt.Errorf("setup: setup.json: %w", err)
	}
	i.install = i.runSetup
	return i, nil
}

// Main opens the payload and runs ui with it - DefaultUI, or an app's
// own - exiting with a message when it fails. The giode CLI's setup
// program calls it:
//
//	//go:embed payload
//	var payload embed.FS
//
//	func main() { setup.Main(payload, setup.DefaultUI) }
func Main(payload fs.FS, ui func(i *Installer) error) {
	if sub, err := fs.Sub(payload, "payload"); err == nil {
		if _, err := fs.Stat(sub, "setup.json"); err == nil {
			payload = sub
		}
	}
	i, err := Open(payload)
	if err == nil {
		err = ui(i)
	}
	if err != nil {
		fail(err)
	}
}

// Image decodes a picture from the payload; nil when name is empty or
// it can't be read.
func (i *Installer) Image(name string) image.Image {
	if name == "" {
		return nil
	}
	f, err := i.payload.Open(path.Clean(name))
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

// DefaultDir is where the app installs unless the user chooses: under
// Program Files for every user, else the user's
// %LOCALAPPDATA%\Programs, in a folder named after the app.
func (i *Installer) DefaultDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if i.Info.PerMachine {
		base = os.Getenv("ProgramFiles")
	}
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "Programs")
	} else if !i.Info.PerMachine {
		base = filepath.Join(base, "Programs")
	}
	return filepath.Join(base, safeName(i.Info.Name))
}

// DefaultChoices are the choices before the user changes any.
func (i *Installer) DefaultChoices() Choices {
	c := Choices{Dir: i.DefaultDir(), StartMenu: i.Info.StartMenu, Desktop: i.Info.Desktop, Options: map[string]bool{}}
	for _, o := range i.Info.Options {
		c.Options[o.ID] = o.Default
	}
	return c
}

// ErrNoDir is returned by Install for an empty install folder.
var ErrNoDir = errors.New("setup: choose a folder to install into")

// Install installs the app as c says, calling progress (from another
// goroutine) with the share done, from 0 to 1. It blocks until the
// setup ends: call it from a goroutine. Installing for every user asks
// for administrator rights first.
func (i *Installer) Install(c Choices, progress func(done float64)) error {
	if strings.TrimSpace(c.Dir) == "" {
		return ErrNoDir
	}
	if progress == nil {
		progress = func(float64) {}
	}
	return i.install(c.Dir, c, progress)
}

// args are the setup's command line for c: silent, the shortcuts and
// options, and the folder, which NSIS takes last and unquoted.
func (i *Installer) args(c Choices) []string {
	b := func(v bool) string {
		if v {
			return "1"
		}
		return "0"
	}
	args := []string{"/S", "/STARTMENU=" + b(c.StartMenu), "/DESKTOP=" + b(c.Desktop)}
	for n, o := range i.Info.Options {
		v, ok := c.Options[o.ID]
		if !ok {
			v = o.Default
		}
		args = append(args, fmt.Sprintf("/CHOICE%d=%s", n, b(v)))
	}
	return append(args, "/D="+c.Dir)
}

// safeName makes name usable as a folder name.
func safeName(name string) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 32 {
			return '-'
		}
		return r
	}, name)
	if name = strings.Trim(name, " ."); name == "" {
		return "App"
	}
	return name
}

// simulate pretends to install, for previews off Windows.
func simulate(progress func(float64)) error {
	for n := 1; n <= 40; n++ {
		sleep(50)
		progress(float64(n) / 40)
	}
	return nil
}

// onWindows is whether the setup really installs.
var onWindows = runtime.GOOS == "windows"

// ErrDeclined is returned by Install when the user refuses the
// administrator prompt of a setup for every user.
var ErrDeclined = errors.New("setup: administrator rights were declined")
