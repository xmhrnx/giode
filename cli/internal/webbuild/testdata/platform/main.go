// Exercise the public Go APIs without browser imports.
package main

import (
	"github.com/xmhrnx/giode/v2/system/battery"
	"github.com/xmhrnx/giode/v2/system/contacts"
	"github.com/xmhrnx/giode/v2/system/location"

	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/xmhrnx/giode/v2/system/storage"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/native"
	"github.com/xmhrnx/giode/v2/services/auth"
	"github.com/xmhrnx/giode/v2/services/passkey"
	"github.com/xmhrnx/giode/v2/services/push"
	"github.com/xmhrnx/giode/v2/services/rtc"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/giode/v2/system/power"
	"github.com/xmhrnx/giode/v2/system/share"
	"github.com/xmhrnx/giode/v2/ui/components/webview"
)

func main() {
	status := giode.NewState("starting")
	var pathsToDrag []string
	a := giode.New(giode.Config{
		Title: "Platform",
		OnReady: func() {
			if status.Get() == "starting" {
				status.Set("waiting")
			}
		},
		OnShareReceived: func(c giode.SharedContent) {
			if len(c.Files) != 1 {
				status.Set("failed incoming files")
				return
			}
			defer c.Files[0].Close()
			b, err := io.ReadAll(c.Files[0])
			status.Set(fmt.Sprintf("received %s %s %s %v", c.Subject, c.Text, b, err))
		},
		OnFileDrop: func(paths []string) {
			pathsToDrag = paths
			b, err := os.ReadFile(paths[0])
			status.Set(fmt.Sprintf("drop %s %v", b, err))
		}})
	var controller webview.Controller
	preview := webview.New().Controller(&controller).HTML("<p>preview</p>")
	draggable := giode.Draggable("data", func(giode.DragState) giode.Element { return giode.Text("drag") }).Export(func() giode.DragExportData {
		return giode.DragExportData{Text: "exported", Files: pathsToDrag}
	})
	target := giode.DropTarget(func(giode.DropState) giode.Element { return giode.Text("drop here") }).
		Accept(giode.DragAccept[giode.DroppedFiles]()).OnDrop(func(e giode.DropEvent) {
		b, err := os.ReadFile(e.Payload.(giode.DroppedFiles).Paths[0])
		status.Set(fmt.Sprintf("target %s %v", b, err))
	})
	toggle := native.Checkbox("Remember").OnChange(func(value bool) { status.Set(fmt.Sprintf("checked %t", value)) })
	input := native.TextInput("Name").OnChange(func(s string) { status.Set("typed " + s) })
	test := giode.Button("Test").OnClick(func() {
		if err := controller.Reload(); err != nil {
			status.Set("failed " + err.Error())
			return
		}
		if err := controller.Evaluate("document.title", func(string, error) {}); !errors.Is(err, giode.ErrNotSupported) {
			status.Set(fmt.Sprintf("failed sandbox: %v", err))
			return
		}
		if err := check(a); err != nil {
			status.Set("failed " + err.Error())
			return
		}
		a.SetClipboard("copied")
		a.ReadClipboard(func(s string) { status.Set("clipboard " + s) })
	})
	if err := a.Run(func() giode.Element {
		return giode.Stack(giode.Styles{}, input, toggle, test, draggable, target, preview, giode.Text(status.Get()))
	}); err != nil {
		panic(err)
	}
}

