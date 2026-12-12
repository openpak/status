package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBuildDiscordPayloadStates(t *testing.T) {
	now := time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)

	up := at(true, true)
	down := at(false)
	down.Group, down.Name, down.Key = "Console", "eShop", "console_eshop"

	t.Run("all operational", func(t *testing.T) {
		v := build([]gatusEndpoint{up})
		p, sig := buildDiscordPayload(v, "https://status.openpak.org", now)
		if len(p.Embeds) != 1 {
			t.Fatalf("embeds = %d, want 1", len(p.Embeds))
		}
		e := p.Embeds[0]
		if e.Color != colorOK {
			t.Errorf("color = %#x, want %#x", e.Color, colorOK)
		}
		if !strings.Contains(e.Title, "🟢") || !strings.Contains(e.Title, "Everything is working") {
			t.Errorf("title = %q", e.Title)
		}
		if strings.Contains(e.Description, "Active issues") {
			t.Errorf("unexpected issues block when healthy: %q", e.Description)
		}
		if !strings.Contains(e.Description, fmt.Sprintf("<t:%d:R>", now.Unix())) {
			t.Errorf("missing relative timestamp in description: %q", e.Description)
		}
		if len(e.Fields) != 1 || e.Fields[0].Name != "🟢 Websites" {
			t.Errorf("fields = %+v", e.Fields)
		}
		if e.Footer == nil || e.Footer.Text != "OpenPak Status · status.openpak.org" {
			t.Errorf("footer = %+v", e.Footer)
		}
		// Signature must ignore wall-clock time so heartbeats don't look like state changes.
		_, sigLater := buildDiscordPayload(v, "https://status.openpak.org", now.Add(time.Hour))
		if sig != sigLater {
			t.Errorf("signature changed across timestamps: %q vs %q", sig, sigLater)
		}
	})

	t.Run("partial outage lists active issues and populates Sub", func(t *testing.T) {
		v := build([]gatusEndpoint{up, down})
		if v.Sub == "" {
			t.Fatal("v.Sub should be populated for partial outages")
		}
		p, _ := buildDiscordPayload(v, "https://status.openpak.org", now)
		e := p.Embeds[0]
		if e.Color != colorWarn {
			t.Errorf("color = %#x, want %#x", e.Color, colorWarn)
		}
		if !strings.Contains(e.Description, "**Active issues**") || !strings.Contains(e.Description, "eShop") {
			t.Errorf("description missing active issues: %q", e.Description)
		}
	})

	t.Run("checker unavailable", func(t *testing.T) {
		p, _ := buildDiscordPayload(unavailableView(), "https://status.openpak.org", now)
		e := p.Embeds[0]
		if e.Color != colorBad || !strings.Contains(e.Title, "Status is unavailable") || len(e.Fields) != 0 {
			t.Errorf("unexpected unavailable embed: %+v", e)
		}
	})

	t.Run("many issues stay within Discord embed limits", func(t *testing.T) {
		var eps []gatusEndpoint
		for i := 0; i < 40; i++ {
			e := at(false)
			e.Group = "Switch NEX"
			e.Name = fmt.Sprintf("switch-game-%02d 22%03d/tcp", i, i)
			e.Key = fmt.Sprintf("switch-nex_game-%02d", i)
			eps = append(eps, e)
		}
		p, _ := buildDiscordPayload(build(eps), "https://status.openpak.org", now)
		e := p.Embeds[0]
		if len([]rune(e.Description)) > maxDescLen {
			t.Errorf("description too long: %d runes", len([]rune(e.Description)))
		}
		if !strings.Contains(e.Description, "+34 more") {
			t.Errorf("expected truncation marker in description: %q", e.Description)
		}
	})
}

