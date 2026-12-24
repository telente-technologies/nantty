package live_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"nantty/modules/live/src/generated/ent/livecomment"
)

func TestConcurrentCommentsEnforcePerUserCooldown(t *testing.T) {
	harness := startLiveModuleAgainstFreshSchema(t)
	host := harness.newUser("host", "creator")
	viewer := harness.newUser("viewer", "buyer")
	other := harness.newUser("other", "buyer")
	liveId := harness.goLive(host, nil)
	harness.expect("PUT", "/api/v1/lives/"+liveId+"/room-settings", &host, "", map[string]any{"slowModeSeconds": 10}, http.StatusOK)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	tx, err := harness.module.Container.Client.Tx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	key := fmt.Sprintf("comment:%s:%s", liveId, viewer.id)
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", key); err != nil {
		t.Fatal(err)
	}

	type result struct {
		status int
		body   map[string]any
		err    error
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	for range 2 {
		go func() {
			<-start
			request, err := http.NewRequestWithContext(ctx, http.MethodPost, harness.server.URL+"/api/v1/lives/"+liveId+"/comments", bytes.NewBufferString(`{"text":"concurrent comment"}`))
			if err != nil {
				results <- result{err: err}
				return
			}
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Authorization", "Bearer "+viewer.token)
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				results <- result{err: err}
				return
			}
			defer response.Body.Close()
			body := map[string]any{}
			err = json.NewDecoder(response.Body).Decode(&body)
			results <- result{status: response.StatusCode, body: body, err: err}
		}()
	}
	close(start)
	deadline := time.Now().Add(5 * time.Second)
	for {
		rows, err := tx.QueryContext(ctx, `SELECT count(*) FROM pg_locks held JOIN pg_locks waiting
			ON waiting.locktype = held.locktype AND waiting.database = held.database
			AND waiting.classid = held.classid AND waiting.objid = held.objid AND waiting.objsubid = held.objsubid
			WHERE held.pid = pg_backend_pid() AND held.locktype = 'advisory' AND held.granted AND NOT waiting.granted`)
		if err != nil {
			t.Fatal(err)
		}
		var waiting int
		if !rows.Next() {
			rows.Close()
			t.Fatal("could not count waiting comment requests")
		}
		err = rows.Scan(&waiting)
		rows.Close()
		if err != nil {
			t.Fatal(err)
		}
		if waiting >= 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("comment requests did not overlap at the per-user lock: %d waiting", waiting)
		}
		time.Sleep(10 * time.Millisecond)
	}

	harness.comment(liveId, other, "another user can comment", http.StatusCreated)
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	created, rejected := 0, 0
	for range 2 {
		response := <-results
		if response.err != nil {
			t.Fatal(response.err)
		}
		switch {
		case response.status == http.StatusCreated:
			created++
		case response.status == http.StatusTooManyRequests && response.body["code"] == "SLOW_MODE":
			details, _ := response.body["details"].(map[string]any)
			if details["retryAfterSeconds"] != float64(10) {
				t.Fatalf("unexpected cooldown: %v", response.body)
			}
			rejected++
		default:
			t.Fatalf("unexpected comment response: %d %v", response.status, response.body)
		}
	}
	if created != 1 || rejected != 1 {
		t.Fatalf("expected one creation and one cooldown, got %d and %d", created, rejected)
	}
	count, err := harness.module.Container.Client.LiveComment.Query().Where(
		livecomment.LiveID(uuid.MustParse(liveId)), livecomment.AuthorID(viewer.id),
	).Count(ctx)
	if err != nil || count != 1 {
		t.Fatalf("expected one persisted comment, got %d: %v", count, err)
	}
	harness.clock.Advance(10 * time.Second)
	harness.comment(liveId, viewer, "after the cooldown", http.StatusCreated)
}
