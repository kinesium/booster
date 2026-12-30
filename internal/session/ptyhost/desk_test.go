package ptyhost

import (
	"testing"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/session"
)

func TestATabOfTheDeskStaysOneAndKeepsItsFirstPrompt(t *testing.T) {
	t.Parallel()
	r := newTalker(t)
	dir := realFolder(t, t.TempDir())
	info, err := r.h.Create(session.Spec{Kind: kindAgent, Size: testSize, Dir: dir, Desk: true, Prompt: openingWords})
	if err != nil {
		t.Fatal(err)
	}
	if !info.Desk || info.Dir != dir || info.First != openingWords || info.ProjectDir() != "" {
		t.Errorf("it starts as %+v", info)
	}
	r.shows(info.ID, "args:start "+info.Agent)
	r.nextCore()
	eventually(t, "it starts new with its first prompt", func() bool { return len(r.lines("start start ")) == 2 })
	r.says(info, agentstate.Started, agentstate.Prompted, agentstate.Finished)
	r.nextBuild()
	r.nextCore()
	eventually(t, "from then on it is resumed, in its folder and with no role", func() bool {
		return len(r.lines("start resume agent=none role= place= id="+info.ID+" in "+dir)) == 1
	})
	if now := r.h.List(); len(now) != 1 || !now[0].Desk || now[0].First != "" {
		t.Errorf("after the restarts: %+v", now)
	}
}