func TestDiscordSyncLifecycle(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	var lastThreadID string
	var nextPatchStatus = http.StatusOK
	created := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		calls = append(calls, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		lastThreadID = r.URL.Query().Get("thread_id")

		var p discordPayload
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || len(p.Embeds) != 1 {
			http.Error(w, "bad payload", http.StatusBadRequest)
			return
		}
		switch r.Method {
		case http.MethodPost:
			created++
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"id":"msg-%d"}`, created)
		case http.MethodPatch:
			if nextPatchStatus != http.StatusOK {
				st := nextPatchStatus
				nextPatchStatus = http.StatusOK
				if st == http.StatusTooManyRequests {
					w.Header().Set("Retry-After", "60")
				}
				w.WriteHeader(st)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"msg-1"}`))
		default:
			http.Error(w, "unexpected method", http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	stateFile := filepath.Join(t.TempDir(), "state", "discord-message-id")
	cfg := discordConfig{
		WebhookURL: srv.URL + "/api/webhooks/12345/secret-token?thread_id=999",
		StateFile:  stateFile,
		StatusURL:  "https://status.openpak.org",
		Heartbeat:  5 * time.Minute,
	}
	syncer, err := newDiscordSyncer(cfg, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	cur := time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)
	syncer.now = func() time.Time { return cur }

	okView := build([]gatusEndpoint{at(true)})
	badView := build([]gatusEndpoint{at(false)})

	// 1. Initial sync creates the message and saves its ID.
	if err := syncer.sync(context.Background(), okView); err != nil {
		t.Fatalf("initial sync: %v", err)
	}
	if syncer.msgID != "msg-1" {
		t.Fatalf("msgID = %q, want msg-1", syncer.msgID)
	}
	if saved, err := os.ReadFile(stateFile); err != nil || strings.TrimSpace(string(saved)) != "msg-1" {
		t.Fatalf("state file = %q, err = %v", string(saved), err)
	}
	if lastThreadID != "999" {
		t.Errorf("thread_id not preserved on POST: %q", lastThreadID)
	}

	// 2. Same view within heartbeat window does not hit Discord.
	cur = cur.Add(1 * time.Minute)
	if err := syncer.sync(context.Background(), okView); err != nil {
		t.Fatalf("noop sync: %v", err)
	}
	if len(calls) != 1 {
		t.Fatalf("calls = %v, expected no edit within heartbeat", calls)
	}

	// 3. State change triggers immediate PATCH (preserving thread_id).
	cur = cur.Add(20 * time.Second)
	if err := syncer.sync(context.Background(), badView); err != nil {
		t.Fatalf("change sync: %v", err)
	}
	if len(calls) != 2 || !strings.HasPrefix(calls[1], "PATCH /api/webhooks/12345/secret-token/messages/msg-1?") {
		t.Fatalf("calls = %v", calls)
	}
	if lastThreadID != "999" {
		t.Errorf("thread_id not preserved on PATCH: %q", lastThreadID)
	}

	// 4. After heartbeat elapses, unchanged view sends a heartbeat PATCH.
	cur = cur.Add(6 * time.Minute)
	if err := syncer.sync(context.Background(), badView); err != nil {
		t.Fatalf("heartbeat sync: %v", err)
	}
	if len(calls) != 3 {
		t.Fatalf("expected heartbeat PATCH, calls = %v", calls)
	}

	// 5. HTTP 429 backs off and skips subsequent syncs until Retry-After expires.
	mu.Lock()
	nextPatchStatus = http.StatusTooManyRequests
	mu.Unlock()
	cur = cur.Add(20 * time.Second)
	if err := syncer.sync(context.Background(), okView); err == nil {
		t.Fatal("expected error on 429")
	}
	callsBefore := len(calls)
	cur = cur.Add(10 * time.Second)
	if err := syncer.sync(context.Background(), okView); err != nil {
		t.Fatalf("expected silent backoff skip, got %v", err)
	}
	if len(calls) != callsBefore {
		t.Fatalf("sync fired during rate-limit backoff")
	}

	// 6. HTTP 404 on PATCH (message deleted in Discord) recreates and updates state file.
	mu.Lock()
	nextPatchStatus = http.StatusNotFound
	mu.Unlock()
	cur = cur.Add(2 * time.Minute)
	if err := syncer.sync(context.Background(), okView); err != nil {
		t.Fatalf("recreate sync: %v", err)
	}
	if syncer.msgID != "msg-2" {
		t.Fatalf("msgID = %q, want msg-2 after 404 recovery", syncer.msgID)
	}
	if saved, err := os.ReadFile(stateFile); err != nil || strings.TrimSpace(string(saved)) != "msg-2" {
		t.Fatalf("updated state file = %q, err = %v", string(saved), err)
	}

	// 7. A fresh syncer (process restart) reloads msg-2 from state file and PATCHes instead of POSTing.
	restarted, err := newDiscordSyncer(cfg, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if restarted.msgID != "msg-2" {
		t.Fatalf("restarted msgID = %q, want msg-2", restarted.msgID)
	}
}

func TestDiscordRedactSecret(t *testing.T) {
	secret := "super-secret-webhook-token"
	s, err := newDiscordSyncer(discordConfig{
		WebhookURL: "https://discord.com/api/webhooks/12345/" + secret,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := s.redact(errors.New(`Post "https://discord.com/api/webhooks/12345/` + secret + `?wait=true": dial tcp: connection refused`))
	if strings.Contains(got, secret) {
		t.Fatalf("webhook secret leaked in redacted error: %q", got)
	}
}
