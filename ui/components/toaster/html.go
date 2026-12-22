package toaster

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (t *Toaster) WebNode() dom.Node {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := dom.Styled("div", t.st).With("aria-live", "polite").With("class", "g-toasts")
	add := func(entries []*toast) {
		for _, entry := range entries {
			if t.dismiss[entry.id] || entry.leaving {
				continue
			}
			msg := dom.El("div", dom.Attrs{"data-g-toast": t.duration.Milliseconds()}, entry.msg)
			if entry.action != nil {
				msg = msg.Add(dom.Button(entry.label, entry.action))
			}
			n = n.Add(msg.Add(dom.Button("×", nil).With("aria-label", "Dismiss").With("data-g-close", true).With("onclick", dom.Bind(func() { t.Dismiss(entry.id) }, false))))
		}
	}
	add(t.toasts)
	add(t.pending)
	return n
}
