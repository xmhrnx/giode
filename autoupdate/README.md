# Release updater

Apps embed their exact published GitHub tag at build time. An empty or
development tag disables the worker. Use Config.Start at UI startup and
Service.SetEnabled for the user's preference. Apps with manual controls
create one Config.NewService, call SetEnabled for their preference, and
call Service.Check on that same instance for manual checks. Concurrent
checks share the result and a staged install is reused until restart.
Config.Run checks once for command-line programs.
Keep Repo and Name fixed in code. Name is the release binary stem.

The worker checks on launch and every six hours until an update is ready.
It uses public GitHub metadata over HTTPS and requires the GitHub asset
digest and byte count. This trusts the repository's release publishers.
A release without a matching verified asset is skipped and retried.
Windows setup waits for exit. Replacement binaries and macOS bundles
take effect on the next launch. Linux package installations use polkit.
The existing process is never killed.

Store installs are metadata-only. Build a standalone Android package with
`go run github.com/xmhrnx/giode/autoupdate/cmd/directapk giode build -release android`.
Build the Play bundle separately with `giode build -release aab`. Only
the standalone build receives the installer bridge and permission. Android
checks the installer of record, package identity, signer and version code,
then asks the system installer to confirm the update.

Run `go test -race ./...` in this module. Cross-compile desktop targets
with `GOOS=windows go build ./...` and `GOOS=darwin go build ./...`.
