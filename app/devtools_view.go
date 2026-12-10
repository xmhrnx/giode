package app

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"github.com/xmhrnx/giode/v2/internal/inspect"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

type toolRow struct{ selectRow, fold widget.Clickable }

var (
	toolPanel        = toolColor(0xf5f7fa)
	toolLine         = toolColor(0xd9dee6)
	toolText         = toolColor(0x202733)
	toolMuted        = toolColor(0x556171)
	toolAccent       = toolColor(0x255eb7)
	toolSelected     = toolColor(0xe6effe)
	toolBuild        = toolColor(0x276fa3)
	toolRender       = toolColor(0x7653b0)
	toolPickIcon     = toolIcon(icons.ImageCenterFocusStrong)
	toolElementsIcon = toolIcon(icons.ActionCode)
	toolProfileIcon  = toolIcon(icons.ActionTimeline)
	toolRecordIcon   = toolIcon(icons.AVFiberManualRecord)
	toolStopIcon     = toolIcon(icons.AVStop)
	toolOpenIcon     = toolIcon(icons.NavigationExpandMore)
	toolClosedIcon   = toolIcon(icons.NavigationChevronRight)
)

func toolColor(rgb uint32) color.NRGBA {
	return color.NRGBA{uint8(rgb >> 16), uint8(rgb >> 8), uint8(rgb), 255}
}

func toolIcon(data []byte) *widget.Icon {
	icon, err := widget.NewIcon(data)
	if err != nil {
		panic(err)
	}
	return icon
}

func toolFill(gtx layout.Context, size image.Point, c color.NRGBA) {
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: size}.Op())
}

func toolDivider(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Constraints.Max.X, max(1, gtx.Dp(1)))
	toolFill(gtx, size, toolLine)
	return layout.Dimensions{Size: size}
}

func (d *devTools) caption(size unit.Sp, value string, tint color.NRGBA, weight font.Weight) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		l := material.Label(d.theme, size, value)
		l.Color = tint
		l.Font.Weight = weight
		l.MaxLines = 1
		return l.Layout(gtx)
	}
}

func toolGlyph(icon *widget.Icon, size unit.Dp, tint color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		px := gtx.Dp(size)
		gtx.Constraints = layout.Exact(image.Pt(px, px))
		return icon.Layout(gtx, tint)
	}
}

// toolBand centers natural-height content in a shared row. Gio's west
// alignment keeps the minimum height when it measures its child.
func toolBand(gtx layout.Context, height unit.Dp, content layout.Widget) layout.Dimensions {
	gtx.Constraints.Min.Y = min(gtx.Dp(height), gtx.Constraints.Max.Y)
	return layout.W.Layout(gtx, func(inner layout.Context) layout.Dimensions {
		inner.Constraints.Min.Y = 0
		return content(inner)
	})
}

func (d *devTools) list(state *widget.List) material.ListStyle {
	l := material.List(d.theme, state)
	l.AnchorStrategy = material.Overlay
	return l
}

func (d *devTools) control(w *widget.Clickable, icon *widget.Icon, name string, active bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return w.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			pointer.CursorPointer.Add(gtx.Ops)
			fg := toolMuted
			if active {
				fg = toolAccent
			}
			return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				size := gtx.Constraints.Min
				if w.Hovered() || gtx.Focused(w) {
					toolFill(gtx, size, toolSelected)
				}
				if active {
					paint.FillShape(gtx.Ops, toolAccent, clip.Rect(image.Rect(0, size.Y-gtx.Dp(3), size.X, size.Y)).Op())
				}
				return layout.Dimensions{Size: size}
			}, func(gtx layout.Context) layout.Dimensions {
				return toolBand(gtx, 44, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(toolGlyph(icon, 16, fg)), layout.Rigid(layout.Spacer{Width: 8}.Layout), layout.Rigid(d.caption(13, name, fg, font.Medium)))
					})
				})
			})
		})
	}
}

