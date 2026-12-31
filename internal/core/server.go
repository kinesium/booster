package core

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/stevetosak/booster/internal/agentstate"
	"github.com/stevetosak/booster/internal/agentwork"
	"github.com/stevetosak/booster/internal/arrangement"
	"github.com/stevetosak/booster/internal/ask"
	"github.com/stevetosak/booster/internal/brief"
	"github.com/stevetosak/booster/internal/bringback"
	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/changes"
	"github.com/stevetosak/booster/internal/elsewhere"
	"github.com/stevetosak/booster/internal/feed"
	"github.com/stevetosak/booster/internal/files"
	"github.com/stevetosak/booster/internal/icon"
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
	"github.com/stevetosak/booster/internal/recent"
	"github.com/stevetosak/booster/internal/reports"
	"github.com/stevetosak/booster/internal/results"
	"github.com/stevetosak/booster/internal/session"
	"github.com/stevetosak/booster/internal/settings"
	"github.com/stevetosak/booster/internal/setup"
	"github.com/stevetosak/booster/internal/sorter"
	"github.com/stevetosak/booster/internal/theme"
	"github.com/stevetosak/booster/internal/transcript"
	"github.com/stevetosak/booster/internal/updates"
	"github.com/stevetosak/booster/internal/versions"
	"github.com/stevetosak/booster/internal/voice"
	"github.com/stevetosak/booster/internal/walk"
)

// ErrRunning means another core holds the lock.
var ErrRunning = errors.New("a core is already running")

// Config is what the core serves.
type Config struct {
	Paths    Paths
	Backend  session.Backend
	Starts   *ownstart.Starts
	Pause    *pause.Pause
	Projects *project.Registry
	// Offers brings the repositories of kalfa's Agents here that are no Project.
	Offers   *offers.Offers
	Setup    *setup.Setup
	Kalfa    *kalfasetup.Setup
	NewAgent *newagent.Maker
	Overview *overview.Overview
	// Arranged is how the Operator arranged the Agents tree.
	Arranged *arrangement.Store
	// Keeper starts the threads of the Agents.
	Keeper *keeper.Keeper
	Feed   *feed.Feed
	Cards  *cardwork.Deck
	// Sorter sorts Inbox.
	Sorter  *sorter.Sorter
	Results *results.Store
	Reports reports.Sources
	// Ends has the sessions whose work is over.
	Ends *over.Ends
	// Owners has what is stuck.
	Owners *owners.Owners
	// Past are the sessions that ended, as the Overview's are; nil for none.
	Past *past.Store
	// Returns brings a session that ended back; nil for never.
	Returns  *bringback.Returns
	Recent   *recent.Store
	Settings *settings.Store
	Themes   *theme.Store
	// ConfigDir is the folder of the settings file and the themes folder,
	// whose files the Settings place opens; "" for none.
	ConfigDir string
	// Focus gets the session the Operator looks at in a window, "" for none.
	Focus func(window any, session string)
	// PageOrigin is the whole origin (scheme included) of the window's page,
	// the only origin let in over TCP.
	PageOrigin string
	// BusyEvery is how often the changes of a checkout in which an agent
	// works are read again; 0 for busyEvery.
	BusyEvery time.Duration
	// Servers starts the code room's language servers; nil for none.
	Servers *lsp.Pool
	// Asker answers questions about the code; nil for one that runs claude.
	Asker *ask.Asker
	// Walks writes the walks through merged work, and Voice says them; nil for ones
	// that have none.
	Walks *walk.Maker
	Voice *voice.Voice
	// Icons has the Projects' icons drawn; nil for one that starts no run.
	Icons *icon.Maker
	// BeforeStop runs first when the core stops, while its sessions still live;
	// nil for nothing.
	BeforeStop func()
	// Harnesses looks up the agents' programs, with renew after it brought the
	// PATH up to date; nil for none.
	Harnesses func(ctx context.Context, renew bool) []setup.Tool
	// Transcripts reads what the agents' sessions said; nil for the transcripts
	// of the agents that run in the core's own environment.
	Transcripts *transcript.Store
	// Briefs writes what the sessions are about; nil for nobody.
	Briefs *brief.Briefer
	// Proposals offers new threads, and Names names the sessions; nil for nobody.
	Proposals *proposal.Offers
	Names     *naming.Namer
	// Syncs starts the memory syncs; nil for one that starts none.
	Syncs *memsync.Runner
	// Builds brings kalfa up to date where it follows its develop; nil for nothing.
	Builds *kalfabuilds.Runner
	// Elsewhere has the work of the Operator's other machines; nil for none.
	Elsewhere *elsewhere.Elsewhere
	// Updates looks for a new release of booster; nil for a booster that does not
	// update itself.
	Updates *updates.Updater
	// Before has what the core gave that this one took the place of.
	Before Doors
	// Stayed is why another version did not take over, when this one runs on.
	Stayed string
	// CanTakeOver says why the booster program at that path cannot take the place
	// of this core; nil for a core that nothing takes the place of.
	CanTakeOver func(program string) error
	// OwnWork names short work of the core that a takeover waits for, as the clone of
	// a repository; "" for none.
	OwnWork func() string
	// EndOwnWork ends what the core does beside this server, while the server still
	// answers, and GiveOn then takes the sessions for the next core: both run where
	// another program takes over, in place of Backend.Shutdown.
	EndOwnWork, GiveOn func()
}

