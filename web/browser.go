package web

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// ErrUnavailable means there is no browser, for example during prerendering.
var ErrUnavailable = errors.New("web: browser unavailable")

// Storage represents a browser storage area scoped to the current origin.
type Storage struct{ name string }

var (
	LocalStorage   = Storage{"localStorage"}
	SessionStorage = Storage{"sessionStorage"}
)

// Get distinguishes an absent item from an empty value. Storage permissions
// and quota failures are returned as errors.
func (s Storage) Get(key string) (string, bool, error) { return browser(s.name, "getItem", key) }
func (s Storage) Set(key, value string) error          { return call(s.name, "setItem", key, value) }
func (s Storage) Remove(key string) error              { return call(s.name, "removeItem", key) }
func (s Storage) Clear() error                         { return call(s.name, "clear") }

func call(object, method string, args ...any) error {
	_, _, err := browser(object, method, args...)
	return err
}
func read(object, property string) string {
	v, _, _ := browser(object, "", property)
	return v
}

// Available is false during the build and in native apps.
func Available() bool             { return available() }
func Title() string               { return read("document", "title") }
func SetTitle(title string) error { return call("document", "=", "title", title) }
func URL() string                 { return read("location", "href") }
func Path() string                { return read("location", "pathname") }
func Hash() string                { return read("location", "hash") }
func Query() url.Values {
	values, _ := url.ParseQuery(strings.TrimPrefix(read("location", "search"), "?"))
	return values
}
func Language() string { return read("navigator", "language") }
func Online() bool     { return read("navigator", "onLine") == "true" }
func Back() error      { return call("history", "back") }
func Forward() error   { return call("history", "forward") }
func Reload() error    { return call("location", "reload") }

func navigate(method, href string) error {
	u, err := url.Parse(strings.TrimSpace(href))
	if err != nil || u.Scheme != "" && u.Scheme != "https" && u.Scheme != "http" {
		return fmt.Errorf("web: invalid navigation URL")
	}
	if method == "pushState" || method == "replaceState" {
		return call("history", method, nil, "", href)
	}
	return call("location", method, href)
}

func Navigate(href string) error     { return navigate("assign", href) }
func Replace(href string) error      { return navigate("replace", href) }
func PushState(href string) error    { return navigate("pushState", href) }
func ReplaceState(href string) error { return navigate("replaceState", href) }

// Cookie reads a script-visible cookie written with SetCookie.
func Cookie(name string) (string, bool) {
	for part := range strings.SplitSeq(read("document", "cookie"), ";") {
		k, v, found := strings.Cut(strings.TrimSpace(part), "=")
		if found && k == name {
			decoded, err := url.PathUnescape(v)
			return decoded, err == nil
		}
	}
	return "", false
}

// SetCookie encodes the value before assigning document.cookie. Browser
// policy can silently reject cookies. HttpOnly must be set by the server.
func SetCookie(c http.Cookie) error {
	if c.HttpOnly {
		return errors.New("web: HttpOnly requires a server response")
	}
	c.Value = url.PathEscape(c.Value)
	if err := c.Valid(); err != nil {
		return err
	}
	return call("document", "=", "cookie", c.String())
}

func DeleteCookie(name, path string) error {
	return SetCookie(http.Cookie{Name: name, Path: path, MaxAge: -1})
}
