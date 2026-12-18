# Fields and actions

[Try the price filter and rating](#/gallery/filters). Construct fields once, then read them in your view. Setters update silently. User edits and `Change` methods notify the handler.

## Price filter

```gox tab="GOX"
price := <rangeSlider low={0.2} high={0.8} />
stars := <rating setValue={3} />
reset := <button onClick={func() {
	price.SetRange(0, 1)
	stars.SetValue(0)
}}>Reset</button>
filters := <card>{price}{stars}{reset}</card>
```
```go tab="Go"
price := giode.RangeSlider(0.2, 0.8)
stars := giode.Rating(5)
stars.SetValue(3)
reset := giode.Button("Reset").OnClick(func() {
	price.SetRange(0, 1)
	stars.SetValue(0)
})
filters := giode.Card(giode.Styles{}, price, stars, reset)
```

`price.Range()` returns two `float32` values. Pass `onChange={func(low, high float32) { ... }}` for live updates. Range, alpha, hue and comparison sliders use fractions. The angle slider and color wheel use degrees clockwise from the top. Arrow keys adjust the focused slider. On a range slider, Space switches between the two handles. Home and End move to the limits.

## Choose a location

The callback receives the path of values. A node without an explicit value uses its label. Changing an ancestor clears deeper choices.

```gox tab="GOX"
places := []giode.ChoiceNode{
	{Label: "Paris", Children: []giode.ChoiceNode{{Label: "Studio"}}},
}
location := <treeSelect nodes={places} />
pin := <pinInput length={4} password={true} />
```
```go tab="Go"
places := []giode.ChoiceNode{
	{Label: "Paris", Children: []giode.ChoiceNode{{Label: "Studio"}}},
}
location := giode.TreeSelect(places)
pin := giode.PinInput(4).Password(true)
```

`PinInput` calls `OnComplete(func(string))` once the code reaches the target length. `MaskInput` accepts digits at `#`, letters at `A` and either at `*`. Use `SetChecked` on sibling radios to enforce a single choice. `TagsInput` accepts new values and `PillsInput` uses supplied choices. Both accept `<option value="go">Go</option>` children.

## Pick files

Pass the running `*giode.App` to the file controls. The callback owns the selected readers. Read large files in a worker, close each reader, and post any UI changes back to the app. This example just records the names.

```gox tab="GOX"
var names []string
pick := <fileInput app={app} multiple={true} onChange={func(files []giode.PickedFile) {
	for _, file := range files {
		names = append(names, file.Name)
		file.Close()
	}
}}>Choose files</fileInput>
```
```go tab="Go"
var names []string
pick := giode.FileInput(app, "Choose files").Multiple(true).OnChange(func(files []giode.PickedFile) {
	for _, file := range files {
		names = append(names, file.Name)
		file.Close()
	}
})
```

Use `OnError` for picker failures. Cancellation leaves the previous selection alone. `DownloadTrigger` invokes the save picker with a suggested name. `Dropzone` receives [Giode drag payloads](dragdrop.md) within the app. To accept desktop files, enable `Config.FileDropTargets` and pass `accept={giode.DragAccept[giode.DroppedFiles]()}` to the dropzone.

## Constructor reference

Use the names below after `giode.` in Go or as case-insensitive GOX tags. The arguments follow Go order. In GOX use named properties, put content between the tags and supply `style` only when needed.

### Actions and choices

| Constructor | Purpose |
| --- | --- |
| `ActionIcon(icon Element, st ...Styles)` | Is an icon button. Supply Label for assistive technology. |
| `CloseButton(st ...Styles)` | Provides a compact dismiss action. |
| `UnstyledButton(content Element, st ...Styles)` | Gives custom content button interactions without a painted frame. |
| `NavLink(label string, st ...Styles)` | Shows a navigation action with an optional leading icon. |
| `Toggle(label string, st ...Styles)` | Creates a button that retains its pressed state. |
| `Burger(st ...Styles)` | Switches between menu and close glyphs. |
| `Radio(label string, st ...Styles)` | Selects an option. SetChecked synchronizes siblings without firing a callback. |
| `Checkbox(label string, st ...Styles)` | Is a labeled boolean field. |
| `Switch(label string, st ...Styles)` | Is a labeled switch. |
| `Rating(count int, st ...Styles)` | Lets users choose a number of stars. Clicking the active star clears it. |

### Text and numbers

| Constructor | Purpose |
| --- | --- |
| `TextInput(placeholder string, st ...Styles)` | Is a single line editor. |
| `Textarea(placeholder string, st ...Styles)` | Is a wrapping multiline editor. |
| `PasswordInput(placeholder string, st ...Styles)` | Masks typed text. |
| `NumberInput(value float64, st ...Styles)` | Edits a numeric value. |
| `MaskInput(pattern string, st ...Styles)` | Uses # for a digit, A for a letter and * for either. |
| `PinInput(length int, st ...Styles)` | Accepts a fixed-length numeric code, including pasted codes. |
| `PhoneInput(placeholder string, st ...Styles)` | Accepts a leading plus and at most 15 digits. |
| `JsonInput(placeholder string, st ...Styles)` | Validates JSON on edit and indents valid documents on blur. |
| `RichTextEditor(placeholder string, st ...Styles)` | Edits formatted content with undo and redo. |
| `EmojiPickerInput(placeholder string, onChange func(string), st ...Styles)` | Inserts chosen emoji at the editor's caret. |

### Selection

| Constructor | Purpose |
| --- | --- |
| `Autocomplete(placeholder string, options []string, st ...Styles)` | Suggest completions while typing. Pass both placeholder and options. |
| `Select(st Styles, options ...string)` | Presents a list of choices. |
| `NativeSelect(st Styles, options ...string)` | Use the Giode selection control on every platform. |
| `SegmentedControl(options ...string)` | Selects one of several adjacent buttons. |
| `Pill(label string, st ...Styles)` | Renders a removable label. |
| `TagsInput(placeholder string, st ...Styles)` | Accepts free-form tags and optional suggestions. |
| `PillsInput(placeholder string, st ...Styles)` | Edits a list of removable choices. |
| `Tree(roots func() []TreeNode, draw func(TreeNode, TreeRowState) Element, st ...Styles)` | Displays a navigable hierarchy of lazy nodes. |
| `TreeSelect(nodes []ChoiceNode, st ...Styles)` | Presents a hierarchy of expandable choices. |
| `Cascader(nodes []ChoiceNode, st ...Styles)` | Expands one choice column per level. |

### Sliders and colors

| Constructor | Purpose |
| --- | --- |
| `Slider(st ...Styles)` | Edits a value from zero to one. |
| `RangeSlider(low float32, high float32, st ...Styles)` | Edits two endpoints from zero to one. |
| `CompareSlider(before image.Image, after image.Image, st ...Styles)` | Reveals the first image over the second with a draggable divider. |
| `HueSlider(st ...Styles)` | Selects a hue as a fraction of a turn. |
| `AlphaSlider(color string, st ...Styles)` | Selects opacity for the given color. |
| `AngleSlider(st ...Styles)` | Selects a clockwise angle in degrees starting at twelve o'clock. |
| `ColorWheel(st ...Styles)` | Selects a hue in degrees on a circular spectrum. |
| `ColorPicker(value string, st ...Styles)` | Selects a color, optionally including alpha. |
| `ColorInput(value string, onChange func(string), st ...Styles)` | Combines a color string field with a picker. |

### Files and dragging

| Constructor | Purpose |
| --- | --- |
| `FileButton(app *App, label string, st ...Styles)` | Hands the selected readers to OnChange on the UI goroutine. The recipient owns the readers and must close them. |
| `FileInput(app *App, label string, st ...Styles)` | Displays the names returned by a FileButton. |
| `DownloadTrigger(app *App, name string, data []byte, done func(error), label string, st ...Styles)` | Writes the data to a destination chosen by the user. The completion callback runs on the UI goroutine. |
| `Dropzone(content Element, st ...Styles)` | Accepts drags and highlights the drop location. |
