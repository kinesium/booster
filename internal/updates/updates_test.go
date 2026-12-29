package updates

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/versions"
)

// says is a program that says it is that version.
func says(version string) string { return "#!/bin/sh\necho 'booster " + version + "'\n" }

func program(name, text string) *tar.Header {
	return &tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(text)), Linkname: text}
}

// pack is a packed release; a file's text is in its Linkname.
func pack(t *testing.T, headers ...*tar.Header) []byte {
	t.Helper()
	var out bytes.Buffer
	zipped := gzip.NewWriter(&out)
	files := tar.NewWriter(zipped)
	for _, h := range headers {
		text := ""
		if h.Typeflag == tar.TypeReg {
			text, h.Linkname = h.Linkname, ""
		}
		if err := files.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := files.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(files.Close(), zipped.Close()); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// atGitHub is a stand-in for GitHub with that answer for the newest release, in
// which FILE is the address of the file.
func atGitHub(t *testing.T, status int, answer string, file []byte) Source {
	t.Helper()
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		fmt.Fprint(w, strings.ReplaceAll(answer, "FILE", server.URL+"/file"))
	})
	mux.HandleFunc("/file", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(file) })
	return Source{API: server.URL}
}

// answer is GitHub's for a release with that file.
func answer(tag string, file []byte) string {
	return fmt.Sprintf(`{"tag_name": %q, "target_commitish": %q, "published_at": "2026-12-28T10:00:00Z", "html_url": %q, "assets": [
		{"name": "booster-plan9-mips.tar.gz", "size": 1, "digest": "sha256:00", "browser_download_url": "http://nowhere.invalid"},
		{"name": %q, "size": %d, "digest": "sha256:%x", "browser_download_url": "FILE"}]}`,
		tag, commitOf(tag), pageOf(tag), packed(), len(file), sha256.Sum256(file))
}

func pageOf(tag string) string { return "https://github.com/pier/booster/releases/tag/" + tag }

// cameOut is when each release did.
var cameOut = time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)

func commitOf(tag string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(tag)))[:40] }

func TestAReleaseIsFoundAndCame(t *testing.T) {
	const commit = " of commit 60022a6d0c5b"
	for name, headers := range map[string][]*tar.Header{
		"booster": {program("booster", says("1.2.3"+commit))},
		"booster.app": {
			{Name: "booster.app/", Typeflag: tar.TypeDir, Mode: 0o755},
			{Name: "booster.app/Contents/Info.plist", Typeflag: tar.TypeReg, Mode: 0o644},
			program("booster.app/Contents/MacOS/booster", says("1.2.3"+commit)),
		},
	} {
		t.Run(name, func(t *testing.T) {
			file := pack(t, headers...)
			r, err := atGitHub(t, http.StatusOK, answer("v1.2.3", file), file).Newest(t.Context())
			if err != nil || r.Number != (versions.Number{Major: 1, Minor: 2, Patch: 3}) || r.commit != commitOf("v1.2.3") || r.page != pageOf("v1.2.3") || !r.out.Equal(cameOut) || r.Size != int64(len(file)) {
				t.Fatalf("the newest is %+v, %v", r, err)
			}
			dir := t.TempDir()
			item, err := r.Get(t.Context(), dir)
			if err != nil || item != versions.Item(filepath.Join(dir, name)) {
				t.Fatalf("it came as %q, %v", item, err)
			}
			if info, err := os.Stat(item.Program()); err != nil || info.Mode().Perm()&0o100 == 0 {
				t.Errorf("the program is %v, %v", info, err)
			}
		})
	}
}

func TestAPageElsewhereIsNotOpened(t *testing.T) {
	file := pack(t, program("booster", says("1.2.3")))
	r, err := atGitHub(t, http.StatusOK, strings.ReplaceAll(answer("v1.2.3", file), "https://github.com/", "https://github.com.invalid/"), file).Newest(t.Context())
	if err != nil || r.page != "" {
		t.Errorf("the page is %q, %v", r.page, err)
	}
}

func TestNoNewestRelease(t *testing.T) {
	file := pack(t, program("booster", says("1.2.3")))
	if _, err := atGitHub(t, http.StatusNotFound, `{"message": "Not Found"}`, nil).Newest(t.Context()); !errors.Is(err, ErrNone) {
		t.Errorf("with no release it says %v", err)
	}
	for want, a := range map[string]struct {
		status int
		answer string
	}{
		"403, API rate limit exceeded": {http.StatusForbidden, `{"message": "API rate limit exceeded"}`},
		"502, Bad Gateway":             {http.StatusBadGateway, "<html>"},
		"no number of a release":       {http.StatusOK, answer("nightly", file)},
		"no booster for this system":   {http.StatusOK, `{"tag_name": "v1.2.3", "assets": []}`},
		"no sha256":                    {http.StatusOK, strings.ReplaceAll(answer("v1.2.3", file), "sha256:", "md5:")},
	} {
		if _, err := atGitHub(t, a.status, a.answer, file).Newest(t.Context()); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("it says %v, want %q", err, want)
		}
	}
}

func TestWhatIsNotTheReleaseIsRefused(t *testing.T) {
	good := pack(t, program("booster", says("1.2.3")))
	outside := filepath.Join(t.TempDir(), "outside")
	for want, a := range map[string]struct{ named, came []byte }{
		"sha256 is another one": {good, append(bytes.Clone(good[:len(good)-1]), good[len(good)-1]+1)},
		"more than":             {good, append(bytes.Clone(good), 0)},
		"\"booster 1.2.30\"":    same(pack(t, program("booster", says("1.2.30")))),
		"does not run":          same(pack(t, program("booster", "#!/bin/sh\necho needs a newer system; exit 1\n"))),
		"holds 2 things":        same(pack(t, program("booster", says("1.2.3")), program("more", ""))),
		"holds 0 things":        same(pack(t)),
		"escapes":               same(pack(t, program("../"+filepath.Base(outside), says("1.2.3")))),
		"neither a file":        same(pack(t, &tar.Header{Name: "booster", Typeflag: tar.TypeSymlink, Linkname: outside})),
		"gzip":                  same([]byte("no archive")),
	} {
		r, err := atGitHub(t, http.StatusOK, answer("v1.2.3", a.named), a.came).Newest(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if item, err := r.Get(t.Context(), t.TempDir()); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("it is %q, %v, want a refusal with %q", item, err, want)
		}
	}
}

func same(file []byte) struct{ named, came []byte } { return struct{ named, came []byte }{file, file} }

func TestAGetThatIsStopped(t *testing.T) {
	file := pack(t, program("booster", says("1.2.3")))
	r, err := atGitHub(t, http.StatusOK, answer("v1.2.3", file), file).Newest(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if _, err := r.Get(ctx, t.TempDir()); !errors.Is(err, context.Canceled) {
		t.Errorf("it says %v", err)
	}
}
