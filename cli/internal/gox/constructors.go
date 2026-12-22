package gox

import "strings"

// Constructor describes a framework tag. Params holds the constructor's named
// arguments in Go order, independently of the order used in the opening tag.
// StyleIndex is -1 when the function does not take a style. Variadic names an
// optional slice of final arguments, excluding a variadic style.
type Constructor struct {
	Name, Result       string
	Signature          string // Go argument order and named GOX bindings
	Aliases, Params    []string
	StyleIndex         int
	StyleRequired      bool
	Variadic           string
	Text, Child, State string
	ChildView          bool
	Fluent, Void       []string
}

// Toggle controls embed a Pressable. Invoke its promoted methods for their
// side effects so later attributes still target the outer ToggleElement.
const toggleSettings = "SetChecked Change Click AnchorContext Context Content Disabled DragThreshold Focusable " +
	"Label OnDoubleClick OnDragEnd OnDragMove OnDragStart OnLongPress OnPress OnPrimaryClick OnSecondaryClick Semantics Styles"

func constructor(name, signature, result, fluent, void string) Constructor {
	c := Constructor{
		Name: name, Signature: signature, Result: result,
		StyleIndex: -1, Fluent: strings.Fields(fluent), Void: strings.Fields(void),
	}
	if member, ok := strings.CutPrefix(name, "Input."); ok {
		if member == "Text" {
			c.Aliases = []string{"input", "textinput"}
		} else {
			c.Aliases = []string{strings.ToLower(member)}
		}
	}
	switch name {
	case "BackdropImage":
		c.Aliases = []string{"backgroundimage"}
	case "Collapsible":
		c.Aliases = []string{"collapse"}
	}
	for _, arg := range strings.Fields(signature) {
		switch {
		case arg == "style!" || arg == "style?":
			c.StyleIndex = len(c.Params)
			c.StyleRequired = arg == "style!"
		case strings.HasPrefix(arg, "..."):
			c.Variadic = arg[3:]
		default:
			kind, field, annotated := strings.Cut(arg, ":")
			if annotated {
				arg = field
				switch kind {
				case "text":
					c.Text = arg
				case "PressState", "DragState", "DropState":
					c.Child, c.ChildView, c.State = arg, true, kind
				case "child", "view":
					c.Child = arg
					c.ChildView = kind == "view"
				}
			}
			c.Params = append(c.Params, arg)
		}
	}
	return c
}