func (d *devTools) toolbar(gtx layout.Context) layout.Dimensions {
	action := d.control(&d.picker, toolPickIcon, "Pick element", d.picking)
	if d.picking {
		action = d.control(&d.picker, toolPickIcon, "Cancel picker", true)
	}
	if d.profiler {
		action = d.control(&d.record, toolRecordIcon, "Record", false)
		if d.recording {
			action = d.control(&d.record, toolStopIcon, "Stop recording", true)
		}
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(d.control(&d.elementsTab, toolElementsIcon, "Elements", !d.profiler)),
		layout.Rigid(d.control(&d.profilerTab, toolProfileIcon, "Profiler", d.profiler)),
		layout.Flexed(1, layout.Spacer{}.Layout), layout.Rigid(action))
}

func (d *devTools) heading(title, value string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			toolFill(gtx, gtx.Constraints.Min, toolPanel)
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}, func(gtx layout.Context) layout.Dimensions {
			return toolBand(gtx, 36, func(inner layout.Context) layout.Dimensions {
				inner.Constraints.Min.X = inner.Constraints.Max.X
				return layout.Inset{Left: 16, Right: 16}.Layout(inner, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
						layout.Flexed(1, d.caption(13, title, toolText, font.SemiBold)), layout.Rigid(d.caption(12, value, toolMuted, font.Normal)))
				})
			})
		})
	}
}

func (d *devTools) inspectView(gtx layout.Context) layout.Dimensions {
	axis := layout.Horizontal
	if gtx.Constraints.Max.X < gtx.Dp(620) {
		axis = layout.Vertical
	}
	return layout.Flex{Axis: axis}.Layout(gtx, layout.Flexed(.56, d.hierarchy), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		if axis == layout.Vertical {
			return toolDivider(gtx)
		}
		size := image.Pt(max(1, gtx.Dp(1)), gtx.Constraints.Max.Y)
		toolFill(gtx, size, toolLine)
		return layout.Dimensions{Size: size}
	}), layout.Flexed(.44, d.properties))
}

func (d *devTools) hierarchy(gtx layout.Context) layout.Dimensions {
	nodes := d.scene.Nodes
	var visible []int
	hiddenDepth := -1
	for i, n := range nodes {
		if hiddenDepth >= 0 && n.Depth > hiddenDepth {
			continue
		}
		hiddenDepth = -1
		if d.folded[n.Path] {
			hiddenDepth = n.Depth
		}
		if d.reveal && n.Path == d.selected {
			d.tree.ScrollTo(len(visible))
			d.reveal = false
		}
		visible = append(visible, i)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(d.heading("Component tree", fmt.Sprintf("%d elements", len(nodes)))), layout.Rigid(toolDivider), layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		return d.list(&d.tree).Layout(gtx, len(visible), func(gtx layout.Context, i int) layout.Dimensions {
			idx := visible[i]
			n := nodes[idx]
			branch := idx+1 < len(nodes) && nodes[idx+1].Depth > n.Depth
			row := d.rows[n.Path]
			if row == nil {
				row = new(toolRow)
				d.rows[n.Path] = row
			}
			if row.fold.Clicked(gtx) {
				d.folded[n.Path] = !d.folded[n.Path]
				d.window.Invalidate()
			}
			if row.selectRow.Clicked(gtx) {
				d.selected = n.Path
				d.details.ScrollTo(0)
				d.picking = false
				d.refresh()
			}
			height := gtx.Dp(30)
			width := gtx.Constraints.Max.X
			if n.Path == d.selected {
				toolFill(gtx, image.Pt(width, height), toolSelected)
				toolFill(gtx, image.Pt(gtx.Dp(3), height), toolAccent)
			} else if row.selectRow.Hovered() || gtx.Focused(&row.selectRow) {
				toolFill(gtx, image.Pt(width, height), toolPanel)
			}
			for level := 0; level < min(n.Depth, 12); level++ {
				x := gtx.Dp(unit.Dp(20 + 16*level))
				paint.FillShape(gtx.Ops, toolLine, clip.Rect(image.Rect(x, 0, x+1, height)).Op())
			}
			gtx.Constraints = layout.Exact(image.Pt(width, height))
			return layout.Inset{Left: unit.Dp(9 + min(n.Depth, 12)*16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !branch {
						return layout.Spacer{Width: 22}.Layout(gtx)
					}
					return row.fold.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						icon := toolOpenIcon
						name := "Collapse " + n.Kind
						if d.folded[n.Path] {
							icon = toolClosedIcon
							name = "Expand " + n.Kind
						}
						semantic.LabelOp(name).Add(gtx.Ops)
						pointer.CursorPointer.Add(gtx.Ops)
						return layout.UniformInset(3).Layout(gtx, toolGlyph(icon, 16, toolMuted))
					})
				}), layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.Y = height
					return row.selectRow.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						pointer.CursorPointer.Add(gtx.Ops)
						return toolBand(gtx, 30, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
								layout.Rigid(d.caption(13, n.Kind, toolText, font.Medium)),
								layout.Rigid(layout.Spacer{Width: 8}.Layout),
								layout.Flexed(1, d.caption(13, n.Label, toolMuted, font.Normal)))
						})
					})
				}))
			})
		})
	}))
}

