package cli

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/stevetosak/booster/internal/activity"
	"github.com/stevetosak/booster/internal/agents"
	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/arrangement"
	"github.com/stevetosak/booster/internal/ask"
	"github.com/stevetosak/booster/internal/attention"
	"github.com/stevetosak/booster/internal/brief"
	"github.com/stevetosak/booster/internal/bringback"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/closings"
	"github.com/stevetosak/booster/internal/conversations"
	"github.com/stevetosak/booster/internal/core"
	"github.com/stevetosak/booster/internal/desktop"
	"github.com/stevetosak/booster/internal/elsewhere"
	"github.com/stevetosak/booster/internal/feed"
	"github.com/stevetosak/booster/internal/gitcli"
	"github.com/stevetosak/booster/internal/github"
	"github.com/stevetosak/booster/internal/headless"
	"github.com/stevetosak/booster/internal/icon"
	"github.com/stevetosak/booster/internal/instance"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/kalfabuilds"
	"github.com/stevetosak/booster/internal/kalfasetup"
	"github.com/stevetosak/booster/internal/keeper"
	"github.com/stevetosak/booster/internal/lsp"
	"github.com/stevetosak/booster/internal/memsync"
	"github.com/stevetosak/booster/internal/naming"
	"github.com/stevetosak/booster/internal/newagent"
	"github.com/stevetosak/booster/internal/offers"
	"github.com/stevetosak/booster/internal/over"
	"github.com/stevetosak/booster/internal/overview"
	"github.com/stevetosak/booster/internal/owners"
	"github.com/stevetosak/booster/internal/ownstart"
	"github.com/stevetosak/booster/internal/past"
	"github.com/stevetosak/booster/internal/pause"
	"github.com/stevetosak/booster/internal/project"
	"github.com/stevetosak/booster/internal/proposal"
	"github.com/stevetosak/booster/internal/realpath"
	"github.com/stevetosak/booster/internal/recent"
	"github.com/stevetosak/booster/internal/reports"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/scope"
	"github.com/stevetosak/booster/internal/session"
	"github.com/stevetosak/booster/internal/session/ptyhost"
	"github.com/stevetosak/booster/internal/settings"
	"github.com/stevetosak/booster/internal/setup"
	"github.com/stevetosak/booster/internal/shellenv"
	"github.com/stevetosak/booster/internal/sorter"
	"github.com/stevetosak/booster/internal/takeover"
	"github.com/stevetosak/booster/internal/theme"
	"github.com/stevetosak/booster/internal/transcript"
	"github.com/stevetosak/booster/internal/updates"
	"github.com/stevetosak/booster/internal/versions"
	"github.com/stevetosak/booster/internal/voice"
	"github.com/stevetosak/booster/internal/walk"
	"github.com/stevetosak/booster/internal/window"

	// Its init chooses the integrated GPU before Wails reads the environment;
	// OriginalEnviron keeps the environment as it was for the core and the
	// agents.
	"github.com/stevetosak/booster/internal/webviewgpu"
)

