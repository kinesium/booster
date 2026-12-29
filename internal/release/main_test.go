package main

import (
	"os"
	"testing"
)

const changelog = `# What is new

Some words on the file.

## 0.2

- Agents fly.

## 0.1

- The first one.
`

func TestTheNextNumber(t *testing.T) {
	for name, c := range map[string]struct {
		tags []string
		want string
	}{
		"the first release":                  {nil, "0.2.0"},
		"a new entry begins at zero":         {[]string{"v0.1.0", "v0.1.11"}, "0.2.0"},
		"a patch goes up by itself":          {[]string{"v0.2.0", "v0.1.11"}, "0.2.1"},
		"ten comes after nine":               {[]string{"v0.2.10", "v0.2.9"}, "0.2.11"},
		"other tags are no releases":         {[]string{"v0.2", "0.2.7", "v0.2.8-try", "keep"}, "0.2.0"},
		"a minor of ten is higher than two":  {[]string{"v0.10.0"}, ""},
		"an entry below the last is a fault": {[]string{"v1.0.0"}, ""},
	} {
		next, words, err := nextRelease(changelog, c.tags)
		if c.want == "" {
			if err == nil {
				t.Errorf("%s: %v, want a fault", name, next)
			}
			continue
		}
		if err != nil || next.String() != c.want || words != "- Agents fly." {
			t.Errorf("%s: %v with %q, %v; want %s", name, next, words, err, c.want)
		}
	}
}

func TestAChangelogThatSaysTooLittle(t *testing.T) {
	for _, text := range []string{"", "# What is new\n", "## 0.2.1\n\nwords", "## next\n\nwords", "## 0.2\n\n## 0.1\n\nwords"} {
		if next, _, err := nextRelease(text, nil); err == nil {
			t.Errorf("%q gives %v, want a fault", text, next)
		}
	}
}

func TestBoostersOwnChangelog(t *testing.T) {
	text, err := os.ReadFile("../../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := nextRelease(string(text), nil); err != nil {
		t.Error(err)
	}
}
