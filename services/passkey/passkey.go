// Package passkey creates passkeys and signs in with them through the
// platform's passkey sheet: iCloud Keychain on iOS and macOS, Google
// Password Manager or another provider on Android 14 and later, Windows
// Hello or a security key on Windows. The server's side is WebAuthn; see
// docs/auth.md.
package passkey

import (
	"context"

	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/internal/apphost"
	"github.com/xmhrnx/giode/v2/internal/platform/signin"
	"github.com/xmhrnx/giode/v2/internal/webauthn"
)

// Create registers a passkey for the signed-in user with the
// platform's passkey sheet: iCloud Keychain on iOS and macOS, Google
// Password Manager or another provider on Android 14 and later, Windows
// Hello or a security key on Windows.
//
// options is the JSON of the server's registration options
// (PublicKeyCredentialCreationOptionsJSON, as SimpleWebAuthn's
// generateRegistrationOptions or go-webauthn's BeginRegistration return;
// a {"publicKey": ...} wrapper is fine). The result is the
// RegistrationResponseJSON to send back for verification.
//
// It ends with auth.ErrCanceled when the user closes the sheet, and
// auth.ErrUnsupported where the platform has no passkeys (Linux, the
// web, Android before 14). The app must be associated with the relying
// party's domain; see docs/auth.md. Call it off the UI goroutine.
func Create(ctx context.Context, a *app.App, options []byte) ([]byte, error) {
	c, raw, err := webauthn.ParseCreation(options)
	if err != nil {
		return nil, err
	}
	return signin.PasskeyCreate(ctx, apphost.Of(a), c, raw)
}

// SignIn signs in with a passkey: the platform shows the
// user's passkeys for the site (or those the server allows) and signs
// the server's challenge with the one picked.
//
// options is the JSON of the server's authentication options
// (PublicKeyCredentialRequestOptionsJSON); the result is the
// AuthenticationResponseJSON to send back. It ends with
// auth.ErrNoPasskey when there's no passkey to use, besides the errors
// Create can end with.
func SignIn(ctx context.Context, a *app.App, options []byte) ([]byte, error) {
	r, raw, err := webauthn.ParseRequest(options)
	if err != nil {
		return nil, err
	}
	return signin.PasskeyGet(ctx, apphost.Of(a), r, raw)
}
