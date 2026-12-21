//go:build !ios

package battery

import (
	"context"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func Current(ctx context.Context) (Status, error) {
	b, err := exec.CommandContext(ctx, "pmset", "-g", "batt").Output()
	if err != nil {
		return Status{}, err
	}
	m := regexp.MustCompile("([0-9]+)%;[ ]*([^;]+)").FindSubmatch(b)
	if m == nil {
		return Status{}, platform.ErrNotSupported
	}
	n, _ := strconv.Atoi(string(m[1]))
	profile, err := exec.CommandContext(ctx, "pmset", "-g").Output()
	return Status{float64(n) / 100, strings.HasPrefix(string(m[2]), "charg"), regexp.MustCompile("lowpowermode +1").Match(profile), err == nil && strings.Contains(string(profile), "lowpowermode")}, nil
}
