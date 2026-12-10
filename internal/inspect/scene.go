// Package inspect records a desktop view while the developer tools are open.
// Access is serialized by the app's frame lock, like the layout pass itself.
package inspect

import (
	"fmt"
	"image"
	"strconv"
)

type Property struct {
	Name, Value string
}

type Node struct {
	Properties                 []Property
	Path, Kind, Label, Details string
	Depth                      int
	Origin, Size               image.Point
	Clip                       interface{ Rect() image.Rectangle }
	children                   int
}

func (n *Node) Bounds() image.Rectangle {
	return image.Rectangle{Min: n.Origin, Max: n.Origin.Add(n.Size)}
}

func (n *Node) VisibleBounds() image.Rectangle {
	r := n.Bounds()
	if n.Clip != nil {
		r = r.Intersect(n.Clip.Rect())
	}
	return r
}

type Scene struct {
	Nodes []*Node
	stack []*Node
	roots int
}

// Current is set for the inspected frame only. Portal frames and measurement
// passes do not contribute nodes.
var Current *Scene

func (s *Scene) Enter(kind, label, details string) *Node {
	n := &Node{Kind: kind, Label: label, Details: details, Depth: len(s.stack)}
	if len(s.stack) == 0 {
		s.roots++
		n.Path = strconv.Itoa(s.roots)
	} else {
		parent := s.stack[len(s.stack)-1]
		parent.children++
		n.Path = fmt.Sprintf("%s/%d", parent.Path, parent.children)
	}
	s.Nodes = append(s.Nodes, n)
	s.stack = append(s.stack, n)
	return n
}

func (s *Scene) Leave(n *Node, size image.Point) { n.Size = size; s.stack = s.stack[:len(s.stack)-1] }

func (s *Scene) Hit(p image.Point) *Node {
	for i := len(s.Nodes) - 1; i >= 0; i-- {
		if n := s.Nodes[i]; p.In(n.VisibleBounds()) {
			return n
		}
	}
	return nil
}
