package sorter

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/gittest"
	"github.com/stevetosak/booster/internal/kalfa"
)

// TestProof: only a commit of the finished work proves that a card is built,
// and it is named by the pull request that brought it in.
func TestProof(t *testing.T) {
	gittest.Isolate(t)
	dir := gittest.Repo(t, filepath.Join(gittest.Dir(t), "app"))
	git := func(args ...string) string { return strings.TrimSpace(gittest.Run(t, dir, args...)) }
	commit := func(subject string) string {
		git("commit", "--allow-empty", "-m", subject)
		return git("rev-parse", "HEAD")
	}
	main := git("rev-parse", "--abbrev-ref", "HEAD")
	plain := commit("Paint the pier")
	squashed := commit("Mend the gate (#7)")
	git("checkout", "-q", "-b", "feat/bell")
	inPull := commit("Ring the bell")
	git("checkout", "-q", main)
	git("merge", "--no-ff", "-m", "Merge pull request #8 from x/feat/bell", "feat/bell")
	merge := git("rev-parse", "HEAD")
	git("checkout", "-q", "-b", "feat/open")
	open := commit("Not merged (#9)")
	git("checkout", "-q", main)

	p := placeOf("app", dir)
	if p.Main != main {
		t.Fatalf("the main line is %q, want %q", p.Main, main)
	}
	for name, c := range map[string]struct{ commit, want string }{
		"a commit on the main line": {plain, `^commit [0-9a-f]+, \d{4}-\d\d-\d\d$`},
		"a squashed pull request":   {squashed, `^PR #7, merged \d{4}-\d\d-\d\d \([0-9a-f]+\)$`},
		"a merge":                   {merge[:8], `^PR #8, merged \d{4}-\d\d-\d\d \(` + merge[:7]},
		"a commit of a merge":       {inPull, `^PR #8, merged \d{4}-\d\d-\d\d \(` + merge[:7]},
	} {
		if got, err := p.proof(c.commit); err != nil || !regexp.MustCompile(c.want).MatchString(got) {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	for name, commit := range map[string]string{"an open branch": open, "no commit": "0123456789abcdef", "a name": main, "an option": "--all", "nothing": ""} {
		if got, err := p.proof(commit); err == nil {
			t.Errorf("%s proves %q", name, got)
		}
	}
	if _, err := placeOf("none", t.TempDir()).proof(plain); err == nil {
		t.Error("a folder with no repository proves a commit")
	}
}

// TestSorting: what an answer may say of which card.
func TestSorting(t *testing.T) {
	gittest.Isolate(t)
	dir := gittest.Repo(t, filepath.Join(gittest.Dir(t), "app"))
	head := strings.TrimSpace(gittest.Run(t, dir, "rev-parse", "HEAD"))
	var a answer
	doc := `{"cards":[
		{"id":"new","title":"T","goal":"G","doneWhen":"D","topic":"Mail","duplicate":{"of":"old","reason":"same"}},
		{"id":"built","title":"B","built":{"project":"APP","commit":"` + head + `","reason":"it does"}},
		{"id":"guess","title":"C","owner":"orchestrator","built":{"project":"app","commit":"0123456789ab","reason":"surely"}},
		{"id":"elsewhere","built":{"project":"other","commit":"` + head + `","reason":"surely"}},
		{"id":"foreign","built":{"project":"app","commit":"` + head + `","reason":"it does"}},
		{"id":"old","title":"no","topic":"Mail","duplicate":{"of":"new","reason":"same"}}],
		"topics":[{"name":"Mail","about":"what guests get"}]}`
	if err := answerChecker.Check([]byte(doc)); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(doc), &a); err != nil {
		t.Fatal(err)
	}
	at := time.Now()
	fresh := []cards.Card{{ID: "new"}, {ID: "built", Project: "app"}, {ID: "guess", Project: "app"}, {ID: "elsewhere", Project: "app"}, {ID: "foreign", Project: "ledger"}}
	r := cards.Reading{At: at, Fresh: fresh, Others: []cards.Card{{ID: "old"}}}
	got, unproven := a.sorting(r, []place{placeOf("app", dir)})
	if unproven != 3 || len(got.Cards) != 6 || !strings.Contains(got.Cards[1].Mark.Proof, head[:7]) {
		t.Fatalf("%d unproven, %+v", unproven, got.Cards)
	}
	got.Cards[1].Mark.Proof = ""
	want := cards.Sorting{At: at, About: map[string]string{"Mail": "what guests get"}, Cards: []cards.Found{
		{Card: "new", Title: "T", Goal: "G", DoneWhen: "D", Topic: "Mail", Mark: &cards.Mark{Kind: cards.Duplicate, Of: "old", Reason: "same"}},
		{Card: "built", Title: "B", Mark: &cards.Mark{Kind: cards.Built, Reason: "it does"}},
		{Card: "guess", Title: "C", Owner: kalfa.RoleOrchestrator},
		{Card: "elsewhere"},
		{Card: "foreign"}, // its proof is of a Project that its card may not name
		{Card: "old", Topic: "Mail"},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the sorting: %+v\nwant %+v", got, want)
	}
	r.Kind = cards.Kind{Shared: true, ByHand: true} // these lie together on every machine
	if got, unproven := a.sorting(r, []place{placeOf("app", dir)}); unproven != 2 || got.Kind != r.Kind || got.Cards[4].Mark == nil {
		t.Errorf("of the cards that go to the other machines: %d unproven, %+v", unproven, got)
	}
}

func TestASortOfGuidedCardsAlone(t *testing.T) {
	guided := cards.Reading{Fresh: []cards.Card{{ID: "a", Kind: "small", Body: "a body", Notes: []cards.Note{{Text: "raw"}}}}}
	if q := string(question(guided, nil)); strings.Contains(q, "kind") || strings.Contains(q, "autonomous") || strings.Contains(q, "a body") || hasMarked(guided.Fresh) {
		t.Errorf("the question of a guided card: %s", q)
	}
	told := strings.Join(runArgs(Default, nil, false), " ")
	if strings.Contains(told, "autonomous") || strings.Contains(told, `"kind"`) || strings.Contains(told, "waitsFor") || strings.Contains(told, `"asks"`) {
		t.Errorf("a run with no marked card is told of them: %s", told)
	}

	marked := cards.Reading{Fresh: []cards.Card{{ID: "b", Body: "a body", Mode: &cards.Mode{}}}}
	var q asked
	if err := json.Unmarshal(question(marked, nil), &q); err != nil || !q.Fresh[0].Autonomous || q.Fresh[0].Body != "a body" {
		t.Errorf("the question of a marked card: %+v, %v", q.Fresh, err)
	}
	told = strings.Join(runArgs(Default, nil, hasMarked(marked.Fresh)), " ")
	for _, want := range append([]string{"# Cards that start by themselves", `"kind":{"enum":["small"`, `"waitsFor":{"type":"object"`, `"asks":{"type":"string"`}, kalfa.WorkKinds...) {
		if !strings.Contains(told, want) {
			t.Errorf("a run with a marked card is not told of %s", want)
		}
	}
	var a answer
	if err := json.Unmarshal([]byte(`{"cards":[{"id":"b","goal":"G","doneWhen":"D","kind":"small","asks":"Which gate?","waitsFor":{"of":"c","reason":"It needs the gate."}}],"topics":[]}`), &a); err != nil {
		t.Fatal(err)
	}
	if got, _ := a.sorting(marked, nil); got.Cards[0].Kind != "small" || got.Cards[0].Asks != "Which gate?" || got.Cards[0].WaitsFor != "c" || got.Cards[0].WaitsWhy != "It needs the gate." {
		t.Errorf("the sorting: %+v", got)
	}
}

// TestQuestion: the run gets every open card, with what the Operator gave it.
func TestQuestion(t *testing.T) {
	at := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	r := cards.Reading{
		At:     at,
		Fresh:  []cards.Card{{ID: "a", Project: "harbor", Column: cards.Inbox, Notes: []cards.Note{{Text: "second", Written: at, Context: "the Board"}, {Text: "first"}}, Title: "Mine", Yours: []cards.Part{cards.PartTitle}}},
		Others: []cards.Card{{ID: "b", Project: "ledger", Column: cards.Ready, Topic: "t1"}, {ID: "c", Column: cards.Inbox, Notes: []cards.Note{{Text: "alone"}}}},
		Topics: []cards.Topic{{ID: "t1", Name: "Mail", About: "what guests get", Yours: []cards.Part{cards.PartAbout}}},
	}
	var q asked
	if err := json.Unmarshal(question(r, []place{{Project: "harbor", Folder: "/h", Main: "main"}}), &q); err != nil {
		t.Fatal(err)
	}
	want := asked{
		Now:      at,
		Projects: []place{{Project: "harbor", Folder: "/h", Main: "main"}},
		Topics:   []askedTopic{{Name: "Mail", About: "what guests get", Cards: 1, Theirs: []cards.Part{cards.PartAbout}}},
		Fresh:    []askedCard{{ID: "a", Project: "harbor", Written: at, Window: "the Board", Notes: []string{"second", "first"}, Title: "Mine", Alone: true, Column: cards.Inbox, Theirs: []cards.Part{cards.PartTitle}}},
		Others:   []askedCard{{ID: "b", Project: "ledger", Topic: "Mail", Column: cards.Ready}, {ID: "c", Notes: []string{"alone"}, Alone: true, Column: cards.Inbox}},
	}
	if !reflect.DeepEqual(q, want) {
		t.Errorf("the question: %+v\nwant %+v", q, want)
	}
}
