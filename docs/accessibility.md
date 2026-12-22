# Accessibility

Giode describes the UI as a tree of nodes - what each element is, what it says, what state
it's in - and hands it to the platform's screen reader. The same tree serves automation
(the [MCP server](mcp.md) and tests).

| Platform | Screen reader | Bridge support | Verification |
| --- | --- | --- | --- |
| Android | TalkBack | The giode CLI's Gio patches (revision 20 onwards) expose nodes, actions and announcements. | Device check pending. |
| Windows | Narrator, NVDA, JAWS | UI Automation exposes nodes, invoke, toggle, value, range, expand/collapse and selection patterns, focus changes and announcements. Point queries use the current mouse position. | Screen-reader check pending. |
| macOS | VoiceOver | NSAccessibility exposes nodes with roles, labels, values, states and frames. It supports pressing, adjusting, setting text, focusing and announcements. An assistive app's first request enables the tree. | VoiceOver check pending. |
| iOS | VoiceOver, Switch Control | UIAccessibility exposes nodes in reading order with labels, values, hints, traits, activation, slider adjustments, focus moves and announcements while assistive technology runs. | Device check pending. |
| Linux | Orca | AT-SPI exposes the window, roles, states, names, descriptions, relations, text, values, actions and extents. Focus, state, value and text changes and announcements generate events. Coordinates are screen-relative on X11 and window-relative on Wayland. Set `NO_AT_BRIDGE=1` to disable the bridge. | Orca 48.1 and the AT-SPI registry checked on Debian 13, X11, with the contact form below. Wayland and audible playback remain unverified. |

## Check a form with a screen reader

Start your screen reader, then run the contact form from the Giode repository root.

```sh
go run ./examples/accessibility
```

1. Focus the **Contact settings** window. Tab to **Edit contact** and press Enter. The **Contact details** dialog opens with focus on the required **Email** entry.
2. Press Shift+Tab to wrap to **Save** and Tab to wrap back to **Email**. Tab to **Save** again and press Enter with the field empty. Focus returns to **Email**. Look for the invalid state, the message “Enter an email address” and the “Fix 1 problem” summary.
3. Press Shift+Tab to focus the summary link **Email: Enter an email address**. Activate it with Enter and check that **Email** has focus again.
4. Type `tester@example.com`, Tab to **Save** and press Enter. The dialog closes, focus returns to **Edit contact** and the status announces “Saved tester@example.com”.
5. Press Enter to reopen the dialog. The field contains the saved address. Press Escape and check that focus returns to **Edit contact**.

On December 9, 2026, this sequence ran on Xvfb with keyboard input, Orca 48.1
and Speech Dispatcher. Orca’s English speech-output log contained “Contact details dialog”,
“Email entry required”, “invalid entry”, the validation message and summary, the named
error link, “Edit contact button” and the saved status. A separate AT-SPI client confirmed
the modal role, the focused invalid field, the focused link and the restored button focus.
The run used a virtual audio output. Audible delivery, timing and pronunciation still need
a listening check.

## What components report

Built-in components fill the tree in themselves:

- **Roles**: buttons, links, checkboxes, switches (`Switch`), radio buttons (`Segmented`'s
  segments), text fields, sliders, progress bars and spinners, selects, tabs, menu items,
  tree items (`TreeView`), headings (`title.H1`-`H6`, Markdown headings), lists (Markdown
  lists), dialogs (`Dialog`, `Sheet`, `Drawer`), status messages and alerts (toasts),
  images, scroll areas.
- **States**: checked, unchecked or mixed; selected (tabs, segments, tree items);
  expanded or collapsed (selects, submenus, accordion sections, tree items); disabled;
  focused; busy (spinners); a slider's or progress bar's value and range; a list item's
  place in its list.
- **Announcements**: a toast is read when it appears, after what's being read; an error
  toast at once.

Some need a name from you:

