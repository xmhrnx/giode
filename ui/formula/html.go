package formula

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (f *Formula) WebNode() dom.Node {
	tag := "div"
	if f.inline {
		tag = "span"
	}
	return dom.Styled(tag, f.st, f.src).With("role", "math")
}
