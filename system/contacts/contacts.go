// Package contacts reads user-selected contacts and vCard address books.
package contacts

import (
	"context"
	"errors"
	"io"

	"github.com/emersion/go-vcard"
	"github.com/xmhrnx/giode/v2/app"
	"github.com/xmhrnx/giode/v2/system/files"
)

type Contact struct {
	Name         string
	Email, Phone []string
}

func Read(r io.Reader) ([]Contact, error) {
	d := vcard.NewDecoder(r)
	var contacts []Contact
	for {
		c, err := d.Decode()
		if errors.Is(err, io.EOF) {
			return contacts, nil
		}
		if err != nil {
			return nil, err
		}
		contacts = append(contacts, Contact{c.Value("FN"), c.Values("EMAIL"), c.Values("TEL")})
	}
}
func Write(w io.Writer, contacts []Contact) error {
	e := vcard.NewEncoder(w)
	for _, v := range contacts {
		c := vcard.Card{}
		c.SetValue("VERSION", "4.0")
		c.SetValue("FN", v.Name)
		for _, m := range v.Email {
			c.AddValue("EMAIL", m)
		}
		for _, p := range v.Phone {
			c.AddValue("TEL", p)
		}
		if err := e.Encode(c); err != nil {
			return err
		}
	}
	return nil
}
func pickFile(ctx context.Context, a *app.App) ([]Contact, error) {
	f, err := files.Open(ctx, a, files.Filter{Extensions: []string{"vcf"}})
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Read(f)
}
