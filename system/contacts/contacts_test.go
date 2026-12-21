package contacts

import (
	"bytes"
	"reflect"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	people := []Contact{{"Demo", []string{"a@example.org", "b@example.org"}, []string{"+12025550101"}}}
	var buf bytes.Buffer
	if err := Write(&buf, people); err != nil {
		t.Fatal(err)
	}
	out, err := Read(&buf)
	if err != nil || !reflect.DeepEqual(out, people) {
		t.Fatal(out, err)
	}
}