// Doors are what makes a core the one of its instance: the lock, and the socket
// that programs reach it by. They stay open from one core to the next, so no
// other core starts between them and a call that comes then waits for the answer.
type Doors struct{ Lock, Socket *os.File }

// looked is the answer to a look at what a session is about.
type looked struct {
	Come bool `json:"come"` // new words are on their way, since those there are old
}

type rowsInSight struct {
	Sessions []string `json:"sessions"`
}

// Server serves the API on both listeners.
type Server struct {
	backend   session.Backend
	starts    *ownstart.Starts
	pause     *pause.Pause
	projects  *project.Registry
	offers    *offers.Offers
	setup     *setup.Setup
	kalfa     *kalfasetup.Setup
	newAgent  *newagent.Maker
	overview  *overview.Overview
	arranged  *arrangement.Store
	keeper    *keeper.Keeper
	proposals *proposal.Offers
	names     *naming.Namer
	feed      *feed.Feed
	cards     *cardwork.Deck
	sorter    *sorter.Sorter
	results   *results.Store
	reports   reports.Sources
	ends      *over.Ends
	owners    *owners.Owners
	past      *past.Store
	returns   *bringback.Returns
	recent    *recent.Store
	settings  *settings.Store
	themes    *theme.Store
	// configDir is the folder of the settings file and the themes folder.
	configDir string
	files     files.Files
	changes   *changes.Tracker
	servers   *lsp.Pool
	asker     *ask.Asker
	walks     *walk.Maker
	voice     *voice.Voice
	teller    teller
	icons     *icon.Maker
	harnesses func(ctx context.Context, renew bool) []setup.Tool
	// transcripts are the agents' own, which the core only reads.
	transcripts *transcript.Store
	briefs      *brief.Briefer
	syncs       *memsync.Runner
	joins       joiner
	builds      *kalfabuilds.Runner
	elsewhere   *elsewhere.Elsewhere
	updates     *updates.Updater
	// busyEvery is how often the changes of a checkout in which an agent
	// works are read again.
	busyEvery time.Duration
	focus     func(window any, session string)
	windows   windows
	// shells is held while a checkout's shell is looked up and started.
	shells sync.Mutex
	origin string
	paths  Paths
	token  string

	lock       *os.File
	uds, tcp   net.Listener
	http       *http.Server
	beforeStop func()
	stopOnce   sync.Once
	image      string // names this core among those of one process
	takeover
	stopping chan struct{} // closed first: the windows are let go
	stopped  chan struct{} // closed last
}

type unixKey struct{}

