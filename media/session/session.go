// Package session publishes playback metadata and delivers system media keys.
package session

type Metadata struct {
	Title, Artist, Album, Artwork string
	Playing                       bool
}
type Action string

const (
	Play     Action = "play"
	Pause    Action = "pause"
	Next     Action = "nexttrack"
	Previous Action = "previoustrack"
	Stop     Action = "stop"
	Toggle   Action = "toggle"
)

type Session interface {
	Update(Metadata) error
	Close() error
}