```go
giode.Dialog(&open, content).Label("Delete project?")   // read when it opens
giode.Drawer(&open, giode.SideStart, 280, nav).Label("Navigation")
giode.Progress(0.4).Label("Uploading report.pdf")         // "Uploading report.pdf, 40%"
input := giode.Input.Text("you@example.com").Label("Email").Required(true).
	Invalid("Enter an email address")                   // red border, read with the field
giode.IconButton(icon).Label("Delete")                     // an icon has no text to read
```

## Keyboard

Every control takes keyboard focus with Tab and Shift+Tab, in the order it's laid out, and
shows a focus ring while focused from the keyboard. A click or a tap focuses without a ring,
as browsers do (`:focus-visible`).

`Dialog`, `Sheet` and `Drawer` trap the focus while open: opening moves it to their first
control, Tab and Shift+Tab wrap around inside, and closing gives it back to what had it
before. A dialog opened from another dialog traps it in turn.

Opened by a tap, as on phones, they don't move the focus in: nothing inside has it until
the user taps a control or reaches one with the keyboard, so a text field doesn't open the
on-screen keyboard by itself. The control behind gives the focus up, and closing doesn't
give it back to a text field, which would open the keyboard again. `AutoFocus(false)` on
any of them leaves the focus out after a click or a key too.

### Skip links and landmarks

A long navigation before the content costs a keyboard user a Tab for every link on every
screen. A skip link is the first Tab stop: hidden until focused, then shown in the corner;
Enter moves the focus to the first control of a landmark.

```gox tab="GOX"
var mainLandmark = <newLandmark>Main content</newLandmark>
var nav = <newLandmark>Navigation</newLandmark>
var skip = <skipLink label="Skip to main content" target={mainLandmark} />

func view() giode.Element {
	return <row>
		{skip}
		<nav.Wrap><sidebar /></nav.Wrap>
		<mainLandmark.Wrap><content /></mainLandmark.Wrap>
	</row>
}
```
```go tab="Go"
var mainLandmark = giode.NewLandmark("Main content")
var nav = giode.NewLandmark("Navigation")
var skip = giode.SkipLink("Skip to main content", mainLandmark)

func view() giode.Element {
	return giode.Row(giode.Styles{},
		skip, // first: the first Tab stop, taking no space
		nav.Wrap(sidebar()),
		mainLandmark.Wrap(content()),
	)
}
```

Landmarks are regions to screen readers too, which list them by name to jump between.

### Text fields

A text field reports its caret and selection with its text (not a password field's), so a
screen reader reads the character, word or selection the caret moves over and can move
the caret itself: Narrator and NVDA through UI Automation's Text pattern (ranges by
character, word and line), Orca through AT-SPI's Text interface, VoiceOver on macOS through the
selected text range, TalkBack through the node's text selection (giode CLI patches,
revision 21 on). A custom field reports them with `HasCaret`, `Caret` and `Anchor` on its
node, and takes them back through a `SetSelection(start, end int)` method on its `Target`.

## Custom elements

`Pressable` reports a button with its `Label`. `Semantics` makes it something else:

```go
row := giode.Pressable(rowView).Label(contact.Name).
	Semantics(func(n *giode.SemanticNode) {
		n.Kind = giode.SemanticListItem
		n.Selected = contact.ID == selectedID
		n.Pos, n.Count = i+1, len(contacts) // "3 of 120"
	})
```

`Accessible(element, func(n *SemanticNode))` changes the nodes any element reports - a
text as a heading, a line as a status message that's announced when it changes:

```go
giode.Accessible(giode.Text("Settings", big), func(n *giode.SemanticNode) {
	n.Kind, n.Level = giode.SemanticHeading, 1
})
giode.Accessible(giode.Text(syncState), func(n *giode.SemanticNode) {
	n.Kind, n.Live = giode.SemanticStatus, giode.LivePolite
})
```