func (d *devTools) properties(gtx layout.Context) layout.Dimensions {
	n := d.node(d.selected)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(d.heading("Properties", "")), layout.Rigid(toolDivider), layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		if n == nil {
			hint := "Select a component in the tree or use Pick element."
			if d.picking {
				hint = "Click an element in the app window."
			}
			return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				l := material.Label(d.theme, 14, hint)
				l.Color = toolMuted
				return l.Layout(gtx)
			})
		}
		r := n.Bounds()
		fields := []inspect.Property{{Name: "Size", Value: fmt.Sprintf("%d × %d px", r.Dx(), r.Dy())}, {Name: "Origin", Value: fmt.Sprintf("%d, %d px", r.Min.X, r.Min.Y)}}
		if n.Label != "" {
			fields = append(fields, inspect.Property{Name: "Label", Value: n.Label})
		}
		if n.Details != "" {
			fields = append(fields, inspect.Property{Name: "Value", Value: n.Details})
		}
		fields = append(fields, n.Properties...)
		return d.list(&d.details).Layout(gtx, len(fields)+1, func(gtx layout.Context, i int) layout.Dimensions {
			if i == 0 {
				return layout.Inset{Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return toolBand(gtx, 44, d.caption(18, n.Kind, toolText, font.Medium))
				})
			}
			return d.propertyRow(gtx, fields[i-1])
		})
	}))
}

func (d *devTools) propertyRow(gtx layout.Context, field inspect.Property) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 16, Right: 16, Top: 6, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = min(gtx.Dp(104), gtx.Constraints.Max.X/2)
					return d.caption(13, field.Name, toolMuted, font.Normal)(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return propertySwatch(gtx, field) }),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					l := material.Label(d.theme, 13, field.Value)
					l.Color = toolText
					return l.Layout(gtx)
				}))
		})
	}), layout.Rigid(toolDivider))
}

func propertySwatch(gtx layout.Context, field inspect.Property) layout.Dimensions {
	if field.Name != "Color" && field.Name != "Background" {
		return layout.Dimensions{}
	}
	col, err := properties.ParseColor(field.Value)
	if err != nil {
		return layout.Dimensions{}
	}
	edge := gtx.Dp(14)
	toolFill(gtx, image.Pt(edge, edge), toolMuted)
	inner := clip.Rect(image.Rect(1, 1, edge-1, edge-1)).Op()
	paint.FillShape(gtx.Ops, toolColor(0xffffff), inner)
	paint.FillShape(gtx.Ops, col, inner)
	return layout.Dimensions{Size: image.Pt(edge+gtx.Dp(6), edge), Baseline: gtx.Dp(2)}
}