func runWindow(e env, args []string) error {
	flags := flag.NewFlagSet("window", flag.ContinueOnError)
	show := flags.String("session", "", "id of the session to show")
	x := flags.Int("x", -1, "absolute window x position")
	y := flags.Int("y", -1, "absolute window y position")
	stands := flags.String("stands", "", "how the window stood in whose place this one comes, as JSON; that window sets it, and this one waits for its end")
	if err := parse(flags, args); err != nil {
		return err
	}
	var before *window.Stands
	if *stands != "" {
		if err := json.Unmarshal([]byte(*stands), &before); err != nil {
			return fmt.Errorf("-stands: %w", err)
		}
		awaitWindow()
	}
	if gpu := webviewgpu.Choice(); gpu != "" {
		log.Printf("webview GL: %s", gpu)
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	launch := core.Launch{Self: self, Env: originalEnviron(), Unit: e.inst.CoreUnit()}
	locate := func() (core.Info, error) { return core.Ensure(e.paths(), launch) }
	info, err := locate()
	if err != nil {
		return err
	}
	log.Printf("core %d (instance %s) at %s", info.PID, e.inst.Name, info.Addr)
	if *show != "" { // a window that is open shows it; a new one is told by its page's URL
		if err := e.client().Show(*show); err != nil {
			return err
		}
	}
	return window.Run(window.Options{App: e.inst.AppName(), Name: e.inst.WindowName(), Page: e.page, Core: info, Locate: locate, Home: homeDir(), Session: *show, X: *x, Y: *y, Stands: before, Again: func(program, session string, stands window.Stands) error {
		return openAgain(e.inst, program, session, stands)
	}})
}

// runCore runs the core until it stops, or until another build of booster takes
// its place in this process.
func runCore(e env, args []string) error {
	taken, err := takeCore() // before anything starts a program
	if err != nil {
		return err
	}
	var trial trial
	next, err := serveCore(e, args, taken, &trial)
	trial.leaves()
	if trial.failed(err) {
		return trial.back(e, args, taken, err)
	}
	if err != nil || next == nil {
		return err
	}
	return next.exec()
}

func serveCore(e env, args []string, taken *takenCore, trial *trial) (*successor, error) {
	flags := flag.NewFlagSet("core", flag.ContinueOnError)
	takes := flags.Int(takesFlag, 0, "say whether this build can take over from one that gives what it holds in that form, and end")
	from := flags.String(fromFlag, "", "the instance that it would take over, for -takes")
	nudge := flags.Bool("nudge", e.inst.Name == instance.Main, "nudge the kalfa Agents that have not taken a request when the Overview is read (default: in the main instance only)")
	sortAfter := flags.Duration("sort-after", sortAfter(e.inst), "how long after the last new note an agent sorts Inbox by itself, 0 for never (default: 5m in the main instance, never in any other, since each sort takes some of the Operator's Claude plan)")
	startAfter := flags.Duration("autonomous-after", cardwork.StartAfter, "how long an autonomous card waits before it starts by itself; only an instance that is not main takes another time")
	nameSessions := flags.Bool("name-sessions", e.inst.Name == instance.Main, "name the main sessions by the Operator's prompts, shorten the long titles of the others, and offer a new thread for another subject, each with a run of a small model (default: in the main instance only, since each run takes a little of the Operator's Claude plan)")
	briefSessions := flags.Bool("brief-sessions", e.inst.Name == instance.Main, "say what each session is about, with a run of a small model after each turn of an agent (default: in the main instance only, since each run takes a little of the Operator's Claude plan)")
	cardPlaces := flags.Bool("kalfa-places", e.inst.Name == instance.Main, "keep the cards at the places that kalfa names for their Projects (default: in the main instance only, since any other one would write to the Operator's memory)")
	startSyncs := flags.Bool("syncs", e.inst.Name == instance.Main, "start kalfa's memory sync with the Operator's other machines (default: in the main instance only, since any other one would send and change the Operator's memory)")
	kalfaFirst := flags.Duration("kalfa-first", kalfaFirst(e.inst), "where kalfa follows its develop, bring it up to date by itself, and how long the memory sync at the start, after a wake and at the return of the network waits for that, 0 for never (default: 5m in the main instance, never in any other, since the Operator's sessions run on that kalfa)")
	temporaryAfter := flags.Duration("temporary-after", ptyhost.TemporaryAfter, "how long a temporary shell stays with no command that runs")
	restAfter := flags.Duration("rest-after", over.After, "how long a thread that nobody uses, or a session whose work is over, rests before it sleeps; one with no report on its work ends instead")
	stuckAfter := flags.Duration("stuck-after", owners.Rest, "how long a session rests with its work open and nothing named that it waits for before it shows as stuck")
	conversationsDir := flags.String("conversations", conversationsIn(e.inst), "the folder in which each talk of the Desk gets a folder of its own, while the setting desk.talks names none (default: ~/Conversations in the main instance, and a folder in its state folder in any other)")
	updatesEvery := flags.Duration("updates-every", updatesEvery(e.inst), "how often it looks for a new release of booster, and at most each minute for a commit of develop on a machine that follows it, 0 for a booster that does not update itself (default: 1h in the main instance, never in any other)")
	trialTime := flags.Duration("trial", versions.TrialTime, "how long a new version has to run before it stays")
	silent := flags.Duration("silent", silentTime, "how long a new version may give no answer before the version before takes its place")
	if err := parse(flags, args); err != nil {
		return nil, err
	}
	if *takes != 0 {
		return nil, canTake(e.inst, *takes, *from)
	}
	if (*cardPlaces || *startSyncs || *kalfaFirst != 0) && !e.inst.OwnsData() {
		return nil, fmt.Errorf("the instance %s has no data folder of its own: -kalfa-places, -syncs and -kalfa-first need an XDG_DATA_HOME beside the Operator's", e.inst.Name)
	}
	if *startAfter != cardwork.StartAfter && e.inst.Name == instance.Main {
		return nil, errors.New("-autonomous-after is for a trial: the main instance gives the Operator the whole time to take a card back")
	}
	config, err := e.inst.ConfigDir()
	if err != nil {
		return nil, err
	}
	state, err := e.inst.StateDir()
	if err != nil {
		return nil, err
	}
	conversationsAt, err := filepath.Abs(cmp.Or(*conversationsDir, filepath.Join(state, "conversations")))
	if err != nil {
		return nil, err
	}
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	doors, err := taken.doors(e.paths())
	if err != nil {
		return nil, err
	}
	if err := trial.begin(state, self, taken); err != nil {
		return nil, err
	}
	go trial.watch(e, args, *trialTime, *silent)
	resolved := taken.environ(originalEnviron())
	environ := childEnviron(e.inst, resolved)
	files, err := agents.Write(state, self, environ)
	if err != nil {
		return nil, err
	}
	projects := project.NewRegistry(filepath.Join(config, projectsFile))
	var host *ptyhost.Host // the feed reads it once it runs
	var feeds *feed.Feed
	var sorts *sorter.Sorter
	var pauses *pause.Pause
	var gives *cardwork.Giver
	var names *naming.Namer
	var tasks *overview.Overview
	var briefs *brief.Briefer
	var notifications *desktop.Notifications
	kalfaCLI := &kalfa.Client{Env: gitcli.WithoutRepoEnv(environ)}
	var places cards.Places // none: the cards stay in the state folder
	if *cardPlaces {
		places = cardwork.Places{Projects: projects.List, List: kalfaCLI.ListNotesOf, Notes: kalfaCLI.Notes, All: kalfaCLI.AllNotes}
	}
	kept := cards.New(state, places, func() {
		feeds.Changed()
		sorts.Changed()
		gives.Wake()
	})
	if *cardPlaces {
		kept.UseNotes(kalfaCLI)
	}
	var srv *core.Server // set before the first sync, and before the first click
	var newer *updates.Updater
	var syncs *memsync.Runner
	var kalfas *kalfasetup.Setup
	readAgain := func(paths []string) {
		kept.Look()
		tasks.TookIn(paths)
	}
	builds := kalfabuilds.New(kalfabuilds.Options{
		Kalfa:    kalfaCLI,
		ByItself: *kalfaFirst != 0,
		Window:   func() bool { return srv.HasWindow() },
		Switched: func(ctx context.Context) {
			kalfas.State(ctx, true)
			readAgain(nil)
			feeds.Refresh()
			syncs.Say(memsync.Update)
		},
		File: filepath.Join(state, "kalfa-builds.json"),
	})
	syncing := memsync.Options{
		Window: func() bool { return srv.HasWindow() },
		Took:   readAgain,
		File:   filepath.Join(state, "sync-told.json"),
		Names:  filepath.Join(state, "sync-machines.json"),
		Woke:   func() { newer.Soon() },
	}
	if *kalfaFirst != 0 {
		syncing.First, syncing.FirstAtMost = builds.First, *kalfaFirst
	}
	starts := ownstart.New()
	comes := elsewhere.Options{
		Starts: starts,
		Ended: func(project string) { // the click took in what the machines sent, and says no paths
			readAgain(nil)
			tasks.TookIn([]string{"projects/" + project + "/tasks"})
		},
	}
	if *startSyncs {
		syncing.Kalfa, comes.Kalfa = kalfaCLI, kalfaCLI
	}
	syncs = memsync.New(syncing)
	away := elsewhere.New(comes)
	kept.OnShared(func() { syncs.Say(memsync.Card) })
	kept.OnTell(func(list []kalfa.Tell) {
		if gives != nil {
			go gives.Tell(list)
		}
	})
	recents, err := recent.Open(filepath.Join(state, "recent.json"))
	if err != nil {
		return nil, err
	}
	missing, err := offers.Open(offers.Options{
		File:     filepath.Join(state, offersFile),
		Agents:   func() []kalfa.Agent { return tasks.KnownAgents() },
		Projects: projects,
		Home:     homeDir(),
		Env:      environ,
		OnChange: func() { feeds.Changed() },
		OnAdded: func() {
			feeds.Refresh()
			kept.Look()  // kalfa may name another place for its cards
			gives.Wake() // a card may wait for the Agent whose repository came
		},
	})
	if err != nil {
		return nil, err
	}
	waiting, err := results.Open(filepath.Join(state, "results.json"), func() { feeds.Changed() })
	if err != nil {
		return nil, err
	}
	prefs, err := settings.Open(filepath.Join(config, "settings.json"), settings.Checks{talksPlace: checkTalksPlace})
	if err != nil {
		return nil, err
	}
	defer prefs.Close()
	talksAt := func() conversations.Place { return talksIn(prefs, conversationsAt) }
	themes, err := theme.Open(filepath.Join(config, "themes"))
	if err != nil {
		return nil, err
	}
	defer themes.Close()
	sorts = sorter.New(sorter.Options{
		Cards:    kept,
		Projects: projects.Overview,
		After:    *sortAfter,
		On:       func() bool { return settings.Get[bool](prefs, "inbox.sort") && !pauses.Holds() },
		Choice: func() headless.Choice {
			return headless.Choice{Model: settings.Get[string](prefs, "inbox.sortModel"), Effort: settings.Get[string](prefs, "inbox.sortEffort")}
		},
		Env:      environ,
		Dir:      e.paths().Sort,
		OnChange: func() { feeds.Changed() },
	})
	did, err := activity.Open(filepath.Join(state, "activity.json"))
	if err != nil {
		return nil, err
	}
	closed, err := closings.Open(filepath.Join(state, "card-results.json"))
	if err != nil {
		return nil, err
	}
	ended := past.Open(filepath.Join(state, "past-sessions.jsonl"))
	arranged := arrangement.New(filepath.Join(state, arrangedFile))
	transcripts := transcript.New(environ)
	var parts *owners.Owners
	live := func() []session.Info { return parts.Mark(host.List()) }
	tasks = overview.New(overview.Sources{
		Kalfa:    kalfaCLI,
		Projects: projects.Overview,
		Sessions: live,
		Linked: func(project string) []string {
			return slices.Concat(kept.Linked(project), waiting.Reported(results.OfTask))
		},
		Reported: func() []string { return waiting.Reported(results.OfRequest) },
		Closed:   closed,
		Plans:    kept.Plans,
		Machine:  kept.Machine,
		OnTasks: func() {
			feeds.Changed()
			gives.Wake() // a card may wait for a Task that is closed now
			names.Changed()
			go tasks.SettleActivity(context.Background())
		},
		OnAgents: func() {
			feeds.Changed() // the registry may name a repository that is not here
			gives.Wake()
			names.Changed() // a thread names its session, and is in no view
		},
		Home:     homeDir(),
		Nudge:    *nudge,
		Activity: did,
		Past:     ended,
		Arranged: arranged.Read,
	})
	deck := cardwork.New(kept, cardwork.Sources{Sessions: live, Projects: projects.Overview, Tasks: tasks.Tasks, Spell: kalfaCLI.Spell, StartAfter: *startAfter, Settle: func(id string, answered time.Time) error { return host.Settle(id, answered) }})
	var ends *over.Ends
	hearing := func(live []session.Info) []session.Info { return ends.Hearing(live) }
	told := reports.Sources{Results: func(live []session.Info) []results.Report { return waiting.Reports(hearing(live)) }, Tasks: tasks.Tasks, Agents: tasks.KnownAgents, Card: kept.Tied, Cards: deck.Finder}
	ends, err = over.Open(filepath.Join(state, "over.json"), over.Sources{
		Sessions:     live,
		Works:        tasks.Works,
		Reports:      told.Reports,
		End:          func(id string, why session.Over) (session.WaitReason, error) { return host.End(id, why) },
		Rest:         func(id string) error { return host.Rest(id) },
		ReadTasks:    tasks.ChangedIn,
		ReadRequests: tasks.ThreadsChanged,
		OnChange:     func() { feeds.Changed() },
		After:        *restAfter,
	})
	if err != nil {
		return nil, err
	}
	parts, err = owners.Open(filepath.Join(state, "owners.json"), owners.Sources{
		Sessions:     func() []session.Info { return host.List() },
		Works:        tasks.Works,
		Over:         ends.Over,
		Requests:     tasks.Requests,
		Machine:      kept.Machine,
		WaitsForCard: kept.WaitsForCard,
		Paused:       func() bool { return pauses.Holds() },
		Prompt:       func(id string, p session.Prompt) (session.Delivery, error) { return host.Prompt(id, p) },
		Withdraw:     func(id, key string) (bool, error) { return host.Withdraw(id, key) },
		DropQuestion: func(id string) error { return host.DropQuestion(id) },
		AskAgain:     func(id string, q agentstate.Question) error { return host.AskAgain(id, q) },
		ReadTasks:    tasks.ChangedIn,
		ReadRequests: tasks.ThreadsChanged,
		OnChange:     func() { feeds.Changed() },
		Rest:         *stuckAfter,
	})
	if err != nil {
		return nil, err
	}
	runs := programs(files)
	var closesAfter time.Duration
	if runs[session.KindShell].Marks {
		closesAfter = *temporaryAfter
	}
	var proposals *proposal.Offers
	feeds = feed.New(feed.Sources{Sessions: func() []session.Info { return host.List() }, Owned: parts.Mark, Stuck: parts.Stuck, Over: func() map[string]session.Over { return ends.Over() }, Proposals: func() map[string]session.Proposal { return proposals.Open() }, Projects: projects.Overview, ShortIDs: tasks.ShortIDs, Cards: deck.Cards, StartsPaused: deck.PausedSince, Pause: func() *pause.State { return pauses.State() }, Topics: deck.Topics, CardProblems: deck.Problems, Sort: sorts.State, Results: func(live []session.Info) []results.Waiting { return waiting.Waiting(hearing(live)) }, Reports: told.Reports, Offers: missing.List, Limits: func() *agentwork.Limits { return host.Limits() }, Notices: func() *feed.NoticeFault { return notifications.Fault() }, NotRestored: func() string { return host.NotRestored() }, Conversations: func() string { return talksAt().Dir }, TemporaryAfter: closesAfter, KalfaSaid: tasks.Said})
	proposals = proposal.New(proposal.Options{
		Sessions: live,
		On:       func() bool { return *nameSessions && settings.Get[bool](prefs, "threads.offers") },
		Limits:   func() *agentwork.Limits { return host.Limits() },
		Env:      environ,
		Dir:      e.paths().Names,
		OnChange: func() {
			feeds.Changed()
			names.Changed()
		},
	})
	names = naming.New(naming.Options{
		Sessions:  live,
		WorkNames: deck.WorkNames,
		Set:       func(id, name, title string) { host.SetWorkName(id, name, title) },
		On:        func() bool { return *nameSessions && settings.Get[bool](prefs, "sessions.names") },
		Holds:     func(id string) bool { return proposals.Holds(id) },
		Limits:    func() *agentwork.Limits { return host.Limits() },
		Env:       environ,
		Dir:       e.paths().Names,
	})
	briefs = brief.New(brief.Options{
		Sessions: live,
		Work: func(s session.Info) brief.Work {
			all, _ := projects.Overview() // with none known the folder names the repository
			return brief.WorkIn(tasks.Tasks(live(), all.Projects), all.Projects, s)
		},
		Said: func(ctx context.Context, s session.Info) (transcript.End, error) {
			return transcripts.End(ctx, s.Kind, s.Agent)
		},
		Set: func(id string, b *session.Brief) {
			if !host.SetBrief(id, b) { // it ended meanwhile
				ended.SetBrief(id, b)
			}
		},
		On:     func() bool { return *briefSessions && settings.Get[bool](prefs, "sessions.briefs") },
		Limits: func() *agentwork.Limits { return host.Limits() },
		Env:    environ,
		Dir:    e.paths().Names,
	})
	var keep *keeper.Keeper // set before the first program starts
	show := func(id string) {
		if desktop.ClickOpensApp {
			srv.Show(id)
			return
		}
		openWindow(e.inst, self, id)
	}
	notifications = desktop.New(e.inst.AppName(), func(about attention.Subject) {
		switch {
		case about.Session != "":
			show(about.Session)
		case about.Sync, about.Version, about.Agent == kalfa.RoleConversation:
			openWindow(e.inst, self, "") // for the first two its island opens by itself
		default:
			go openMain(about.Agent, keep, notifications, show)
		}
	}, feeds.Changed)
	scopes := scope.New(e.inst.AppName(), func() int { return settings.Get[int](prefs, "sessions.memoryLimit") })
	host = ptyhost.New(ptyhost.Options{
		Scrollback:     func() int { return settings.Get[int](prefs, "terminal.scrollback") },
		Programs:       runs,
		Env:            environ,
		Socket:         e.paths().Socket,
		StateFile:      filepath.Join(state, sessionsFile),
		Scopes:         scopes,
		TemporaryAfter: *temporaryAfter,
		ConversationFolder: func(prompt string) (string, error) {
			return talksAt().Make(prompt, time.Now())
		},
		OnChange: func() {
			feeds.Changed()
			gives.Wake()
			pauses.Wake()
		},
		OnTyped:    func(id, key string) { gives.Typed(id, key) },
		TaskClosed: func(info session.Info) bool { return tasks.TaskClosed(info) },
		OnEnd: func(info session.Info, closed bool) {
			tasks.Ended(info, did.Ended(info).Ended)
			keep.Ended(info, closed)
			if info.Waiting != nil {
				notifications.Show(attention.NotDelivered(info))
			}
		},
		OnPrompt: func(id string) {
			if err := waiting.Given(id, hearing(host.List())); err != nil {
				log.Printf("results: those given to session %s: %v", id, err)
			}
		},
		OnReport: func(id string, r agentstate.Report, own bool) {
			proposals.Heard(id, r, own)
			names.Heard(id, r, own)
			briefs.Heard(id, r)
			pauses.Heard(id, r)
		},
		OnStaleAnswer: func(info session.Info, answer string) { notifications.Show(attention.NotAnswered(info, answer)) },
		Paused:        func() bool { return pauses.Holds() },
		Passes:        func(id string) { pauses.Passes(id) },
	})
	trial.host.Store(host)
	pauses, err = pause.Open(filepath.Join(state, "pause.json"), pause.Sources{Sessions: host.List, Interrupt: host.Interrupt, StopSubagents: host.StopSubagents, Prompt: host.Prompt, PauseStarts: deck.Pause, OnChange: feeds.Changed})
	if err != nil {
		return nil, err
	}
	keep = keeper.New(keeper.Sources{
		Agents:   registry(kalfaCLI),
		Projects: projects.Overview,
		Sessions: host.List,
		Due:      host.DueThreads,
		Again:    host.StartDue,
		Drop:     host.DropThread,
		Start:    host.Create,
	}, keeper.Options{})
	gives = cardwork.NewGiver(deck, cardwork.GiverSources{
		Owner:      tasks.OwnerAmong,
		KnownOwner: tasks.KnownOwner,
		Open: func(ctx context.Context, agent string) (session.Info, error) {
			return keep.OpenFor(ctx, agent, session.Size{}, "a card of the Board is to start")
		},
		Sessions: host.List,
		Prompt:   host.Prompt,
		Withdraw: host.Withdraw,
		Agents:   tasks.KnownAgents,
		StartOwner: func(ctx context.Context, s kalfa.OwnerStart) (kalfa.StartedOwner, error) {
			return kalfaCLI.StartOwner(ctx, e.paths().Socket, s)
		},
		Starts:  starts,
		Changed: tasks.Changed,
		OnLooked: func(all cardwork.ProjectsRead) {
			sessions := live()
			putAwayStarted(told, kept, waiting, sessions, all)
			told.PutAwayAnswered(sessions, all, kept.Answered, waiting.PutAway)
		},
		OnChange: feeds.Changed,
		Limits:   func() *agentwork.Limits { return host.Limits() },
	})
	watcher := attention.New(notifications, func(id string) {
		if err := waiting.Saw(id, hearing(host.List())); err != nil {
			log.Printf("results: those seen in session %s: %v", id, err)
		}
	})
	kalfas = kalfasetup.New(kalfasetup.Options{Kalfa: kalfaCLI, Projects: projects, Changed: tasks.AgentChanged, Env: environ, Updating: syncs.Updating, Develop: builds})
	tools := setup.NewTools(environ, renewPath)
	steps, err := setup.Open(setup.Options{
		File:     filepath.Join(state, setupFile),
		Projects: projects,
		Offers:   missing.List,
		Worked:   func() bool { return anyAgent(host.List(), ended.All()) },
		Tools:    tools,
		Kalfa:    kalfas.State,
		Agents:   tasks.Agents,
	})
	if err != nil {
		return nil, err
	}
	var endOwnWork func() // set before Serve
	var given handover
	var beside ptyhost.Beside
	maker := newagent.New(newagent.Options{Projects: projects, Kalfa: kalfaCLI, GitHub: &github.Client{Env: environ}, Offers: missing, MakeAgent: kalfas.MakeAgent, Open: keep.OpenNew, Lives: keep.Lives, Env: environ})
	asker := ask.New(ask.Options{Env: environ, Choice: func() headless.Choice {
		return headless.Choice{Model: settings.Get[string](prefs, "ask.model"), Effort: settings.Get[string](prefs, "ask.effort")}
	}})
	walks := walk.New(walk.Options{Folder: filepath.Join(state, walksDir), Env: environ, Record: recordOf(kalfaCLI)})
	icons := icon.NewMaker(icon.Options{Folder: filepath.Join(state, iconsDir), Env: environ})
	newer, err = updaterOf(e.inst, state, self, environ, updates.Options{
		Every:   *updatesEvery,
		OnTrial: trial.running != nil,
		Window:  func() bool { return srv.HasWindow() },
		Before: func(ctx context.Context) {
			ctx, stop := context.WithTimeout(ctx, *kalfaFirst+syncFirst)
			defer stop()
			syncs.Settled(ctx)
		},
		On:   func() bool { return settings.Get[bool](prefs, "updates.auto") },
		Rest: func() bool { return srv.HandsRest() },
	})
	if err != nil {
		return nil, err
	}
	srv, err = core.Listen(core.Config{
		Paths:     e.paths(),
		Backend:   host,
		Starts:    starts,
		Pause:     pauses,
		Projects:  projects,
		Offers:    missing,
		Setup:     steps,
		Kalfa:     kalfas,
		NewAgent:  maker,
		Overview:  tasks,
		Arranged:  arranged,
		Keeper:    keep,
		Proposals: proposals,
		Names:     names,
		Feed:      feeds,
		Cards:     deck,
		Sorter:    sorts,
		Results:   waiting,
		Reports:   told,
		Ends:      ends,
		Owners:    parts,
		Past:      ended,
		Returns:   bringback.New(bringback.Sources{Past: ended.Find, Sessions: live, Projects: projects.Overview, HasConversation: transcripts.Has, Start: host.BringBack}),
		Recent:    recents,
		Settings:  prefs,
		Themes:    themes,
		ConfigDir: config,
		Focus: func(window any, id string) {
			watcher.Focus(window, id)
			ends.Focus(window, id)
			parts.Focus(window, id)
		},
		PageOrigin:  window.PageOrigin,
		Servers:     lsp.NewPool(lsp.Languages(), environ),
		Asker:       asker,
		Walks:       walks,
		Icons:       icons,
		Voice:       voice.New(voice.Options{Home: voiceHome(), Sounds: filepath.Join(state, walksDir, "sounds")}),
		Transcripts: transcripts,
		Briefs:      briefs,
		Syncs:       syncs,
		Builds:      builds,
		Elsewhere:   away,
		Updates:     newer,
		BeforeStop: func() {
			gives.Stop()
			pauses.Stop()
		},
		Before:      doors,
		Stayed:      taken.stayed(),
		CanTakeOver: func(program string) error { return canTakeOver(program, e.inst, args) },
		OwnWork: func() string {
			switch {
			case missing.Cloning():
				return "the clone of a repository"
			case maker.Running().Step != "":
				return "a new Agent that is being made"
			case syncs.View().Updating:
				return "the update of kalfa"
			case syncs.Syncs():
				return "the memory sync"
			case sorts.State().Running:
				return "the sort of Inbox"
			case asker.Asking():
				return "the answer to a question about code"
			case walks.Making():
				return "the walk that an agent writes"
			case icons.Drawing():
				return "the icon that an agent draws"
			}
			return ""
		},
		EndOwnWork: func() {
			endOwnWork()
			given.Silent = time.Now()
		},
		GiveOn: func() {
			given.Host, beside = host.HandOver()
			given.Told = watcher.Told()
		},
		Harnesses: tools.Harnesses,
	})
	if err != nil {
		return nil, err
	}
	// After Listen: the core's lock makes this core the only one that writes the
	// cards.
	if err := deck.Load(); err != nil {
		return nil, err
	}
	// After Listen too, and before a session can end.
	if added, known := ended.TakeOver(did.Sessions(), func(s past.Session) string {
		return transcripts.Began(s.Kind, s.Dir, s.Started, s.Ended)
	}); added > 0 {
		log.Printf("past sessions: took over %d from the activity log, %d with their transcript", added, known)
	}
	// Before Restore starts the first program.
	outliveTerminal()
	// Restore after Listen: the core's lock makes this core the only one
	// that starts the saved sessions again.
	started, errs := taken.sessions(host, watcher)
	for _, err := range errs {
		log.Printf("restore: %v", err)
	}
	for _, s := range started {
		if taken == nil && s.IsThread() {
			log.Printf("started %s's thread %s in %s: it was open when the last core stopped", s.KalfaAgent, s.ID, s.Dir)
		}
	}
	tasks.Down(host.DueThreads(), time.Now())
	log.Printf("core %d (instance %s) restored %d sessions", os.Getpid(), e.inst.Name, len(started))
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	views, unsubscribe := feeds.Subscribe()
	defer unsubscribe()
	go feeds.Run(ctx)
	go missing.Sweep()       // after Listen: the core's lock
	go tasks.SettlePast(ctx) // after TakeOver
	go keep.Run(ctx)         // after Restore, which says which threads could not start
	gives.Start()            // after Restore too, which says which prompts still wait
	pauses.Start()
	go watcher.Run(ctx, views)
	go attention.TellSync(ctx, notifications, syncs)
	go attention.TellFall(ctx, notifications, newer)
	go syncs.Run(ctx) // after Listen: only one core of an instance syncs
	go builds.Run(ctx)
	go away.Follow(ctx, syncs)
	if holdsSleep(e.inst) {
		go syncs.HoldSleep(ctx)
	}
	go deck.Run(ctx)
	atEnds, noMoreEnds := feeds.Subscribe()
	defer noMoreEnds()
	go ends.Run(ctx, atEnds) // after Restore
	toOwners, noMoreOwners := feeds.Subscribe()
	defer noMoreOwners()
	go parts.Run(ctx, toOwners) // after Restore
	sorted := make(chan struct{})
	go func() {
		defer close(sorted)
		sorts.Run(ctx)
	}()
	toName, noMoreNames := feeds.Subscribe()
	defer noMoreNames()
	named := make(chan struct{})
	go func() {
		defer close(named)
		names.Run(ctx, toName)
	}()
	judged := make(chan struct{})
	go func() {
		defer close(judged)
		proposals.Run(ctx)
	}()
	briefed := make(chan struct{})
	go func() {
		defer close(briefed)
		briefs.Run(ctx) // after Restore: a session with no brief gets one
	}()
	drawn := iconHand{
		wake: make(chan struct{}, 1), on: func() bool { return settings.Get[bool](prefs, "agents.icons") && !pauses.Holds() },
		limits: func() *agentwork.Limits { return host.Limits() }, projects: projects.Overview, agents: tasks.KnownAgents,
		icons: icons, kept: projects.IconOf, draw: srv.DrawIcon,
	}
	go drawn.run(ctx)
	go follow(ctx, prefs, func() {
		drawn.changed()
		sorts.Changed()
		names.Changed()
		briefs.Changed()
		scopes.Renew()
		newer.Changed()
		feeds.Changed()
	})
	go notifications.Run(ctx)
	go newer.Run(ctx) // after Listen: the core's lock
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() { <-sig; srv.Stop() }()
	log.Printf("core %d (instance %s) listening: %s", os.Getpid(), e.inst.Name, srv)
	endOwnWork = sync.OnceFunc(func() {
		stop()
		limit := time.After(ownWorkEnds)
		// A sort that runs ends with the core, and so do a run for a name and a brief.
		for what, ended := range map[string]chan struct{}{"the sort of Inbox": sorted, "the names of sessions": named, "the offer of a thread": judged, "the briefs": briefed} {
			select {
			case <-ended:
			case <-limit:
				log.Printf("%s did not end in %v and is left", what, ownWorkEnds)
				return
			}
		}
	})
	desktop.Main(srv.Serve)
	trial.leaves()
	endOwnWork()
	if err := trial.running.Pause(); err != nil { // to stop is no fall
		log.Printf("the trial of this version: %v", err)
	}
	next := srv.Successor()
	if next == nil {
		builds.End() // the next version waits for it, and a stop leaves nobody who does
		log.Printf("core %d stopped", os.Getpid())
		return nil, nil
	}
	given.Environ = shellenv.Current(resolved)
	return &successor{Successor: next, args: args, given: given, beside: beside, dir: e.paths().Dir, store: versions.In(state), self: self}, nil
}

// syncFirst is how long a look for another version waits for the memory sync, which comes
// before it at the start, at a wake and when the network returns, beside the time in which
// that waits for the update of kalfa.
const syncFirst = 30 * time.Second

func kalfaFirst(inst instance.Instance) time.Duration {
	if inst.Name != instance.Main {
		return 0
	}
	return 5 * time.Minute
}

// ownWorkEnds is how long the core's own work may take to end once it is told to.
const ownWorkEnds = 10 * time.Second

// holdsSleep says whether the machine's sleep waits for the instance's core. A trial of
// another instance than the main one must not keep the Operator's laptop awake, so it
// needs a system bus of its own.
func holdsSleep(inst instance.Instance) bool {
	return inst.Name == instance.Main || os.Getenv("DBUS_SYSTEM_BUS_ADDRESS") != ""
}

// sortAfter is how long after the last new note an instance sorts Inbox by
// itself. Another instance than the main one is for a test of booster, often
// with copied notes, and must not spend the Operator's Claude plan on them.
func sortAfter(inst instance.Instance) time.Duration {
	if inst.Name != instance.Main {
		return 0
	}
	return sorter.After
}

func conversationsIn(inst instance.Instance) string {
	if inst.Name != instance.Main {
		return ""
	}
	return filepath.Join(homeDir(), "Conversations")
}

// talksPlace is the setting that names the place of the conversations.
const talksPlace = "desk.talks"

func checkTalksPlace(value json.RawMessage) error {
	var text string
	if err := json.Unmarshal(value, &text); err != nil {
		return err
	}
	return conversations.At(text, homeDir()).Check()
}

func talksIn(prefs *settings.Store, otherwise string) conversations.Place {
	if text, chosen := settings.Chosen[string](prefs, talksPlace); chosen {
		return conversations.At(text, homeDir())
	}
	return conversations.Place{Dir: otherwise}
}

// updatesEvery is how often an instance looks for a release. Another one than the main
// one is a build of a checkout, or for a test.
func updatesEvery(inst instance.Instance) time.Duration {
	if inst.Name != instance.Main {
		return 0
	}
	return updates.Every
}

// follow calls changed after each change of the settings until ctx ends.
func follow(ctx context.Context, prefs *settings.Store, changed func()) {
	states, stop := prefs.Subscribe()
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-states:
			changed()
		}
	}
}

