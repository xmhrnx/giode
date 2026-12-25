package ui

import (
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/components/accordion"
	"github.com/xmhrnx/giode/v2/ui/components/appshell"
	"github.com/xmhrnx/giode/v2/ui/components/autocomplete"
	"github.com/xmhrnx/giode/v2/ui/components/avatar"
	"github.com/xmhrnx/giode/v2/ui/components/badge"
	"github.com/xmhrnx/giode/v2/ui/components/button"
	"github.com/xmhrnx/giode/v2/ui/components/calendarview"
	"github.com/xmhrnx/giode/v2/ui/components/chart"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/chip"
	"github.com/xmhrnx/giode/v2/ui/components/colorpicker"
	"github.com/xmhrnx/giode/v2/ui/components/combobox"
	"github.com/xmhrnx/giode/v2/ui/components/copybutton"
	"github.com/xmhrnx/giode/v2/ui/components/datagrid"
	"github.com/xmhrnx/giode/v2/ui/components/datepicker"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/doctabs"
	"github.com/xmhrnx/giode/v2/ui/components/drawer"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/emojipicker"
	"github.com/xmhrnx/giode/v2/ui/components/icon"
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
	"github.com/xmhrnx/giode/v2/ui/components/imageutil"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/components/lazylist"
	"github.com/xmhrnx/giode/v2/ui/components/licenses"
	"github.com/xmhrnx/giode/v2/ui/components/markdown"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/giode/v2/ui/components/numberinput"
	"github.com/xmhrnx/giode/v2/ui/components/pagination"
	"github.com/xmhrnx/giode/v2/ui/components/palette"
	"github.com/xmhrnx/giode/v2/ui/components/progress"
	"github.com/xmhrnx/giode/v2/ui/components/richedit"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"
	"github.com/xmhrnx/giode/v2/ui/components/sheet"
	"github.com/xmhrnx/giode/v2/ui/components/skiplink"
	"github.com/xmhrnx/giode/v2/ui/components/slider"
	"github.com/xmhrnx/giode/v2/ui/components/spinner"
	"github.com/xmhrnx/giode/v2/ui/components/splitpane"
	"github.com/xmhrnx/giode/v2/ui/components/swipeable"
	"github.com/xmhrnx/giode/v2/ui/components/tabs"
	"github.com/xmhrnx/giode/v2/ui/components/terminal"
	"github.com/xmhrnx/giode/v2/ui/components/title"
	"github.com/xmhrnx/giode/v2/ui/components/titlebar"
	"github.com/xmhrnx/giode/v2/ui/components/toaster"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"
	"github.com/xmhrnx/giode/v2/ui/components/tooltip"
	"github.com/xmhrnx/giode/v2/ui/components/transition"
	"github.com/xmhrnx/giode/v2/ui/components/treeview"
	"github.com/xmhrnx/giode/v2/ui/components/virtuallist"
	"github.com/xmhrnx/giode/v2/ui/components/zoom"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/elements/dnd"
	"github.com/xmhrnx/giode/v2/ui/elements/platform"
	"github.com/xmhrnx/giode/v2/ui/fonts"
	"github.com/xmhrnx/giode/v2/ui/i18n"
	"github.com/xmhrnx/giode/v2/ui/router"
	"github.com/xmhrnx/giode/v2/ui/shortcut"
	"github.com/xmhrnx/giode/v2/ui/state"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// --- Types ---------------------------------------------------------------

type Element = elements.Element

// Context is what an element's Layout gets: the constraints it must
// fit, the display metric, the ops to draw into and the input source
// (Gio's layout.Context). Dimensions is what Layout returns: the size
// it took and its baseline. With these, a custom element needs nothing
// from Gio:
//
//	func (r *Rating) Layout(gtx giode.Context) giode.Dimensions { ... }
type (
	Context     = layout.Context
	Dimensions  = layout.Dimensions
	Constraints = layout.Constraints
)
type Styles = styles.Styles

type Inset = properties.Inset

// Color is a CSS-like color: "#3b82f6", "rgb(59 130 246)", a name, or a
// "theme.*" token that follows the palette.
type Color = properties.Color
type BoxShadow = properties.BoxShadow
type ScrollBar = properties.ScrollBar

type Breakpoint = elements.Breakpoint

// RichTextSpan is one run of a RichText paragraph, made with Span or
// Link.
type RichTextSpan = elements.Span

// MarkdownOptions configures Markdown.
type MarkdownOptions = markdown.Options

type (
	Corners         = properties.Corners
	ColorStop       = properties.ColorStop
	LinearGradient  = properties.LinearGradient
	Transform       = properties.Transform
	StyleTransition = properties.Transition
	Easing          = properties.Easing
	Display         = properties.Display
	Visibility      = properties.Visibility
	TextTransform   = properties.TextTransform
	TextOverflow    = properties.TextOverflow

	// MemoCache caches a subtree's painted output across frames; see
	// Memo.
	PressState       = elements.PressState
	ClickEvent       = elements.ClickEvent
	DragEvent        = elements.DragEvent
	ClickSource      = elements.ClickSource
	MouseButton      = elements.MouseButton
	PressableElement = elements.Pressable

	MemoCache    = elements.MemoCache
	SemanticNode = elements.SemanticNode
	SemanticKind = elements.SemanticKind
	// CheckState, ExpandState and LiveMode are accessibility states of a
	// SemanticNode; SemanticContainer is a container being laid out.
	CheckState        = elements.CheckState
	ExpandState       = elements.ExpandState
	LiveMode          = elements.LiveMode
	SemanticContainer = elements.SemanticContainer
)

// Semantic roles, for SemanticNode.Kind; see accessibility.md.
const (
	SemanticText         = elements.SemanticText
	SemanticButton       = elements.SemanticButton
	SemanticInput        = elements.SemanticInput
	SemanticCheckbox     = elements.SemanticCheckbox
	SemanticSlider       = elements.SemanticSlider
	SemanticSelect       = elements.SemanticSelect
	SemanticTab          = elements.SemanticTab
	SemanticMenuItem     = elements.SemanticMenuItem
	SemanticLink         = elements.SemanticLink
	SemanticImage        = elements.SemanticImage
	SemanticScroll       = elements.SemanticScroll
	SemanticCustom       = elements.SemanticCustom
	SemanticHeading      = elements.SemanticHeading
	SemanticSwitch       = elements.SemanticSwitch
	SemanticRadio        = elements.SemanticRadio
	SemanticProgress     = elements.SemanticProgress
	SemanticGroup        = elements.SemanticGroup
	SemanticList         = elements.SemanticList
	SemanticListItem     = elements.SemanticListItem
	SemanticTable        = elements.SemanticTable
	SemanticRow          = elements.SemanticRow
	SemanticCell         = elements.SemanticCell
	SemanticColumnHeader = elements.SemanticColumnHeader
	SemanticDialog       = elements.SemanticDialog
	SemanticAlert        = elements.SemanticAlert
	SemanticStatus       = elements.SemanticStatus
	SemanticMenu         = elements.SemanticMenu
	SemanticMenuBar      = elements.SemanticMenuBar
	SemanticTabList      = elements.SemanticTabList
	SemanticTabPanel     = elements.SemanticTabPanel
	SemanticTree         = elements.SemanticTree
	SemanticTreeItem     = elements.SemanticTreeItem
	SemanticComboBox     = elements.SemanticComboBox
	SemanticToolbar      = elements.SemanticToolbar
	SemanticRegion       = elements.SemanticRegion
)

// Accessibility states (SemanticNode.Checked, Expanded, Live).
const (
	NotCheckable  = elements.NotCheckable
	Unchecked     = elements.Unchecked
	Checked       = elements.Checked
	Mixed         = elements.Mixed
	NotExpandable = elements.NotExpandable
	Collapsed     = elements.Collapsed
	Expanded      = elements.Expanded
	LiveOff       = elements.LiveOff
	LivePolite    = elements.LivePolite
	LiveAssertive = elements.LiveAssertive
)

var (
	// Accessible lays an element out and adjusts the nodes it reports
	// to screen readers (a text as a heading); AccessibleGroup makes it
	// a container (a region, a list, a toolbar).
	Accessible      = elements.Accessible
	AccessibleGroup = elements.AccessibleGroup
	// RecordSemantic reports a custom component's node;
	// BeginSemanticGroup starts a container around its content.
	RecordSemantic     = elements.RecordSemantic
	BeginSemanticGroup = elements.BeginSemanticGroup
)

// Watch tracks the fields a component caching its own output draws
// from; see MemoCache.LayoutOwn.
type Watch[T comparable] = elements.Watch[T]

// Style value and element types, for declaring variables and
// helpers that take them.
type (
	Align           = properties.Align
	BackgroundFit   = properties.BackgroundFit
	BackgroundImage = properties.BackgroundImage
	Cursor          = properties.Cursor
	FlexDirection   = properties.FlexDirection
	FontStyle       = properties.FontStyle
	FontWeight      = properties.FontWeight
	Justify         = properties.Justify
	MaxLines        = properties.MaxLines
	Overflow        = properties.Overflow
	Position        = properties.Position
	TabWidth        = properties.TabWidth
	TextAlign       = properties.TextAlign
	TextDecoration  = properties.TextDecoration
	Wrap            = properties.Wrap
	Fit             = properties.Fit

	TableElement = elements.TableElement
	BoxElement   = elements.BoxElement
	// KeyframeAnimation plays styles through keyframes on a Box
	// (BoxElement.Animation); Keyframe is one of its steps.
	KeyframeAnimation = elements.KeyframeAnimation
	Keyframe          = elements.Keyframe
	TextElement       = elements.TextElement
	RichTextElement   = elements.RichTextElement
	DividerElement    = elements.DividerElement
	RawFunc           = elements.RawFunc
	Painter           = elements.Painter
	CanvasPath        = elements.Path
	TextAnchor        = elements.TextAnchor
	OutOfFlow         = elements.OutOfFlow
	// ContextMenu is what an element's Context takes: a Menu, or a
	// menu of your own.
	ContextMenu = elements.ContextMenu
	// Contextual gives a custom element Context; see extending.md.
	Contextual = elements.Contextual
)

type Tab = tabs.Tab

// DocTab is one document's tab in DocTabs; DocTabsElement the strip.
type DocTab = doctabs.Tab

// DataGridColumn is one of a DataGrid's columns; DataGridElement the
// grid, DataGridSortKey a level of its sort.
type DataGridColumn = datagrid.Column
type DataGridElement = datagrid.DataGrid

// Platform is a set of platforms, for OnlyOn and IsPlatform;
// PlatformViews an element per platform, for ByPlatform.
type Platform = platform.Platform
type PlatformViews = platform.Views

const (
	// The platforms; combine them with |. PlatformLinux includes other
	// Unix desktops; PlatformDesktop is Windows, macOS and Linux,
	// PlatformMobile Android and iOS.
	PlatformWindows = platform.Windows
	PlatformMacOS   = platform.MacOS
	PlatformLinux   = platform.Linux
	PlatformAndroid = platform.Android
	PlatformIOS     = platform.IOS
	PlatformWeb     = platform.Web
	PlatformDesktop = platform.Desktop
	PlatformMobile  = platform.Mobile
	// CurrentPlatform is the platform the app was built for: a
	// constant.
	CurrentPlatform = platform.Current
)

// DraggableElement is content that can be dragged (Draggable);
// DropTargetElement an area drags can be dropped on (DropTarget). See
// the dnd package.
type DraggableElement = dnd.Draggable
type DropTargetElement = dnd.DropTarget

// DragState is a Draggable's state for its content, DropState a
// DropTarget's; DropEvent is a drop, DragResult how a drag ended.
type DragState = dnd.DragState
type DropState = dnd.DropState
type DropEvent = dnd.DropEvent
type DragResult = dnd.DragResult

// DragSourceStyle is how a dragged Draggable shows in its place;
// DragAxis limits its preview's movement.
type DragSourceStyle = dnd.SourceStyle

// DragExportData is what a Draggable gives other applications when it's
// dragged out of the window (Export): files, text.
type DragExportData = dnd.ExportData

// DroppedFiles is the payload of files dragged in from other
// applications, for drop targets (Config.FileDropTargets).
type DroppedFiles = dnd.Files
type DragAxis = dnd.Axis

// DragAccept returns a DropTarget.Accept predicate for payloads of
// type T.
func DragAccept[T any]() func(payload any) bool { return dnd.AcceptType[T]() }

// DragPayload returns a drop's payload as a T.
func DragPayload[T any](payload any) (T, bool) { return dnd.As[T](payload) }

// MoveItem moves s[from] to insertion slot to (a DropEvent's Index for
// a drop in its own list) and returns the index it lands at.
func MoveItem[T any](s []T, from, to int) int { return dnd.Move(s, from, to) }

// InsertItem inserts v at slot i and returns the slice; RemoveItem
// removes s[i].
func InsertItem[T any](s []T, i int, v T) []T { return dnd.Insert(s, i, v) }

// RemoveItem: see InsertItem.
func RemoveItem[T any](s []T, i int) []T { return dnd.Remove(s, i) }

const (
	// DragSourceDim fades a dragged Draggable in its place (the
	// default), DragSourceHide leaves its space empty, DragSourceKeep
	// draws it as it is.
	DragSourceDim  = dnd.SourceDim
	DragSourceHide = dnd.SourceHide
	DragSourceKeep = dnd.SourceKeep
	// DragAxisVertical and DragAxisHorizontal: a list's axis
	// (DropTarget.List), or the one a preview keeps to
	// (Draggable.LockAxis).
	DragAxisBoth       = dnd.AxisBoth
	DragAxisVertical   = dnd.AxisVertical
	DragAxisHorizontal = dnd.AxisHorizontal
)

type DataGridSortKey = datagrid.SortKey

// DataGridFilter is a filter on a DataGrid column (SetFilter, OnFilter).
type DataGridFilter = datagrid.ColumnFilter
type DocTabsElement = doctabs.DocTabs

// MenuElement is a Menu: a context menu, a menu bar's menu, or a
// DocTabs tab menu to add items to.
type MenuElement = menu.Menu
type Side = drawer.Side

type Mode = properties.Mode
type Palette = properties.Palette

// Theme names a built-in pair of light and dark palettes.
type Theme = properties.Theme

type AppShellConfig = appshell.Config
type AppShellSlot = appshell.Slot

type ButtonVariant = button.Variant
type ButtonElement = button.Button

// Landmark is a named region skip links jump to; see NewLandmark.
type Landmark = skiplink.Landmark

// SkipLinkElement is the link SkipLink returns.
type SkipLinkElement = skiplink.SkipLink
type IconButtonVariant = iconbutton.Variant

// State is a minimal global-state primitive: an observable value
// readable/writable from anywhere, including a goroutine outside the
// render loop (a network response, a timer), not just from within a
// Layout call. Create it with NewState.
type State[T any] = state.State[T]

// NewState returns a State holding initial.
func NewState[T any](initial T) *State[T] {
	return state.New(initial)
}

// Shortcuts registers app-wide keyboard shortcuts for this frame: call
// it from the view every frame. They fire whatever has focus, unless
// the focused field (or anything else in the UI) takes the key first;
// see OnKey.
//
//	giode.Shortcuts(
//		giode.Shortcut("Mod+T", newTab),
//		giode.Shortcut("Mod+,", openSettings),
//		giode.Shortcut("F5", refresh),
//	)
func Shortcuts(list ...KeyShortcut) {
	// Name the shortcuts' keys too: Gio gives Tab and Shift+Tab only to
	// a listener that names them, and moves the focus otherwise.
	named := make([]elements.NamedKey, len(list))
	for i, s := range list {
		named[i] = elements.NamedKey{Name: s.Name, Mods: s.Mods}
	}
	elements.OnKey(func(e key.Event) bool { return shortcut.Handle(e, list) }, named...)
}

// KeyShortcut is a keyboard shortcut made with Shortcut.
type KeyShortcut = shortcut.Shortcut

// NamedKey is a key, with exactly the modifiers to hold, that an OnKey
// handler asks for by name: Tab and Shift+Tab reach only a handler that
// names them. See OnKey.
type NamedKey = elements.NamedKey

// Keyed returns the state stored under (scope, key), creating it with
// init the first time - persistent per-item state (a Pressable, a text
// field) for lists that change at runtime. Entries not asked for in a
// while are dropped, so removed items don't leak. Use stable keys
// (IDs), not indexes.
func Keyed[T any](scope, key any, init func() T) T {
	return elements.Keyed(scope, key, init)
}

// KeyedCache is a typed map of per-item state that drops entries not
// asked for in a while; hold one in a stateful component.
type KeyedCache[K comparable, V any] = elements.KeyedCache[K, V]

// NewKeyedCache returns an empty KeyedCache.
func NewKeyedCache[K comparable, V any]() *KeyedCache[K, V] {
	return elements.NewKeyedCache[K, V]()
}

var (
	// ForgetKeyed drops a Keyed entry right away.
	ForgetKeyed = elements.ForgetKeyed
	// SetKeyedRetention sets how many frames Keyed entries survive
	// without being asked for.
	SetKeyedRetention = elements.SetKeyedRetention
)

// NamedState returns a State registered under name, so tooling - the
// MCP server's state_list/state_set tools - can read and set it. T
// must be JSON-encodable for that.
func NamedState[T any](name string, initial T) *State[T] {
	return state.Named(name, initial)
}

const (
	VariantContained = button.VariantContained
	VariantOutlined  = button.VariantOutlined
	VariantGhost     = button.VariantGhost

	IconButtonContained = iconbutton.VariantContained
	IconButtonOutlined  = iconbutton.VariantOutlined
	IconButtonGhost     = iconbutton.VariantGhost
)

type Router = router.Router
type Route = router.Route

// --- Elements ------------------------------------------------------------

// Row lays children out horizontally, vertically centered by default.
// Use AlignStart for a top-aligned row.
func Row(st Styles, children ...Element) *BoxElement {
	if st.Align == "" {
		st.Align = AlignCenter
	}
	return elements.Row(st, children...)
}

var (
	Box = elements.Box
	// Keyframes returns a keyframe animation through frames, for
	// BoxElement.Animation.
	Keyframes = elements.Keyframes
	Stack     = elements.Stack
	// Grid lays children out on a grid; see elements.Grid.
	Grid = elements.Grid
	// GridSpan places a grid's child across n tracks, wherever there's
	// room; GridCell from a 1-based track across span tracks. They go
	// in its GridColumn and GridRow.
	GridSpan = properties.Span
	GridCell = properties.Cell
	Text     = elements.Text
	Raw      = elements.Raw
	// Intl returns the translation of key in the app's locale with data
	// filled into its {placeholders}: a map, a struct or name, value
	// pairs; a "count" picks plural forms. Turn translations on with
	// Config.Intl. See i18n.Intl.
	Intl = i18n.Intl
	// SetLocale switches the app's locale ("fa", "pt-BR"); the UI
	// redraws in it.
	SetLocale = i18n.SetLocale
	// Locale returns the app's locale.
	Locale = i18n.Locale
	// Locales lists the locales with messages loaded.
	Locales = i18n.Locales
	// Canvas is an element drawn with a Painter: shapes, arcs, rings,
	// sectors and paths in dp; see elements.Canvas.
	Canvas = elements.Canvas

	Divider = elements.Divider
	// RichText lays out differently styled spans as one wrapping
	// paragraph; see elements.RichText.
	RichText = elements.RichText
	// Span is a run of text in a RichText; Link a tappable one.
	Span = elements.SpanText
	Link = elements.Link
	// SpanElement sets an element, such as an inline formula, in a
	// RichText's line; see elements.SpanElement.
	SpanElement = elements.SpanElement
	// Markdown renders Markdown as giode elements; see markdown.New.
	Markdown = markdown.New
	// MarkdownFetchImage loads images for MarkdownOptions.LoadImage:
	// URLs, data: URIs and files; see markdown.FetchImage.
	MarkdownFetchImage = markdown.FetchImage
	Responsive         = elements.Responsive
	// ActiveBreakpoint returns the name of the breakpoint the innermost
	// enclosing Responsive matched.
	ActiveBreakpoint = elements.ActiveBreakpoint
	// Compact reports whether the innermost enclosing Responsive matched
	// a breakpoint named "compact".
	Compact = elements.Compact
	// HandleBack registers a handler for the system Back button for the
	// current frame; see elements.HandleBack.
	HandleBack = elements.HandleBack
	// OnKey registers, for this frame, a handler for the keys nothing
	// else took (app shortcuts); see elements.OnKey.
	OnKey = elements.OnKey
	// NoInset is an explicit zero Padding or Margin: an all-zero Inset
	// means unset (Merge keeps the base's, components use their default).
	NoInset = properties.NoInset
	// Shortcut returns a keyboard shortcut ("Mod+T", "Ctrl+Shift+P",
	// "F5") running action; Mod is Command on macOS, Ctrl elsewhere.
	// Register shortcuts with Shortcuts. See package shortcut.
	Shortcut = shortcut.New
	// FormatShortcut writes a shortcut spec the way this platform
	// shows it: "⇧⌘T" on macOS, "Ctrl+Shift+T" elsewhere.
	FormatShortcut = shortcut.Format
	// TouchInput reports whether the user is interacting by touch.
	TouchInput = elements.TouchInput

	// Pressable makes any content clickable; its content is rebuilt
	// with the current PressState so it can restyle itself.
	Pressable = elements.NewPressable

	// Memo caches the output of build under key, rebuilding only when
	// its deps, the States it reads, its constraints or the theme
	// change - see elements.MemoCache for the full rules.
	Memo = elements.Memo
	// SelectionArea makes the Text, RichText and Markdown inside its
	// child selectable as one, across elements, like a web page.
	SelectionArea = elements.SelectionArea

	// NewMemoCache returns a cache to hold in a stateful component.
	NewMemoCache = elements.NewMemoCache
	// InvalidateCaches forces every Memo to rebuild on the next frame.
	InvalidateCaches = elements.InvalidateCaches

	// AfterLayout runs a function once the current frame's layout is
	// done, on the UI goroutine - for handlers that change the model
	// the frame is still reading.
	AfterLayout = elements.AfterLayout
	// DisplayScale returns the display's pixels per dp as of the last
	// frame; DpToPx and PxToDp convert with it. Safe from anywhere.
	DisplayScale = elements.DisplayScale
	DpToPx       = elements.DpToPx
	PxToDp       = elements.PxToDp

	Table       = elements.Table
	TableHeader = elements.TableHeader
	TableRow    = elements.TableRow
	TableCell   = elements.TableCell
)

// --- Components -----------------------------------------------------------

var (
	Button = button.New
	// CopyButton copies text to the clipboard when clicked and briefly
	// shows a check mark.
	CopyButton = copybutton.New
	IconButton = iconbutton.New
	Tabs       = tabs.New
	// DocTabs is a strip of document tabs the app adds, removes and
	// renames, with close buttons and unsaved dots; see doctabs.New.
	DocTabs = doctabs.New
	// DataGrid is a virtualized table for large data sets; see
	// datagrid.New.
	DataGrid = datagrid.New
	// NewLandmark returns a named region of the window - the main
	// content, the navigation - that skip links jump to and screen
	// readers move between; see skiplink.Landmark.
	NewLandmark = skiplink.NewLandmark
	// SkipLink is a link that shows only while keyboard-focused and
	// moves the focus into a Landmark; see skiplink.SkipLink.
	SkipLink = skiplink.New
	// OnlyOn shows what its builder makes on some platforms only, and
	// nothing elsewhere; see platform.OnlyOn.
	OnlyOn = platform.OnlyOn
	// ByPlatform shows the current platform's element of a
	// PlatformViews; see platform.ByPlatform.
	ByPlatform = platform.ByPlatform
	// IsPlatform reports whether the app runs on one of a set of
	// platforms.
	IsPlatform = platform.Is
	// Draggable is content that can be dragged to a DropTarget,
	// carrying a payload; see dnd.NewDraggable.
	Draggable = dnd.NewDraggable
	// DropTarget is an area drags can be dropped on; see
	// dnd.NewDropTarget.
	DropTarget = dnd.NewDropTarget
	// DropListItem makes an element item index of the innermost list
	// DropTarget, for its insertion slots; see dnd.ListItem.
	DropListItem = dnd.ListItem
	// Dragging reports whether a drag is in progress; CancelDrag ends
	// it.
	Dragging   = dnd.Dragging
	CancelDrag = dnd.Cancel
	// CanDragOut reports whether drags can leave the window on this
	// platform (Draggable.Export).
	CanDragOut = dnd.CanExport
	Scroll     = scroll.New
	// Swipeable makes a row reveal actions when swiped sideways; see
	// swipeable.New.
	Swipeable = swipeable.New
	// Zoomable pinch-zooms and pans its content - a page, a photo, a
	// crop editor - with a double tap and Ctrl+wheel too; see zoom.New.
	Zoomable = zoom.New
	// Sheet is a modal bottom sheet, or with Adaptive a centered
	// dialog on wide screens; see sheet.New.
	Sheet = sheet.New
	// Chip is a small rounded label for filters and tags; Badge a
	// counter or dot; Avatar a picture or initials in a circle.
	Chip   = chip.New
	Badge  = badge.New
	Avatar = avatar.New
	Drawer = drawer.New
	Dialog = dialog.New
	Menu   = menu.New
	// MenuBar groups menus into a menu bar (File, Edit, View): once one
	// is open, moving onto another's trigger switches to it; see
	// menu.Bar.
	MenuBar = menu.NewBar

	Progress   = progress.Progress
	Spinner    = spinner.Spinner
	Image      = imageutil.New
	Tooltip    = tooltip.New
	Accordion  = accordion.New
	Pagination = pagination.New

	H1 = title.H1
	H2 = title.H2
	H3 = title.H3
	H4 = title.H4
	H5 = title.H5
	H6 = title.H6
)

// InputAPI groups the constructors for components whose purpose is
// collecting a value from the user.
type InputAPI struct {
	// Text creates a single-line text field.
	Text func(placeholder string, st ...Styles) *input.Input
	// Checkbox creates a checkbox. label is optional: pass "" for a
	// bare checkbox with no label.
	Checkbox func(label string, st ...Styles) *checkbox.Checkbox
	// Slider creates a horizontal slider in the range [0, 1].
	Slider func(st ...Styles) *slider.Slider
	// Select creates a dropdown choosing among options.
	Select func(st Styles, options ...string) *dropdown.Select
	// AutoComplete creates a text field with a filtered suggestion
	// list.
	AutoComplete func(placeholder string, options []string, st ...Styles) *autocomplete.AutoComplete
	// Switch creates an on/off switch with an animated knob. label is
	// optional.
	Switch func(label string, st ...Styles) *toggle.Switch
	// Segmented creates a segmented control choosing among options.
	Segmented func(options ...string) *segmented.Control
	// Number creates a numeric field between − and + steppers; set its
	// Range, Step and Decimals.
	Number func(value float64, st ...Styles) *numberinput.NumberInput
	// Color creates a color picker - saturation and brightness square,
	// hue bar, optional alpha bar, hex field and preset swatches -
	// showing value ("#3366FF").
	Color func(value string, st ...Styles) *colorpicker.ColorPicker
	// Date creates a date field with a calendar popover; typed dates
	// follow the locale's order.
	Date func(st ...Styles) *datepicker.DatePicker
	// DateRange creates start and end date fields with a two-month
	// calendar.
	DateRange func(st ...Styles) *datepicker.DateRangePicker
	// Time creates a time field with a list of times.
	Time func(st ...Styles) *datepicker.TimePicker
	// DateTime creates a date field and a time field together.
	DateTime func() *datepicker.DateTimeField
}

// Input groups the form-control constructors that collect user
// input: Input.Text, Input.Checkbox, Input.Slider, Input.Select and
// Input.AutoComplete.
var Input = InputAPI{
	Text:         input.New,
	Checkbox:     checkbox.New,
	Slider:       slider.New,
	Select:       dropdown.New,
	AutoComplete: autocomplete.New,
	Switch:       toggle.New,
	Segmented:    segmented.New,
	Number:       numberinput.New,
	Color:        colorpicker.New,
	Date:         datepicker.New,
	DateRange:    datepicker.NewRange,
	Time:         datepicker.NewTime,
	DateTime:     datepicker.NewDateTime,
}

// CalendarView creates a calendar of events by month, week, day or
// agenda; see calendarview.CalendarView.
var CalendarView = calendarview.New

// CalendarEvent is an event a CalendarView shows.
type CalendarEvent = calendarview.Event

// CalendarMode is what a CalendarView shows.
type CalendarMode = calendarview.Mode

// CalendarViewElement is CalendarView's type.
type CalendarViewElement = calendarview.CalendarView

// Chart creates a chart of a kind; see chart.Chart.
var Chart = chart.New

// Sparkline draws a small line of values without axes.
var Sparkline = chart.Sparkline

// ChartTimeX converts a time to a ChartPoint X on a time axis.
var ChartTimeX = chart.TimeX

// FormatNumber writes a number compactly: 1.2k, 3.4M.
var FormatNumber = chart.FormatNumber

// Chart types.
type (
	ChartElement = chart.Chart
	ChartKind    = chart.Kind
	ChartSeries  = chart.Series
	ChartPoint   = chart.Point
	ChartAxis    = chart.Axis
	ChartBand    = chart.Band
	ChartLegend  = chart.LegendPos
)

// Chart kinds.
const (
	ChartLine          = chart.Line
	ChartArea          = chart.Area
	ChartBar           = chart.Bar
	ChartHorizontalBar = chart.HorizontalBar
	ChartScatter       = chart.Scatter
	ChartPie           = chart.Pie
	ChartDonut         = chart.Donut
	ChartFunnel        = chart.Funnel
	ChartGauge         = chart.Gauge
	ChartHeatmap       = chart.Heatmap
)

// Chart legend positions.
const (
	ChartLegendAuto   = chart.LegendAuto
	ChartLegendNone   = chart.LegendNone
	ChartLegendTop    = chart.LegendTop
	ChartLegendBottom = chart.LegendBottom
)

// RichEditor creates a rich text editor; see richedit.RichEditor. Its
// document model is package richdoc.
var RichEditor = richedit.New

// RichEditorElement is RichEditor's type.
type RichEditorElement = richedit.RichEditor

// RichSuggestion is an entry of a RichEditor suggestion list.
type RichSuggestion = richedit.Suggestion

// What Enter does in a RichEditor.
const (
	RichSubmitNone     = richedit.SubmitNone
	RichSubmitEnter    = richedit.SubmitEnter
	RichSubmitShortcut = richedit.SubmitShortcut
)

const (
	CalendarMonth  = calendarview.Month
	CalendarWeek   = calendarview.Week
	CalendarDay    = calendarview.Day
	CalendarAgenda = calendarview.Agenda
)

// DateCalendar creates a month calendar to pick a day or a range from;
// see datepicker.DateCalendar.
var DateCalendar = datepicker.NewCalendar

// TimeOfDay is a time on a clock, what a time field holds.
type TimeOfDay = datepicker.TimeOfDay

// DatePickerElement and the others are the date and time fields' types.
type (
	DatePickerElement      = datepicker.DatePicker
	DateRangePickerElement = datepicker.DateRangePicker
	TimePickerElement      = datepicker.TimePicker
	DateTimeFieldElement   = datepicker.DateTimeField
	DateCalendarElement    = datepicker.DateCalendar
)

// SheetMode selects when a Select opens as a bottom sheet; see
// dropdown.Select.Sheet.
type SheetMode = dropdown.SheetMode

const (
	SheetNever   = dropdown.SheetNever
	SheetCompact = dropdown.SheetCompact
	SheetAlways  = dropdown.SheetAlways
)

// ScrollAxis selects the directions a Scroll scrolls in, and
// ScrollAnchor where it keeps growing content; see scroll.Scroll.Axis
// and Anchor.
type (
	ScrollAxis   = scroll.Axis
	ScrollAnchor = scroll.Anchor
)

const (
	Vertical     = scroll.Vertical
	Horizontal   = scroll.Horizontal
	AnchorTop    = scroll.AnchorTop
	AnchorBottom = scroll.AnchorBottom
)

// SubmitMode selects which keys submit an Input; see
// input.Input.SubmitOn.
type SubmitMode = input.SubmitMode

const (
	SubmitDefault          = input.SubmitDefault
	SubmitEnter            = input.SubmitEnter
	SubmitEnterUnlessShift = input.SubmitEnterUnlessShift
	SubmitNever            = input.SubmitNever
)

// Detent is a height a Sheet rests at.
type Detent = sheet.Detent

const (
	DetentFit    = sheet.DetentFit
	DetentMedium = sheet.DetentMedium
	DetentLarge  = sheet.DetentLarge
)

// SwipeAction is a button revealed behind a Swipeable row.
type SwipeAction = swipeable.Action

// Keyboard selects the on-screen keyboard for Input.Text fields; see
// input.Input.Keyboard.
type Keyboard = input.Keyboard

const (
	KeyboardText    = input.KeyboardText
	KeyboardNumeric = input.KeyboardNumeric
	KeyboardEmail   = input.KeyboardEmail
	KeyboardURL     = input.KeyboardURL
	KeyboardPhone   = input.KeyboardPhone
)

const (
	SideLeft  = drawer.Left
	SideRight = drawer.Right
	// SideStart and SideEnd follow the reading direction: left and
	// right, swapped in a right-to-left locale.
	SideStart = drawer.Start
	SideEnd   = drawer.End
)

// --- Icons ----------------------------------------------------------------

// Giode bundles no icon set: load the icons your app uses from SVG
// files (or path data, IconVG, images) and, optionally, register them
// by name.
var (
	// IconSVG renders raw SVG path data on a 24x24 viewBox.
	IconSVG = icon.SVG
	// IconSVGEvenOdd is IconSVG with fill-rule="evenodd": inner
	// subpaths cut holes whichever way they run.
	IconSVGEvenOdd = icon.SVGEvenOdd
	// IconSVGCustom renders raw SVG path data on a custom viewBox.
	IconSVGCustom = icon.SVGCustom
	// IconSVGStroke strokes raw SVG path data (outline icon sets).
	IconSVGStroke = icon.SVGStroke
	IconImage     = icon.Image
	IconIconVG    = icon.IconVG
	LoadIconVG    = icon.LoadIconVG

	// LoadIconSVG parses a whole .svg file's bytes; call .Icon(st...)
	// on the result to render it.
	LoadIconSVG = icon.LoadSVG
	// MustLoadIconSVG is LoadIconSVG, panicking on error - convenient
	// for bytes known at compile time, e.g. via go:embed.
	MustLoadIconSVG = icon.MustLoadSVG
	// LoadIconSVGFile and LoadIconSVGFS read and parse an .svg file
	// from disk or from an fs.FS (such as an embed.FS).
	LoadIconSVGFile = icon.LoadSVGFile
	LoadIconSVGFS   = icon.LoadSVGFS

	// RegisterIcon, RegisterIconSVG, RegisterIconsFS and
	// RegisterIconsDir add icons to the default registry; Icon renders
	// one by name.
	RegisterIcon     = icon.Register
	RegisterIconSVG  = icon.RegisterSVG
	RegisterIconsFS  = icon.RegisterFS
	RegisterIconsDir = icon.RegisterDir
	LookupIcon       = icon.Lookup
	IconNames        = icon.Names
	// Icon renders a registered icon; an unknown name renders as empty
	// space of the icon's size.
	Icon = icon.Named
)

type (
	IconDocument = icon.Document
	IconSource   = icon.Source
	IconPath     = icon.Path
	IconRegistry = icon.Registry
)

// --- Fonts ----------------------------------------------------------------

var (
	UseGofont     = fonts.UseGofont
	RegisterFonts = fonts.Register
	// RegisterFont adds TTF, OTF, TTC or WOFF font files by family, weight
	// and style; see fonts.RegisterFont.
	RegisterFont = fonts.RegisterFont
	// SetDefaultFont makes a registered family the font of all text
	// without a FontFamily, Giode's components included; see
	// fonts.SetDefaultFont and Config.Font.
	SetDefaultFont = fonts.SetDefaultFont
)

// FontFile is a font file for RegisterFont.
type FontFile = fonts.File

// --- Colors and insets -----------------------------------------------------

var (
	HexColor = properties.HexColor
	// Mix blends two colors in sRGB space, like CSS; see properties.Mix.
	Mix = properties.Mix
	// ParseColor validates any CSS color (hex, rgb(), hsl(), named).
	ParseColor = properties.ParseColor
	// ParseStyles builds a typed Styles value from the same strings accepted in GOX.
	ParseStyles = styles.ParseStyles
	// RegisterStyleImage binds a GOX BackgroundImage name to a decoded image.
	RegisterStyleImage = styles.RegisterStyleImage

	// Linear builds a linear gradient for Styles.BackgroundGradient.
	Linear = properties.Linear

	UniformCorners = properties.UniformCorners
	TopCorners     = properties.TopCorners
	BottomCorners  = properties.BottomCorners

	UniformInset   = properties.UniformInset
	SymmetricInset = properties.SymmetricInset
)

// --- Theming ---------------------------------------------------------------

const (
	ThemeSlate    = properties.ThemeSlate
	ThemeOcean    = properties.ThemeOcean
	ThemeForest   = properties.ThemeForest
	ThemeEmber    = properties.ThemeEmber
	ThemeRose     = properties.ThemeRose
	ThemeIris     = properties.ThemeIris
	ThemeSand     = properties.ThemeSand
	ThemeGraphite = properties.ThemeGraphite

	ModeLight = properties.ModeLight
	ModeDark  = properties.ModeDark
)

var (
	// Themes lists the available presets, starting with the default.
	Themes = properties.Themes
	// SetTheme replaces both palettes without changing the mode.
	SetTheme = properties.SetTheme
	// SetMode switches the active color mode, changing what every
	// "theme.*" color token (e.g. Styles{Background: "theme.surface"})
	// resolves to on the next frame.
	SetMode = properties.SetMode
	// CurrentMode returns the active color mode (ModeLight by
	// default).
	CurrentMode = properties.CurrentMode
	// SetPalette replaces the palette used for mode m, changing what
	// every "theme.*" color token resolves to while that mode is
	// active. Start from DefaultLightPalette/DefaultDarkPalette to
	// override just a few fields.
	SetPalette = properties.SetPalette
	// SetThemeColor names an app color for one mode: "theme.<name>"
	// resolves to it while that mode is active (see Palette.Custom).
	SetThemeColor = properties.SetThemeColor
	// ToggleMode switches between light and dark mode.
	ToggleMode = properties.ToggleMode
	// CurrentPalette returns the palette of the active mode.
	CurrentPalette = properties.CurrentPalette
)

// DefaultLightPalette and DefaultDarkPalette are the built-in
// palettes for ModeLight/ModeDark, in effect until SetPalette
// overrides one of them.
var (
	DefaultLightPalette = properties.DefaultLightPalette
	DefaultDarkPalette  = properties.DefaultDarkPalette
)

// --- Title bar ----------------------------------------------------------------

// TitleBar returns a custom window title bar for a frameless window:
// a drag handle with the title, optional icon and menus, and
// minimize/maximize/close buttons. Pass the *App:
//
//	app := giode.New(giode.Config{Frameless: true, Resizable: true})
//	bar := giode.TitleBar(app, "My app")
var TitleBar = titlebar.New

// TitleBarSystemVariant is the title bar look of the system the app runs
// on: TitleBarMac on macOS, TitleBarGNOME or TitleBarKDE on Linux (from
// the desktop it runs in), TitleBarWindows elsewhere.
var TitleBarSystemVariant = titlebar.SystemVariant

// TitleBarFlex marks a leading or trailing title bar element, such as
// a DocTabs strip, as flexible: it shrinks to the room left, down to
// min dp (120 when 0), rather than going into the overflow button's
// panel, which takes the other elements first.
//
//	bar.Leading(menus, giode.TitleBarFlex(tabs, 0))
var TitleBarFlex = titlebar.Flex

type (
	TitleBarVariant   = titlebar.Variant
	TitleBarButton    = titlebar.Button
	TitleBarWindow    = titlebar.Window
	TitleBarPlacement = titlebar.TitlePlacement
	// TitleBarFullscreener is a TitleBarWindow that can go full screen,
	// as *App and *PortalWindow can: TitleBarMac's green button then
	// enters full screen, and Option-click zooms.
	TitleBarFullscreener = titlebar.Fullscreener
)

const (
	TitleBarWindows = titlebar.VariantWindows
	TitleBarMac     = titlebar.VariantMac
	TitleBarGNOME   = titlebar.VariantGNOME
	TitleBarKDE     = titlebar.VariantKDE

	TitleBarMinimize = titlebar.ButtonMinimize
	TitleBarMaximize = titlebar.ButtonMaximize
	TitleBarClose    = titlebar.ButtonClose

	// Where the title goes; see TitleBar.TitlePlacement.
	TitleBarTitleAuto   = titlebar.TitleAuto
	TitleBarTitleStart  = titlebar.TitleStart
	TitleBarTitleCenter = titlebar.TitleCenter
)

// --- Tree view ----------------------------------------------------------------------

// TreeView is a virtualized, keyboard-navigable tree. It owns
// expansion and selection by key and draws indentation, arrows and
// selection; the row function draws only each node's content.
var TreeView = treeview.New

type (
	TreeViewElement = treeview.Tree
	TreeNode        = treeview.Node
	TreeRowState    = treeview.RowState
)

// --- Toasts -----------------------------------------------------------------------

// Toaster shows small notifications in a corner of the window that
// disappear on their own. Lay it out once per frame anywhere; call
// Show from any goroutine.
var Toaster = toaster.New

type (
	ToasterElement = toaster.Toaster
	ToastKind      = toaster.Kind
	ToastPlacement = toaster.Placement
)

const (
	ToastInfo    = toaster.Info
	ToastSuccess = toaster.Success
	ToastWarning = toaster.Warning
	ToastError   = toaster.Error

	ToastBottomRight  = toaster.BottomRight
	ToastBottomLeft   = toaster.BottomLeft
	ToastBottomCenter = toaster.BottomCenter
	ToastTopRight     = toaster.TopRight
	ToastTopLeft      = toaster.TopLeft
	ToastTopCenter    = toaster.TopCenter
	// ToastBottomEnd (the default), ToastBottomStart, ToastTopEnd and
	// ToastTopStart follow the reading direction.
	ToastBottomEnd   = toaster.BottomEnd
	ToastBottomStart = toaster.BottomStart
	ToastTopEnd      = toaster.TopEnd
	ToastTopStart    = toaster.TopStart
)

// Placement is the side of its trigger a tooltip (or any portal placed
// with elements.RegisterPortalAround) goes.
type Placement = elements.Placement

const (
	// PlaceAuto puts it below the trigger, or above when it doesn't fit.
	PlaceAuto  = elements.PlaceAuto
	PlaceBelow = elements.PlaceBelow
	PlaceAbove = elements.PlaceAbove
)

// --- Virtual list ---------------------------------------------------------------

// LazyGrid lays out as many columns of minCellWidth dp as fit and builds
// only the visible cells. Gap separates cells. Call CellHeight for a fixed
// height instead of square cells.
//
//	grid := giode.LazyGrid(count, 160, thumbnail, giode.Styles{Gap: 8})
var LazyGrid = virtuallist.NewGrid

// LazyGridElement is the scrollable grid returned by LazyGrid.
type LazyGridElement = virtuallist.List

// VirtualList is a vertical list of equal-height rows (height in dp)
// that only builds the rows in or near the viewport:
//
//	list := giode.VirtualList(func() int { return len(rows) }, 32,
//		func(i int) giode.Element { return rowView(rows[i]) })
var VirtualList = virtuallist.New

type (
	VirtualListElement = virtuallist.List
	ScrollAlign        = virtuallist.Align
)

const (
	ScrollAlignNearest = virtuallist.AlignNearest
	ScrollAlignStart   = virtuallist.AlignStart
	ScrollAlignCenter  = virtuallist.AlignCenter
	ScrollAlignEnd     = virtuallist.AlignEnd
)

// --- Licenses ---------------------------------------------------------------

// LicensesView lists the open-source licenses of the app's modules, from
// the JSON giode licenses writes; a row per module expands to its text.
var LicensesView = licenses.New

// --- Lazy list ------------------------------------------------------------------

// LazyList is a vertical list of rows of any height, identified by
// keys, that only builds the rows in or near the viewport. It keeps its
// place when rows above change, and can stick to the end like a chat:
//
//	list := giode.LazyList(
//		func() int { return len(msgs) },
//		func(i int) any { return msgs[i].ID },
//		func(i int) giode.Element { return messageRow(msgs[i]) },
//	).Anchor(giode.LazyAnchorBottom)
var LazyList = lazylist.New

type (
	LazyListElement = lazylist.List
	LazyAnchor      = lazylist.Anchor
	LazyAlign       = lazylist.Align
)

const (
	LazyAnchorTop    = lazylist.AnchorTop
	LazyAnchorBottom = lazylist.AnchorBottom
	LazyAlignStart   = lazylist.AlignStart
	LazyAlignCenter  = lazylist.AlignCenter
	LazyAlignEnd     = lazylist.AlignEnd
)

// --- Transitions ----------------------------------------------------------------

// Transition animates a component in and out. It takes the component,
// the effect (combine kinds with |), the duration and a CSS-style
// easing:
//
//	panel := giode.Transition(content, giode.FadeUp, giode.TransitionNormal, giode.EaseOut)
//	giode.Button("Toggle").OnClick(panel.Toggle)
var Transition = transition.New

type (
	TransitionKind    = transition.Kind
	TransitionElement = transition.Transition
)

const (
	Fade          = transition.Fade
	SlideUp       = transition.SlideUp
	SlideDown     = transition.SlideDown
	SlideLeft     = transition.SlideLeft
	SlideRight    = transition.SlideRight
	Enlarge       = transition.Enlarge
	Shrink        = transition.Shrink
	Rotate        = transition.Rotate
	Collapse      = transition.Collapse
	CollapseWidth = transition.CollapseWidth
	FadeUp        = transition.FadeUp
	Zoom          = transition.Zoom
	Pop           = transition.Pop

	TransitionFast   = transition.Fast
	TransitionNormal = transition.Normal
	TransitionSlow   = transition.Slow
)

// --- AppShell ---------------------------------------------------------------

var (
	// AppShell returns a full-window layout: Header/Navbar/Aside/Footer
	// (each optional, via AppShellConfig) are fixed to their respective
	// edges, and Main fills the remaining space, offset by whichever of
	// them are present.
	AppShell = appshell.New
	// Header, Navbar, Aside and Footer build an AppShellConfig field -
	// AppShellConfig{Header: giode.Header(60, ...), ...}.
	Header = appshell.Header
	Navbar = appshell.Navbar
	Aside  = appshell.Aside
	Footer = appshell.Footer
	// Main wraps an AppShell's main content area.
	Main = appshell.Main
	// Section groups content inside a Navbar/Aside as a scrollable
	// area.
	Section = appshell.Section
)

// --- Routing ---------------------------------------------------------------

var NewRouter = router.New

// --- Component kit -----------------------------------------------------------

var (
	Scale    = kit.Scale
	Hovered  = kit.Hovered
	Pressed  = kit.Pressed
	Alpha    = kit.Alpha
	ClampPos = kit.ClampPos
)

// OverlayMargin is the default distance kept between an overlay and
// the window edges.
const OverlayMargin = kit.Margin

// --- Style constants ---------------------------------------------------------

const (
	FlexDirectionRow    = properties.FlexDirectionRow
	FlexDirectionColumn = properties.FlexDirectionColumn

	WrapNoWrap = properties.WrapNoWrap
	WrapWrap   = properties.WrapWrap

	AlignStart   = properties.AlignStart
	AlignCenter  = properties.AlignCenter
	AlignEnd     = properties.AlignEnd
	AlignStretch = properties.AlignStretch
	// AlignBaseline lines a row's children up on their baselines.
	AlignBaseline = properties.AlignBaseline

	JustifyStart        = properties.JustifyStart
	JustifyCenter       = properties.JustifyCenter
	JustifyEnd          = properties.JustifyEnd
	JustifySpaceBetween = properties.JustifySpaceBetween
	JustifySpaceAround  = properties.JustifySpaceAround
	JustifySpaceEvenly  = properties.JustifySpaceEvenly

	TextAlignStart  = properties.TextAlignStart
	TextAlignCenter = properties.TextAlignCenter
	TextAlignEnd    = properties.TextAlignEnd

	FontWeightThin       = properties.FontWeightThin
	FontWeightExtraLight = properties.FontWeightExtraLight
	FontWeightLight      = properties.FontWeightLight
	FontWeightNormal     = properties.FontWeightNormal
	FontWeightMedium     = properties.FontWeightMedium
	FontWeightSemiBold   = properties.FontWeightSemiBold
	FontWeightBold       = properties.FontWeightBold
	FontWeightExtraBold  = properties.FontWeightExtraBold
	FontWeightBlack      = properties.FontWeightBlack

	FontStyleNormal = properties.FontStyleNormal
	FontStyleItalic = properties.FontStyleItalic

	CursorDefault    = properties.CursorDefault
	CursorNone       = properties.CursorNone
	CursorText       = properties.CursorText
	CursorPointer    = properties.CursorPointer
	CursorCrosshair  = properties.CursorCrosshair
	CursorGrab       = properties.CursorGrab
	CursorGrabbing   = properties.CursorGrabbing
	CursorNotAllowed = properties.CursorNotAllowed
	CursorWait       = properties.CursorWait
	CursorProgress   = properties.CursorProgress
	CursorMove       = properties.CursorMove
	CursorVertical   = properties.CursorVertical
	CursorColResize  = properties.CursorColResize
	CursorRowResize  = properties.CursorRowResize
	CursorEWResize   = properties.CursorEWResize
	CursorNSResize   = properties.CursorNSResize
	CursorNESWResize = properties.CursorNESWResize
	CursorNWSEResize = properties.CursorNWSEResize
	CursorNResize    = properties.CursorNResize
	CursorSResize    = properties.CursorSResize
	CursorEResize    = properties.CursorEResize
	CursorWResize    = properties.CursorWResize
	CursorNEResize   = properties.CursorNEResize
	CursorNWResize   = properties.CursorNWResize
	CursorSEResize   = properties.CursorSEResize
	CursorSWResize   = properties.CursorSWResize

	FitNone    = properties.FitNone
	FitContain = properties.FitContain
	FitCover   = properties.FitCover
	FitStretch = properties.FitStretch

	PositionStatic   = properties.PositionStatic
	PositionRelative = properties.PositionRelative
	PositionAbsolute = properties.PositionAbsolute
	// PositionSticky, PositionStickyStart and PositionStickyTopStart hold
	// a box at a Scroll's top, start or both edges when scrolled past.
	PositionSticky         = properties.PositionSticky
	PositionStickyStart    = properties.PositionStickyStart
	PositionStickyTopStart = properties.PositionStickyTopStart
	// Flush is an explicit zero offset for Top, Right, Bottom and Left,
	// whose zero value means unset: Bottom: giode.Flush pins a box to
	// the bottom edge.
	Flush = properties.Flush

	TextDecorationNone        = properties.TextDecorationNone
	TextDecorationUnderline   = properties.TextDecorationUnderline
	TextDecorationLineThrough = properties.TextDecorationLineThrough

	OverflowVisible = properties.OverflowVisible
	OverflowHidden  = properties.OverflowHidden

	DisplayNone       = properties.DisplayNone
	DisplayGrid       = properties.DisplayGrid
	VisibilityVisible = properties.VisibilityVisible
	VisibilityHidden  = properties.VisibilityHidden

	TextTransformNone       = properties.TextTransformNone
	TextTransformUppercase  = properties.TextTransformUppercase
	TextTransformLowercase  = properties.TextTransformLowercase
	TextTransformCapitalize = properties.TextTransformCapitalize

	TextOverflowClip     = properties.TextOverflowClip
	TextOverflowEllipsis = properties.TextOverflowEllipsis

	MousePrimary   = elements.MousePrimary
	MouseSecondary = elements.MouseSecondary
	MouseMiddle    = elements.MouseMiddle

	ClickPointer      = elements.ClickPointer
	ClickKeyboard     = elements.ClickKeyboard
	ClickProgrammatic = elements.ClickProgrammatic

	EaseInOut     = properties.EaseInOut
	Ease          = properties.Ease
	EaseLinear    = properties.EaseLinear
	EaseIn        = properties.EaseIn
	EaseOut       = properties.EaseOut
	EaseOutBack   = properties.EaseOutBack
	EaseSpring    = properties.EaseSpring
	EaseInBack    = properties.EaseInBack
	EaseOutBounce = properties.EaseOutBounce
)

// The points of a text Painter.Text can put at (x, y).
const (
	TextAnchorTopLeft     = elements.TextAnchorTopLeft
	TextAnchorTop         = elements.TextAnchorTop
	TextAnchorTopRight    = elements.TextAnchorTopRight
	TextAnchorLeft        = elements.TextAnchorLeft
	TextAnchorCenter      = elements.TextAnchorCenter
	TextAnchorRight       = elements.TextAnchorRight
	TextAnchorBottomLeft  = elements.TextAnchorBottomLeft
	TextAnchorBottom      = elements.TextAnchorBottom
	TextAnchorBottomRight = elements.TextAnchorBottomRight
)

// Canvas stroke styles and layers: Path.StrokeWith takes a StrokeStyle
// (caps, joins, miter limit, dashes), Painter.Layer a LayerStyle
// (opacity, blur, blend mode).
type (
	StrokeStyle = elements.StrokeStyle
	LineCap     = elements.LineCap
	LineJoin    = elements.LineJoin
	BlendMode   = elements.BlendMode
	LayerStyle  = elements.LayerStyle
)

const (
	CapButt         = elements.CapButt
	CapRound        = elements.CapRound
	CapSquare       = elements.CapSquare
	JoinMiter       = elements.JoinMiter
	JoinRound       = elements.JoinRound
	JoinBevel       = elements.JoinBevel
	BlendNormal     = elements.BlendNormal
	BlendMultiply   = elements.BlendMultiply
	BlendScreen     = elements.BlendScreen
	BlendOverlay    = elements.BlendOverlay
	BlendDarken     = elements.BlendDarken
	BlendLighten    = elements.BlendLighten
	BlendColorDodge = elements.BlendColorDodge
	BlendColorBurn  = elements.BlendColorBurn
	BlendHardLight  = elements.BlendHardLight
	BlendSoftLight  = elements.BlendSoftLight
	BlendDifference = elements.BlendDifference
	BlendExclusion  = elements.BlendExclusion
	BlendHue        = elements.BlendHue
	BlendSaturation = elements.BlendSaturation
	BlendColor      = elements.BlendColor
	BlendLuminosity = elements.BlendLuminosity
)

// Canvas transforms, gradients, images, recordings and raw paths:
// Painter.Transform takes an Affine, Path.FillGradient a Gradient (its
// stops are ColorStops), Painter.Record returns a Recording to Draw,
// and RawPath strokes with caps, joins and dashes for raw Gio drawing,
// with BlurImage and BlendImage for layers rendered to images.
type (
	Affine       = elements.Affine
	Gradient     = elements.Gradient
	GradientKind = elements.GradientKind
	Recording    = elements.Recording
	RawPath      = elements.RawPath
)

const (
	GradientLinear = elements.GradientLinear
	GradientRadial = elements.GradientRadial
)

var (
	NewLinearGradient = elements.NewLinearGradient
	NewRadialGradient = elements.NewRadialGradient
	BlurImage         = elements.BlurImage
	BlendImage        = elements.BlendImage
)

// --- Selection inputs and command surfaces ---------------------------------

var (
	// Combobox is a searchable field that picks one option, from a list
	// or an asynchronous source; see combobox.New.
	Combobox = combobox.New
	// MultiSelect picks several options as chips; with Creatable it's a
	// tag input. See combobox.NewMulti.
	MultiSelect = combobox.NewMulti
	// Mentions adds @-style suggestions at the caret of a text field;
	// see combobox.NewMentions.
	Mentions = combobox.NewMentions
	// CommandPalette is a Mod+K search over the app's commands; see
	// palette.New.
	CommandPalette = palette.New
	// EmojiPicker is a searchable emoji grid with skin tones and
	// recents; see emojipicker.New.
	EmojiPicker = emojipicker.New
	// FuzzyMatch scores a fuzzy match of query in s; see combobox.Match.
	FuzzyMatch = combobox.Match
)

// ComboOption is a Combobox, MultiSelect or Mentions option.
type ComboOption = combobox.Option

// ComboSource fetches options for a query, for options on a server.
type ComboSource = combobox.Source

// PaletteCommand is a CommandPalette command.
type PaletteCommand = palette.Command

// AutofillKind is what a text field holds, for password managers and
// AutoFill: Input.Autofill.
type AutofillKind = input.AutofillKind

// What a text field holds; see Input.Autofill.
const (
	AutofillNone        = input.AutofillNone
	AutofillUsername    = input.AutofillUsername
	AutofillPassword    = input.AutofillPassword
	AutofillNewPassword = input.AutofillNewPassword
	AutofillEmail       = input.AutofillEmail
	AutofillOneTimeCode = input.AutofillOneTimeCode
	AutofillName        = input.AutofillName
	AutofillPhone       = input.AutofillPhone
	AutofillAddress     = input.AutofillAddress
	AutofillPostalCode  = input.AutofillPostalCode
)

// The types the component constructors return, for keeping a stateful
// component in a struct field or passing it around; the constructor
// itself has the plain name (Dialog creates a *DialogElement).
type (
	AccordionElement      = accordion.Accordion
	AvatarElement         = avatar.Avatar
	BadgeElement          = badge.Badge
	ChipElement           = chip.Chip
	ComboboxElement       = combobox.Combobox
	MultiSelectElement    = combobox.MultiSelect
	MentionsElement       = combobox.Mentions
	CopyButtonElement     = copybutton.CopyButton
	DialogElement         = dialog.Dialog
	DrawerElement         = drawer.Drawer
	EmojiPickerElement    = emojipicker.Picker
	IconButtonElement     = iconbutton.Button
	ImageElement          = imageutil.ImageElement
	LicensesElement       = licenses.View
	PaginationElement     = pagination.Pagination
	CommandPaletteElement = palette.Palette
	ProgressElement       = progress.ProgressElement
	SheetElement          = sheet.Sheet
	SpinnerElement        = spinner.SpinnerElement
	SwipeableElement      = swipeable.Swipeable
	TabsElement           = tabs.Tabs
	TitleBarElement       = titlebar.TitleBar
	TooltipElement        = tooltip.Tooltip
	ZoomElement           = zoom.Zoom

	// ComboboxList is a combobox's list of options; Emoji one emoji of
	// the picker's set; License a module's license for LicensesView;
	// IconVGIcon a decoded IconVG icon; MenuItem a menu's row.
	ComboboxList = combobox.List
	Emoji        = emojipicker.Emoji
	License      = licenses.License
	IconVGIcon   = icon.IconVGIcon
	MenuItem     = menu.Item

	// The data grid's data source and layout types.
	DataGridSource       = datagrid.Source
	DataGridLoader       = datagrid.Loader
	DataGridSorter       = datagrid.Sorter
	DataGridFilterer     = datagrid.Filterer
	DataGridKeyer        = datagrid.Keyer
	DataGridLayout       = datagrid.GridLayout
	DataGridColumnLayout = datagrid.ColumnLayout
	DataGridEditorKind   = datagrid.EditorKind
	DataGridExportFormat = datagrid.ExportFormat

	// RichSubmitMode is what Enter does in a rich editor; RichSuggester
	// supplies its suggestions.
	RichSubmitMode = richedit.SubmitMode
	RichSuggester  = richedit.Suggester
)

// The handles the Input constructors and Scroll return, for struct
// fields and function parameters: InputElement is a text field
// (Input.Text), CheckboxElement, SelectElement, SliderElement,
// SwitchElement, SegmentedElement, AutoCompleteElement,
// NumberInputElement and ColorPickerElement the other Input fields,
// ScrollElement a Scroll.
type (
	InputElement        = input.Input
	CheckboxElement     = checkbox.Checkbox
	SelectElement       = dropdown.Select
	SliderElement       = slider.Slider
	SwitchElement       = toggle.Switch
	SegmentedElement    = segmented.Control
	AutoCompleteElement = autocomplete.AutoComplete
	NumberInputElement  = numberinput.NumberInput
	ColorPickerElement  = colorpicker.ColorPicker
	ScrollElement       = scroll.Scroll
)

// DataGridSliceSource is a data grid source over a slice of rows.
type DataGridSliceSource[T any] = datagrid.SliceSource[T]

// KeyboardInput takes the keyboard for content the app draws itself -
// a terminal, a game, a canvas: it gets focus, the text typed (layout,
// dead keys and input methods applied) at OnText, and the other keys
// at OnKey, with Enter, Space and Tab passed on rather than activating
// anything. Create it once and lay it out every frame; see
// input.KeyboardInput.
//
//	term := giode.KeyboardInput(screen).
//		OnText(func(s string) { pty.Write([]byte(s)) }).
//		OnKey(func(e giode.KeyEvent) bool { return sendKey(pty, e) }).
//		Keyboard(giode.KeyboardText)
func KeyboardInput(content Element) *KeyboardInputElement {
	return input.NewKeyboardInput(content)
}

// KeyboardInputElement is the element KeyboardInput returns.
type KeyboardInputElement = input.KeyboardInput

// WatchKeys registers fn, for this frame, to see every key press and
// release the app gets before anything acts on it - the modifier keys
// too, for a double Shift; see elements.WatchKeys. Call it from the
// view every frame, as with OnKey.
func WatchKeys(fn func(e KeyEvent)) {
	elements.WatchKeys(fn)
}

// KeyEvent is a key press or release; KeyName names its key, as
// "A", "5", "F5" or one of the Key* names; KeyModifiers are the
// modifiers held.
type (
	KeyEvent     = key.Event
	KeyName      = key.Name
	KeyModifiers = key.Modifiers
	KeyState     = key.State
)

// KeyModShortcut is Command on Apple platforms and Ctrl elsewhere.
var KeyModShortcut = key.ModShortcut

// Key states, modifiers and the names of keys that aren't characters.
const (
	KeyPress   = key.Press
	KeyRelease = key.Release

	KeyModCtrl    = key.ModCtrl
	KeyModShift   = key.ModShift
	KeyModAlt     = key.ModAlt
	KeyModSuper   = key.ModSuper
	KeyModCommand = key.ModCommand

	KeyLeft      = key.NameLeftArrow
	KeyRight     = key.NameRightArrow
	KeyUp        = key.NameUpArrow
	KeyDown      = key.NameDownArrow
	KeyReturn    = key.NameReturn
	KeyEnter     = key.NameEnter
	KeyEscape    = key.NameEscape
	KeyHome      = key.NameHome
	KeyEnd       = key.NameEnd
	KeyBackspace = key.NameDeleteBackward
	KeyDelete    = key.NameDeleteForward
	KeyPageUp    = key.NamePageUp
	KeyPageDown  = key.NamePageDown
	KeyTab       = key.NameTab
	KeySpace     = key.NameSpace
	KeyCtrl      = key.NameCtrl
	KeyShift     = key.NameShift
	KeyAlt       = key.NameAlt
	KeySuper     = key.NameSuper
	KeyCommand   = key.NameCommand
	KeyBack      = key.NameBack
	KeyF1        = key.NameF1
	KeyF2        = key.NameF2
	KeyF3        = key.NameF3
	KeyF4        = key.NameF4
	KeyF5        = key.NameF5
	KeyF6        = key.NameF6
	KeyF7        = key.NameF7
	KeyF8        = key.NameF8
	KeyF9        = key.NameF9
	KeyF10       = key.NameF10
	KeyF11       = key.NameF11
	KeyF12       = key.NameF12
)

// WindowDragArea makes content a handle that drags its window, like an
// OS title bar: for a frameless window or portal drawing its own
// chrome. On Windows it also maximizes on a double-click and snaps to
// screen edges. Wrap buttons inside it in NoWindowDrag so they stay
// clickable. TitleBar does both for you.
func WindowDragArea(content Element) Element {
	return dom.Alternative(nativeWindowDragArea(content), func() dom.Node { return dom.El("div", nil, content) })
}

func nativeWindowDragArea(content Element) Element {
	return elements.Raw(func(gtx layout.Context) layout.Dimensions {
		m := op.Record(gtx.Ops)
		dims := content.Layout(gtx)
		c := m.Stop()
		kit.DragArea(gtx, dims.Size)
		c.Add(gtx.Ops)
		return dims
	})
}

// NoWindowDrag keeps el, inside a WindowDragArea, from dragging the
// window, so a press on it reaches it.
func NoWindowDrag(el Element) Element {
	return dom.Alternative(nativeNoWindowDrag(el), func() dom.Node { return dom.El("div", nil, el) })
}

func nativeNoWindowDrag(el Element) Element {
	return elements.Raw(func(gtx layout.Context) layout.Dimensions {
		dims := el.Layout(gtx)
		kit.BlockDrag(gtx, dims.Size)
		return dims
	})
}

// Terminal is a terminal: it runs a shell or any program in a
// pseudo-terminal (Start) or shows one the app connects (Attach and
// Write, for an SSH session), drawing its screen and taking the
// keyboard for it. Create it once and lay it out every frame; see
// package terminal.
//
//	term := giode.Terminal().OnExit(func(code int, err error) { closeTab() })
//	if err := term.Start(nil); err != nil { ... } // the user's shell
func Terminal() *TerminalElement { return terminal.New() }

// TerminalElement is the element Terminal returns; TerminalPalette its
// colors.
type (
	TerminalElement = terminal.Terminal
	TerminalPalette = terminal.Palette
)

// SplitPane is two panes with a divider between them the user drags:
// a sidebar and an editor, an editor and a terminal. Create it once
// and lay it out every frame; see package splitpane.
//
//	split := giode.SplitPane(sidebar, editor).FirstSize(240)
func SplitPane(first, second func() Element) *SplitPaneElement {
	return splitpane.New(first, second)
}

// SplitPaneElement is the element SplitPane returns; SplitAxis how its
// panes are placed.
type (
	SplitPaneElement = splitpane.SplitPane
	SplitAxis        = splitpane.Axis
)

const (
	SplitHorizontal = splitpane.Horizontal
	SplitVertical   = splitpane.Vertical
)

// ComponentElement is a view with a cancellable lifetime.
type ComponentElement = elements.ComponentElement

// Component scopes mount, update and removal callbacks to a stable key.
var Component = elements.Component
