package tts

import (
	"context"

	"github.com/xmhrnx/giode/v2/internal/browser"
)

func Voices(ctx context.Context) ([]Voice, error) {
	v, err := browser.Await(ctx, "voices")
	if err != nil {
		return nil, err
	}
	out := make([]Voice, v.Length())
	for i := range out {
		out[i] = Voice{v.Index(i).Get("name").String(), v.Index(i).Get("lang").String()}
	}
	return out, nil
}
func Speak(ctx context.Context, text, voice string) error {
	_, err := browser.Await(ctx, "speak", text, voice)
	return err
}
