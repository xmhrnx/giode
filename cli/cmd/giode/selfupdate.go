package main

import (
	"context"
	"fmt"
	"os"

	"github.com/xmhrnx/giode/autoupdate"
)

func updateConfig(version string) autoupdate.Config {
	return autoupdate.Config{Repo: "giode", Name: "giode", Version: version,
		Notify: func(msg string) { fmt.Fprintln(os.Stderr, "giode:", msg) }}
}

const selfUpdateUsage = `
Usage: giode self-update [version]

Replaces this giode with the latest release (or the given one, like
v2.1.0) for this computer, downloaded from GitHub. Installed with go
install instead? Run go install github.com/xmhrnx/giode/v2/cli/cmd/giode@main.
`

func cmdSelfUpdate(args []string) error {
	fs := flags("self-update", selfUpdateUsage)
	force := fs.Bool("force", false, "reinstall even when already up to date")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return fmt.Errorf("expected at most one version")
	}
	target := ""
	if len(pos) == 1 {
		target = pos[0]
	}
	tag, err := updateConfig(currentVersion()).RunTarget(context.Background(), target, *force)
	if err == nil && tag == "" {
		fmt.Printf("giode %s is up to date.\n", currentVersion())
	}
	return err
}
