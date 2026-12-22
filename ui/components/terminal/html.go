package terminal

import (
	"strings"

	dom "github.com/xmhrnx/giode/v2/internal/webdom"
)

func (t *Terminal) WebNode() dom.Node {
	snap := t.emu.Snapshot(t.scroll)
	var lines []string
	for _, l := range snap.Lines {
		lines = append(lines, l.Text())
	}
	n := dom.El("pre", dom.Attrs{"class": "g-terminal", "tabindex": 0, "role": "log", "aria-label": "Terminal"}, strings.Join(lines, "\n"))
	if t.out != nil {
		n = n.With("onkeydown", func(key string) {
			codes := map[string]string{"Enter": "\r", "Backspace": "\x7f", "Escape": "\x1b", "ArrowUp": "\x1b[A", "ArrowDown": "\x1b[B", "ArrowLeft": "\x1b[D", "ArrowRight": "\x1b[C"}
			if code, ok := codes[key]; ok {
				t.Send([]byte(code))
			} else if len([]rune(key)) == 1 {
				t.Send([]byte(key))
			}
		})
	}
	return n
}
