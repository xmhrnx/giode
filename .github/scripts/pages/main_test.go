package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestAsset(t *testing.T) {
	// Cloudflare workers-utils asset-hash fixture.
	file := fileAsset("index.html", []byte("hello world"))
	if file.Key != "b21ba0581fdc5f20b592c79af3d230e2" || file.Value != "aGVsbG8gd29ybGQ=" || !file.Base64 {
		t.Fatal(file)
	}
}

func TestDirectUpload(t *testing.T) {
	const project = "/accounts/account/pages/projects/docs"
	site := fstest.MapFS{
		"index.html":      {Data: []byte("hello world")},
		"next/index.html": {Data: []byte("hello world")},
		"next/app.js":     {Data: []byte("module")},
	}
	const key = "b21ba0581fdc5f20b592c79af3d230e2"
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		want := "Bearer token"
		if strings.HasPrefix(r.URL.Path, "/pages/") {
			want = "Bearer upload"
		}
		if r.Header.Get("Authorization") != want {
			t.Errorf("wrong authorization for %s", r.URL.Path)
		}
		var result any
		switch r.Method + " " + r.URL.Path {
		case "GET " + project:
			http.NotFound(w, r)
			return
		case "POST /accounts/account/pages/projects":
			if r.Header.Get("Content-Type") != "application/json" {
				t.Error("expected JSON project")
			}
		case "GET " + project + "/upload-token":
			result = map[string]string{"jwt": "upload"}
		case "POST /pages/assets/check-missing":
			var request struct{ Hashes []string }
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.Hashes) != 2 {
				t.Errorf("hashes: %v %v", request, err)
			}
			result = []string{key}
		case "POST /pages/assets/upload":
			var files []asset
			if err := json.NewDecoder(r.Body).Decode(&files); err != nil || len(files) != 1 || files[0].Key != key {
				t.Errorf("unexpected upload: %v %v", files, err)
			}
		case "POST /pages/assets/upsert-hashes":
		case "POST " + project + "/deployments":
			var manifest map[string]string
			if err := json.Unmarshal([]byte(r.FormValue("manifest")), &manifest); err != nil || manifest["/index.html"] != key || manifest["/next/index.html"] != key || manifest["/next/app.js"] == "" {
				t.Errorf("manifest: %v %v", manifest, err)
			}
			if r.FormValue("branch") != "main" || r.FormValue("commit_hash") != "abc" {
				t.Error("missing commit metadata")
			}
			result = map[string]any{"id": "123", "latest_stage": map[string]string{"name": "deploy", "status": "success"}}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]any{"success": true, "result": result})
	}))
	defer server.Close()
	c := client{server.URL, "token", server.Client()}
	if err := c.deploy(site, "account", "docs", "abc"); err != nil {
		t.Fatal(err)
	}
	if calls != 7 {
		t.Fatalf("got %d API calls", calls)
	}
}

func TestRejectedUpload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pages/assets/check-missing" {
			t.Errorf("unexpected request after failure: %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"success":false,"errors":[{"message":"denied"}]}`)
	}))
	defer server.Close()
	c := client{server.URL, "token", server.Client()}
	if _, err := c.upload(fstest.MapFS{"index.html": {}, "next/index.html": {}}); err == nil {
		t.Fatal("expected upload rejection")
	}
}
