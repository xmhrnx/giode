// Command pages publishes a staged static site using Cloudflare Pages Direct
// Upload. Keep deployment credentials and dependencies out of the site build.
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"github.com/zeebo/blake3"
)

type client struct {
	base, token string
	http        *http.Client
}

func main() {
	account, project, token := os.Getenv("CLOUDFLARE_ACCOUNT_ID"), os.Getenv("PROJECT"), os.Getenv("CLOUDFLARE_API_TOKEN")
	if len(os.Args) != 2 || account == "" || project == "" || token == "" {
		log.Fatal("usage: pages SITE_DIR with PROJECT, CLOUDFLARE_ACCOUNT_ID and CLOUDFLARE_API_TOKEN")
	}
	c := client{"https://api.cloudflare.com/client/v4", token, &http.Client{Timeout: 2 * time.Minute}}
	if err := c.deploy(os.DirFS(os.Args[1]), account, project, os.Getenv("GITHUB_SHA")); err != nil {
		log.Fatal(err)
	}
}

var errNotFound = errors.New("Pages resource not found")

type form map[string]string

// Cloudflare uses a common JSON envelope for project and asset requests.
func (c client) call(endpoint string, body, result any) error {
	method, contentType := http.MethodGet, ""
	var r io.Reader
	switch value := body.(type) {
	case nil:
	case form:
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		for k, v := range value {
			if err := w.WriteField(k, v); err != nil {
				return err
			}
		}
		if err := w.Close(); err != nil {
			return err
		}
		method, contentType, r = http.MethodPost, w.FormDataContentType(), &buf
	default:
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		method, contentType, r = http.MethodPost, "application/json", bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base+endpoint, r)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("%s: %w", endpoint, errNotFound)
	}
	var envelope struct {
		Success bool
		Errors  []struct {
			Code    int
			Message string
		}
		Result json.RawMessage
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("%s: %s: %w", endpoint, resp.Status, err)
	}
	if resp.StatusCode/100 != 2 || !envelope.Success {
		return fmt.Errorf("%s: %s: %v", endpoint, resp.Status, envelope.Errors)
	}
	if result != nil {
		return json.Unmarshal(envelope.Result, result)
	}
	return nil
}

type asset struct {
	Key      string            `json:"key"`
	Value    string            `json:"value"`
	Metadata map[string]string `json:"metadata"`
	Base64   bool              `json:"base64"`
}

func fileAsset(name string, b []byte) asset {
	ext := path.Ext(name)
	value := base64.StdEncoding.EncodeToString(b)
	// Match Cloudflare's asset-hash contract, including the extension.
	digest := blake3.Sum256([]byte(value + strings.TrimPrefix(ext, ".")))
	mediaType := mime.TypeByExtension(ext)
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}
	return asset{hex.EncodeToString(digest[:16]), value, map[string]string{"contentType": mediaType}, true}
}

func (c client) upload(site fs.FS) (string, error) {
	manifest := make(map[string]string)
	files := make(map[string]asset)
	var keys []string
	err := fs.WalkDir(site, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unexpected asset %s", name)
		}
		b, err := fs.ReadFile(site, name)
		if err != nil {
			return err
		}
		f := fileAsset(name, b)
		manifest["/"+name] = f.Key
		if _, exists := files[f.Key]; !exists {
			files[f.Key] = f
			keys = append(keys, f.Key)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if manifest["/index.html"] == "" || manifest["/next/index.html"] == "" {
		return "", errors.New("expected both release and Next pages")
	}
	hashes := map[string][]string{"hashes": keys}
	var missing []string
	if err := c.call("/pages/assets/check-missing", hashes, &missing); err != nil {
		return "", err
	}
	for len(missing) > 0 {
		var batch []asset
		for size := 0; len(missing) > 0 && size < 16<<20; {
			f, ok := files[missing[0]]
			if !ok {
				return "", errors.New("unknown asset requested by Pages")
			}
			missing = missing[1:]
			batch = append(batch, f)
			size += len(f.Value)
		}
		if err := c.call("/pages/assets/upload", batch, nil); err != nil {
			return "", err
		}
	}
	if err := c.call("/pages/assets/upsert-hashes", hashes, nil); err != nil {
		return "", err
	}
	b, err := json.Marshal(manifest)
	return string(b), err
}

func (c client) deploy(site fs.FS, account, project, commit string) error {
	projects := "/accounts/" + url.PathEscape(account) + "/pages/projects"
	route := projects + "/" + url.PathEscape(project)
	if err := c.call(route, nil, nil); errors.Is(err, errNotFound) {
		if err := c.call(projects, map[string]any{"name": project, "production_branch": "main"}, nil); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	var upload struct{ JWT string }
	if err := c.call(route+"/upload-token", nil, &upload); err != nil {
		return err
	}
	if upload.JWT == "" {
		return errors.New("Pages did not supply an upload token")
	}
	assets := c
	assets.token = upload.JWT
	manifest, err := assets.upload(site)
	if err != nil {
		return err
	}
	fields := form{"manifest": manifest, "branch": "main", "commit_dirty": "true"}
	if commit != "" {
		fields["commit_hash"] = commit
	}
	var deployment struct {
		ID, URL string
		Stage   struct{ Name, Status string } `json:"latest_stage"`
	}
	if err := c.call(route+"/deployments", fields, &deployment); err != nil {
		return err
	}
	if deployment.ID == "" {
		return errors.New("missing deployment ID")
	}
	status := route + "/deployments/" + url.PathEscape(deployment.ID)
	for attempt := 0; attempt < 60; attempt++ {
		stage := deployment.Stage
		if stage.Name == "deploy" && stage.Status == "success" {
			log.Printf("Published %s", deployment.URL)
			return nil
		}
		if stage.Status == "failure" || stage.Status == "canceled" {
			return fmt.Errorf("deployment %s: %s %s", deployment.ID, stage.Name, stage.Status)
		}
		time.Sleep(3 * time.Second)
		if err := c.call(status, nil, &deployment); err != nil {
			return err
		}
	}
	return fmt.Errorf("timed out waiting for deployment %s", deployment.ID)
}
