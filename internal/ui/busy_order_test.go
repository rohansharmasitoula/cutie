package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rohansharmasitoula/cutie/internal/agents"
	"github.com/rohansharmasitoula/cutie/internal/config"
	"github.com/rohansharmasitoula/cutie/internal/github"
	"github.com/rohansharmasitoula/cutie/internal/herdr"
)

// busyPR is a review PR by author in repo; base names the branch it builds on.
func busyPR(author, repo string, n int, base string) github.PR {
	return github.PR{Repo: "acme/" + repo, RepoName: repo, Number: n, Author: author,
		Branch: fmt.Sprintf("b%d", n), Base: base, Status: github.StatusToReview}
}

func rowOrder(m model) string {
	var rows []string
	for _, it := range m.items() {
		if it.header {
			rows = append(rows, "["+it.repo+"]")
			continue
		}
		rows = append(rows, fmt.Sprintf("%d", it.pr.Number))
	}
	return strings.Join(rows, " ")
}

func TestAgentsDoNotMoveRows(t *testing.T) {
	review := []github.PR{
		busyPR("amy", "api", 1, "main"),
		busyPR("bob", "api", 2, "main"),
		busyPR("bob", "api", 3, "main"),  // reviewing
		busyPR("cat", "web", 4, "main"),  // its agent waits for you
		busyPR("dan", "web", 5, "main"),  // its agent is starting
		busyPR("eve", "web", 6, "main"),  // its agent went idle
		busyPR("fay", "web", 9, "main"),  // no agent
		busyPR("fay", "web", 7, "main"),  // no agent
		busyPR("fay", "web", 8, "b7"),    // reviewing, built on 7, so it stays under it
		busyPR("gus", "api", 10, "main"), // finished
	}
	agentOn := func(n int, status string) herdr.Agent {
		for _, p := range review {
			if p.Number == n {
				return herdr.Agent{Name: agents.Name(p), Status: status}
			}
		}
		t.Fatalf("no PR %d", n)
		return herdr.Agent{}
	}
	byName := map[string]herdr.Agent{}
	for _, a := range []herdr.Agent{agentOn(3, "working"), agentOn(4, "blocked"), agentOn(6, "idle"), agentOn(8, "working"), agentOn(10, "done")} {
		byName[a.Name] = a
	}
	m := model{tab: tabReview, grouped: true, byUser: true, collapsed: map[string]bool{},
		review: review, byName: byName, inflight: map[string]bool{review[4].Key(): true}}

	want := "[@amy] 1 [@bob] 2 3 [@cat] 4 [@dan] 5 [@eve] 6 [@fay] 9 7 8 [@gus] 10"
	if got := rowOrder(m); got != want {
		t.Errorf("by author\n got %s\nwant %s", got, want)
	}

	m.byUser = false
	want = "[api] 1 2 3 10 [web] 4 5 6 9 7 8"
	if got := rowOrder(m); got != want {
		t.Errorf("by repo\n got %s\nwant %s", got, want)
	}
}

func TestStartedReviewLeavesTheQueue(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := taskModel(t, config.Config{}, tabReview)
	m.review = []github.PR{busyPR("amy", "api", 1, "main"), busyPR("bob", "api", 2, "main"), busyPR("cat", "api", 3, "main")}
	m.queue = []string{m.review[0].Key(), m.review[1].Key(), m.review[2].Key()}
	next, _ := m.Update(agentsMsg{agents: []herdr.Agent{
		{Name: agents.Name(m.review[0]), Status: "working"},
		{Name: agents.Name(m.review[1]), Status: "idle"},
	}})
	if got := strings.Join(next.(model).queue, " "); got != "acme/api#2 acme/api#3" {
		t.Errorf("queue is %q, want only the PRs nobody is reviewing", got)
	}
}

func TestSelectionStaysOnItsRowWhenAnApprovalReordersTheList(t *testing.T) {
	m := taskModel(t, config.Config{}, tabReview)
	m.review = []github.PR{busyPR("amy", "api", 1, "main"), busyPR("bob", "api", 2, "main")}
	m.grouped, m.byUser = true, false
	m.cursor = 2 // PR 2, under [api] and PR 1

	next, _ := m.Update(approvalMsg{key: m.review[0].Key()})
	m = next.(model)
	if got := rowOrder(m); got != "[api] 2 1" {
		t.Fatalf("rows %s, want the approved PR 1 last", got)
	}
	if it := m.selectedItem(); it == nil || it.pr == nil || it.pr.Number != 2 {
		t.Errorf("after the reorder the cursor is on %+v, want PR 2 still", it)
	}

	// Moving the cursor is still the user's: k moves up to the header, not back to PR 2.
	m, _ = press(t, m, "k")
	if it := m.selectedItem(); it == nil || !it.header {
		t.Errorf("k from PR 2 selected %+v, want the api header", it)
	}
}
