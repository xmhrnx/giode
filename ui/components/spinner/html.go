package spinner

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (s *SpinnerElement) WebNode() dom.Node {
	return dom.Styled("span", s.st).With("role", "status").With("aria-label", "Loading").With("class", "g-spinner")
}