// registry reads kalfa's Agent registry for the keeper and logs the faults
// kalfa found in it.
func registry(c *kalfa.Client) func(context.Context) ([]kalfa.Agent, error) {
	return func(ctx context.Context) ([]kalfa.Agent, error) {
		agents, problems, err := c.Agents(ctx, homeDir())
		for _, p := range problems {
			log.Printf("keeper: kalfa's registry: %s", p)
		}
		return agents, err
	}
}

// outliveTerminal keeps the core running when the terminal that started it
// closes. It catches SIGHUP and does not ignore it: a child inherits an
// ignored signal, so a session's programs would outlive their tab.
func outliveTerminal() {
	signal.Notify(make(chan os.Signal, 1), syscall.SIGHUP)
}

// openWindow starts a window on a session; when one is open, that one comes to
// the front instead.
func openWindow(inst instance.Instance, self, id string) {
	cmd := exec.Command(self, "window", "-session", id)
	cmd.Env = append(originalEnviron(), inst.ChildEnv()...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // the window outlives the core
	if err := cmd.Start(); err != nil {
		log.Printf("open the window: %v", err)
		return
	}
	go func() { _ = cmd.Wait() }()
}

// lastWindow is open as long as this process, whose end the window after it waits for.
var lastWindow *os.File

// lastWindowFD is where that window finds the other end.
const lastWindowFD = 3

// openAgain starts the window of another build, which comes in the place of this one.
func openAgain(inst instance.Instance, program, session string, stands window.Stands) error {
	how, err := json.Marshal(stands)
	if err != nil {
		return err
	}
	ended, open, err := os.Pipe()
	if err != nil {
		return err
	}
	defer ended.Close()
	cmd := exec.Command(program, "window", "-session", session, "-stands", string(how))
	cmd.Env = append(originalEnviron(), inst.ChildEnv()...)
	cmd.ExtraFiles = []*os.File{ended}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		_ = open.Close()
		return err
	}
	lastWindow = open
	return cmd.Process.Release()
}

