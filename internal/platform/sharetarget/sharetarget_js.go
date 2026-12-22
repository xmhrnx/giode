package sharetarget

import (
	"os"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/browser"
	"github.com/xmhrnx/giode/v2/internal/mobile"
)

func IsShareScheme(string) bool { return false }

func Listen(deliver func(mobile.Shared)) error {
	if js.Global().Get("location").Get("search").String() != "?giode-share" {
		return nil
	}
	var receive js.Func
	receive = js.FuncOf(func(_ js.Value, args []js.Value) any {
		defer receive.Release()
		go func() {
			content := mobile.Shared{Text: args[0].String(), Subject: args[1].String()}
			for i := 0; i < args[2].Length(); i++ {
				path := args[2].Index(i).String()
				f, err := os.Open(path)
				if err != nil {
					continue
				}
				os.Remove(path)
				meta := args[3].Index(i)
				content.Files = append(content.Files, mobile.SharedFile{File: f, Name: meta.Get("name").String(), MIME: meta.Get("type").String(), Size: int64(meta.Get("size").Float())})
			}
			deliver(content)
		}()
		return nil
	})
	_, err := browser.Call("shares", receive)
	if err != nil {
		receive.Release()
	}
	return err
}