// Listen takes the core's lock and opens both listeners.
func Listen(cfg Config) (_ *Server, err error) {
	p := cfg.Paths
	if err := p.ensureDir(); err != nil {
		return nil, err
	}
	// Each step that holds a resource adds its release here; they run in
	// reverse when a later step fails.
	var undo []func()
	defer func() {
		if err != nil {
			for i := len(undo) - 1; i >= 0; i-- {
				undo[i]()
			}
		}
	}()

	lock := cfg.Before.Lock
	if lock == nil {
		lock, err = p.TakeLock()
	}
	if err != nil {
		return nil, err
	}
	undo = append(undo, func() { _ = lock.Close() })
	uds, err := cfg.Before.listen(p)
	if err != nil {
		return nil, err
	}
	undo = append(undo, func() { _ = uds.Close() })
	tcp, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	undo = append(undo, func() { _ = tcp.Close() })
	tok := make([]byte, 32+8)
	if _, err := rand.Read(tok); err != nil {
		return nil, err
	}
	s := &Server{
		backend: cfg.Backend, starts: cmp.Or(cfg.Starts, ownstart.New()), pause: cfg.Pause, projects: cfg.Projects, offers: cfg.Offers, setup: cfg.Setup, kalfa: cfg.Kalfa, newAgent: cfg.NewAgent, overview: cfg.Overview, arranged: cfg.Arranged, keeper: cfg.Keeper, proposals: cmp.Or(cfg.Proposals, proposal.New(proposal.Options{})), names: cmp.Or(cfg.Names, naming.New(naming.Options{})), feed: cfg.Feed, cards: cfg.Cards, sorter: cfg.Sorter, results: cfg.Results, reports: cfg.Reports, ends: cfg.Ends, owners: cfg.Owners, past: cfg.Past, returns: cfg.Returns, recent: cfg.Recent, settings: cfg.Settings, themes: cfg.Themes, configDir: cfg.ConfigDir, focus: cfg.Focus, origin: cfg.PageOrigin, paths: p, beforeStop: cfg.BeforeStop, harnesses: cfg.Harnesses,
		changes: changes.NewTracker(changes.Read), busyEvery: cmp.Or(cfg.BusyEvery, busyEvery), servers: cmp.Or(cfg.Servers, lsp.NewPool(nil, nil)), asker: cmp.Or(cfg.Asker, ask.New(ask.Options{})), walks: cmp.Or(cfg.Walks, walk.New(walk.Options{})), voice: cmp.Or(cfg.Voice, voice.New(voice.Options{})), icons: cmp.Or(cfg.Icons, icon.NewMaker(icon.Options{})), transcripts: cmp.Or(cfg.Transcripts, transcript.New(os.Environ())), briefs: cfg.Briefs, syncs: cmp.Or(cfg.Syncs, memsync.New(memsync.Options{})), builds: cmp.Or(cfg.Builds, kalfabuilds.New(kalfabuilds.Options{})), elsewhere: cmp.Or(cfg.Elsewhere, elsewhere.New(elsewhere.Options{})), updates: cmp.Or(cfg.Updates, updates.New(updates.Options{Own: versions.Self()})),
		token: hex.EncodeToString(tok[:32]), image: hex.EncodeToString(tok[32:]), takeover: takeover{gate: newGate(), stayed: cfg.Stayed, can: cfg.CanTakeOver, ownWork: cfg.OwnWork, endOwnWork: cfg.EndOwnWork, giveOn: cfg.GiveOn}, lock: lock, uds: uds, tcp: tcp, stopping: make(chan struct{}), stopped: make(chan struct{}),
	}
	program, build := ownProgram()
	if err := writeInfo(p, Info{Addr: tcp.Addr().String(), Token: s.token, PID: os.Getpid(), Program: program, Build: build}); err != nil {
		return nil, err
	}
	s.http = &http.Server{
		Handler:   s.routes(),
		ConnState: s.gate.watch,
		ConnContext: func(ctx context.Context, c net.Conn) context.Context {
			if c.LocalAddr().Network() == "unix" {
				return context.WithValue(ctx, unixKey{}, true)
			}
			return ctx
		},
	}
	return s, nil
}

