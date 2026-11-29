package giode

import (
	"context"

	"github.com/xmhrnx/giode/internal/optin"
	"github.com/xmhrnx/giode/internal/platform"
	"github.com/xmhrnx/giode/internal/platform/speech"
)

// Transcript is one result of Dictate: the text recognized so far,
// replaced by each later result, until the Final one.
type Transcript struct {
	Text  string
	Final bool
	Err   error
}

// Dictate listens through the microphone and transcribes speech, for a
// microphone button in a composer. Results arrive on the channel as the
// user speaks - each holds the whole transcript so far - and the
// channel closes after the Final one, which comes when the user stops
// speaking. Cancelling ctx stops listening early; a final result still
// follows.
//
// It needs the github.com/xmhrnx/giode/media/dictate package imported (see
// it): the speech recognizer and microphone code live there, so apps
// that don't dictate don't carry them, nor face App Store questions
// about them. Without it Dictate returns an error wrapping
// ErrNotSupported.
//
// It uses the platform's speech recognizer, asking for permission the
// first time: Android's SpeechRecognizer, and SFSpeechRecognizer on iOS
// (the app's Info.plist needs NSMicrophoneUsageDescription and
// NSSpeechRecognitionUsageDescription, ios.usage.microphone and
// ios.usage.speech in giode.toml, or it returns an error wrapping
// ErrNotSupported; see docs/platform.md). Elsewhere it returns
// ErrNotSupported. lang is a BCP 47 tag ("en-US"), or "" for the
// device's language.
func (a *App) Dictate(ctx context.Context, lang string) (<-chan Transcript, error) {
	if !optin.DictateLinked {
		return nil, errDictateNotLinked
	}
	in, err := speech.Listen(ctx, a.host(), lang)
	if err != nil {
		return nil, err
	}
	out := make(chan Transcript, 16)
	go func() {
		defer close(out)
		for r := range in {
			out <- Transcript{Text: r.Text, Final: r.Final, Err: r.Err}
		}
	}()
	return out, nil
}

var errDictateNotLinked = platform.NotLinked("dictate")
