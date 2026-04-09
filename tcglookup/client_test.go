package tcglookup

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := NewClient("tlk_test_xxx", WithBaseURL(srv.URL))
	return c, srv
}

func TestSearchPassesQueryParams(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cards/search" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("q"); got != "charizard" {
			t.Errorf("q=%q", got)
		}
		if got := r.URL.Query().Get("game"); got != "pokemon" {
			t.Errorf("game=%q", got)
		}
		w.Header().Set("X-RateLimit-Limit", "100")
		w.Header().Set("X-RateLimit-Remaining", "99")
		_, _ = w.Write([]byte(`{"data":[],"total":0,"limit":5,"offset":0}`))
	})

	resp, err := c.Cards.Search(context.Background(), &CardSearchParams{
		Q: "charizard", Game: "pokemon", Limit: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Total != 0 {
		t.Errorf("Total=%d", resp.Total)
	}
	if c.RateLimit.Remaining != 99 {
		t.Errorf("Remaining=%d", c.RateLimit.Remaining)
	}
}

func TestGetCard(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cards/abc-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"id":"abc-123","name":"Charizard","set":{"id":"s","slug":"base","name":"Base Set"},"game":{"id":"g","slug":"pokemon","name":"Pokemon"},"prices":{"raw":{}},"updated_at":"2026-04-10"}`))
	})
	card, err := c.Cards.Get(context.Background(), "abc-123")
	if err != nil {
		t.Fatal(err)
	}
	if card.Name != "Charizard" {
		t.Errorf("Name=%q", card.Name)
	}
}

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		status int
		check  func(error) bool
	}{
		{401, func(err error) bool { var e *AuthenticationError; return errors.As(err, &e) }},
		{403, func(err error) bool { var e *PlanAccessError; return errors.As(err, &e) }},
		{404, func(err error) bool { var e *NotFoundError; return errors.As(err, &e) }},
		{429, func(err error) bool { var e *RateLimitError; return errors.As(err, &e) }},
	}
	for _, tc := range cases {
		c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(`{"error":"boom"}`))
		})
		_, err := c.Games.List(context.Background(), nil)
		if err == nil || !tc.check(err) {
			t.Errorf("status %d: wrong error type: %T %v", tc.status, err, err)
		}
		if !strings.Contains(err.Error(), "boom") {
			t.Errorf("status %d: missing message: %v", tc.status, err)
		}
	}
}

func TestBatchSearchChunks(t *testing.T) {
	calls := 0
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		ids := r.URL.Query().Get("ids")
		count := strings.Count(ids, ",") + 1
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[`))
		for i := 0; i < count; i++ {
			if i > 0 {
				_, _ = w.Write([]byte(","))
			}
			_, _ = w.Write([]byte(`{"id":"x","name":"X","set":{"id":"s","slug":"s","name":"S"},"game":{"id":"g","slug":"pokemon","name":"P"},"prices":{"raw":{}},"updated_at":"2026"}`))
		}
		_, _ = w.Write([]byte(`],"total":` + itoa(count) + `,"limit":` + itoa(count) + `,"offset":0}`))
	})

	ids := make([]string, 45)
	for i := range ids {
		ids[i] = "id"
	}
	resp, err := c.Cards.Search(context.Background(), &CardSearchParams{IDs: ids})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Errorf("expected 3 chunked calls, got %d", calls)
	}
	if len(resp.Data) != 45 {
		t.Errorf("expected 45 merged cards, got %d", len(resp.Data))
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
