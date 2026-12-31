// Package updates finds the newest release of booster at GitHub and gets it. How a
// release is packed is what the pipeline and packaging/check-release.sh hold to.
package updates

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/versions"
)

const (
	askTime = 30 * time.Second
	getTime = 15 * time.Minute
	runTime = 10 * time.Second
	// maxSize is far more than a release has, and less than the memory of a machine.
	maxSize = 256 << 20
)

// releasePage and a number are the page of a release for a person.
const releasePage = "https://github.com/kinesium/booster/releases/tag/v"

// commitPage and a commit are the page of it, and comparePage and two of them are all that
// came from the one to the other.
const (
	commitPage  = "https://github.com/kinesium/booster/commit/"
	comparePage = "https://github.com/kinesium/booster/compare/"
)

// ErrNone says that no release is out.
var ErrNone = errors.New("booster has no release yet")

// api is booster's repository in the API of GitHub. A rehearsal stamps a stand-in
// with -ldflags -X.
var api = "https://api.github.com/repos/kinesium/booster"

// Source is where the releases are.
type Source struct {
	API string // the repository's address in GitHub's API
}

// GitHub has the releases that the pipeline makes.
func GitHub() Source { return Source{API: api} }

// Release is one that is out, with its file for this system.
type Release struct {
	Number versions.Number
	Size   int64 // of the packed file, in bytes
	commit string
	out    time.Time // when it came out
	page   string    // what is new in it, at GitHub; "" when GitHub does not say
	url    string
	digest string // sha256 in hexadecimal digits
}

// packed is the name of the file with a release for this system.
func packed() string { return "booster-" + runtime.GOOS + "-" + runtime.GOARCH + ".tar.gz" }

// Newest is the release that came out last.
func (s Source) Newest(ctx context.Context) (Release, error) {
	ctx, stop := context.WithTimeout(ctx, askTime)
	defer stop()
	var doc struct {
		Tag    string    `json:"tag_name"`
		Commit string    `json:"target_commitish"` // the pipeline names the commit itself
		Out    time.Time `json:"published_at"`
		Page   string    `json:"html_url"`
		Assets []struct {
			Name   string `json:"name"`
			Size   int64  `json:"size"`
			Digest string `json:"digest"`
			URL    string `json:"browser_download_url"`
		} `json:"assets"`
	}
	body, status, err := get(ctx, s.API+"/releases/latest", 1<<20)
	switch {
	case err != nil:
		return Release{}, fmt.Errorf("ask GitHub for the newest release: %w", err)
	case status == http.StatusNotFound:
		return Release{}, ErrNone
	case status != http.StatusOK:
		return Release{}, fmt.Errorf("ask GitHub for the newest release: %s", refusal(status, body))
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return Release{}, fmt.Errorf("the newest release at GitHub: %w", err)
	}
	number, err := versions.ParseNumber(strings.TrimPrefix(doc.Tag, "v"))
	if err != nil {
		return Release{}, fmt.Errorf("the newest release at GitHub: %w", err)
	}
	if !strings.HasPrefix(doc.Page, "https://github.com/") {
		doc.Page = "" // the window opens it in the browser
	}
	for _, a := range doc.Assets {
		if a.Name != packed() {
			continue
		}
		digest, ok := strings.CutPrefix(a.Digest, "sha256:")
		if !ok {
			return Release{}, fmt.Errorf("GitHub gives no sha256 of %s in the release %v", a.Name, number)
		}
		return Release{Number: number, Size: a.Size, commit: doc.Commit, out: doc.Out, page: doc.Page, url: a.URL, digest: digest}, nil
	}
	return Release{}, fmt.Errorf("the release %v has no booster for this system (%s)", number, packed())
}

// Get puts the release into the empty folder dir, and proves that it is the one that
// GitHub names and that it runs on this system.
func (r Release) Get(ctx context.Context, dir string) (versions.Item, error) {
	item, err := r.get(ctx, dir)
	if err != nil {
		return "", fmt.Errorf("get booster %v: %w", r.Number, err)
	}
	return item, nil
}

