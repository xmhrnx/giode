package battery

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func Current(ctx context.Context) (Status, error) {
	if err := ctx.Err(); err != nil {
		return Status{}, err
	}
	dirs, _ := filepath.Glob("/sys/class/power_supply/*")
	for _, d := range dirs {
		read := func(key string) string {
			b, _ := os.ReadFile(filepath.Join(d, key))
			return strings.TrimSpace(string(b))
		}
		if read("type") != "Battery" {
			continue
		}
		n, err := strconv.Atoi(read("capacity"))
		if err != nil {
			continue
		}
		profile, err := os.ReadFile("/sys/firmware/acpi/platform_profile")
		s := read("status")
		return Status{float64(n) / 100, s == "Charging" || s == "Full", strings.TrimSpace(string(profile)) == "low-power", err == nil}, nil
	}
	return Status{}, platform.ErrNotSupported
}