// awaitWindow returns once the window before has ended: an instance has one window,
// and a second one only brings the first to the front. That one saves first.
func awaitWindow() {
	_ = syscall.SetNonblock(lastWindowFD, true) // else it takes no deadline
	ended := os.NewFile(lastWindowFD, "the window before")
	if ended == nil {
		return
	}
	defer ended.Close()
	_ = ended.SetReadDeadline(time.Now().Add(15 * time.Second))
	_, _ = io.Copy(io.Discard, ended)
}

// openMain shows the Agent's first thread, and starts one when none lives. A
// failure is told as a notice, since there is no window to say it.
func openMain(agent string, keep *keeper.Keeper, notifier attention.Notifier, show func(session string)) {
	info, err := keep.Open(context.Background(), agent, session.Size{})
	if err != nil {
		log.Printf("open the Agent %s: %v", agent, err)
		notifier.Show(attention.Notice{Title: agent, Body: err.Error(), Urgent: true})
		return
	}
	show(info.ID)
}

// originalEnviron is the environment that booster was started with. A core that
// took over was started with one variable more, which is for it alone.
func originalEnviron() []string { return takeover.Without(webviewgpu.OriginalEnviron()) }

// childEnviron is the environment of the core's children (the sessions, the
// Ask runs, the language servers, kalfa): the Operator's, as operatorEnviron
// gives it, and on top of it what the instance adds, whatever the login shell
// says. git and ripgrep get the
// core's own environment, so the addition goes there too.
func childEnviron(inst instance.Instance, resolved []string) []string {
	added := inst.ChildEnv()
	for _, kv := range added {
		name, value, _ := strings.Cut(kv, "=")
		_ = os.Setenv(name, value)
	}
	return append(slices.Clone(resolved), added...)
}