func check(a *giode.App) error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if p, err := location.Current(ctx); err != nil || p.Latitude != 51 {
		return fmt.Errorf("location %v %v", p, err)
	}
	if s, err := battery.Current(ctx); err != nil || s.Level != 0.65 || !s.Charging {
		return fmt.Errorf("battery %v %v", s, err)
	}
	if people, err := contacts.Pick(ctx, a); err != nil || len(people) != 1 || people[0].Name != "Demo" {
		return fmt.Errorf("contacts %v %v", people, err)
	}
	db, err := storage.Open(ctx, "webcheck")
	if err != nil {
		return err
	}
	if err = db.Put(ctx, "key", []byte("value")); err != nil {
		return err
	}
	db.Close()
	db, err = storage.Open(ctx, "webcheck")
	if err != nil {
		return err
	}
	defer db.Close()
	if v, err := db.Get(ctx, "key"); err != nil || string(v) != "value" {
		return fmt.Errorf("IndexedDB reopen: %q %v", v, err)
	}
	if err = db.Delete(ctx, "key"); err != nil {
		return err
	}
	picked, err := files.Pick(ctx, a, files.PickOptions{})
	if err != nil || len(picked) != 1 {
		return fmt.Errorf("pick %v", err)
	}
	b, err := io.ReadAll(picked[0])
	picked[0].Close()
	if err != nil || string(b) != "selected" || picked[0].Size != 8 {
		return fmt.Errorf("picked %s %v", b, err)
	}
	if _, err = files.Open(ctx, a); !errors.Is(err, giode.ErrCanceled) {
		return fmt.Errorf("cancel %v", err)
	}
	timeout, stop := context.WithTimeout(ctx, 40*time.Millisecond)
	defer stop()
	if _, err = files.Open(timeout, a); !errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("timeout %v", err)
	}
	folder, err := files.PickFolder(ctx, a, files.FolderOptions{})
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder)
	if content, err := os.ReadFile(folder + "/sub/file.txt"); err != nil || string(content) != "nested" {
		return fmt.Errorf("folder %s %v", content, err)
	}
	dir, err := os.MkdirTemp("", "test")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := dir + "/sample.txt"
	if err = os.WriteFile(path, []byte("hello"), 0600); err != nil {
		return err
	}
	if names, err := os.ReadDir(dir); err != nil || len(names) != 1 {
		return fmt.Errorf("readdir %v %v", names, err)
	}
	if err = share.Share(ctx, a, share.File{Path: path}); err != nil {
		return fmt.Errorf("share %w", err)
	}
	w, err := files.Save(ctx, a, "save.txt")
	if err != nil {
		return err
	}
	if _, err = io.WriteString(w, "saved"); err != nil {
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	if err = notification.SetBadge(4); err != nil {
		return err
	}
	if err = power.KeepScreenOn(a, true); err != nil {
		return err
	}
	if err = power.KeepScreenOn(a, false); err != nil {
		return err
	}
	if err = notification.Notify(a, "test", "notice"); err != nil {
		return err
	}
	if err = identity(ctx, a); err != nil {
		return err
	}
	if err = subscription(ctx); err != nil {
		return err
	}
	return loopback(ctx, a)
}

var relay string

func loopback(ctx context.Context, a *giode.App) error {
	got := make(chan string, 1)
	servers := []rtc.ICEServer{{URLs: []string{relay}, Username: "test", Credential: "local"}}
	left, err := rtc.New(ctx, a, rtc.Config{ICEServers: servers, RelayOnly: true})
	if err != nil {
		return err
	}
	defer left.Close()
	right, err := rtc.New(ctx, a, rtc.Config{ICEServers: servers, RelayOnly: true, OnDataChannel: func(d *rtc.DataChannel) {
		d.OnMessage(func(data []byte, text bool) { got <- fmt.Sprintf("%s:%t:%s", d.Label(), text, data) })
	}})
	if err != nil {
		return err
	}
	defer right.Close()
	d, err := left.OpenDataChannel("messages", true)
	if err != nil {
		return err
	}
	d.OnOpen(func() {
		if err := d.SendText("hello"); err != nil {
			got <- err.Error()
		}
	})
	offer, err := left.Offer(ctx)
	if err != nil {
		return err
	}
	answer, err := right.Answer(ctx, offer)
	if err != nil {
		return err
	}
	if err = left.Accept(answer); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return fmt.Errorf("%w %s %s", ctx.Err(), left.State(), right.State())
	case msg := <-got:
		if msg != "messages:true:hello" {
			return fmt.Errorf("rtc %s", msg)
		}
	}
	return nil
}

func identity(ctx context.Context, a *giode.App) error {
	cred, err := passkey.SignIn(ctx, a, []byte(`{"publicKey":{"challenge":"AQID","rpId":"example.test"}}`))
	if err != nil || string(cred) != `{"id":"confirmed"}` {
		return fmt.Errorf("passkey %s %v", cred, err)
	}
	session := a.Auth(auth.Provider{ClientID: "test", AuthURL: "https://example.test/auth", TokenURL: "/token"})
	tok, err := session.SignIn(ctx)
	if err != nil || tok.AccessToken != "sample" || !session.SignedIn() {
		return fmt.Errorf("sign-in %v", err)
	}
	return nil
}

func subscription(ctx context.Context) error {
	ep, err := push.Token(ctx)
	if err != nil || ep != "https://example.test/subscription" {
		return fmt.Errorf("push %v", err)
	}
	keys, err := push.Keys()
	if err != nil || keys.Auth != "auth" || keys.P256dh != "key" {
		return fmt.Errorf("keys %v %v", keys, err)
	}
	return push.Unregister()
}
