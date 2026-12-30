package walk

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/stevetosak/booster/internal/gitcli"
)

// The run stands in a folder of its own: the repository as it was after the merge,
// the changed files as they were before it, the change with the numbers of its
// lines, and what is written about the work.
const (
	beforeDir  = "before"
	afterDir   = "after"
	changeFile = "material/change.txt"
	workFile   = "material/work.md"
)

const (
	maxFile    = 512 << 10
	maxTree    = 96 << 20
	maxChange  = 400 << 10
	maxRecord  = 48 << 10
	gitPatient = time.Minute
)

func layOut(dir, folder string, m Merge, record string) error {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := layTree(dir, root, m.Commit, afterDir, nil); err != nil {
		return err
	}
	if err := layTree(dir, root, m.parent, beforeDir, m.paths); err != nil {
		return err
	}
	diff, err := gitcli.RunWithin(gitPatient, dir, nil, "diff", "--no-color", "--no-ext-diff", "-M", m.parent, m.Commit)
	if err != nil {
		return err
	}
	if err := put(root, changeFile, clip(numbered(string(diff)), maxChange)); err != nil {
		return err
	}
	commits, err := gitcli.Run(dir, nil, "log", "--reverse", "--format=%B%n", m.parent+".."+m.Commit)
	if err != nil {
		return err
	}
	work := "# What the commits say\n\n" + clip(string(commits), maxRecord)
	if record != "" {
		work += "\n\n# The record of the work\n\n" + clip(record, maxRecord)
	}
	return put(root, workFile, work)
}

type blob struct {
	id, name string
	size     int
}

// layTree puts the text files of a commit below into; only gives it some of them,
// nil for all.
func layTree(dir string, root *os.Root, commit, into string, only []string) error {
	out, err := gitcli.RunWithin(gitPatient, dir, nil, "ls-tree", "-r", "-l", "-z", "--full-tree", commit)
	if err != nil {
		return err
	}
	var blobs []blob
	var ids strings.Builder
	total := 0
	for entry := range strings.SplitSeq(string(out), "\x00") {
		meta, name, ok := strings.Cut(entry, "\t")
		f := strings.Fields(meta)
		if !ok || len(f) != 4 || !strings.HasPrefix(f[0], "100") || only != nil && !slices.Contains(only, name) {
			continue
		}
		size, err := strconv.Atoi(f[3])
		if err != nil || size > maxFile || total+size > maxTree {
			continue
		}
		total += size
		blobs = append(blobs, blob{id: f[2], name: name, size: size})
		ids.WriteString(f[2] + "\n")
	}
	if len(blobs) == 0 {
		return nil
	}
	all, err := gitcli.RunWithin(gitPatient, dir, strings.NewReader(ids.String()), "cat-file", "--batch")
	if err != nil {
		return err
	}
	br := bufio.NewReader(bytes.NewReader(all))
	for _, b := range blobs {
		if _, err := br.ReadString('\n'); err != nil {
			return fmt.Errorf("git cat-file: %w", err)
		}
		text := make([]byte, b.size+1)
		if _, err := io.ReadFull(br, text); err != nil {
			return fmt.Errorf("git cat-file: %w", err)
		}
		if text = text[:b.size]; bytes.IndexByte(text, 0) >= 0 {
			continue
		}
		if err := put(root, into+"/"+b.name, string(text)); err != nil {
			return err
		}
	}
	return nil
}

func put(root *os.Root, name, text string) error {
	if err := root.MkdirAll(path.Dir(name), 0o700); err != nil {
		return err
	}
	return root.WriteFile(name, []byte(text), 0o600)
}

func clip(text string, most int) string {
	if len(text) <= most {
		return text
	}
	return strings.ToValidUTF8(text[:most], "") + "\n[cut here: it is longer]\n"
}

var hunk = regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@(.*)`)

// numbered is a diff with the old and the new number of each line; of tests and of
// what is no code it has the names only.
func numbered(diff string) string {
	var out strings.Builder
	var left []string
	skip, inHunk, before, after := true, false, 0, 0
	for l := range strings.SplitSeq(diff, "\n") {
		if strings.HasPrefix(l, "diff --git ") {
			name := l[strings.LastIndex(l, " b/")+3:]
			inHunk = false
			if skip = !isCode(name) || isTest(name); skip {
				left = append(left, name)
			} else {
				fmt.Fprintf(&out, "\n=== %s   (old number, new number)\n", name)
			}
			continue
		}
		if skip {
			continue
		}
		if h := hunk.FindStringSubmatch(l); h != nil {
			before, _ = strconv.Atoi(h[1])
			after, _ = strconv.Atoi(h[2])
			inHunk = true
			fmt.Fprintf(&out, "...%s\n", h[3])
			continue
		}
		switch {
		case strings.HasPrefix(l, "rename "):
			out.WriteString(l + "\n")
		case !inHunk || l == "":
		case l[0] == '+':
			fmt.Fprintf(&out, "     %4d +%s\n", after, l[1:])
			after++
		case l[0] == '-':
			fmt.Fprintf(&out, "%4d      -%s\n", before, l[1:])
			before++
		case l[0] == ' ':
			fmt.Fprintf(&out, "%4d %4d  %s\n", before, after, l[1:])
			before++
			after++
		}
	}
	if len(left) > 0 {
		out.WriteString("\nChanged too, not shown here: " + strings.Join(left, ", ") + "\n")
	}
	return out.String()
}
