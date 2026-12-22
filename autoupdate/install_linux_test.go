//go:build !android

package autoupdate

import (
	"archive/tar"
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestStores(t *testing.T) {
	for _, key := range []string{"SNAP", "FLATPAK_ID", "SNAP_NAME"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "installed")
			if !Managed() {
				t.Fatal("store install was not detected")
			}
		})
	}
}

func TestStoreSchedulesAndManualCheck(t *testing.T) {
	t.Setenv("FLATPAK_ID", "example.app")
	old := client
	t.Cleanup(func() { client = old })
	synctest.Test(t, func(t *testing.T) {
		var requests, notifications atomic.Int32
		client = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != "api.github.com" {
				t.Error("store requested an asset", r.URL)
			}
			requests.Add(1)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`[{"tag_name":"v1.2.0"}]`))}, nil
		})}
		s := Config{Repo: "orchard", Name: "Orchard", Version: "v1.1.0", Notify: func(string) { notifications.Add(1) }}.Start()
		defer s.Stop()
		s.SetEnabled(true)
		synctest.Wait()
		time.Sleep(4 * time.Second)
		synctest.Wait()
		if requests.Load() != 1 || notifications.Load() != 1 {
			t.Fatal(requests.Load(), notifications.Load())
		}
		time.Sleep(6 * time.Hour)
		synctest.Wait()
		if requests.Load() != 2 || notifications.Load() != 1 {
			t.Fatal(requests.Load(), notifications.Load())
		}
		s.SetEnabled(false)
		time.Sleep(7 * time.Hour)
		synctest.Wait()
		if requests.Load() != 2 {
			t.Fatal("checked after opt-out")
		}
		msg, err := s.Check(context.Background())
		if err != nil || !strings.Contains(msg, "store") || requests.Load() != 3 || notifications.Load() != 1 {
			t.Fatal(msg, err, requests.Load(), notifications.Load())
		}
	})
}

func TestPortableDeb(t *testing.T) {
	for _, name := range []string{"./usr/bin/coffer", "usr/bin/coffer", "../../usr/bin/coffer", "usr/bin/other"} {
		var archive, dst bytes.Buffer
		w := tar.NewWriter(&archive)
		if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0755, Size: 3, Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		w.Write([]byte("app"))
		w.Close()
		err := extractDeb(&archive, &dst, "coffer")
		valid := name == "./usr/bin/coffer" || name == "usr/bin/coffer"
		if valid != (err == nil) || valid != (dst.String() == "app") {
			t.Fatal(name, err)
		}
	}
}