// operatorEnviron is environ, the environment the core got, or the login
// shell's when the core was not started through a terminal. The core finds
// programs by its own PATH, so that one follows.
func operatorEnviron(environ []string) []string {
	if shellenv.FromTerminal(environ) {
		return environ
	}
	resolved, err := shellenv.Resolve(environ, shellenv.Timeout)
	if err != nil {
		log.Printf("the login shell's environment: %v; the core's children get its own", err)
		return environ
	}
	log.Printf("not started through a terminal: the core's children get the login shell's environment")
	_ = os.Setenv("PATH", shellenv.Get(resolved, "PATH"))
	return resolved
}

func renewPath() {
	if err := shellenv.Renew(originalEnviron(), shellenv.Timeout); err != nil {
		log.Printf("the login shell's PATH, read again: %v", err)
	}
}

func anyAgent(live []session.Info, ended []past.Session) bool {
	return slices.ContainsFunc(live, func(s session.Info) bool { return s.Kind != session.KindShell }) ||
		slices.ContainsFunc(ended, func(s past.Session) bool { return s.Kind != session.KindShell })
}

// programs are the session kinds. Claude Code takes a new session id with
// --session-id and refuses one that has a conversation, which --resume
// takes; pi takes --session-id for both. Each agent loads what makes it report
// its state, and pi writes its program status without asking for support.
// What stands in the input shows on Claude Code's screen, and pi reports it.
// castro is built on pi and takes the same.
// Both take a first prompt as their last argument. pi reads one that begins with
// - as a flag unless -- comes before it, and one that begins with @ as a file
// in any case. zsh reads booster's startup file
// first, which marks its commands and gives the user's own ZDOTDIR back.
func programs(files agents.Files) map[session.Kind]ptyhost.Program {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/bash"
	}
	var shellEnv []string
	isZsh := filepath.Base(shell) == "zsh"
	if isZsh {
		zdot := os.Getenv("ZDOTDIR")
		if zdot != "" {
			shellEnv = append(shellEnv, "BOOSTER_ZDOTDIR="+zdot)
		}
		shellEnv = append(shellEnv, "ZDOTDIR="+filepath.Dir(files.Zshenv))
	}
	onPi := func(name string, source agentstate.Source) ptyhost.Program {
		return ptyhost.Program{Argv: []string{name, "--extension", files.PiExtension}, Start: []string{"--session-id", "{id}"}, Prompt: []string{"--", "{prompt}"}, FileMark: "@", Env: []string{"PI_PROGRAM_STATUS=1"}, Source: source, Input: ptyhost.InputReported, Aside: agents.PiAside}
	}
	return map[session.Kind]ptyhost.Program{
		session.KindClaude: {Argv: []string{"claude", "--settings", files.ClaudeSettings}, Start: []string{"--session-id", "{id}"}, Resume: []string{"--resume", "{id}"}, Prompt: []string{"{prompt}"}, Source: agentstate.Titles, Input: ptyhost.InputClaude, Aside: agents.ClaudeAside, StopSubagents: agents.ClaudeStopSubagents},
		session.KindPi:     onPi("pi", agentstate.Programs),
		session.KindCastro: onPi("castro", agentstate.ProgramsLate),
		session.KindShell:  {Argv: []string{shell, "-l"}, Env: shellEnv, Marks: isZsh},
	}
}