`AccessibleGroup(node, element)` makes an element a container - a region, a list, a table,
a toolbar - whose nodes become its children, so a screen reader can tell what they belong
to and jump between regions:

```go
giode.AccessibleGroup(giode.SemanticNode{Kind: giode.SemanticRegion, Label: "Inbox"}, inbox)
```

A custom component records its own node with `RecordSemantic` (see
[extending.md](extending.md)). Set `Target` to the component: when it has a `Click()`
method, a screen reader's activate calls it; `ScrollBy(dx, dy)` lets it scroll;
`SetText(string)` lets it be typed into by voice; `Focus()` lets it take focus. A node
without a `Click` is activated with a tap at its middle.

Use a pointer to the component as `Target` when its ID must survive a period offscreen.
Giode tracks that pointer weakly so the ID registry can release discarded controls.
A value target, such as a row action, keeps its ID across adjacent frames and may get
a new one after an absence. Nodes without targets are numbered in layout order.

## SemanticNode fields

| Field | Meaning |
| --- | --- |
| `Kind` | The role: `SemanticButton`, `SemanticHeading`, `SemanticListItem`, `SemanticDialog`, `SemanticAlert`... |
| `Label`, `Value`, `Description` | The name; the current value (a field's text); longer help or an error. |
| `Level` | A heading's level, a tree item's depth. |
| `Checked` | `Checked`, `Unchecked`, `Mixed`, or `NotCheckable`. |
| `Selected`, `Expanded` | Selection; `Expanded`, `Collapsed` or `NotExpandable`. |
| `Required`, `Invalid`, `Busy`, `Disabled`, `Focused` | States. |
| `Live` | `LivePolite` or `LiveAssertive`: changes are announced. |
| `Min`, `Max`, `Now` | A slider's or progress bar's range and value. |
| `Pos`, `Count` | An item's place in its list or set, from 1. |
| `HasCaret`, `Caret`, `Anchor` | A text field's caret and the other end of its selection, in runes. |
| `Parent`, `LabelledBy`, `DescribedBy`, `Controls` | Relations to other nodes, by ID. |

## Contrast, text size and bold text

The app follows the system's accessibility settings as they change, like its light or dark
appearance:

| Setting | Where it's read | What changes |
| --- | --- | --- |
| High contrast | High Contrast on Windows (with the user's own colors), Increase Contrast on macOS and iOS, the desktop's contrast setting on Linux (portal, GNOME), `prefers-contrast` and forced colors on the web | `"theme.*"` colors resolve against a high-contrast palette: black on white or white on black, no muted grey, status colors at 7:1 or more |
| Text size | Text size on Windows, Dynamic Type on iOS, the text scaling factor on X11 desktops | `sp` sizes grow by the factor; Android and Wayland already scale text themselves |
| Bold text | Bold Text on iOS | every font weight is two steps heavier |

`Config.Contrast`, `Config.BoldText` (`PreferenceSystem`, `PreferenceOff`, `PreferenceOn`) and
`Config.TextScale` (0 follows the system) override them, as do `App.SetContrast`,
`SetBoldText` and `SetTextScale` while the app runs. `giode.HighContrast()` and
`giode.BoldText()` report the current state for custom drawing, and
`properties.SetHighContrastPalette` replaces the high-contrast palette with the app's own.

Sizes given in `sp` follow the text size; sizes in `dp` don't. Layouts that hold text should
let it wrap or grow rather than fix its height.

## Motion

The system's reduce-motion setting is followed; see [styles.md](styles.md#animation).

## Automated checks

Use the optional `devtools/uitest` harness to assert semantic labels and
actions at multiple widths. For example, call
`h.Find(giode.SemanticButton, "Save")` before `h.Click("Save")`. Check the
resulting tree after `h.Resize(image.Pt(390, 844))`. Run a single harness at
a time and call `h.Close()`. These tests exercise the framework tree. Test
focus, announcements and spoken feedback separately with each platform's
screen reader using the form above.
