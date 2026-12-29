package gittest

import "testing"

// TestGitIsCutOff: a parallel test cannot call Isolate, and its repository is the
// same on each machine all the same.
func TestGitIsCutOff(t *testing.T) {
	t.Parallel()
	repo := Repo(t, Dir(t))
	const want = "booster test <test@booster.invalid>, booster test <test@booster.invalid>\n"
	if got := Run(t, repo, "log", "-1", "--format=%an <%ae>, %cn <%ce>"); got != want {
		t.Errorf("the first commit is by %q, want %q", got, want)
	}
}
