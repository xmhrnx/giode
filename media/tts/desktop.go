//go:build !js

package tts

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func engine() string {
	switch runtime.GOOS {
	case "darwin":
		return "say"
	case "windows":
		return "powershell.exe"
	case "linux":
		for _, v := range []string{"espeak-ng", "espeak"} {
			if _, err := exec.LookPath(v); err == nil {
				return v
			}
		}
	}
	return ""
}

const synth = "Add-Type -AssemblyName System.Speech; $s=New-Object System.Speech.Synthesis.SpeechSynthesizer; "

func Voices(ctx context.Context) ([]Voice, error) {
	exe := engine()
	if exe == "" {
		return nil, platform.ErrNotSupported
	}
	args := []string{"--voices"}
	if runtime.GOOS == "darwin" {
		args = []string{"-v", "?"}
	}
	if runtime.GOOS == "windows" {
		args = []string{"-NoProfile", "-NonInteractive", "-Command", synth + "ConvertTo-Json -InputObject @($s.GetInstalledVoices() | ForEach-Object { @{Name=$_.VoiceInfo.Name;Language=$_.VoiceInfo.Culture.Name} }) -Compress"}
	}
	b, err := exec.CommandContext(ctx, exe, args...).Output()
	if err != nil {
		return nil, err
	}
	var out []Voice
	if runtime.GOOS == "windows" {
		err = json.Unmarshal(b, &out)
		return out, err
	}
	for i, line := range strings.Split(string(b), "\n") {
		line, _, _ = strings.Cut(line, "#")
		f := strings.Fields(line)
		if runtime.GOOS == "darwin" && len(f) > 1 {
			out = append(out, Voice{strings.Join(f[:len(f)-1], " "), f[len(f)-1]})
		} else if i > 0 && len(f) >= 4 {
			out = append(out, Voice{f[3], f[1]})
		}
	}
	return out, nil
}
func Speak(ctx context.Context, text, voice string) error {
	exe := engine()
	if exe == "" {
		return platform.ErrNotSupported
	}
	var args []string
	if voice != "" {
		args = append(args, "-v", voice)
	}
	if runtime.GOOS == "windows" {
		args = []string{"-NoProfile", "-NonInteractive", "-Command", synth + "if ($env:GIODE_VOICE) { $s.SelectVoice($env:GIODE_VOICE) }; $s.Speak([Console]::In.ReadToEnd())"}
	}
	if runtime.GOOS == "linux" {
		args = append(args, "--stdin")
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Stdin = strings.NewReader(text)
	if runtime.GOOS == "windows" {
		cmd.Env = append(os.Environ(), "GIODE_VOICE="+voice)
	}
	return cmd.Run()
}
