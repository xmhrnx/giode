package shell

import (
	"fmt"
	"net/url"
	"strings"
)

// allowedSchemes are the URL schemes CheckURL lets through. Links in
// content the app doesn't control (a model's reply, a web page) must
// not reach file:, javascript: or an arbitrary app's handler.
var allowedSchemes = map[string]bool{"http": true, "https": true, "mailto": true, "tel": true, "sms": true}

// CheckURL parses rawURL and returns it if it's an http, https, mailto,
// tel or sms link, the ones apps open for links from untrusted content.
func CheckURL(rawURL string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", fmt.Errorf("giode: invalid URL %q: %w", rawURL, err)
	}
	if !allowedSchemes[strings.ToLower(u.Scheme)] {
		return "", fmt.Errorf("giode: won't open %q: only http, https, mailto, tel and sms links are opened", rawURL)
	}
	return u.String(), nil
}
