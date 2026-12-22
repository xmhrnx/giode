// Command directapk runs a standalone APK build with the Android installer
// bridge and permission. Restore the original configuration before building
// a store bundle, even if the APK build fails.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

//go:embed DirectAPK.java
var bridge []byte

func main() {
	if err := build(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func build(args []string) (err error) {
	if len(args) == 0 {
		return errors.New("expected an APK build command")
	}
	for _, arg := range args {
		if arg == "aab" {
			return errors.New("store bundles must not include the APK installer")
		}
	}
	const config = "giode.toml"
	original, err := os.ReadFile(config)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp(".", "apk-bridge-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "DirectAPK.java")
	if err = os.WriteFile(path, bridge, 0600); err != nil {
		return err
	}
	updated, err := configure(string(original), path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.WriteFile(config, original, 0600)) }()
	if err = os.WriteFile(config, []byte(updated), 0600); err != nil {
		return err
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
	return cmd.Run()
}

func configure(src, path string) (string, error) {
	before, section, ok := strings.Cut(src, "[android]")
	if !ok {
		return "", errors.New("missing [android]")
	}
	end := len(section)
	if i := strings.Index(section, "\n["); i >= 0 {
		end = i
	}
	body := section[:end]
	add := func(key, value string) {
		re := regexp.MustCompile("(?m)^" + key + "[ \\t]*=[ \\t]*\\[")
		if loc := re.FindStringIndex(body); loc != nil {
			body = body[:loc[1]] + strconv.Quote(value) + ", " + body[loc[1]:]
		} else {
			body = "\n" + key + " = [" + strconv.Quote(value) + "]" + body
		}
	}
	add("permissions", "android.permission.REQUEST_INSTALL_PACKAGES")
	add("java", path)
	return before + "[android]" + body + section[end:], nil
}
