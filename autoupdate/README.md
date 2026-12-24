# Release updater

Apps embed their exact published GitHub tag at build time. An empty or
development tag disables the worker. Keep one Service per app. Use
SetEnabled for the background check preference and Stop on shutdown.
Scheduled checks and Service.Check read release metadata only. A new
version prompts the user to open Settings. Render the current Status
and call Begin with the action shown on the clicked button. Download
and Install are separate actions. The verified package stays in private
temporary storage until installation or shutdown. The service rechecks
the file and installation source before handing it to the OS.
Package controls supplies the window prompt and a Settings panel. Apps
with their own preference use Controls.Wrap instead of Controls.Run.
Config.Run and RunTarget are reserved for command-line clients.

The worker checks on launch and every six hours.
It uses public GitHub metadata over HTTPS and requires the GitHub asset
digest and byte count. This trusts the repository's release publishers.
A direct install skips releases without a package for its platform, such
as one that is still building, and looks again at the next check.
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
