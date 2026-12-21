package session

import (
	"sync"
	"syscall/js"

	"github.com/xmhrnx/giode/v2/internal/browser"
)

type player struct {
	cb   js.Func
	once sync.Once
}

func Open(m Metadata, fn func(Action)) (Session, error) {
	p := &player{}
	p.cb = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if fn != nil {
			go fn(Action(args[0].String()))
		}
		return nil
	})
	if err := p.Update(m); err != nil {
		p.cb.Release()
		return nil, err
	}
	return p, nil
}
func (p *player) Update(m Metadata) error {
	_, err := browser.Call("nowPlaying", m.Title, m.Artist, m.Album, m.Artwork, m.Playing, p.cb)
	return err
}
func (p *player) Close() error {
	p.once.Do(func() { browser.Call("nowPlayingClose", p.cb); p.cb.Release() })
	return nil
}
