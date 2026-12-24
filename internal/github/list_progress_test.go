package github

import (
	"encoding/json"
	"testing"
)

// A review whose author's account was deleted comes back with a null author; it must not
// crash the refresh, and a real reviewer's verdict next to it still counts.
func TestConvertDeletedReviewAuthor(t *testing.T) {
	payload := `{"author":{"__typename":"User","login":"you"},"reviews":{"nodes":[
		{"state":"APPROVED","author":null,"submittedAt":"2026-12-01T10:00:00Z"},
		{"state":"CHANGES_REQUESTED","author":{"__typename":"User","login":"maya"},"submittedAt":"2026-12-01T11:00:00Z"}]}}`
	var raw rawPR
	if err := json.Unmarshal([]byte(payload), &raw); err != nil {
		t.Fatal(err)
	}
	got := convert(raw, "you", true, false)
	if want := "2026-12-01T11:00:00Z"; got.LastFeedback.UTC().Format("2006-01-02T15:04:05Z") != want {
		t.Fatalf("LastFeedback=%v, want maya's review at %s", got.LastFeedback, want)
	}
}

func TestListReviewerCompleteness(t *testing.T) {
	cases := []struct {
		name, payload string
		complete      bool
	}{
		{"complete", `{"reviewRequests":{"pageInfo":{"hasNextPage":false},"nodes":[{"requestedReviewer":{"__typename":"User","login":"maya"}}]},"latestReviews":{"pageInfo":{"hasNextPage":false},"nodes":[]}}`, true},
		{"more requests", `{"reviewRequests":{"pageInfo":{"hasNextPage":true},"nodes":[]},"latestReviews":{"pageInfo":{"hasNextPage":false},"nodes":[]}}`, false},
		{"missing page information", `{"reviewRequests":{"nodes":[]},"latestReviews":{"pageInfo":{"hasNextPage":false},"nodes":[]}}`, false},
		{"missing requested reviewer", `{"reviewRequests":{"pageInfo":{"hasNextPage":false},"nodes":[{"requestedReviewer":null}]},"latestReviews":{"pageInfo":{"hasNextPage":false},"nodes":[]}}`, false},
		{"missing review author", `{"reviewRequests":{"pageInfo":{"hasNextPage":false},"nodes":[]},"latestReviews":{"pageInfo":{"hasNextPage":false},"nodes":[{"state":"APPROVED","author":null}]}}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var raw rawPR
			if err := json.Unmarshal([]byte(tc.payload), &raw); err != nil {
				t.Fatal(err)
			}
			got := convert(raw, "you", false, false)
			if got.ReviewersComplete != tc.complete {
				t.Fatalf("complete=%v, want %v", got.ReviewersComplete, tc.complete)
			}
		})
	}
}