func runList(e env, args []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	asJSON := flags.Bool("json", false, "print the sessions as one JSON array, for other programs")
	if err := parse(flags, args); err != nil {
		return err
	}
	list, err := e.client().List()
	if err != nil {
		return err
	}
	if *asJSON {
		if list == nil {
			list = []session.Info{}
		}
		return json.NewEncoder(os.Stdout).Encode(list)
	}
	printSessions(os.Stdout, list, time.Now())
	return nil
}

func printSessions(w io.Writer, list []session.Info, now time.Time) {
	for _, s := range list {
		fmt.Fprintf(w, "%s  %-6s  %3dx%-3d  clients %d  %s  %q", s.ID, s.Kind, s.Size.Cols, s.Size.Rows, s.Clients, s.Dir, s.Called())
		if s.ShortID != "" {
			fmt.Fprintf(w, "  short id %s", s.ShortID)
		}
		if s.Shown != nil {
			fmt.Fprintf(w, "  %s", shownText(*s.Shown, now))
		}
		if s.Agent != "" {
			fmt.Fprintf(w, "  agent %s", s.Agent)
		}
		if s.KalfaAgent != "" {
			fmt.Fprintf(w, "  for %s", s.KalfaAgent)
			if s.KalfaRole != "" {
				fmt.Fprintf(w, " (%s)", s.KalfaRole)
			}
		}
		if s.IsConversation() {
			fmt.Fprint(w, "  conversation")
		}
		if s.IsAsleep() {
			fmt.Fprint(w, ", asleep")
		}
		if s.StartedBy != "" {
			fmt.Fprintf(w, "  started by %s", s.StartedBy)
		}
		fmt.Fprintln(w)
	}
}

