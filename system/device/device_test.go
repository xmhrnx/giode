package device

import "testing"

func TestDevice(t *testing.T) {
	d := Get()
	if d.OS == "" || d.Class != Desktop {
		t.Errorf("Get() = %+v", d)
	}
	if d.TotalRAM == 0 {
		t.Error("TotalRAM unknown on Linux")
	}
}
