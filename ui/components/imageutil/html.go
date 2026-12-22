package imageutil

import dom "github.com/xmhrnx/giode/v2/internal/webdom"

func (i *ImageElement) WebNode() dom.Node { return dom.Image(i.img, "", i.st) }
