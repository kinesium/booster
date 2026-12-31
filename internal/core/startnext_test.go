package core

import (
	"net/http"
	"testing"
	"time"

	"github.com/stevetosak/booster/internal/cards"
	"github.com/stevetosak/booster/internal/cardwork"
	"github.com/stevetosak/booster/internal/kalfa"
	"github.com/stevetosak/booster/internal/reports"
)

func TestStartOnAReport(t *testing.T) {
	p, _, _ := workCore(t)
	next := addCard(t, p, addCardRequest{Project: "app", Title: "Paint the gate"})
	other := addCard(t, p, addCardRequest{Project: "app", Title: "Oil the gate"})
	closed := time.Now().Add(-time.Hour)
	day := closed.Format(time.DateOnly)
	kalfaSays(t, p, "task-list", map[string]any{"schema": 1, "tasks": []kalfa.Task{{ID: "feat-gate", Goal: "Open the gate", Status: kalfa.StatusClosed, Branch: "feat/gate", Started: day, Closed: day, ClosedAt: &closed, Record: "/r", NextCards: []string{next.ID}}}})
	if code := call(t, p, "GET", "/api/overview", nil, nil); code != http.StatusOK {
		t.Fatalf("the overview: %d", code)
	}
	if err := NewClient(p).Result("harbour", "", "", "Task feat-gate closed (Done when holds): the gate"); err != nil {
		t.Fatal(err)
	}
	info, err := ReadInfo(p)
	if err != nil {
		t.Fatal(err)
	}
	var report reports.Report
	listen(t, info).until("the report with its next card", func(e event) bool {
		if e.Type != "feed" || len(e.Reports) != 1 || len(e.Reports[0].NextCards) != 1 {
			return false
		}
		report = e.Reports[0]
		return true
	})
	if got := report.NextCards[0]; got.ID != next.ID || got.Name != "Paint the gate" || got.State != reports.NextOpen {
		t.Errorf("the next card: %+v", got)
	}
	start := func(report, card string) int {
		return callAsWindow(t, p, "POST", "/api/reports/"+report+"/start", startNextRequest{Card: card}, nil)
	}
	if code := call(t, p, "POST", "/api/reports/"+report.ID+"/start", startNextRequest{Card: next.ID}, nil); code != http.StatusForbidden {
		t.Errorf("an agent starts it: %d", code)
	}
	if a, b, c := start(report.ID, other.ID), start("no-report", next.ID), start(report.ID, ""); a != http.StatusNotFound || b != http.StatusNotFound || c != http.StatusNotFound {
		t.Errorf("a card that is not next, no report, no card: %d, %d, %d, want 404", a, b, c)
	}
	waitCard(t, p, next.ID, "still in Inbox", stands(cards.Inbox))
	if code := start(report.ID, next.ID); code != http.StatusOK {
		t.Fatalf("start: %d", code)
	}
	waitCard(t, p, next.ID, "in Ready", func(c cardwork.Card) bool { return c.Column == cards.Ready && c.Start != nil })
	waitCard(t, p, other.ID, "the other", stands(cards.Inbox))
}