func (r Release) get(ctx context.Context, dir string) (versions.Item, error) {
	if r.Size > maxSize {
		return "", fmt.Errorf("it has %d bytes, which no booster has", r.Size)
	}
	ctx, stop := context.WithTimeout(ctx, getTime)
	defer stop()
	file, status, err := get(ctx, r.url, r.Size)
	if err != nil {
		return "", err
	}
	if status != http.StatusOK {
		return "", errors.New(refusal(status, file))
	}
	if sum := sha256.Sum256(file); hex.EncodeToString(sum[:]) != r.digest {
		return "", errors.New("what came is not what GitHub names: its sha256 is another one")
	}
	item, err := unpack(file, dir)
	if err != nil {
		return "", fmt.Errorf("unpack it: %w", err)
	}
	return item, r.runs(ctx, item)
}

// runs starts the program that came. One that needs a newer system fails here, and
// not in the place of the booster that is installed.
func (r Release) runs(ctx context.Context, item versions.Item) error {
	said, err := versionOf(ctx, item)
	if err != nil {
		return fmt.Errorf("it does not run on this system: %w: %s", err, said)
	}
	if want := "booster " + r.Number.String(); said != want && !strings.HasPrefix(said, want+" ") {
		return fmt.Errorf("it says that it is %q", said)
	}
	return nil
}

// versionOf is what the program says of its version.
func versionOf(ctx context.Context, item versions.Item) (string, error) {
	ctx, stop := context.WithTimeout(ctx, runTime)
	defer stop()
	out, err := exec.CommandContext(ctx, item.Program(), "version").CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// get reads what is at an address, and refuses more than most bytes.
func get(ctx context.Context, url string, most int64) (body []byte, status int, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err = io.ReadAll(io.LimitReader(resp.Body, most+1))
	if err == nil && int64(len(body)) > most {
		err = fmt.Errorf("%s has more than %d bytes", url, most)
	}
	return body, resp.StatusCode, err
}

// refusal is what GitHub says in place of an answer, as that it was asked too often.
func refusal(status int, body []byte) string {
	var doc struct{ Message string }
	_ = json.Unmarshal(body, &doc)
	return fmt.Sprintf("GitHub answers %d, %s", status, cmp.Or(doc.Message, http.StatusText(status)))
}

// unpack puts the one thing that a release holds, the program or the app, into dir.
func unpack(file []byte, dir string) (versions.Item, error) {
	root, err := os.OpenRoot(dir) // no name in the file leads out of it
	if err != nil {
		return "", err
	}
	defer root.Close()
	unzipped, err := gzip.NewReader(bytes.NewReader(file))
	if err != nil {
		return "", err
	}
	files := tar.NewReader(unzipped)
	for {
		h, err := files.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		if err := unpackOne(root, h, files); err != nil {
			return "", fmt.Errorf("%s: %w", h.Name, err)
		}
	}
	return only(dir)
}

func unpackOne(root *os.Root, h *tar.Header, content io.Reader) error {
	switch h.Typeflag {
	case tar.TypeDir:
		return root.MkdirAll(h.Name, 0o755)
	case tar.TypeReg:
	default:
		return errors.New("it is neither a file nor a folder")
	}
	if err := root.MkdirAll(filepath.Dir(h.Name), 0o755); err != nil {
		return err
	}
	f, err := root.OpenFile(h.Name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, h.FileInfo().Mode().Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(f, content)
	return errors.Join(err, f.Close())
}

// only is the one thing in dir.
func only(dir string) (versions.Item, error) {
	there, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	if len(there) != 1 {
		return "", fmt.Errorf("it holds %d things, and a release holds one", len(there))
	}
	return versions.Item(filepath.Join(dir, there[0].Name())), nil
}