func (d *devTools) profile(gtx layout.Context) layout.Dimensions {
	st := d.capture.stats()
	d.capture.mu.Lock()
	samples := make([]frameSample, d.capture.n)
	for i := range samples {
		samples[i] = d.capture.buf[(d.capture.next-1-i+len(d.capture.buf))%len(d.capture.buf)]
	}
	d.capture.mu.Unlock()
	status := "No recording"
	if d.recording {
		status = "Recording"
	} else if len(samples) > 0 {
		status = "Capture stopped"
	}
	if st.Frames > 0 {
		status = fmt.Sprintf("%s  ·  %d frames", status, st.Frames)
		if st.FPS > 0 {
			status += fmt.Sprintf("  ·  %.1f fps", st.FPS)
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(d.heading("Frame timeline", status)),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 16, Right: 16, Top: 12, Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return d.timeline(gtx, samples) })
		}),
		layout.Rigid(d.frameColumns([4]string{"Phase", "Average", "P95", "Peak"}, true)),
		layout.Rigid(d.phase("Build", st.Build, st.Frames > 0)),
		layout.Rigid(d.phase("Render", st.Render, st.Frames > 0)),
		layout.Rigid(toolDivider), layout.Rigid(d.heading("Frame history", "Newest first")),
		layout.Rigid(d.frameColumns([4]string{"Frame", "Build", "Render", "Total"}, true)),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return d.list(&d.history).Layout(gtx, len(samples), func(gtx layout.Context, i int) layout.Dimensions {
				s := samples[i]
				return d.frameColumns([4]string{fmt.Sprint(d.frameNumber - i), ms(s.build), ms(s.render), ms(s.build + s.render)}, false)(gtx)
			})
		}))
}

func (d *devTools) timeline(gtx layout.Context, samples []frameSample) layout.Dimensions {
	var ceiling time.Duration = time.Second / 60
	for _, s := range samples {
		ceiling = max(ceiling, s.build+s.render)
	}
	height := min(gtx.Constraints.Max.Y, gtx.Dp(80))
	width := gtx.Constraints.Max.X
	toolFill(gtx, image.Pt(width, height), toolPanel)
	for _, y := range []int{0, height / 2, height - 1} {
		paint.FillShape(gtx.Ops, toolLine, clip.Rect(image.Rect(0, y, width, y+1)).Op())
	}
	slots := max(len(samples), 24)
	gutter := gtx.Dp(50)
	plotWidth := max(0, width-gutter)
	for i, s := range samples {
		slot := len(samples) - 1 - i
		x0 := gutter + slot*plotWidth/slots
		x1 := max(x0+1, gutter+(slot+1)*plotWidth/slots-1)
		build := height - int(float64(height)*float64(s.build)/float64(ceiling))
		total := height - int(float64(height)*float64(s.build+s.render)/float64(ceiling))
		paint.FillShape(gtx.Ops, toolBuild, clip.Rect(image.Rect(x0, build, x1, height)).Op())
		paint.FillShape(gtx.Ops, toolRender, clip.Rect(image.Rect(x0, total, x1, build)).Op())
	}
	label := ms(ceiling)
	if len(samples) == 0 {
		label = "Press Record, then interact with the app."
	}
	layout.Inset{Top: 5, Left: 8}.Layout(gtx, d.caption(12, label, toolMuted, font.Normal))
	return layout.Dimensions{Size: image.Pt(width, height)}
}

func (d *devTools) phase(name string, timing FrameTiming, available bool) layout.Widget {
	values := [4]string{name, "—", "—", "—"}
	if available {
		values = [4]string{name, ms(timing.Avg), ms(timing.P95), ms(timing.Max)}
	}
	return d.frameColumns(values, false)
}

func (d *devTools) frameColumns(values [4]string, header bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Background{}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min
			if header {
				toolFill(gtx, size, toolPanel)
			}
			paint.FillShape(gtx.Ops, toolLine, clip.Rect(image.Rect(0, size.Y-1, size.X, size.Y)).Op())
			return layout.Dimensions{Size: size}
		}, func(gtx layout.Context) layout.Dimensions {
			return toolBand(gtx, 28, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Inset{Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var cols [4]layout.FlexChild
					for i, v := range values {
						cols[i] = layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							l := material.Label(d.theme, 13, v)
							l.MaxLines = 1
							l.Color = toolText
							if header {
								l.Color = toolMuted
								l.Font.Weight = font.Medium
							}
							if i > 0 {
								l.Alignment = text.End
							}
							if i == 0 && v == "Build" {
								l.Color = toolBuild
							}
							if i == 0 && v == "Render" {
								l.Color = toolRender
							}
							return l.Layout(gtx)
						})
					}
					return layout.Flex{Alignment: layout.Baseline}.Layout(gtx, cols[:]...)
				})
			})
		})
	}
}
