# Navigation and overlays

Keep navigation controls and popovers outside the frame callback so that their position and open state survive a redraw.

## Slides and steps

```gox tab="GOX"
slides := <carousel>
	<slide><title>Welcome</title>Start here.</slide>
	<slide><title>Shortcuts</title>Press Escape to close.</slide>
</carousel>
```
```go tab="Go"
slides := giode.Carousel(giode.Styles{},
	giode.Stack(giode.Styles{}, giode.Title(2, "Welcome"), giode.Text("Start here.")),
	giode.Stack(giode.Styles{}, giode.Title(2, "Shortcuts"), giode.Text("Press Escape to close.")))
```

`Carousel` loops by default. `Stepper` stops at either end. Use `Current()`, `Next()`, `Previous()` and `Choose(index)` or listen with `OnChange(func(int))`. `<stepper>` and `<tour>` accept `<step label="...">`. `<lightbox>` accepts slides.

## Open a panel

```gox tab="GOX"
details := <popover>
	<button>Details</button>
	<stack>
		<title level={4}>Storage</title>
		<text>24 GB available</text>
	</stack>
</popover>
```
```go tab="Go"
details := giode.Popover(giode.Button("Details"),
	giode.Stack(giode.Styles{},
		giode.Title(4, "Storage"),
		giode.Text("24 GB available")))
```

The first child triggers the panel and the second supplies its content. You can also pass `trigger={element}` with one child. Escape, Back or a press outside dismisses the panel. `<splitter>` takes two panes. `<collapse>` calls `giode.Collapsible` because `giode.Collapse` names a transition.

`Modal`, `Tour` and `Lightbox` use an external `*bool`. Mount `Modals()` once and use `Open(element)` and `Close()` for stacked dialogs. Mount `Notifications()` once and use the [toaster methods](toaster.md) to enqueue messages.

## Constructor reference

Use the names below after `giode.` in Go or as case-insensitive GOX tags. The arguments follow Go order. In GOX use named properties, put content between the tags and supply `style` only when needed.

### Navigation

| Constructor | Purpose |
| --- | --- |
| `Carousel(st Styles, children ...Element)` | Shows one slide and previous and next controls. |
| `Stepper(st Styles, children ...Element)` | Presents sequential content with direct step navigation. |
| `TableOfContents(headings []string, onSelect func(int), st ...Styles)` | Navigates by a zero-based heading index. |
| `FloatingIndicator(active int, st Styles, children ...Element)` | Draws a selection rule beneath the active child. |
| `Spotlight(commands ...PaletteCommand)` | Searches and invokes commands. |
| `Toolbar(st Styles, children ...Element)` | Supports arrow navigation between focusable children. |

### Space and overflow

| Constructor | Purpose |
| --- | --- |
| `ScrollArea(content func() Element, st ...Styles)` | Exposes a scrollable viewport. |
| `Scroller(st Styles, children ...Element)` | Adds previous and next buttons to a horizontal viewport. |
| `OverflowList(st Styles, children ...Element)` | Fits the leading children and moves the rest into a popover. |
| `Splitter(first func() Element, second func() Element)` | Resizes two panes by dragging their shared edge. |
| `Collapsible(open bool, content Element)` | Removes hidden content from layout and input. |
| `Spoiler(maxHeight int, content Element, st ...Styles)` | Clips tall content until the reader expands it. |

### Panels

| Constructor | Purpose |
| --- | --- |
| `Popover(trigger Element, content Element, st ...Styles)` | Toggles a floating panel when the trigger is activated. |
| `HoverCard(trigger Element, content Element, st ...Styles)` | Opens a floating panel while the pointer is above its target or panel. |
| `ComboboxPopover(options []ComboOption, onSelect func(ComboOption), trigger Element)` | Attaches a selection menu to an arbitrary trigger. |
| `EmojiPickerPopover(onPick func(string), trigger Element)` | Attaches an emoji panel to a trigger. |
| `Overlay(visible bool, content Element, st ...Styles)` | Dims its content and blocks presses while visible. |
| `LoadingOverlay(visible bool, content Element, st ...Styles)` | Shields busy content with a centered activity indicator. |
| `Portal(st Styles, children ...Element)` | Draws the children in the window's overlay pass. |
| `Affix(x int, y int, content Element)` | Positions content a fixed distance from the window's upper left. |
| `FloatingWindow(title string, st Styles, children ...Element)` | Creates a movable panel with a title bar. |
| `ActionBar(open bool, st Styles, children ...Element)` | Floats a group of actions at the bottom of the window. |

### Dialogs and feedback

| Constructor | Purpose |
| --- | --- |
| `Modal(open *bool, content func() Element, st ...Styles)` | Traps focus while its content is open. |
| `Modals(st ...Styles)` | Creates a stack of dialogs. Mount it once in the window. |
| `Notifications(st ...Styles)` | Manages timed notification messages. |
| `FocusTrap(active *bool, content Element)` | Restricts Tab traversal and restores focus on deactivation. Keep the returned element mounted while changing active. |
| `Lightbox(open *bool, st Styles, children ...Element)` | Presents media slides in a dismissible dialog. |
| `Tour(open *bool, st Styles, children ...Element)` | Presents a sequence of instructional panels with a finish action. |
