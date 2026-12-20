# Context menu

Right-click menu that opens at the cursor and keeps itself within the window bounds,
flipping above the cursor when it would overflow the bottom edge.

In GOX, the direct children of `<menu>` describe the rows in display order.
Use `<item label="Open" onClick={open} shortcut="Mod+O" />` for a command and
`<separator />` for a divider. `<iconItem>` also takes `icon`, `<checkItem>`
takes a `checked` function and `<radioItem>` takes a `selected` function.
A `<disabledItem>` takes a label. A `<subMenu>` takes a label and a nested
`<menu>` or `menu={existingMenu}`. Use `<iconSubMenu>` to add an icon.

Inside a callback that receives an existing menu, use `<menu bind={m}>` to
append the same child tags. See the [tab menu example](doctabs.md).

## Global right-click

```go
menu := giode.Menu(giode.Styles{}).
	Item("New", newDocument).
	IconItem(trashIcon, "Delete", deleteSelection). // any IconSource, see Icons
	Separator().
	DisabledItem("Locked")

app := giode.New(giode.Config{Title: "Editor"})
app.SetContextMenu(menu) // right-click anywhere in the window opens it
```

The app registers the right-click area and renders the menu on top automatically. A
right-click on an element with its own menu (see below) opens that one instead.

## On one element: Context

Every element and component has `Context(menu)`: a right-click on it, or a long-press on a
touch screen, opens the menu at the pointer, wherever the element sits in the layout.

```gox tab="GOX"
rowMenu := <menu>
	<item label="Rename" onClick={rename} />
	<item label="Delete" onClick={remove} />
</menu>
row := <box padding="8" context={rowMenu}>
	<text>{name}</text>
</box>
```
```go tab="Go"
rowMenu := giode.Menu().
	Item("Rename", rename).
	Item("Delete", remove)

row := giode.Box(giode.Styles{Padding: giode.UniformInset(8)}, giode.Text(name))
row.Context(rowMenu)
```

That's all: the menu doesn't need to be laid out anywhere, the frame draws it while it's
open. The element still gets its own presses, so a `Pressable` with a context menu still
clicks. With elements inside each other, the innermost one with a menu opens its own: a
menu on a list and another on one of its rows open on the row for the row's, elsewhere on
the list for the list's. One menu can be anchored to many elements; to know which one
opened it, set a variable from the element instead (see `OpenAtClick` below).
`Context(nil)` removes it.

Elements in a view are built every frame, so call `Context` where the element is built.
Dialog, Sheet, Drawer, Menu and Toaster, which paint over the window, don't have one.

## Manual control

```go
menu.OpenAtClick(e)       // where a ClickEvent happened
menu.OpenAt(f32.Pt(x, y)) // window pixel coordinates
menu.Toggle(f32.Pt(x, y))
menu.Close()
menu.Opened()
```

