package base

import (
	"fmt"
	"slices"

	"github.com/xmhrnx/giode/v2/ui/state"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (m *memoEl) WebNode() dom.Node {
	c := webMemos[m.key]
	if c == nil {
		c = &webMemo{}
		webMemos[m.key] = c
	}
	theme, epoch := properties.ThemeVersion(), cacheEpoch.Load()
	if c.reads == nil || c.reads.Changed() || !depsEqual(c.deps, m.deps) || theme != c.theme || epoch != c.epoch {
		c.reads = state.Track()
		defer c.reads.Stop()
		c.retain = nil
		defer pushRetainScope(&c.retain)()
		c.deps = slices.Clone(m.deps)
		c.theme, c.epoch = theme, epoch
		c.child = m.build()
	} else {
		for _, touch := range c.retain {
			touch()
		}
	}
	c.alive = frameNumber
	return dom.El("div", dom.Attrs{"style": "display:contents", "data-g-key": fmt.Sprint(m.key)}, c.child)
}

func (a accessible) WebNode() dom.Node {
	n := SemanticNode{Kind: SemanticText}
	if a.fn != nil {
		a.fn(&n)
	}
	return semanticWeb(n, a.el)
}

func (a accessibleGroup) WebNode() dom.Node { return semanticWeb(a.n, a.el) }
func semanticWeb(s SemanticNode, el Element) dom.Node {
	n := dom.El("div", dom.Attrs{"style": "display:contents"}, el)
	if s.Kind == SemanticHeading {
		n = dom.El(fmt.Sprintf("h%d", max(1, min(6, s.Level))), nil, el)
	}
	switch s.Kind {
	case SemanticAlert, SemanticStatus, SemanticGroup, SemanticList, SemanticListItem, SemanticToolbar:
		n = dom.El("div", dom.Attrs{"role": string(s.Kind)}, el)
	case SemanticProgress:
		n = dom.El("div", dom.Attrs{"role": "progressbar", "aria-valuetext": s.Value}, el)
	case SemanticImage:
		n = dom.El("div", dom.Attrs{"role": "img"}, el)
	}
	if s.Label != "" {
		n = n.With("aria-label", s.Label)
	}
	return n
}

type webMemo struct {
	reads               *state.Tracker
	deps                []any
	retain              []func()
	child               Element
	alive, theme, epoch uint64
}

var webMemos = map[any]*webMemo{}
