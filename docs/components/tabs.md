# Tabs

Tab bar with per-tab views. Only the selected view is built each frame.

```gox tab="GOX"
tabs := <tabs onChange={func(i int) { selectTab(i) }}>
	<tab label="Home">{homeView}</tab>
	<tab label="Settings">{settingsView}</tab>
</tabs>

// in the view:
<stack>{tabs}</stack>
```
```go tab="Go"
tabs := giode.Tabs(giode.Styles{},
	giode.Tab{Label: "Home", View: func() giode.Element { return homeView }},
	giode.Tab{Label: "Settings", View: func() giode.Element { return settingsView }},
).OnChange(func(i int) { selectTab(i) })

// in the view:
giode.Stack(giode.Styles{}, tabs)
```

Each direct `<tab>` adds a label and a view. A child element becomes the lazy view
function. Use `view={renderHome}` to supply an existing function, or
`<tab props={tabDefinition} />` to add an existing `giode.Tab`.

## API

| Member | Description |
| --- | --- |
| `Tabs(st Styles, tabs ...Tab) *Tabs` | Creates the bar. |
| `Selected() int` | Active tab index. |
| `SetSelected(i int)` | Switches tabs without invoking OnChange. |
| `OnChange(fn func(index int)) *Tabs` | Change handler. |
| `Add(tab Tab) *Tabs` | Appends a tab. |
| `Remove(i int)` | Removes a tab; the selection stays on its tab, or moves to the neighbour. |
| `SetLabel(i int, label string)` | Renames a tab. |
| `SetTabs(tabs ...Tab)` | Replaces the tabs. |
| `Len() int` | Number of tabs. |

For open documents, with close buttons, unsaved dots and tabs that shrink and scroll, use
[DocTabs](doctabs.md).

## Styles

| Property | Role |
| --- | --- |
| `Color` | Active underline, default `theme.primary`. |
| `BorderColor` | Active label color, default `theme.text`. Inactive labels use `theme.muted`. |
