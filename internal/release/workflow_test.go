package main

import (
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func workflowText(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile("../../.github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// jobs are the texts of the workflow's jobs by their names.
func jobs(t *testing.T) map[string]string {
	t.Helper()
	_, text, ok := strings.Cut(workflowText(t), "\njobs:\n")
	if !ok {
		t.Fatal("the workflow has no jobs")
	}
	of := map[string]string{}
	names := regexp.MustCompile(`(?m)^  ([a-z]+):\n`).FindAllStringSubmatchIndex(text, -1)
	for i, at := range names {
		end := len(text)
		if i+1 < len(names) {
			end = names[i+1][0]
		}
		of[text[at[2]:at[3]]] = text[at[1]:end]
	}
	return of
}

// script is the last script of a job, as GitHub gives it to bash.
func script(t *testing.T, job string) string {
	t.Helper()
	text := jobs(t)[job]
	at := strings.LastIndex(text, "        run: |\n")
	if at < 0 {
		t.Fatalf("the job %s has no script", job)
	}
	var lines []string
	for line := range strings.Lines(text[at+len("        run: |\n"):]) {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "          ") {
			break
		}
		lines = append(lines, strings.TrimPrefix(line, "          "))
	}
	return strings.Join(lines, "")
}

func runJob(t *testing.T, job string, w world, env ...string) (after world, said string, err error) {
	t.Helper()
	gh, now := w.gitHub(t)
	cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", script(t, job))
	cmd.Env = append(append(os.Environ(), gh...), env...)
	out, err := cmd.CombinedOutput()
	t.Logf("%s", out)
	return now(), string(out), err
}

func TestTheTagIsOnTheCommitOfMain(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		tags    map[string]string
		refuses bool
		goesOn  bool
	}{
		"a new tag":                              {map[string]string{}, false, true},
		"a repeated run":                         {map[string]string{"v0.2.1": mergeCommit}, false, true},
		"GitHub refuses the tag":                 {map[string]string{}, true, false},
		"GitHub refuses it and a maintainer did": {map[string]string{"v0.2.1": mergeCommit}, true, true},
		"the tag is on another commit":           {map[string]string{"v0.2.1": otherCommit}, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			after, _, err := runJob(t, "tag", world{Tags: c.tags, RefuseTag: c.refuses}, "TAG=v0.2.1", "GITHUB_SHA="+mergeCommit)
			if (err == nil) != c.goesOn {
				t.Errorf("the job ended with %v", err)
			}
			if c.goesOn && after.Tags["v0.2.1"] != mergeCommit {
				t.Errorf("the tags are %v", after.Tags)
			}
		})
	}
}

func TestThePublication(t *testing.T) {
	t.Parallel()
	files := []string{"packed/booster-linux-amd64.tar.gz", "packed/booster-darwin-arm64.tar.gz"}
	before := outRelease{ID: 1, Tag: "v0.2.0", Latest: true}
	newer := outRelease{ID: 2, Tag: "v0.2.10", Latest: true}
	draft := outRelease{ID: 3, Tag: "v0.2.9", Draft: true, Target: defaultBranch, Files: files[:1]}
	for name, c := range map[string]struct {
		releases []outRelease
		fail     string
		want     []string // tag, and whether it is the latest or a draft
		fails    bool
	}{
		"the first run":                          {[]outRelease{before}, "", []string{"v0.2.0", "v0.2.9 latest"}, false},
		"after a run that left drafts":           {[]outRelease{before, draft, {ID: 4, Tag: "v0.2.9", Draft: true}}, "", []string{"v0.2.0", "v0.2.9 latest"}, false},
		"after a newer release":                  {[]outRelease{newer}, "", []string{"v0.2.10 latest", "v0.2.9"}, false},
		"it is out already":                      {[]outRelease{before, {ID: 5, Tag: "v0.2.9", Latest: true}}, "", []string{"v0.2.0 latest", "v0.2.9 latest"}, false},
		"the draft of another release stays":     {[]outRelease{before, {ID: 6, Tag: "v0.3.0", Draft: true}}, "", []string{"v0.2.0", "v0.3.0 draft", "v0.2.9 latest"}, false},
		"GitHub does not say what is there":      {[]outRelease{before, draft}, "--paginate", []string{"v0.2.0 latest", "v0.2.9 draft"}, true},
		"GitHub does not say what the newest is": {[]outRelease{before}, "/latest", []string{"v0.2.0 latest"}, true},
		"GitHub does not say what the draft is":  {[]outRelease{before}, "release view", []string{"v0.2.0 latest", "v0.2.9 draft"}, true},
		"the last step fails":                    {[]outRelease{before}, "release edit", []string{"v0.2.0 latest", "v0.2.9 draft"}, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			after, _, err := runJob(t, "publish", world{Tags: map[string]string{"v0.2.9": mergeCommit}, Releases: c.releases, Fail: c.fail}, "NUMBER=0.2.9", "BEFORE=v0.2.0", "GITHUB_SHA="+mergeCommit)
			if (err != nil) != c.fails {
				t.Errorf("the job ended with %v", err)
			}
			var got []string
			for _, r := range after.Releases {
				is := r.Tag
				if r.Latest {
					is += " latest"
				}
				if r.Draft {
					is += " draft"
				}
				got = append(got, is)
				if r.ID >= 100 && !slices.Equal(r.Files, files) {
					t.Errorf("%s has the files %q", r.Tag, r.Files)
				}
				if r.ID >= 100 && r.Target != mergeCommit {
					t.Errorf("%s names %q and not its commit", r.Tag, r.Target)
				}
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("the releases are %q, want %q", got, c.want)
			}
		})
	}
}