func runNew(e env, args []string) error {
	flags := flag.NewFlagSet("new", flag.ContinueOnError)
	kind := flags.String("kind", string(session.KindShell), "claude, pi, castro or shell")
	dir := flags.String("dir", homeDir(), "working folder; a conversation gets one of its own")
	temporary := flags.Bool("temp", false, fmt.Sprintf("a shell that closes by itself %v after its last command; it needs zsh", ptyhost.TemporaryAfter))
	agent := flags.String("agent", "", "the kalfa Agent the session works for")
	role := flags.String("role", "", "the session's role for its Agent: "+kalfa.RoleNames()+"; or, with no Agent, "+kalfa.RoleConversation)
	prompt := flags.String("prompt", "", "the agent's first prompt")
	if err := parse(flags, args); err != nil {
		return err
	}
	abs, err := filepath.Abs(*dir)
	if err != nil {
		return err
	}
	if *role == kalfa.RoleConversation {
		if isGiven(flags, "dir") {
			return usageError("a conversation gets a folder of its own: leave -dir out")
		}
		abs = ""
	}
	info, err := e.client().Create(session.Spec{
		Kind:       session.Kind(*kind),
		Dir:        abs,
		KalfaAgent: *agent,
		KalfaRole:  *role,
		StartedBy:  e.callingSession(),
		Start:      os.Getenv(ownstart.EnvKey),
		Prompt:     *prompt,
		Temporary:  *temporary,
	})
	if err != nil {
		return err
	}
	fmt.Println(info.ID)
	return nil
}