// Constructors lists Giode's element and compound-component constructors.
// A text, child or view argument can come from inside the tag. A view is
// evaluated when the component requests its content.
var Constructors = []Constructor{
	nativeConstructor("Button", "text:label style?", "OnClick"),
	nativeConstructor("TextInput", "text:placeholder style?", "Value OnChange"),
	nativeConstructor("TextArea", "text:placeholder style?", "Value OnChange"),
	nativeConstructor("SearchField", "text:placeholder style?", "Value OnChange"),
	nativeConstructor("PasswordInput", "text:placeholder style?", "Value OnChange"),
	nativeConstructor("Switch", "style?", "Label Checked OnChange"),
	nativeConstructor("Checkbox", "text:label style?", "Checked OnChange"),
	nativeConstructor("Slider", "style?", "Value OnChange"),
	nativeConstructor("Progress", "value style?", ""),
	nativeConstructor("DatePicker", "style?", "Value OnChange"),
	nativeConstructor("TimePicker", "style?", "Value OnChange"),
	nativeConstructor("Calendar", "style?", "Value OnChange"),
	nativeConstructor("Select", "options style?", "Value OnChange"),
	nativeConstructor("SegmentedControl", "options style?", "Value OnChange"),
	nativeConstructor("FloatingActionButton", "text:label style?", "OnClick"),
	nativeConstructor("View", "widget style?", ""),
	nativeConstructor("Map", "latitude longitude style?", ""),
	nativeConstructor("PDF", "url style?", ""),
	nativeConstructor("Video", "url style?", ""),
	nativeConstructor("Camera", "style?", ""),
	nativeConstructor("ios.SegmentedControl", "options style?", "Value OnChange"),
	nativeConstructor("macos.SearchField", "text:placeholder style?", "Value OnChange"),
	nativeConstructor("windows.Calendar", "style?", "Value OnChange"),
	nativeConstructor("android.FloatingActionButton", "text:label style?", "OnClick"),
	nativeConstructor("linux.Calendar", "style?", "Value OnChange"),
	constructor("Accessible", "child:element fn", "Element", "", ""),
	constructor("AccessibleGroup", "node child:element", "Element", "", ""),
	constructor("Accordion", "style?", "*AccordionElement", "Item SingleOpen", "AnchorContext Context SetExpanded"),
	constructor("ActionBar", "open style! ...children", "Element", "", ""),
	constructor("ActionIcon", "child:icon style?", "*IconButtonElement", "Icon Label OnClick Styles Variant", "AnchorContext Click Context"),
	constructor("Affix", "x y child:content", "Element", "", ""),
	constructor("AgendaView", "events", "*CalendarViewElement", "AgendaDays Header HourHeight Locale Mode Modes OnChange OnCreate OnDayClick OnEventClick OnRange SecondZone SetEvents Snap Source Zone", "Show"),
	constructor("Alert", "style! ...children", "Element", "", ""),
	constructor("AlphaSlider", "color style?", "*TrackElement", "OnChange", "SetValue Change SetRange ChangeRange"),
	constructor("Anchor", "url text:text style?", "*RichTextElement", "FloatStart OnLink Selectable", "AnchorContext Context"),
	constructor("AngleSlider", "style?", "*TrackElement", "OnChange", "SetValue Change SetRange ChangeRange"),
	constructor("AppShell", "config style?", "Element", "", ""),
	constructor("AreaChart", "series", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("Aside", "width child:content style?", "*AppShellSlot", "", ""),
	constructor("AspectRatio", "ratio child:content style?", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Avatar", "text:name style?", "*AvatarElement", "Image", "AnchorContext Context"),
	constructor("BackdropImage", "img style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Badge", "text:text style?", "*BadgeElement", "On", "AnchorContext Context"),
	constructor("BarChart", "series", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("BarsList", "labels values", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("Blockquote", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Box", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Breadcrumbs", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("BubbleChart", "series", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("BulletChart", "value target limit style?", "Element", "", ""),
	constructor("Burger", "style?", "*ToggleElement", "OnChange OnClick", toggleSettings),
	constructor("Button", "text:label style?", "*ButtonElement", "Disabled Icon Label Loading OnClick Styles TrailingIcon Variant", "AnchorContext Click Context Focus"),
	constructor("ByPlatform", "views", "Element", "", ""),
	constructor("Calendar", "style?", "*DateCalendarElement", "Calendar Disabled Limits Locale Months OnMonth OnRange OnSelect Range Zone", "Click Focus SetRange SetSelected ShowMonth"),
	constructor("CalendarView", "", "*CalendarViewElement", "AgendaDays Header HourHeight Locale Mode Modes OnChange OnCreate OnDayClick OnEventClick OnRange SecondZone SetEvents Snap Source Zone", "Show"),
	constructor("CandlestickChart", "candles style?", "Element", "", ""),
	constructor("Canvas", "style! draw", "Element", "", ""),
	constructor("Card", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Carousel", "style! ...children", "*PagesElement", "Loop Labels OnChange", "SetCurrent Choose Next Previous"),
	constructor("Cascader", "nodes style?", "*PathSelector", "OnChange", "Choose"),
	constructor("Center", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Chart", "kind", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("Chip", "text:label style?", "*ChipElement", "Icon OnClick OnRemove Selected SelectedStyles", "AnchorContext Click Context"),
	constructor("CloseButton", "style?", "*IconButtonElement", "Icon Label OnClick Styles Variant", "AnchorContext Click Context"),
	constructor("Code", "text:text style?", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("CodeHighlight", "text:source style?", "Element", "", ""),
	constructor("Collapsible", "open child:content", "Element", "", ""),
	constructor("ColorInput", "text:value onChange style?", "Element", "", ""),
	constructor("ColorPicker", "text:value style?", "*ColorPickerElement", "Alpha OnChange Presets Styles", "AnchorContext Context SetNRGBA SetValue"),
	constructor("ColorSwatch", "color style?", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("ColorWheel", "style?", "*TrackElement", "OnChange", "SetValue Change SetRange ChangeRange"),
	constructor("Combobox", "text:placeholder style?", "*ComboboxElement", "Debounce Messages MinChars OnSelect Options Source Strings", "AnchorContext Clear Context SetValue"),
	constructor("ComboboxPopover", "options onSelect child:trigger", "*PopoverElement", "OnChange", "SetOpen"),
	constructor("CommandPalette", "...commands", "*CommandPaletteElement", "Key Placeholder", "Add Close Open OutOfFlow Run SetCommands SetRecents Toggle"),
	constructor("CompareSlider", "before after style?", "*TrackElement", "OnChange", "SetValue Change SetRange ChangeRange"),
	constructor("CompositeChart", "series", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("Container", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("CopyButton", "text style?", "*CopyButtonElement", "Feedback Labels OnCopy", "AnchorContext Click Context"),
	constructor("DataGrid", "source columns style?", "*DataGridElement", "Checkboxes FilterRow Freeze Label OnActivate OnEdit OnFilter OnLayoutChange OnSelect OnSort RowHeight RowMenu", "AnchorContext ClearFilters Context CopyItems GroupBy MoveColumn Refresh RestoreLayout Select SelectAll SetColumnHidden SetColumns SetFilter SetGroupOpen Sort"),
	constructor("DataList", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("DateCalendar", "style?", "*DateCalendarElement", "Calendar Disabled Limits Locale Months OnMonth OnRange OnSelect Range Zone", "Click Focus SetRange SetSelected ShowMonth"),
	constructor("DateInput", "style?", "*DatePickerElement", "Calendar Disabled Label Limits Locale OnChange Required Zone", "SetValue"),
	constructor("DatePicker", "style?", "*DateCalendarElement", "Calendar Disabled Limits Locale Months OnMonth OnRange OnSelect Range Zone", "Click Focus SetRange SetSelected ShowMonth"),
	constructor("DatePickerInput", "style?", "*DatePickerElement", "Calendar Disabled Label Limits Locale OnChange Required Zone", "SetValue"),
	constructor("DateTimePicker", "", "*DateTimeFieldElement", "Labels Locale OnChange Step Zone", "SetValue"),
	constructor("DayView", "events", "*CalendarViewElement", "AgendaDays Header HourHeight Locale Mode Modes OnChange OnCreate OnDayClick OnEventClick OnRange SecondZone SetEvents Snap Source Zone", "Show"),
	constructor("Dialog", "open view:content style?", "*DialogElement", "AutoFocus Dismissible Label Padding Top", "OutOfFlow"),
	constructor("Diff", "before after style?", "Element", "", ""),
	constructor("Divider", "style?", "*DividerElement", "OnHover", "AnchorContext Context Enable RegisterArea"),
	constructor("DocTabs", "style?", "*DocTabsElement", "Add Closable Indicator NoTabMenu OnClose OnCloseTabs OnNew OnPin OnReorder OnSelect TabMenu TabWidth", "AnchorContext Context Insert Move Remove Rename Select SelectNext SetIcon SetModified SetPinned SetTitle SetTooltip"),
	constructor("DonutChart", "labels values", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("DownloadTrigger", "app name data done text:label style?", "*ButtonElement", "Disabled Icon Label Loading OnClick Styles TrailingIcon Variant", "AnchorContext Click Context Focus"),
	constructor("Draggable", "payload DragState:content", "*DraggableElement", "Content Disabled Export Label LockAxis OnDragEnd OnDragStart Payload Preview Source TouchImmediate", ""),
	constructor("Drawer", "open side width view:content style?", "*DrawerElement", "Animated AutoFocus Dismissible Duration Label Styles SwipeToOpen", "OutOfFlow"),
	constructor("DropListItem", "index child:element", "Element", "", ""),
	constructor("DropTarget", "DropState:content", "*DropTargetElement", "Accept Content Disabled Indicator List OnDrop OnEnter OnLeave", ""),
	constructor("Dropzone", "child:content style?", "*DropTargetElement", "Accept Content Disabled Indicator List OnDrop OnEnter OnLeave", ""),
	constructor("EmojiPicker", "", "*EmojiPickerElement", "OnPick SkinTone", "SetRecents"),
	constructor("EmojiPickerInput", "text:placeholder onChange style?", "Element", "", ""),
	constructor("EmojiPickerPopover", "onPick child:trigger", "*PopoverElement", "OnChange", "SetOpen"),
	constructor("EmptyState", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Fieldset", "legend style! ...children", "Element", "", ""),
	constructor("FileButton", "app text:label style?", "*FileControl", "Accept Multiple OnChange OnError", "Pick"),
	constructor("FileInput", "app text:label style?", "*FileControl", "Accept Multiple OnChange OnError", "Pick"),
	constructor("Flex", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("FloatingIndicator", "active style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("FloatingWindow", "title style! ...children", "Element", "", ""),
	constructor("FocusTrap", "active child:content", "Element", "", ""),
	constructor("Footer", "height child:content style?", "*AppShellSlot", "", ""),
	constructor("Form", "bind onSubmit style! ...children", "Element", "", ""),
	constructor("FunnelChart", "labels values", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("GaugeChart", "value low high", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("Grid", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Group", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("H1", "text:text style?", "Element", "", ""),
	constructor("H2", "text:text style?", "Element", "", ""),
	constructor("H3", "text:text style?", "Element", "", ""),
	constructor("H4", "text:text style?", "Element", "", ""),
	constructor("H5", "text:text style?", "Element", "", ""),
	constructor("H6", "text:text style?", "Element", "", ""),
	constructor("Header", "height child:content style?", "*AppShellSlot", "", ""),
	constructor("Heatmap", "rows columns values", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("Highlight", "query text:text style?", "*RichTextElement", "FloatStart OnLink Selectable", "AnchorContext Context"),
	constructor("HoverCard", "trigger child:content style?", "*PopoverElement", "OnChange", "SetOpen"),
	constructor("HueSlider", "style?", "*TrackElement", "OnChange", "SetValue Change SetRange ChangeRange"),
	constructor("Icon", "text:name style?", "Element", "", ""),
	constructor("IconButton", "child:icon style?", "*IconButtonElement", "Icon Label OnClick Styles Variant", "AnchorContext Click Context"),
	constructor("IconIconVG", "data style?", "Element", "", ""),
	constructor("IconImage", "image style?", "Element", "", ""),
	constructor("IconSVG", "text:pathData style?", "Element", "", ""),
	constructor("IconSVGCustom", "pathData viewBox style?", "Element", "", ""),
	constructor("IconSVGEvenOdd", "text:pathData style?", "Element", "", ""),
	constructor("IconSVGStroke", "pathData width style?", "Element", "", ""),
	constructor("Image", "image style?", "*ImageElement", "OnHover", "AnchorContext Context Enable RegisterArea"),
	constructor("Indicator", "label child:content style?", "*BadgeElement", "On", "AnchorContext Context"),
	constructor("InlineDateTimePicker", "value onChange style?", "Element", "", ""),
	constructor("Input.AutoComplete", "placeholder options style?", "*AutoCompleteElement", "OnSelect", "AnchorContext Context SetOptions SetText"),
	constructor("Input.Checkbox", "text:label style?", "*CheckboxElement", "Icon OnChange Outlined", "AnchorContext Context SetChecked Toggle"),
	constructor("Input.Color", "text:value style?", "*ColorPickerElement", "Alpha OnChange Presets Styles", "AnchorContext Context SetNRGBA SetValue"),
	constructor("Input.Date", "style?", "*DatePickerElement", "Calendar Disabled Label Limits Locale OnChange Required Zone", "SetValue"),
	constructor("Input.DateRange", "style?", "*DateRangePickerElement", "Labels Limits Locale OnChange", "SetValue"),
	constructor("Input.DateTime", "", "*DateTimeFieldElement", "Labels Locale OnChange Step Zone", "SetValue"),
	constructor("Input.Number", "value style?", "*NumberInputElement", "Decimals Label OnChange Range Step Styles", "AnchorContext Change Context SetValue"),
	constructor("Input.Segmented", "...options", "*SegmentedElement", "Icons OnChange Styles", "AnchorContext Choose Context SetSelected"),
	constructor("Input.Select", "style! ...options", "*SelectElement", "HoverColor ListStyles OnChange Sheet", "AnchorContext Choose Context SetOptions SetSelected"),
	constructor("Input.Slider", "style?", "*SliderElement", "OnChange", "AnchorContext Change Context SetValue"),
	constructor("Input.Switch", "text:label style?", "*SwitchElement", "Disabled KnobColor OnChange", "AnchorContext Context SetChecked Toggle"),
	constructor("Input.Text", "text:placeholder style?", "*InputElement", "Autocorrect Autofill Invalid Keyboard Label Lines MaxLength Multiline OnBlur OnChange OnFocus OnKeys OnPaste Password Placeholder ReadOnly Required SpellCheck SpellLanguage Styles Submit SubmitOn", "AnchorContext Blur ChangeText Context Focus InsertText Redo SelectAll SetCaret SetSelection SetText SubmitText Undo ValidateOnBlur"),
	constructor("Input.Time", "style?", "*TimePickerElement", "Label Locale OnChange Step", "Clear SetValue"),
	constructor("JsonInput", "text:placeholder style?", "*PatternField", "Label OnChange OnComplete Password", "SetText ChangeText Focus"),
	constructor("JsonViewer", "text:source style?", "Element", "", ""),
	constructor("Kbd", "text:text style?", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("KeyboardInput", "child:content", "*KeyboardInputElement", "Autocorrect Caret Content Keyboard Label OnBlur OnFocus OnKey OnText", "Blur Focus"),
	constructor("LazyGrid", "count minCellWidth item style?", "*LazyGridElement", "CellHeight ClickFocusesRow OnActivate OnFocusChange OnKey OnReachEnd Overscan", "AnchorContext Context Focus ScrollBy ScrollToIndex SetFocusedIndex"),
	constructor("LazyList", "count key item style?", "*LazyListElement", "Anchor OnReachEnd OnReachTop StickyHeaders Version", "AnchorContext Context Invalidate ScrollBy ScrollToBottom ScrollToKey"),
	constructor("LicensesView", "data style?", "*LicensesElement", "", ""),
	constructor("Lightbox", "open style! ...children", "*DialogElement", "AutoFocus Dismissible Label Padding Top", "OutOfFlow"),
	constructor("LineChart", "series", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("Link", "text:text url style?", "RichTextSpan", "WithText", ""),
	constructor("List", "style! ...children", "Element", "", ""),
	constructor("Loader", "style?", "*SpinnerElement", "OnHover", "AnchorContext Context Enable RegisterArea"),
	constructor("LoadingOverlay", "visible child:content style?", "Element", "", ""),
	constructor("Main", "child:content style?", "Element", "", ""),
	constructor("Mark", "text:text style?", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Markdown", "text:source ...options", "Element", "", ""),
	constructor("Marquee", "speed child:content style?", "Element", "", ""),
	constructor("MaskInput", "pattern style?", "*PatternField", "Label OnChange OnComplete Password", "SetText ChangeText Focus"),
	constructor("MaskedDateInput", "style?", "*PatternField", "Label OnChange OnComplete Password", "SetText ChangeText Focus"),
	constructor("MatrixChart", "rows columns values", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("Component", "key view:content", "*ComponentElement", "OnMount OnUpdate OnUnmount", ""),
	constructor("Memo", "key view:build ...deps", "Element", "", ""),
	constructor("Mentions", "field", "*MentionsElement", "Format OnPick Trigger TriggerSource", ""),
	constructor("Menu", "style?", "*MenuElement", "CheckItem Clear DisabledColor DisabledItem HoverColor IconItem IconSubMenu Item ItemPadding RadioItem Separator SeparatorColor Shortcut SubMenu", "Close OpenAt OpenAtClick OpenAtWindow OutOfFlow Toggle"),
	constructor("MenuBar", "", "", "Entry OpenOnHover", ""),
	constructor("MiniCalendar", "style?", "*PeriodPickerElement", "OnChange", "SetValue Show Move Choose"),
	constructor("MobileMonthView", "events style?", "Element", "", ""),
	constructor("Modal", "open view:content style?", "*DialogElement", "AutoFocus Dismissible Label Padding Top", "OutOfFlow"),
	constructor("Modals", "style?", "*ModalsElement", "", "Open Close"),
	constructor("MonthPicker", "style?", "*PeriodPickerElement", "OnChange", "SetValue Show Move Choose"),
	constructor("MonthPickerInput", "style?", "*PeriodPickerElement", "OnChange", "SetValue Show Move Choose"),
	constructor("MonthView", "events", "*CalendarViewElement", "AgendaDays Header HourHeight Locale Mode Modes OnChange OnCreate OnDayClick OnEventClick OnRange SecondZone SetEvents Snap Source Zone", "Show"),
	constructor("MultiSelect", "text:placeholder style?", "*MultiSelectElement", "Creatable Max OnChange Options Source Strings", "AnchorContext Context SetValues"),
	constructor("NativeSelect", "style! ...options", "*SelectElement", "HoverColor ListStyles OnChange Sheet", "AnchorContext Choose Context SetOptions SetSelected"),
	constructor("NavLink", "text:label style?", "*ButtonElement", "Disabled Icon Label Loading OnClick Styles TrailingIcon Variant", "AnchorContext Click Context Focus"),
	constructor("Navbar", "width child:content style?", "*AppShellSlot", "", ""),
	constructor("NavigationProgress", "value style?", "*ProgressElement", "Label OnHover", "AnchorContext Context Enable RegisterArea"),
	constructor("NewLandmark", "text:name", "*Landmark", "", ""),
	constructor("NewRouter", "...routes", "*Router", "Guard Local NotFound", "Navigate Push"),
	constructor("NoWindowDrag", "child:element", "Element", "", ""),
	constructor("Notification", "style! ...children", "Element", "", ""),
	constructor("Notifications", "style?", "*ToasterElement", "Duration Inset Max Placement Stripe", "Dismiss DismissAll"),
	constructor("NumberFormatter", "value decimals style?", "*TextElement", "OnHover Selectable", "AnchorContext Context Enable RegisterArea"),
	constructor("NumberInput", "value style?", "*NumberInputElement", "Decimals Label OnChange Range Step Styles", "AnchorContext Change Context SetValue"),
	constructor("OnlyOn", "platform view:build", "Element", "", ""),
	constructor("OverflowList", "style! ...children", "Element", "", ""),
	constructor("Overlay", "visible child:content style?", "Element", "", ""),
	constructor("Pagination", "total style?", "*PaginationElement", "OnChange", "AnchorContext Context SetCurrent SetTotal"),
	constructor("Paper", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("PasswordInput", "text:placeholder style?", "*InputElement", "Autocorrect Autofill Invalid Keyboard Label Lines MaxLength Multiline OnBlur OnChange OnFocus OnKeys OnPaste Password Placeholder ReadOnly Required SpellCheck SpellLanguage Styles Submit SubmitOn", "AnchorContext Blur ChangeText Context Focus InsertText Redo SelectAll SetCaret SetSelection SetText SubmitText Undo ValidateOnBlur"),
	constructor("Persona", "name detail presence style?", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("PhoneInput", "text:placeholder style?", "*PatternField", "Label OnChange OnComplete Password", "SetText ChangeText Focus"),
	constructor("PieChart", "labels values", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("Pill", "text:label style?", "*ChipElement", "Icon OnClick OnRemove Selected SelectedStyles", "AnchorContext Click Context"),
	constructor("PillsInput", "text:placeholder style?", "*MultiSelectElement", "Creatable Max OnChange Options Source Strings", "AnchorContext Context SetValues"),
	constructor("PinInput", "length style?", "*PatternField", "Label OnChange OnComplete Password", "SetText ChangeText Focus"),
	constructor("Popover", "trigger child:content style?", "*PopoverElement", "OnChange", "SetOpen"),
	constructor("Portal", "style! ...children", "Element", "", ""),
	constructor("Pressable", "PressState:content style?", "*PressableElement", "Content Disabled DragThreshold Focusable Label OnClick OnDoubleClick OnDragEnd OnDragMove OnDragStart OnLongPress OnPress OnPrimaryClick OnSecondaryClick Semantics Styles", "AnchorContext Click Context"),
	constructor("Progress", "value style?", "*ProgressElement", "Label OnHover", "AnchorContext Context Enable RegisterArea"),
	constructor("QRCode", "text:text style?", "Element", "", ""),
	constructor("QuarterPicker", "style?", "*PeriodPickerElement", "OnChange", "SetValue Show Move Choose"),
	constructor("QuarterPickerInput", "style?", "*PeriodPickerElement", "OnChange", "SetValue Show Move Choose"),
	constructor("RadarChart", "labels series style?", "Element", "", ""),
	constructor("RadialBarChart", "values style?", "Element", "", ""),
	constructor("Radio", "text:label style?", "*ToggleElement", "OnChange OnClick", toggleSettings),
	constructor("RangeSlider", "low high style?", "*RangeSliderElement", "OnChange", "SetRange ChangeRange SetValue Change"),
	constructor("Rating", "count style?", "*RatingElement", "OnChange", "SetValue Change"),
	constructor("Raw", "fn", "Element", "", ""),
	constructor("ResourcesDayView", "resources style?", "*ResourceViews", "OnEventClick", "Show"),
	constructor("ResourcesMonthView", "resources style?", "*ResourceViews", "OnEventClick", "Show"),
	constructor("ResourcesSchedule", "resources style?", "*ResourceViews", "OnEventClick", "Show"),
	constructor("ResourcesWeekView", "resources style?", "*ResourceViews", "OnEventClick", "Show"),
	constructor("Responsive", "...breakpoints", "Element", "", ""),
	constructor("RichEditor", "text:placeholder style?", "*RichEditorElement", "Clear LoadImage MarkdownShortcuts MinHeight OnChange OnLinkClick OnLinkEdit OnOps OnSubmit PasteMarkdown Placeholder ReadOnly SetDoc SetMarkdown SetText SlashCommands SubmitOn Suggest", "AnchorContext Blur ClearFormatting Context Focus Indent InsertAtom InsertHTML InsertImage InsertMarkdown InsertRule InsertTable InsertText Redo Select SelectAll SetColor SetKind SetLink ToggleMark Undo"),
	constructor("RichText", "style! ...spans", "*RichTextElement", "FloatStart OnLink Selectable", "AnchorContext Context"),
	constructor("RichTextEditor", "text:placeholder style?", "*RichEditorElement", "Clear LoadImage MarkdownShortcuts MinHeight OnChange OnLinkClick OnLinkEdit OnOps OnSubmit PasteMarkdown Placeholder ReadOnly SetDoc SetMarkdown SetText SlashCommands SubmitOn Suggest", "AnchorContext Blur ClearFormatting Context Focus Indent InsertAtom InsertHTML InsertImage InsertMarkdown InsertRule InsertTable InsertText Redo Select SelectAll SetColor SetKind SetLink ToggleMark Undo"),
	constructor("RingProgress", "value style?", "Element", "", ""),
	constructor("RollingNumber", "value style?", "*RollingNumberElement", "Decimals Duration", "SetValue"),
	constructor("Row", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("SankeyChart", "flows style?", "Element", "", ""),
	constructor("ScatterChart", "series", "*ChartElement", "Animate Categories Description Height Legend OnBrush OnSelect SetGauge SetHeatmap SetSeries Smooth Style Title X Y Y2 Zoomable", "AnchorContext Context ResetZoom"),
	constructor("Schedule", "events", "*CalendarViewElement", "AgendaDays Header HourHeight Locale Mode Modes OnChange OnCreate OnDayClick OnEventClick OnRange SecondZone SetEvents Snap Source Zone", "Show"),
	constructor("Scroll", "view:content style?", "*ScrollElement", "Anchor Axis FitContent OnReachBottom OnScroll Styles", "AnchorContext Context ScrollBy ScrollTo ScrollToBottom ScrollToDp ScrollToX"),
	constructor("ScrollArea", "view:content style?", "*ScrollElement", "Anchor Axis FitContent OnReachBottom OnScroll Styles", "AnchorContext Context ScrollBy ScrollTo ScrollToBottom ScrollToDp ScrollToX"),
	constructor("Scroller", "style! ...children", "Element", "", ""),
	constructor("Section", "view:content style?", "Element", "", ""),
	constructor("SegmentedControl", "...options", "*SegmentedElement", "Icons OnChange Styles", "AnchorContext Choose Context SetSelected"),
	constructor("SelectionArea", "key child:child", "Element", "", ""),
	constructor("SemiCircleProgress", "value style?", "Element", "", ""),
	constructor("Sheet", "open view:content style?", "*SheetElement", "Adaptive AutoFocus Detents Dismissible Footer Styles Title", "OutOfFlow"),
	constructor("SimpleGrid", "columns style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Skeleton", "style?", "Element", "", ""),
	constructor("SkipLink", "label target style?", "*SkipLinkElement", "", "Click Focus"),
	constructor("Space", "style?", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Span", "text:text style?", "RichTextSpan", "WithText", ""),
	constructor("SpanElement", "child:element text:text", "RichTextSpan", "WithText", ""),
	constructor("Sparkline", "values style?", "Element", "", ""),
	constructor("Spinner", "style?", "*SpinnerElement", "OnHover", "AnchorContext Context Enable RegisterArea"),
	constructor("SplitPane", "first second", "*SplitPaneElement", "Axis Content DividerColor FirstSize MinSizes OnResize Ratio", ""),
	constructor("Splitter", "first second", "*SplitPaneElement", "Axis Content DividerColor FirstSize MinSizes OnResize Ratio", ""),
	constructor("Spoiler", "maxHeight child:content style?", "Element", "", ""),
	constructor("Spotlight", "...commands", "*CommandPaletteElement", "Key Placeholder", "Add Close Open OutOfFlow Run SetCommands SetRecents Toggle"),
	constructor("Stack", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Stat", "label value style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Stepper", "style! ...children", "*PagesElement", "Loop Labels OnChange", "SetCurrent Choose Next Previous"),
	constructor("SunburstChart", "nodes style?", "Element", "", ""),
	constructor("Swipeable", "view:content leading trailing", "*SwipeableElement", "", "AnchorContext Close Context SetActions"),
	constructor("Table", "style! ...rows", "*TableElement", "", "AnchorContext Context"),
	constructor("TableCell", "style! child:content", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("TableHeader", "style! ...cells", "Element", "", ""),
	constructor("TableOfContents", "headings onSelect style?", "Element", "", ""),
	constructor("TableRow", "style! ...cells", "Element", "", ""),
	constructor("Tabs", "style! ...tabs", "*TabsElement", "Add OnChange", "AnchorContext Context Remove SetLabel SetSelected SetTabs"),
	constructor("TagsInput", "text:placeholder style?", "*MultiSelectElement", "Creatable Max OnChange Options Source Strings", "AnchorContext Context SetValues"),
	constructor("Terminal", "", "*TerminalElement", "Attach FontFamily FontSize Label OnBell OnExit OnResize OnTitle Padding Palette", "Blur Clear ClearSelection Focus Paste ScrollBy ScrollToBottom SelectAll Send"),
	constructor("Text", "text:text style?", "*TextElement", "OnHover Selectable", "AnchorContext Context Enable RegisterArea"),
	constructor("Textarea", "text:placeholder style?", "*InputElement", "Autocorrect Autofill Invalid Keyboard Label Lines MaxLength Multiline OnBlur OnChange OnFocus OnKeys OnPaste Password Placeholder ReadOnly Required SpellCheck SpellLanguage Styles Submit SubmitOn", "AnchorContext Blur ChangeText Context Focus InsertText Redo SelectAll SetCaret SetSelection SetText SubmitText Undo ValidateOnBlur"),
	constructor("ThemeIcon", "child:content style?", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Tilt", "child:content style?", "Element", "", ""),
	constructor("TimeGrid", "slots onChange style?", "Element", "", ""),
	constructor("TimeInput", "style?", "*TimePickerElement", "Label Locale OnChange Step", "Clear SetValue"),
	constructor("TimePicker", "style?", "*TimePickerElement", "Label Locale OnChange Step", "Clear SetValue"),
	constructor("TimeValue", "value format style?", "*TextElement", "OnHover Selectable", "AnchorContext Context Enable RegisterArea"),
	constructor("Timeline", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("Title", "level text:text style?", "Element", "", ""),
	constructor("TitleBar", "window title style?", "*TitleBarElement", "Hide Icon Leading NativeButtons OnClose Styles Title TitleMaxWidth TitlePlacement Trailing Variant", "AnchorContext Context Press"),
	constructor("TitleBarFlex", "child:element min", "Element", "", ""),
	constructor("Toaster", "style?", "*ToasterElement", "Duration Inset Max Placement Stripe", "Dismiss DismissAll"),
	constructor("Toggle", "text:label style?", "*ToggleElement", "OnChange OnClick", toggleSettings),
	constructor("Toolbar", "style! ...children", "Element", "", ""),
	constructor("Tooltip", "child:trigger content style?", "*TooltipElement", "Placement", "AnchorContext Context SetContent"),
	constructor("Tour", "open style! ...children", "*DialogElement", "AutoFocus Dismissible Label Padding Top", "OutOfFlow"),
	constructor("Transition", "child:child kind duration easing", "*TransitionElement", "Appear Child Duration Easing Hidden Kind OnDone", "AnchorContext Context Hide SetVisible Show Toggle"),
	constructor("Tree", "roots draw style?", "*TreeViewElement", "OnActivate OnCollapse OnExpand OnSelect", "AnchorContext Context Expand Focus Reveal Select Toggle"),
	constructor("TreeSelect", "nodes style?", "*PathSelector", "OnChange", "Choose"),
	constructor("TreeView", "roots draw style?", "*TreeViewElement", "OnActivate OnCollapse OnExpand OnSelect", "AnchorContext Context Expand Focus Reveal Select Toggle"),
	constructor("Treemap", "nodes style?", "Element", "", ""),
	constructor("Typography", "style! ...children", "*BoxElement", "Animate Animation At Key OnClick OnHover Shared", "AnchorContext Context"),
	constructor("UnstyledButton", "child:content style?", "*PressableElement", "Content Disabled DragThreshold Focusable Label OnClick OnDoubleClick OnDragEnd OnDragMove OnDragStart OnLongPress OnPress OnPrimaryClick OnSecondaryClick Semantics Styles", "AnchorContext Click Context"),
	constructor("VirtualList", "count itemHeight item style?", "*VirtualListElement", "CellHeight ClickFocusesRow OnActivate OnFocusChange OnKey OnReachEnd Overscan", "AnchorContext Context Focus ScrollBy ScrollToIndex SetFocusedIndex"),
	constructor("VisuallyHidden", "text:text", "Element", "", ""),
	constructor("WaffleChart", "values style?", "Element", "", ""),
	constructor("WebView", "style?", "*View", "URL HTML Key Controller OnLoad OnNavigate OnError", ""),
	constructor("WeekPicker", "style?", "*PeriodPickerElement", "OnChange", "SetValue Show Move Choose"),
	constructor("WeekPickerInput", "style?", "*PeriodPickerElement", "OnChange", "SetValue Show Move Choose"),
	constructor("WeekView", "events", "*CalendarViewElement", "AgendaDays Header HourHeight Locale Mode Modes OnChange OnCreate OnDayClick OnEventClick OnRange SecondZone SetEvents Snap Source Zone", "Show"),
	constructor("WindowDragArea", "child:content", "Element", "", ""),
	constructor("YearPicker", "style?", "*PeriodPickerElement", "OnChange", "SetValue Show Move Choose"),
	constructor("YearPickerInput", "style?", "*PeriodPickerElement", "OnChange", "SetValue Show Move Choose"),
	constructor("YearView", "year onDayClick style?", "Element", "", ""),
	constructor("Zoomable", "view:content", "*ZoomElement", "DoubleTapScale Limits OnChange OnRotate WheelZoom", "AnchorContext Context Reset SetScale ZoomIn ZoomOut"),
}

var constructorIndex = func() map[string]int {
	index := make(map[string]int, len(Constructors))
	for i, c := range Constructors {
		index[strings.ToLower(c.Name)] = i
		for _, alias := range c.Aliases {
			index[strings.ToLower(alias)] = i
		}
	}
	return index
}()

// LookupConstructor matches a framework selector, short tag or giode-qualified
// name. Source translation also checks which package a qualifier refers to.
func LookupConstructor(tag string) (Constructor, bool) {
	key := strings.TrimPrefix(strings.ToLower(tag), "giode.")
	i, ok := constructorIndex[key]
	if !ok {
		return Constructor{}, false
	}
	return Constructors[i], true
}

// StyleProperty reports whether a style field can be used directly on this
// tag without shadowing a named constructor argument or setter.
func (c Constructor) StyleProperty(name string) bool {
	styled := c.StyleIndex >= 0
	if c.parameter(name) != "" {
		return false
	}
	for _, list := range [][]string{c.Fluent, c.Void} {
		for _, method := range list {
			if strings.EqualFold(name, method) {
				return false
			}
			if method == "Style" || method == "Styles" {
				styled = true
			}
		}
	}
	return styled
}
