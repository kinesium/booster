package takeover

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// The test's own binary is each image: it goes on as the next one until count is
// 0, and says what it got.
func TestMain(m *testing.M) {
	if os.Getenv("TEST_IMAGE") == "" {
		os.Exit(m.Run())
	}
	if err := image(); err != nil {
		fmt.Println("failed:", err)
		os.Exit(1)
	}
	os.Exit(0)
}

// losesASignal is set where a lost signal can stop an exec.
var losesASignal func()

type passed struct {
	Count int
	PID   int
}

func image() error {
	got := passed{Count: 3, PID: os.Getpid()}
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	long := bytes.Repeat([]byte{0, 1, 2, 255}, 1<<20)
	taken, err := Take()
	if err != nil {
		return err
	}
	if taken != nil {
		if err := taken.State(&got); err != nil {
			return err
		}
		r, w = taken.File("read"), taken.File("write")
		if !bytes.Equal(taken.Bytes("long"), long) || len(taken.Bytes("none")) != 0 || taken.File("none") != nil {
			return errors.New("the bytes are not those that were given")
		}
	}
	if os.Getenv(variable) != "" {
		return errors.New("the variable is still there")
	}
	// A child has only what a child gets.
	open, err := exec.Command("sh", "-c", "echo $(ls /dev/fd | wc -l) files, at most $(ulimit -n)").Output()
	if err != nil {
		return err
	}
	if os.Getenv("TEST_LOSES_SIGNAL") != "" {
		losesASignal()
	}
	fmt.Fprintf(w, "image %d in %v, a child has %s;", got.Count, got.PID == os.Getpid(), strings.TrimSpace(string(open)))
	if got.Count == 0 {
		_ = w.Close()
		_, err := io.Copy(os.Stdout, r)
		return err
	}
	got.Count--
	dir := os.Getenv("TEST_DIR")
	return Exec(Next{Program: os.Args[0], Env: os.Environ(), State: got, Dir: dir,
		Files: map[string]*os.File{"read": r, "write": w}, Bytes: map[string][]byte{"long": long, "none": nil}})
}

func TestAProcessGoesOnAsAnotherImage(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("sh", "-c", `ulimit -Sn 200; exec "$0"`, os.Args[0])
	cmd.Env = append(os.Environ(), "TEST_IMAGE=1", "TEST_DIR="+dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	said := strings.Split(strings.TrimSuffix(string(out), ";"), ";")
	if len(said) != 4 {
		t.Fatalf("the images say %q", said)
	}
	_, files, _ := strings.Cut(said[0], "a child has")
	if !strings.HasSuffix(files, "at most 200") {
		t.Errorf("a child of the first image has%s", files)
	}
	for i, line := range said {
		if want := fmt.Sprintf("image %d in true, a child has%s", 3-i, files); line != want {
			t.Errorf("image %d says %q, want %q", i+1, line, want)
		}
	}
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Errorf("files are left: %v, %v", left, err)
	}
}

// filesOfAChild counts what is open in one; the one that started the test may have
// left files open for all.
func filesOfAChild(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("sh", "-c", "ls /dev/fd | wc -l").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestAnExecThatFailsChangesNothing(t *testing.T) {
	before := filesOfAChild(t)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	err = Exec(Next{Program: t.TempDir() + "/none", Files: map[string]*os.File{"r": r}, Dir: t.TempDir()})
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a program that is not there: %v", err)
	}
	if n := filesOfAChild(t); n != before {
		t.Errorf("a child has %s files and had %s: the pipe is open in it", n, before)
	}
	if err := Exec(Next{Program: "/bin/true", Files: map[string]*os.File{"none": nil}, Dir: t.TempDir()}); err == nil {
		t.Error("a file that is not there is given")
	}
}

func TestACopyStaysOpen(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	took := &Taken{state: []byte(`{}`), files: map[string]*os.File{"write": w}, bytes: map[string][]byte{"long": []byte("lines")}}
	again, err := took.Copy()
	if err != nil {
		t.Fatal(err)
	}
	before := filesOfAChild(t)
	took.Close()
	if _, err := took.Copy(); err == nil {
		t.Error("a file that is closed is copied")
	}
	if _, err := again.File("write").WriteString("on"); err != nil || string(again.Bytes("long")) != "lines" {
		t.Errorf("the copy closed with the first one: %v", err)
	}
	if n := filesOfAChild(t); n != before {
		t.Errorf("a child has %s files and had %s: the copy is open in it", n, before)
	}
	again.Close()
	if rest, err := io.ReadAll(r); err != nil || string(rest) != "on" {
		t.Errorf("what came is %q, %v", rest, err)
	}
}

func TestAChildThatHangsInItsStartHoldsNoTakeover(t *testing.T) {
	var lock sync.RWMutex
	lock.RLock()
	if lockWithin(20*time.Millisecond, &lock) {
		t.Error("it has the lock of another one")
	}
	time.AfterFunc(20*time.Millisecond, lock.RUnlock)
	if !lockWithin(5*time.Second, &lock) {
		t.Error("it does not get the lock that is free again")
	}
}

func TestTakes(t *testing.T) {
	for form := range Form + 2 {
		if ok := form >= 1 && form <= Form; (Takes(form) == nil) != ok {
			t.Errorf("the form %d: %v", form, Takes(form))
		}
	}
}

func TestWithout(t *testing.T) {
	got := Without([]string{"A=1", variable + "=7", variable + "_NOT=2"})
	if want := []string{"A=1", variable + "_NOT=2"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}
