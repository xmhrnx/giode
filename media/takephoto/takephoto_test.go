package takephoto

import (
	"testing"

	"github.com/xmhrnx/giode/v2/internal/optin"
)

// Importing the package turns the feature on.
func TestLinked(t *testing.T) {
	if !optin.TakePhotoLinked {
		t.Error("not linked")
	}
}
