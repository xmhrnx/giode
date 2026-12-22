package catalog

var Install = []struct{ Label, Cmd string }{
	{Label: "macOS / Linux", Cmd: "curl -fsSL https://raw.githubusercontent.com/xmhrnx/giode/main/cli/install.sh | sh"},
	{Label: "Windows", Cmd: "irm https://raw.githubusercontent.com/xmhrnx/giode/main/cli/install.ps1 | iex"},
	{Label: "Go", Cmd: "go install github.com/xmhrnx/giode/v2/cli/cmd/giode@main"},
}

var Features = []struct {
	Icon, Title, Text, Demo string
	Wide                    bool
}{
	{Icon: "style", Title: "Styled like CSS", Text: "Padding, gaps, flexbox, borders, radii, shadows, gradients and hover states - 40+ properties on every element, with eight light and dark themes and matching native window colors.", Wide: true, Demo: "props"},
	{Icon: "gpu", Title: "Native and fast", Text: "Gio draws widgets directly on the GPU. Add a native WebView only where you need web content."},
	{Icon: "platforms", Title: "Every screen", Text: "Share views across Windows, macOS, Linux, Android, iOS and the web. In a browser, Giode renders the same components as HTML controls."},
	{Icon: "components", Title: "Components included", Text: "Buttons, inputs, menus, dialogs, sheets, tabs, toasts, tree views, virtual and lazy lists, title bars and more - all restylable."},
	{Icon: "state", Title: "State that just works", Text: "Plain Go variables, keyed per-item state, and observable State values any goroutine can write - the window redraws itself."},
	{Icon: "services", Title: "Platform services", Text: "Notifications, push, in-app purchases, tray icons, file pickers, sharing, secure storage, auto-update and crash reports."},
	{Icon: "cli", Title: "A CLI that ships", Text: "Develop with a live element picker, function profiler and frame timeline in giode dev. Build signed installers, mobile packages and PWAs with the same CLI.", Wide: true, Demo: "terminal"},
	{Icon: "ai", Title: "Agent-ready", Text: "A built-in MCP server lets AI agents see the UI tree, click, type and take screenshots - for testing and automation."},
	{Icon: "raw", Title: "Raw Gio, anytime", Text: "Every element is a Gio widget. Drop to paths, ops and gestures for custom drawing, draw video or 3D under the UI, or host Giode in your own window.", Wide: true},
}

var Samples = []struct{ Key, Label, Title, Text string }{
	{Key: "style", Label: "Elements & styles", Title: "Compose, then style", Text: "Boxes, rows, stacks and text, arranged with flexbox and styled with properties you already know from CSS. Hover styles are one call away."},
	{Key: "state", Label: "State", Title: "State from anywhere", Text: "A State value can be written from a goroutine - a network response, a timer - and the window redraws on its own. No channels, no locks, no invalidate calls."},
	{Key: "components", Label: "Components", Title: "Components with batteries", Text: "Stateful components keep their own input, focus and animation. Create them once, lay them out every frame, chain their setters."},
	{Key: "responsive", Label: "Responsive", Title: "One view, every width", Text: "Responsive switches layouts by the width a component is given, so the same code serves a phone and a 4K monitor."},
}

var Gallery = []struct{ ID, Name, TryIt, Docs string }{
	{ID: "dialog", Name: "Dialog", TryIt: "Open the dialog, then dismiss it with Close, Escape or a click outside the panel.", Docs: "components/dialog"},
	{ID: "autocomplete", Name: "Autocomplete", TryIt: "Type “ber” in the city field and choose a matching suggestion.", Docs: "components/input#autocomplete"},
	{ID: "datagrid", Name: "Data grid", TryIt: "Click a column heading to sort the stops. Use the checkboxes to select rows.", Docs: "components/datagrid"},
	{ID: "filters", Name: "Filters", TryIt: "Drag either end of the price range. Pick a star twice to clear the rating.", Docs: "components/fields"},
	{ID: "breakdown", Name: "Chart types", TryIt: "Switch between a waffle chart, a sunburst and a treemap for the same budget.", Docs: "components/plots"},
	{ID: "themes", Name: "Themes", TryIt: "Cycle through eight presets and switch between light and dark. Your checklist stays in place.", Docs: "styles#themes"},
}