// Serve runs until Stop.
func (s *Server) Serve() {
	go s.gate.serve(s.http, s.uds)
	go func() { _ = s.http.Serve(s.tcp) }()
	go s.followAgents()
	go s.followTasks()
	go s.followJoin()
	<-s.stopped
}

// Stop ends every session, closes the listeners and removes the core's files.
func (s *Server) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopping) // no window sees the sessions end, which the next core starts again
		if s.beforeStop != nil {
			s.beforeStop()
		}
		s.newAgent.Close()
		s.offers.Close() // a clone that runs leaves nothing behind
		s.backend.Shutdown()
		s.servers.Close()
		s.asker.Close()
		s.walks.Close()
		s.icons.Close()
		s.voice.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = s.http.Shutdown(ctx)
		_ = os.Remove(s.paths.Socket)
		_ = os.Remove(s.paths.Info)
		_ = s.lock.Close()
		close(s.stopped)
	})
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.pong()) })
	mux.HandleFunc("GET /api/sessions", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.feed.Named(s.backend.List())) })
	mux.HandleFunc("POST /api/sessions", s.handleCreate)
	mux.HandleFunc("DELETE /api/sessions/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("whenIdle") {
			s.handleCloseWhenIdle(w, r)
			return
		}
		s.reply(w, s.backend.Close(r.PathValue("id")), nil)
	})
	mux.HandleFunc("POST /api/sessions/{id}/over", s.handleOver)
	mux.HandleFunc("POST /api/sessions/{id}/name", s.handleRename)
	mux.HandleFunc("PUT /api/tabs", s.handleArrange)
	mux.HandleFunc("POST /api/sessions/{id}/prompt", s.handlePrompt)
	mux.HandleFunc("POST /api/sessions/{id}/answer", s.operatorOnly(s.handleAnswer))
	mux.HandleFunc("POST /api/sessions/{id}/sleep", func(w http.ResponseWriter, r *http.Request) {
		s.reply(w, s.backend.Sleep(r.PathValue("id")), nil)
	})
	mux.HandleFunc("POST /api/sessions/{id}/deliver", func(w http.ResponseWriter, r *http.Request) {
		if askedBy(r) != cards.Operator && s.pause.Holds() {
			s.reply(w, errPaused, nil)
			return
		}
		s.reply(w, s.backend.DeliverNow(r.PathValue("id")), nil)
	})
	// Only the Operator can say it: an agent could hide what it asks.
	mux.HandleFunc("DELETE /api/sessions/{id}/question", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		s.reply(w, s.backend.DropQuestion(r.PathValue("id")), nil)
	}))
	mux.HandleFunc("POST /api/stuck/leave", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		var req leaveRequest
		if decode(w, r, &req) {
			s.reply(w, s.owners.Leave(req.Key), nil)
		}
	}))
	// The Operator rests on its row, where it says what it is about.
	mux.HandleFunc("POST /api/sessions/{id}/brief", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		s.reply(w, nil, looked{Come: s.briefs != nil && s.briefs.Look(r.PathValue("id"))})
	}))
	mux.HandleFunc("POST /api/briefs/rows", s.operatorOnly(func(w http.ResponseWriter, r *http.Request) {
		var req rowsInSight
		if !decode(w, r, &req) {
			return
		}
		if s.briefs != nil {
			s.briefs.Rows(req.Sessions)
		}
		s.reply(w, nil, nil)
	}))
	mux.HandleFunc("POST /api/sessions/{id}/agent", s.handleReport)
	mux.HandleFunc("POST /api/sessions/{id}/draft", s.handleDraft)
	mux.HandleFunc("POST /api/sessions/{id}/work", s.handleWork)
	mux.HandleFunc("GET /api/sessions/{id}/files", func(w http.ResponseWriter, r *http.Request) {
		files, err := s.backend.Files(r.PathValue("id"))
		s.reply(w, err, writtenFiles{Files: append([]agentwork.File{}, files...)}) // in JSON a list is never null
	})
	mux.HandleFunc("GET /api/sessions/{id}/commands", func(w http.ResponseWriter, r *http.Request) {
		commands, err := s.backend.Commands(r.PathValue("id"))
		s.reply(w, err, shellCommands{Commands: append([]session.Command{}, commands...)}) // in JSON a list is never null
	})
	mux.HandleFunc("GET /api/sessions/{id}/attach", s.handleAttach)
	mux.HandleFunc("POST /api/shutdown", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]bool{"stopping": true})
		go s.Stop()
	})
	mux.HandleFunc("POST /api/takeover", s.handleTakeover)
	mux.HandleFunc("POST /api/sessions/{id}/show", s.handleShow)
	mux.HandleFunc("GET /api/events", s.handleEvents)
	s.syncRoutes(mux)
	s.elsewhereRoutes(mux)
	s.updateRoutes(mux)
	s.restartRoutes(mux)
	s.pauseRoutes(mux)
	s.projectRoutes(mux)
	s.offerRoutes(mux)
	s.setupRoutes(mux)
	s.kalfaRoutes(mux)
	s.buildRoutes(mux)
	s.overviewRoutes(mux)
	s.subjectRoutes(mux)
	s.cardRoutes(mux)
	s.resultRoutes(mux)
	s.pastRoutes(mux)
	s.deskRoutes(mux)
	s.settingRoutes(mux)
	s.themeRoutes(mux)
	s.fileRoutes(mux)
	s.changeRoutes(mux)
	s.searchRoutes(mux)
	s.lspRoutes(mux)
	s.askRoutes(mux)
	s.walkRoutes(mux)
	s.iconRoutes(mux)
	s.writtenRoutes(mux)
	s.outputRoutes(mux)
	return s.guard(mux)
}

