package sensors

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2/internal/platform"
)

func Read(ctx context.Context, kind Kind) (Sample, error) {
	if err := ctx.Err(); err != nil {
		return Sample{}, err
	}
	name := map[Kind]string{Accelerometer: "accel", Gyroscope: "anglvel", Compass: "magn"}[kind]
	if name == "" {
		return Sample{}, platform.ErrNotSupported
	}
	paths, _ := filepath.Glob("/sys/bus/iio/devices/iio:device*/in_" + name + "_x_raw")
	if len(paths) == 0 {
		return Sample{}, platform.ErrNotSupported
	}
	prefix := strings.TrimSuffix(paths[0], "x_raw")
	read := func(name string) (float64, error) {
		b, err := os.ReadFile(prefix + name)
		if err != nil {
			return 0, err
		}
		return strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
	}
	scale, err := read("scale")
	if err != nil {
		return Sample{}, err
	}
	if kind == Gyroscope {
		scale *= 180 / math.Pi
	}
	var vals [3]float64
	for i, axis := range []string{"x", "y", "z"} {
		v, err := read(axis + "_raw")
		if err != nil {
			return Sample{}, err
		}
		vals[i] = v * scale
	}
	if kind == Compass {
		vals = [3]float64{math.Mod(360+math.Atan2(vals[1], vals[0])*180/math.Pi, 360)}
	}
	return Sample{X: vals[0], Y: vals[1], Z: vals[2], At: time.Now()}, nil
}