// TestAReleaseNamesItsCommit: installed boosters read the commit of a release in its
// target, to know a version that was taken back.
func TestAReleaseNamesItsCommit(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		draftAt, outAt string
		out            bool
		says           string
	}{
		"GitHub keeps the commit":           {"", "", true, ""},
		"the draft names the branch":        {defaultBranch, "", false, "::error::The draft of v0.2.9 names " + defaultBranch + " and not its commit " + mergeCommit},
		"the draft names another commit":    {otherCommit, "", false, "::error::The draft of v0.2.9 names " + otherCommit + " and not its commit " + mergeCommit},
		"the draft has a short id":          {mergeCommit[:12], "", false, "::error::"},
		"the commit is lost on the way out": {"", defaultBranch, true, "::warning::v0.2.9 is out and names " + defaultBranch + " and not its commit " + mergeCommit},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := world{Tags: map[string]string{"v0.2.9": mergeCommit}, DraftAt: c.draftAt, OutAt: c.outAt}
			after, said, err := runJob(t, "publish", w, "NUMBER=0.2.9", "BEFORE=v0.2.0", "GITHUB_SHA="+mergeCommit)
			if (err == nil) != c.out {
				t.Errorf("the job ended with %v", err)
			}
			if len(after.Releases) != 1 || after.Releases[0].Draft == c.out {
				t.Errorf("the releases are %+v", after.Releases)
			}
			wantText(t, "the job", said, c.says)
			if c.says == "" && strings.Contains(said, "::") {
				t.Errorf("the job says %q", said)
			}
		})
	}
}

func TestARefusedDraftSaysTheWay(t *testing.T) {
	t.Parallel()
	w := world{Tags: map[string]string{"v0.2.9": mergeCommit}, RefuseTarget: true}
	after, said, err := runJob(t, "publish", w, "NUMBER=0.2.9", "BEFORE=v0.2.0", "GITHUB_SHA="+mergeCommit)
	if err == nil || len(after.Releases) > 0 {
		t.Errorf("the job ended with %v, and the releases are %+v", err, after.Releases)
	}
	wantText(t, "the job", said, "HTTP 403", "::error::GitHub did not take the draft of v0.2.9 at "+mergeCommit+", after v0.2.0.", "docs/releases.md")
}

// TestNothingElseStartsARelease: a pull request is a trial, and the jobs that can write
// run no code of the repository.
func TestNothingElseStartsARelease(t *testing.T) {
	t.Parallel()
	text := workflowText(t)
	_, rest, _ := strings.Cut(text, "\non:\n")
	on, _, _ := strings.Cut(rest, "\npermissions:\n  contents: read\n")
	starts := regexp.MustCompile(`(?m)^  (\S+):`).FindAllStringSubmatch(on, -1)
	if len(starts) != 2 || starts[0][1] != "push" || starts[1][1] != "pull_request" || !strings.Contains(on, "  push:\n    branches: [main]\n  pull_request:\n") {
		t.Errorf("the workflow starts at %q", on)
	}
	var names []string
	for name, job := range jobs(t) {
		names = append(names, name)
		if name != "gate" && name != "linux" && !strings.Contains(job, "\n    if: github.event_name == 'push'\n") {
			t.Errorf("the job %s runs in a trial too", name)
		}
		if writes := strings.Contains(job, ": write"); writes != (name == "tag" || name == "publish") {
			t.Errorf("the job %s can write: %v", name, writes)
		} else if writes && regexp.MustCompile(`checkout@|uses: \./|\*go|go run|make |packaging/`).MatchString(job) {
			t.Errorf("the job %s can write and runs the repository's code", name)
		}
	}
	slices.Sort(names)
	if want := []string{"gate", "linux", "macos", "publish", "tag"}; !slices.Equal(names, want) {
		t.Errorf("the jobs are %q, want %q", names, want)
	}
}