// guard lets in every request on the Unix socket (its mode 0600 limits it to
// the user) and, over TCP, only requests with the token whose Origin, when
// the client sends one, is the window page's. A WebSocket from the page
// cannot set headers, so the token may also come as ?token=.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Context().Value(unixKey{}) != nil {
			next.ServeHTTP(w, r)
			return
		}
		origin := r.Header.Get("Origin")
		if origin != "" && origin != s.origin {
			log.Printf("refused %s %s from origin %q", r.Method, r.URL.Path, origin)
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if origin != "" {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", s.origin)
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
			h.Set("Vary", "Origin")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent) // a CORS preflight carries no token
			return
		}
		given := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if given == "" {
			given = r.URL.Query().Get("token")
		}
		if subtle.ConstantTimeCompare([]byte(given), []byte(s.token)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if !decode(w, r, &req) {
		return
	}
	if req.PerCheckout {
		info, err := s.shellOf(req.Spec)
		s.reply(w, err, info)
		return
	}
	if req.Desk {
		info, err := s.openOnDesk(r, req.Spec)
		s.reply(w, err, info)
		return
	}
	if askedBy(r) != cards.Operator && req.Prompt != "" {
		req.Signature = s.signatureOfFirst(req.Spec)
	}
	info, err := s.backend.Create(req.Spec)
	if err == nil && !info.IsConversation() && !info.Temporary {
		if err := s.recent.Folder(info.Dir); err != nil {
			log.Printf("recent: %v", err)
		}
	}
	s.reply(w, err, info)
}

type renameRequest struct {
	Name string `json:"name"`
}

func (s *Server) handleRename(w http.ResponseWriter, r *http.Request) {
	var req renameRequest
	if decode(w, r, &req) {
		s.reply(w, s.backend.Rename(r.PathValue("id"), req.Name), nil)
	}
}

type arrangeRequest struct {
	Sessions []string `json:"sessions"`
}

func (s *Server) handleArrange(w http.ResponseWriter, r *http.Request) {
	var req arrangeRequest
	if decode(w, r, &req) {
		s.backend.Arrange(req.Sessions)
		s.reply(w, nil, nil)
	}
}