A menu opened with `OpenAt` or `OpenAtClick` draws itself while it's open: it needs no
place in the view. Laying it out somewhere too does no harm (it takes no space, like
`Dialog`). Its panel paints above everything else via a portal (see
[extending.md](../extending.md#rendering-above-everything-portals)), and a press anywhere
in the window outside it closes it. `OpenAt` takes window coordinates and
the panel opens exactly there, whatever containers the menu sits in. To open a menu where a
row or a tab was right-clicked (or long-pressed), pass the click to `OpenAtClick`, which
needs no Gio import:

```go
tabMenu := giode.Menu().
	Item("Close", func() { closeTab(current) }).
	Item("Close others", func() { closeOthers(current) }).
	Separator().
	Item("Move left", func() { moveTab(current, -1) }).
	Item("Move right", func() { moveTab(current, +1) })

tab := giode.Pressable(content).
	OnSecondaryClick(func(e giode.ClickEvent) { current = id; tabMenu.OpenAtClick(e) }).
	OnLongPress(func(e giode.ClickEvent) { current = id; tabMenu.OpenAtClick(e) })
```

A keyboard click (Enter or Space on the focused element) opens it below the element.
Use this when the menu's actions depend on which element opened it; otherwise `Context`
is simpler.

## Dropdown menu: Trigger

Wrap any element so clicking it opens the menu anchored just below, like a "File" menu
button:

```gox tab="GOX"
wrapped := <menu.Trigger>
	<button background="gray">File</button>
</menu.Trigger>

<row>{wrapped}{otherButtons}</row>
```
```go tab="Go"
trigger := giode.Button("File", giode.Styles{Background: "gray"})
wrapped := menu.Trigger(trigger)

// in the view, lay out wrapped in trigger's place; the menu draws
// itself while it's open.
giode.Row(giode.Styles{}, wrapped, otherButtons)
```

The trigger can be anything, clickable or not: a `Button` or a `Pressable` keeps its own
click and still opens the menu.

## Menu bar

Mount the whole bar once to display the triggers and the active menu together.

```gox tab="GOX"
bar := <menuBar>
	<menu label="File">
		<item label="New" onClick={create} />
		<item label="Save" onClick={save} />
	</menu>
</menuBar>
```
```go tab="Go"
bar := giode.MenuBar().Entry("File",
	giode.Menu().Item("New", create).Item("Save", save))
```

### Custom triggers

A row of menus (File, Edit, View) behaves as one with `giode.MenuBar()`. A click on a
trigger opens its menu; once one is open, moving the pointer onto another trigger switches to
that menu, as a desktop menu bar does, and so does clicking it or pressing Left or Right.
`OpenOnHover(true)` opens a menu as soon as the pointer reaches its trigger, without a
click.

```gox tab="GOX"
bar := <menuBar />
titleBar := <titleBar window={app} title="Editor">
	<leading>
		<bar.Add props={fileMenu}><button>File</button></bar.Add>
		<bar.Add props={editMenu}><button>Edit</button></bar.Add>
		<bar.Add props={viewMenu}><button>View</button></bar.Add>
	</leading>
</titleBar>
```
```go tab="Go"
bar := giode.MenuBar() // .OpenOnHover(true) to open without clicking
titleBar.Leading(
	bar.Add(fileMenu, giode.Button("File")),
	bar.Add(editMenu, giode.Button("Edit")),
	bar.Add(viewMenu, giode.Button("View")),
)
// the menus draw themselves while open
```

`bar.Add(m, el)` returns the trigger to lay out in el's place. `bar.Open()` returns the open
menu (nil when none is), for highlighting its button. A menu stays open until an item is
chosen, a click lands outside it, Escape is pressed or the pointer moves to another trigger.

## Nested submenus: SubMenu

`SubMenu` appends an item that reveals a nested panel, cascading to the side, when
hovered:

```go
sub := giode.Menu().
	Item("Copy", copySelection).
	Item("Paste", pasteSelection)

menu := giode.Menu().
	Item("New", newDocument).
	SubMenu("More", sub)
```

`sub` is a `*Menu` built the same way as any other, and can itself contain further
`SubMenu` items for deeper nesting - but must not be registered with `SetContextMenu`,
`OpenAt`, `Toggle` or `Trigger` itself: its parent item's hover is its only way of
opening. Once hover opens it, it stays open until a sibling submenu item is hovered
instead (not the moment the pointer leaves the row), so moving into the submenu's own
panel doesn't flicker it shut. Closing an ancestor menu (`Close`, clicking outside,
Escape) closes every open submenu with it.

## API

| Member | Description |
| --- | --- |
| `Menu(st ...Styles) *Menu` | Creates an empty menu. |
| `Item(label string, action func()) *Menu` | Clickable item. |
| `IconItem(icon IconSource, label string, action func()) *Menu` | Item with a leading icon: any `IconSource` (a bundled icon, an `Icon` element, an image), see [Icons](icons.md). |
| `CheckItem(label string, checked func() bool, action func()) *Menu` | Item with a check mark while `checked` reports true (read every frame). |
| `RadioItem(label string, selected func() bool, action func()) *Menu` | One of a group of choices, with a dot on the selected one. |
| `Shortcut(spec string) *Menu` | Shows a shortcut right-aligned on the last item added, written the platform's way: `Item("Open File…", open).Shortcut("Mod+O")` shows `⌘O` on macOS and `Ctrl+O` elsewhere. Display only; register the key with `giode.Shortcuts` (see [window.md](../window.md#keyboard-shortcuts)). |
| `DisabledItem(label string) *Menu` | Grayed-out item. |
| `Separator() *Menu` | Horizontal line. |
| `SubMenu(label string, submenu *Menu) *Menu` | Item that reveals submenu on hover. |
| `Trigger(el Element) Element` | Wraps el; clicking it opens the menu anchored below. |
| `el.Context(m)` | On any element or component: a right-click or long-press on el opens m at the pointer. |
| `OpenAtClick(e ClickEvent)` | Opens the menu where the click happened: at the pointer, or below the element for a keyboard click. |
| `OpenAt(p f32.Point)` / `Toggle(p f32.Point)` | Opens (or toggles) the menu at a window position in pixels. |

Styles: `Background`, `BorderRadius`, `BorderWidth`, `BorderColor`, `BoxShadow`, `Padding`,
`Color` (item text). By default a menu follows the theme: the `theme.background` color
with `theme.text` items, `theme.muted` disabled ones and `theme.border` separators, in light
and dark mode. Menus have a 1dp `theme.border` border and a soft shadow by default, so
they stand out over panels of their own color; set `BorderColor: "transparent"`, or a
`BoxShadow` with a transparent `Color`, to drop them. Select and autocomplete lists share the
shadow.

When any item has an icon, a check or a radio dot, every row keeps that leading column, so
the labels line up. Panels are as wide as their widest row.

## Behavior

- Opens at the cursor position (or below the `Trigger` element), measured and clamped to
  the window with an 8px margin.
- A menu (or submenu) taller than the window scrolls: with the mouse wheel, a touch drag,
  or the keyboard, and a thin indicator shows the position.
- The keyboard works while a menu is open: Up and Down move the highlight (skipping
  separators and disabled items, wrapping around, and scrolling it into view), Home and
  End jump to the ends, Right (or Enter) opens the highlighted submenu on its first item,
  Left goes back out of it (swapped right to left), and Enter or Space chooses. Moving the
  pointer takes the highlight back.
- Clicking an item runs its action and closes the menu.
- Clicking outside, pressing Escape or pressing the system Back button (Android) closes it - submenus don't have this dismissal
  layer of their own; they close with whichever ancestor menu has it.
- The dismissal layer is modal: clicks under it do not reach the UI.
