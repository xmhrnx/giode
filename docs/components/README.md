# Components

Stateful components are created once and laid out every frame. They are built on the
stateless elements. Try the filters, chart types, Dialog, AutoComplete and DataGrid in the [live component gallery](#/gallery). Each preview includes copyable GOX and Go source.

## Find a component

- [Layout and display](surfaces.md) · Cards, grids, progress indicators, code, JSON and QR codes
- [Fields and actions](fields.md) · Masks, ranges, ratings, color, file controls and nested selection
- [Navigation and overlays](panels.md) · Carousels, steps, popovers, dialogs and floating windows
- [Dates and schedules](periods.md) · Period pickers, time slots and shared schedules
- [Chart types](plots.md) · Series, financial, hierarchical and flow charts

## Individual guides

| Component | Constructor | State |
| --- | --- | --- |
| Button | [button.md](button.md) | clickable |
| Input (text field) | [input.md](input.md) | text |
| Input (checkbox) | [input.md](input.md) | bool |
| Input (slider) | [input.md](input.md) | value |
| Input (select) | [input.md](input.md) | selection |
| Input (autocomplete) | [input.md](input.md) | text, suggestions |
| Tabs | [tabs.md](tabs.md) | selection |
| DocTabs (document tabs) | [doctabs.md](doctabs.md) | tabs, selection, scroll |
| DataGrid | [datagrid.md](datagrid.md) | columns, sort, selection, scroll |
| Draggable, DropTarget | [dragdrop.md](dragdrop.md) | drag in progress, slots |
| Scroll | [scroll.md](scroll.md) | offset |
| Drawer | [drawer.md](drawer.md) | external `*bool` |
| Dialog | [dialog.md](dialog.md) | external `*bool` |
| Menu | [menu.md](menu.md) | items, open |
| Tooltip | [tooltip.md](tooltip.md) | hover |
| TreeView | [treeview.md](treeview.md) | selection, expansion |
| LazyGrid | [lazygrid.md](lazygrid.md) | column count, visible range, focused index |
| VirtualList | [virtuallist.md](virtuallist.md) | visible range, focused index |
| LazyList | [lazylist.md](lazylist.md) | anchor row, measured heights |
| Toaster | [toaster.md](toaster.md) | toasts showing |
| Pressable | [pressable.md](pressable.md) | press state, click events |
| TitleBar | [titlebar.md](titlebar.md) | window state, buttons |
| Terminal | [terminal.md](terminal.md) | screen, history, selection, the program |
| SplitPane | [splitpane.md](splitpane.md) | the divider's place |
| Transition | [transition.md](transition.md) | visibility, progress |
| Progress | [progress.md](progress.md) | stateless |
| Spinner | [spinner.md](spinner.md) | stateless, animated |
| Native widgets (optional) | [native.md](native.md) | system controls, mounted views and typed events |
| WebView (optional) | [webview.md](webview.md) | native page and navigation history |
| Image | [image.md](image.md) | stateless |
| Icons | [icons.md](icons.md) | stateless |
| Title | [title.md](title.md) | stateless |
| AppShell | [appshell.md](appshell.md) | stateless (Section wraps Scroll) |
| Accordion | [accordion.md](accordion.md) | expanded sections |
| Pagination | [pagination.md](pagination.md) | current page |
| Swipeable | [swipeable.md](swipeable.md) | offset, open side |
| Zoomable | [zoom.md](zoom.md) | scale, offset |
| Sheet | [sheet.md](sheet.md) | external `*bool`, detent |
| Input (switch) | [controls.md](controls.md#switch) | bool |
| Input (segmented) | [controls.md](controls.md#segmented) | selection |
| Chip, Badge, Avatar | [controls.md](controls.md) | stateless (a clickable Chip holds press state) |
| Table | [table.md](table.md) | stateless |

Common patterns:

- **Constructors take styles last**: `giode.Button("Go", giode.Styles{...})`,
  `giode.Input.Text("Name", giode.Styles{...})`, `giode.Scroll(content, styles)`.
- **Callbacks**: handlers are plain Go closures and may capture anything; chainable
  setters return the component.
- **Styling**: every component accepts `Styles`; see the individual docs for which
  properties are honored.