func isGiven(flags *flag.FlagSet, name string) (given bool) {
	flags.Visit(func(f *flag.Flag) { given = given || f.Name == name })
	return given
}

func runPrompt(e env, args []string) error {
	flags := flag.NewFlagSet("prompt", flag.ContinueOnError)
	submit := flags.Bool("submit", true, "press Enter after the prompt")
	now := flags.Bool("now", false, "type it at once, also while the agent works or asks")
	ifReady := flags.Bool("if-ready", false, "type it only when the agent can take it at once, else drop it, say why on stderr and exit with status 3")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 2 || *now && *ifReady {
		return usageError("usage: booster prompt [-submit=false] [-now | -if-ready] <id> <text | ->")
	}
	text, err := textOf(flags.Arg(1))
	if err != nil {
		return err
	}
	delivery, err := e.client().Prompt(flags.Arg(0), session.Prompt{Text: text, Submit: *submit, WhenIdle: !*now, IfReady: *ifReady, From: e.callingSession()})
	switch {
	case err != nil:
		return err
	case delivery.NotReady != "":
		fmt.Fprintf(os.Stderr, "not ready: %s\n", delivery.NotReady)
		return errNotReady
	case delivery.Queued && *ifReady:
		return errors.New("the running core is older than -if-ready and queued the prompt: the agent gets it as its next turn")
	case delivery.Queued:
		fmt.Println("queued: the agent gets it as its next turn")
	}
	return nil
}

// textOf is the text that an argument gives: itself, or with "-" what stdin
// has.
func textOf(arg string) (string, error) {
	if arg != "-" {
		return arg, nil
	}
	b, err := io.ReadAll(os.Stdin)
	return strings.TrimRight(string(b), "\n"), err
}

func runResult(e env, args []string) error {
	flags := flag.NewFlagSet("result", flag.ContinueOnError)
	agent := flags.String("agent", "", "the kalfa Agent whose work ended")
	id := flags.String("session", "", "id of the session that started the work, or, with no -agent, of the conversation that sent the request; without it, or when it does not live, the result waits for the Agent's main session")
	repository := flags.String("repository", "", "kalfa project key of the repository of the Task that ended, as github.com/owner/shop, since two repositories of an Agent can have a Task with the same id")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 || *agent == "" && *id == "" {
		return usageError("usage: booster result -agent <name> [-session <id>] [-repository <key>] <text | ->, or for a conversation booster result -session <id> <text | ->")
	}
	text, err := textOf(flags.Arg(0))
	if err != nil {
		return err
	}
	return e.client().Result(*agent, *id, *repository, text)
}

func runRename(e env, args []string) error {
	if len(args) != 2 {
		return usageError("usage: booster rename <id> <name>")
	}
	return e.client().Rename(args[0], args[1])
}

func runClose(e env, args []string) error {
	flags := flag.NewFlagSet("close", flag.ContinueOnError)
	idle := flags.Bool("idle", false, "end it once its agent's turn has ended and no background task runs, also when the session closes itself")
	flags.Bool("until-seen", false, "end it once the Operator has seen the report on its work, which -finished or -request names")
	task := flags.String("finished", "", "id of the kalfa Task of the session, which is closed; the text says what came of it")
	thread := flags.String("request", "", "id of the kalfa request of the session, which has ended")
	if err := parse(flags, args); err != nil {
		return err
	}
	given := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { given[f.Name] = true })
	id := flags.Arg(0)
	switch {
	case !given["until-seen"] && !given["finished"] && !given["request"] && flags.NArg() == 1:
	case *idle && *task != "" && !given["request"] && flags.NArg() == 2: // -until-seen is newer than -finished
		text, err := textOf(flags.Arg(1))
		if err != nil {
			return err
		}
		return e.client().WorkOver(id, session.Over{Task: *task, Text: text})
	case *idle && *thread != "" && given["until-seen"] && !given["finished"] && flags.NArg() == 1:
		return e.client().WorkOver(id, session.Over{Thread: *thread})
	default:
		return usageError("usage: booster close [-idle] <id>, or booster close -idle -until-seen -finished <task> <id> <text | ->, or booster close -idle -until-seen -request <thread> <id>")
	}
	if !*idle {
		return e.client().Close(id)
	}
	delivery, err := e.client().CloseWhenIdle(id)
	if err != nil {
		return err
	}
	if delivery.Queued {
		fmt.Println("queued: the session ends when its agent's turn has ended")
	}
	return nil
}

func runStop(e env, args []string) error {
	if len(args) != 0 {
		return usageError("usage: booster stop")
	}
	return e.client().Shutdown()
}

// homeDir is the home folder by its real path, as the sessions' folders are.
func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "/"
	}
	return realpath.Or(home)
}

func putAwayStarted(told reports.Sources, kept *cards.Store, waiting *results.Store, live []session.Info, known func() (project.Overview, error)) {
	_, starts := kept.Board()
	if len(starts.From) == 0 || starts.Unsure {
		return
	}
	all, err := known()
	if err != nil {
		return
	}
	for _, r := range told.Started(live, all.Projects, starts.From) {
		if err := waiting.PutAway(r.ID); err != nil {
			log.Printf("reports: one whose next cards all started stays: %v", err)
		}
	}
}