func (s *Server) handlePrompt(w http.ResponseWriter, r *http.Request) {
	var req session.Prompt
	if !decode(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	req.Operator = askedBy(r) == cards.Operator
	if !req.Operator && s.runsAgent(id) {
		req.Text += s.signatureOf(req.From, req.Text)
	}
	delivery, err := s.backend.Prompt(id, req)
	s.reply(w, err, delivery)
}

// handleReport takes what a session's agent says about itself; booster's hook
// and its pi extension send it.
func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	var rep agentstate.Report
	if decode(w, r, &rep) {
		s.reply(w, s.backend.Report(r.PathValue("id"), rep), nil)
	}
}

// writtenFiles are the files a session's agent wrote, the first written first.
type writtenFiles struct {
	Files []agentwork.File `json:"files"`
}

// shellCommands are the commands that run in a session's shell.
type shellCommands struct {
	Commands []session.Command `json:"commands"`
}

// draftReport is an agent's word on whether text that is not sent stands in
// its input; booster's pi extension sends it.
type draftReport struct {
	Draft bool `json:"draft"`
}

func (s *Server) handleDraft(w http.ResponseWriter, r *http.Request) {
	var rep draftReport
	if decode(w, r, &rep) {
		s.reply(w, s.backend.ReportDraft(r.PathValue("id"), rep.Draft), nil)
	}
}

// handleWork takes what a session's agent says of its work; booster's hook and
// its tap in front of the status line send it.
func (s *Server) handleWork(w http.ResponseWriter, r *http.Request) {
	var rep agentwork.Report
	if decode(w, r, &rep) {
		id := r.PathValue("id")
		err := s.backend.ReportWork(id, rep)
		if err == nil {
			s.afterCommand(id, rep.Tool)
		}
		s.reply(w, err, nil)
	}
}

func (s *Server) reply(w http.ResponseWriter, err error, v any) {
	var share *cards.ShareError
	switch {
	case errors.As(err, &share):
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(shareReply{Error: err.Error(), Share: share.Share})
	case errors.Is(err, session.ErrNoSession), errors.Is(err, project.ErrNotFound), errors.Is(err, arrangement.ErrNoAgent), errors.Is(err, cards.ErrNotFound), errors.Is(err, cards.ErrNoTopic), errors.Is(err, transcript.ErrNone), errors.Is(err, errNoProposal):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, session.ErrUnknownKind), errors.Is(err, session.ErrBadReport), errors.Is(err, session.ErrBadOver), errors.Is(err, session.ErrNoPrompt), errors.Is(err, errNoAnswer), errors.Is(err, errNoWords), errors.Is(err, session.ErrNotTemporary), errors.Is(err, session.ErrBadAgent), errors.Is(err, session.ErrBadConversation), errors.Is(err, session.ErrBadTab), errors.Is(err, session.ErrBadThread), errors.Is(err, errFolder), errors.Is(err, errNoShell),
		errors.Is(err, project.ErrInvalid), errors.Is(err, arrangement.ErrInvalid), errors.Is(err, cards.ErrInvalid), errors.Is(err, results.ErrInvalid), errors.Is(err, settings.ErrInvalid), errors.Is(err, setup.ErrInvalid):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, errOperator), errors.Is(err, cards.ErrYours), errors.Is(err, cards.ErrMode):
		http.Error(w, err.Error(), http.StatusForbidden)
	case errors.Is(err, project.ErrConflict), errors.Is(err, cards.ErrClosed), errors.Is(err, cards.ErrAnswered), errors.Is(err, cards.ErrWaits), errors.Is(err, cards.ErrNotReady), errors.Is(err, cards.ErrOnItsWay), errors.Is(err, cardwork.ErrBegun), errors.Is(err, cardwork.ErrMade), errors.Is(err, cardwork.ErrPart), errors.Is(err, cardwork.ErrNoResult), errors.Is(err, cardwork.ErrPlaceTaken), errors.Is(err, sorter.ErrRunning), errors.Is(err, sorter.ErrNothing), errors.Is(err, settings.ErrFaulty), errors.Is(err, session.ErrQueueFull),
		errors.Is(err, session.ErrNoneWaits), errors.Is(err, session.ErrNoQuestion), errors.Is(err, session.ErrOtherQuestion), errors.Is(err, session.ErrStopping), errors.Is(err, session.ErrDraft), errors.Is(err, session.ErrNoInput), errors.Is(err, session.ErrAwake), errors.Is(err, bringback.ErrNoWay), errors.Is(err, errOwned), errors.Is(err, pause.ErrNotPaused), errors.Is(err, owners.ErrNotStuck):
		http.Error(w, err.Error(), http.StatusConflict)
	case err != nil:
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
	case v == nil:
		writeJSON(w, map[string]bool{"ok": true})
	default:
		writeJSON(w, v)
	}
}

