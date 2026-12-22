package ui

import (
	"fmt"
	"image"
	"strings"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/giode/v2/ui/styles"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

func panelDefaults() Styles {
	return Styles{Background: "theme.surface", BorderWidth: 1, BorderColor: "theme.border", BorderRadius: 12, Padding: UniformInset(16), Gap: 10}
}

// Paper groups children on a themed surface.
func Paper(st Styles, children ...Element) *BoxElement {
	return Stack(styles.Merge(Styles{Background: "theme.surface", BorderRadius: 10, Padding: UniformInset(12)}, st), children...)
}

// Card groups related content inside a bordered panel.
func Card(st Styles, children ...Element) *BoxElement {
	return Stack(styles.Merge(panelDefaults(), st), children...)
}

// Group wraps a row of controls when the available width runs out.
func Group(st Styles, children ...Element) *BoxElement {
	return Row(styles.Merge(Styles{Gap: 8, Wrap: WrapWrap}, st), children...)
}

// Flex arranges children along the chosen axis.
func Flex(st Styles, children ...Element) *BoxElement {
	return Box(styles.Merge(Styles{FlexDirection: FlexDirectionRow, Gap: 8}, st), children...)
}

// Center centers content along both axes.
func Center(st Styles, children ...Element) *BoxElement {
	return Box(styles.Merge(Styles{Align: AlignCenter, Justify: JustifyCenter, Width: -1}, st), children...)
}

// Container centers a width-limited column. MaxWidth sets the column limit.
func Container(st Styles, children ...Element) *BoxElement {
	return Center(Styles{}, Stack(styles.Merge(Styles{Width: -1, MaxWidth: 960, Padding: UniformInset(16), Gap: 12}, st), children...))
}

// Space reserves space in a layout.
func Space(st ...Styles) *BoxElement {
	return Box(styles.Merge(Styles{Width: 8, Height: 8}, st...))
}

// SimpleGrid lays out equal columns. With zero columns it fits as many
// tracks of 180 dp as possible. GridColumns can override either choice.
func SimpleGrid(columns int, st Styles, children ...Element) *BoxElement {
	tracks := "repeat(auto-fill, minmax(180, 1fr))"
	if columns > 0 {
		tracks = fmt.Sprintf("repeat(%d, 1fr)", min(columns, 1024))
	}
	return Grid(styles.Merge(Styles{GridColumns: properties.GridTracks(tracks), Width: -1, Gap: 12}, st), children...)
}

// AspectRatio sizes a box by its width divided by height.
func AspectRatio(ratio float32, content Element, st ...Styles) *BoxElement {
	if !(ratio > 0) {
		ratio = 1
	}
	return Box(styles.Merge(Styles{Width: -1, AspectRatio: properties.AspectRatio(ratio), Overflow: OverflowHidden}, st...), content)
}

// BackdropImage paints an image underneath the children.
func BackdropImage(img image.Image, st Styles, children ...Element) *BoxElement {
	return Stack(styles.Merge(Styles{BackgroundImage: img, BackgroundFit: "cover", Overflow: OverflowHidden}, st), children...)
}

// Fieldset groups fields with an accessible legend.
func Fieldset(legend string, st Styles, children ...Element) Element {
	parts := []Element{Text(legend, Styles{FontWeight: "semibold"})}
	return AccessibleGroup(SemanticNode{Kind: SemanticGroup, Label: legend}, Card(st, append(parts, children...)...))
}

// Typography lays out prose and headings with consistent spacing.
func Typography(st Styles, children ...Element) *BoxElement {
	return Stack(styles.Merge(Styles{Width: -1, Gap: 12, MaxWidth: 760}, st), children...)
}

// Title creates a heading. Level is clamped to 1 through 6.
func Title(level int, text string, st ...Styles) Element {
	return []func(string, ...Styles) Element{H1, H2, H3, H4, H5, H6}[max(1, min(6, level))-1](text, st...)
}

// Anchor opens a link with the app's normal rich-text link handler.
func Anchor(url, text string, st ...Styles) *RichTextElement {
	if text == "" {
		text = url
	}
	return RichText(styles.Merge(Styles{Color: "theme.primary", TextDecoration: TextDecorationUnderline}, st...), Link(text, url))
}

// Blockquote presents a quotation with an accent rule.
func Blockquote(st Styles, children ...Element) *BoxElement {
	return Row(styles.Merge(Styles{Align: AlignStretch, Gap: 12}, st),
		Box(Styles{Width: 4, Background: "theme.primary", BorderRadius: 2}),
		Stack(Styles{FlexGrow: 1, Gap: 6, Padding: SymmetricInset(0, 6)}, children...))
}

func inlineLabel(text string, base Styles, st []Styles) *BoxElement {
	s := styles.Merge(base, st...)
	label := Styles{FontFamily: s.FontFamily, Color: s.Color, FontWeight: s.FontWeight, FontSize: s.FontSize}
	return Box(s, Text(text, label))
}

// Code displays literal, monospaced content.
func Code(text string, st ...Styles) *BoxElement {
	return inlineLabel(text, Styles{Background: Mix("theme.text", "theme.background", .07), FontFamily: "Go Mono", FontSize: 13, Padding: SymmetricInset(6, 3), BorderRadius: 5}, st)
}

// Kbd renders the name of a key as a keycap.
func Kbd(text string, st ...Styles) *BoxElement {
	return inlineLabel(text, Styles{Background: "theme.surface", BorderColor: "theme.border", BorderWidth: 1, FontSize: 12, FontWeight: "semibold", Padding: SymmetricInset(6, 3), BorderRadius: 5}, st)
}

// Mark emphasizes a short phrase.
func Mark(text string, st ...Styles) *BoxElement {
	return inlineLabel(text, Styles{Background: "#ffe39a", Color: "#392606", Padding: SymmetricInset(3, 1), BorderRadius: 3}, st)
}

// Highlight emphasizes every case-insensitive occurrence of query.
func Highlight(query, text string, st ...Styles) *RichTextElement {
	var spans []RichTextSpan
	runes, q := []rune(text), []rune(query)
	start := 0
	for i := 0; len(q) > 0 && i+len(q) <= len(runes); {
		if !strings.EqualFold(string(runes[i:i+len(q)]), query) {
			i++
			continue
		}
		if i > start {
			spans = append(spans, Span(string(runes[start:i])))
		}
		start = i + len(q)
		spans = append(spans, Span(string(runes[i:start]), Styles{Color: "theme.primary", FontWeight: "bold", TextDecoration: TextDecorationUnderline}))
		i = start
	}
	spans = append(spans, Span(string(runes[start:])))
	return RichText(styles.Merge(Styles{}, st...), spans...)
}

// List presents bulleted items with list semantics.
func List(st Styles, children ...Element) Element {
	rows := make([]Element, len(children))
	for i, child := range children {
		rows[i] = AccessibleGroup(SemanticNode{Kind: SemanticListItem}, Row(Styles{Gap: 8, Align: AlignStart}, Text("•", Styles{Color: "theme.primary"}), child))
	}
	return AccessibleGroup(SemanticNode{Kind: SemanticList}, Stack(styles.Merge(Styles{Gap: 6}, st), rows...))
}

// DataList displays alternating label and value children in two columns.
func DataList(st Styles, children ...Element) *BoxElement {
	return Grid(styles.Merge(Styles{Width: -1, GridColumns: "auto 1fr", Gap: 16, RowGap: 8}, st), children...)
}

// Breadcrumbs separates the links in a navigation path.
func Breadcrumbs(st Styles, children ...Element) *BoxElement {
	var items []Element
	for i, child := range children {
		if i > 0 {
			items = append(items, Text("/", Styles{Color: "theme.muted"}))
		}
		items = append(items, child)
	}
	return Group(st, items...)
}

// Timeline shows each child alongside a point on a vertical line.
func Timeline(st Styles, children ...Element) *BoxElement {
	rows := make([]Element, len(children))
	for i, child := range children {
		dot := Box(Styles{Width: 12, Height: 12, BorderRadius: 6, Background: "theme.primary"})
		marks := []Element{dot}
		if i+1 < len(children) {
			marks = append(marks, Box(Styles{FlexGrow: 1, Width: 2, Background: "theme.border"}))
		}
		rail := Stack(Styles{Align: AlignCenter, Gap: 4, Padding: Inset{Top: 4}}, marks...)
		rows[i] = Row(Styles{Gap: 12, Align: AlignStretch}, rail, Stack(Styles{Padding: Inset{Bottom: 16}, FlexGrow: 1}, child))
	}
	return Stack(st, rows...)
}

// Stat displays a metric with its label and optional supporting content.
func Stat(label, value string, st Styles, children ...Element) *BoxElement {
	header := []Element{Text(label, Styles{FontSize: 13, Color: "theme.muted"}), Text(value, Styles{FontSize: 28, FontWeight: "bold"})}
	return Stack(styles.Merge(Styles{Gap: 5}, st), append(header, children...)...)
}

// EmptyState centers explanatory content and optional actions.
func EmptyState(st Styles, children ...Element) *BoxElement {
	return Stack(styles.Merge(Styles{Width: -1, Padding: UniformInset(28), Align: AlignCenter, Justify: JustifyCenter, Gap: 10}, st), children...)
}

// Alert announces a message and groups related actions.
func Alert(st Styles, children ...Element) Element {
	s := styles.Merge(Styles{Background: Mix("theme.primary", "theme.surface", .09), BorderRadius: 10, Padding: UniformInset(14), Gap: 6}, st)
	return AccessibleGroup(SemanticNode{Kind: SemanticAlert}, Stack(s, children...))
}

// Notification displays an inline status message. Use Toaster for timed messages.
func Notification(st Styles, children ...Element) Element {
	return AccessibleGroup(SemanticNode{Kind: SemanticStatus}, Card(st, children...))
}

// Persona combines an avatar, presence dot, name and supporting text.
func Persona(name, detail, presence string, st ...Styles) *BoxElement {
	var portrait Element = Avatar(name, Styles{Width: 40, Height: 40})
	if presence != "" {
		portrait = Badge("", Styles{Background: presence}).On(portrait)
	}
	return Row(styles.Merge(Styles{Gap: 10}, st...), portrait, Stack(Styles{Gap: 2},
		Text(name, Styles{FontWeight: "semibold"}), Text(detail, Styles{FontSize: 13, Color: "theme.muted"})))
}

// ThemeIcon places an icon on a tinted background.
func ThemeIcon(content Element, st ...Styles) *BoxElement {
	return Center(styles.Merge(Styles{Width: 36, Height: 36, Background: Mix("theme.primary", "theme.surface", .14), BorderRadius: 9}, st...), content)
}

// Indicator pins a dot or label to a child.
func Indicator(label string, content Element, st ...Styles) *BadgeElement {
	return Badge(label, st...).On(content)
}

// ColorSwatch shows a color sample with an accessible name.
func ColorSwatch(color string, st ...Styles) *BoxElement {
	return Box(styles.Merge(Styles{Width: 28, Height: 28, Background: color, BorderRadius: 14, BorderWidth: 1, BorderColor: "theme.border"}, st...), VisuallyHidden(color))
}

// VisuallyHidden exposes a description to accessibility without occupying space.
func VisuallyHidden(text string) Element {
	return dom.Alternative(nativeVisuallyHidden(text), func() dom.Node { return dom.El("span", dom.Attrs{"class": "g-sr"}, text) })
}

func nativeVisuallyHidden(text string) Element {
	return Raw(func(gtx Context) Dimensions {
		elements.RecordSemantic(gtx, SemanticNode{Kind: SemanticText, Label: text}, image.Pt(1, 1))
		return Dimensions{}
	})
}