// decode reads a JSON request body into v; on a fault it answers 400 and
// returns false.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// The attach protocol. The core sends a text "hello" with the snapshot's
// size, one binary message with the snapshot, then binary output; a text
// "end" says why the output stopped. The client sends binary input and text
// "resize" messages.
type (
	helloMessage struct {
		Type string       `json:"type"` // "hello"
		Size session.Size `json:"size"`
	}
	endMessage struct {
		Type   string `json:"type"`   // "end"
		Reason string `json:"reason"` // "ended" or "too-slow"
	}
	clientMessage struct {
		Type string `json:"type"` // "resize"
		Cols uint16 `json:"cols"`
		Rows uint16 `json:"rows"`
	}
)

func (s *Server) handleAttach(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.backend.Attach(id)
	if err != nil {
		s.reply(w, err, nil)
		return
	}
	defer a.Detach()
	log.Printf("session %s: attached from %s (snapshot %d bytes for %dx%d)", id, r.RemoteAddr, len(a.Snapshot()), a.Size().Cols, a.Size().Rows)
	defer log.Printf("session %s: detached from %s", id, r.RemoteAddr)
	// The guard checked the Origin over TCP; the Unix socket has none.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	go func() {
		defer cancel()
		s.readInput(ctx, conn, id, askedBy(r) == cards.Operator)
	}()

	hello, _ := json.Marshal(helloMessage{Type: "hello", Size: a.Size()})
	if conn.Write(ctx, websocket.MessageText, hello) != nil ||
		conn.Write(ctx, websocket.MessageBinary, a.Snapshot()) != nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopping:
			return // no end is said: the client attaches again, to the next core
		case chunk, ok := <-a.Output():
			if !ok {
				reason := "ended"
				if errors.Is(a.Err(), session.ErrTooSlow) {
					reason = "too-slow"
				}
				end, _ := json.Marshal(endMessage{Type: "end", Reason: reason})
				_ = conn.Write(ctx, websocket.MessageText, end)
				conn.Close(websocket.StatusNormalClosure, reason)
				return
			}
			if conn.Write(ctx, websocket.MessageBinary, chunk) != nil {
				return
			}
		}
	}
}

func (s *Server) readInput(ctx context.Context, conn *websocket.Conn, id string, takesKeys bool) {
	for {
		typ, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if typ == websocket.MessageBinary && !takesKeys {
			log.Printf("session %s: refused the keys of a program that is not the window", id)
			conn.Close(websocket.StatusPolicyViolation, errOperator.Error())
			return
		}
		if typ == websocket.MessageBinary {
			if err := s.backend.Write(id, data); err != nil {
				return
			}
			continue
		}
		var m clientMessage
		if json.Unmarshal(data, &m) == nil && m.Type == "resize" {
			if err := s.backend.Resize(id, session.Size{Cols: m.Cols, Rows: m.Rows}); err != nil {
				log.Printf("session %s: resize: %v", id, err)
			}
		}
	}
}

// String names the listeners for the log.
func (s *Server) String() string {
	return fmt.Sprintf("unix %s, tcp %s", s.paths.Socket, s.tcp.Addr())
}
