package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	defaultStatusURL        = "https://status.openpak.org"
	defaultDiscordHeartbeat = 5 * time.Minute

	// Discord embed sidebar colours aligned with OpenPak's status palette.
	colorOK    = 0x34d399 // --ok (dark)
	colorWarn  = 0xfbbf24 // --warn (dark)
	colorBad   = 0xdc2626 // --bad (clear red on light and dark Discord)
	maxDescLen = 3800     // safety margin below Discord's 4096-char description cap
	maxFields  = 25       // Discord's per-embed field limit
)

type discordConfig struct {
	WebhookURL string
	MessageID  string
	StateFile  string
	StatusURL  string
	Heartbeat  time.Duration
}

func loadDiscordConfig() discordConfig {
	stateFile := strings.TrimSpace(os.Getenv("DISCORD_STATE_FILE"))
	if stateFile == "" {
		if dir := strings.TrimSpace(os.Getenv("STATE_DIRECTORY")); dir != "" {
			stateFile = filepath.Join(dir, "discord-message-id")
		}
	}
	heartbeat := defaultDiscordHeartbeat
	if raw := strings.TrimSpace(os.Getenv("DISCORD_HEARTBEAT")); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil && d >= 0 {
			heartbeat = d
		} else {
			log.Printf("status: discord: ignoring invalid DISCORD_HEARTBEAT %q", raw)
		}
	}
	return discordConfig{
		WebhookURL: strings.TrimSpace(os.Getenv("DISCORD_WEBHOOK_URL")),
		MessageID:  strings.TrimSpace(os.Getenv("DISCORD_MESSAGE_ID")),
		StateFile:  stateFile,
		StatusURL:  getenv("DISCORD_STATUS_URL", defaultStatusURL),
		Heartbeat:  heartbeat,
	}
}

type discordPayload struct {
	Embeds []discordEmbed `json:"embeds"`
}

type discordEmbed struct {
	Title       string         `json:"title"`
	Description string         `json:"description,omitempty"`
	URL         string         `json:"url,omitempty"`
	Color       int            `json:"color"`
	Fields      []discordField `json:"fields,omitempty"`
	Footer      *discordFooter `json:"footer,omitempty"`
	Timestamp   string         `json:"timestamp,omitempty"`
}

type discordField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

type discordFooter struct {
	Text string `json:"text"`
}

func stateDot(state string) string {
	switch state {
	case "ok":
		return "🟢"
	case "some", "partial":
		return "🟡"
	default:
		return "🔴"
	}
}

func stateColor(state string) int {
	switch state {
	case "ok":
		return colorOK
	case "some", "partial":
		return colorWarn
	default:
		return colorBad
	}
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return string(r[:max])
	}
	return string(r[:max-1]) + "…"
}

// formatIssuesBlock renders failing checks grouped by network for the embed description,
// capped so even a widespread outage stays comfortably within Discord's character limits.
func formatIssuesBlock(issues []Issue) string {
	if len(issues) == 0 {
		return ""
	}
	var order []string
	by := map[string][]string{}
	for _, is := range issues {
		if _, ok := by[is.Network]; !ok {
			order = append(order, is.Network)
		}
		by[is.Network] = append(by[is.Network], is.Name)
	}
	var b strings.Builder
	b.WriteString("**Active issues**")
	const perNetLimit = 6
	const maxBlockLen = 1500
	for idx, net := range order {
		names := by[net]
		extra := 0
		if len(names) > perNetLimit {
			extra = len(names) - perNetLimit
			names = names[:perNetLimit]
		}
		line := "\n• **" + net + ":** " + strings.Join(names, ", ")
		if extra > 0 {
			line += fmt.Sprintf(" (+%d more)", extra)
		}
		if b.Len()+len(line) > maxBlockLen {
			remaining := len(order) - idx
			b.WriteString(fmt.Sprintf("\n• *…and %d more affected %s*", remaining, plural(remaining, "network")))
			break
		}
		b.WriteString(line)
	}
	return b.String()
}

// buildDiscordPayload converts the status page view into a single Discord embed
// and a deterministic state signature (ignoring timestamps) used to avoid unnecessary edits.
func buildDiscordPayload(view *pageView, statusURL string, now time.Time) (discordPayload, string) {
	var descParts []string
	if view.Sub != "" {
		descParts = append(descParts, view.Sub)
	}
	if block := formatIssuesBlock(view.Issues); block != "" {
		descParts = append(descParts, block)
	}
	// Put the signature together before appending the live relative timestamp.
	var sig strings.Builder
	sig.WriteString(view.State)
	sig.WriteByte('|')
	sig.WriteString(view.Headline)
	sig.WriteByte('|')
	sig.WriteString(strings.Join(descParts, "\n"))

	descParts = append(descParts, fmt.Sprintf("Updated <t:%d:R>", now.Unix()))
	desc := truncateRunes(strings.Join(descParts, "\n\n"), maxDescLen)

	fields := make([]discordField, 0, len(view.Networks))
	for i, n := range view.Networks {
		if i >= maxFields {
			break
		}
		f := discordField{
			Name:   truncateRunes(stateDot(n.State)+" "+n.Title, 256),
			Value:  truncateRunes(fmt.Sprintf("**%s**\n%s", n.Label, n.Sum), 1024),
			Inline: true,
		}
		fields = append(fields, f)
		sig.WriteByte('|')
		sig.WriteString(n.ID)
		sig.WriteByte(':')
		sig.WriteString(n.State)
		sig.WriteByte(':')
		sig.WriteString(n.Sum)
	}

	footerText := "OpenPak Status"
	if u, err := url.Parse(statusURL); err == nil && u.Host != "" {
		footerText += " · " + u.Host
	}

	embed := discordEmbed{
		Title:       truncateRunes(stateDot(view.State)+" "+view.Headline, 256),
		Description: desc,
		URL:         statusURL,
		Color:       stateColor(view.State),
		Fields:      fields,
		Footer:      &discordFooter{Text: footerText},
		Timestamp:   now.UTC().Format(time.RFC3339),
	}
	return discordPayload{Embeds: []discordEmbed{embed}}, sig.String()
}

type discordSyncer struct {
	cfg        discordConfig
	baseURL    *url.URL
	client     *http.Client
	now        func() time.Time
	msgID      string
	lastSig    string
	lastSent   time.Time
	retryAfter time.Time
}

func newDiscordSyncer(cfg discordConfig, client *http.Client) (*discordSyncer, error) {
	u, err := url.Parse(cfg.WebhookURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, errors.New("invalid DISCORD_WEBHOOK_URL")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	s := &discordSyncer{
		cfg:     cfg,
		baseURL: u,
		client:  client,
		now:     time.Now,
		msgID:   cfg.MessageID,
	}
	if s.msgID == "" && cfg.StateFile != "" {
		if b, err := os.ReadFile(cfg.StateFile); err == nil {
			s.msgID = strings.TrimSpace(string(b))
		} else if !errors.Is(err, os.ErrNotExist) {
			log.Printf("status: discord: read state file %s: %v", cfg.StateFile, err)
		}
	}
	return s, nil
}

func (s *discordSyncer) createURL() string {
	u := *s.baseURL
	q := u.Query()
	q.Set("wait", "true")
	u.RawQuery = q.Encode()
	return u.String()
}

func (s *discordSyncer) editURL(msgID string) string {
	u := *s.baseURL
	u.Path = u.Path + "/messages/" + url.PathEscape(msgID)
	return u.String()
}

// redact removes the webhook URL and token from error strings before they reach logs.
func (s *discordSyncer) redact(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if s.cfg.WebhookURL != "" {
		msg = strings.ReplaceAll(msg, s.cfg.WebhookURL, "<discord-webhook>")
	}
	if s.baseURL != nil && s.baseURL.Path != "" {
		msg = strings.ReplaceAll(msg, s.baseURL.Path, "/api/webhooks/<redacted>")
	}
	return msg
}

func (s *discordSyncer) saveMessageID(id string) {
	if s.cfg.StateFile == "" {
		return
	}
	dir := filepath.Dir(s.cfg.StateFile)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		log.Printf("status: discord: mkdir %s: %v", dir, err)
		return
	}
	tmp := s.cfg.StateFile + ".tmp"
	if err := os.WriteFile(tmp, []byte(id+"\n"), 0o600); err != nil {
		log.Printf("status: discord: write state file: %v", err)
		return
	}
	if err := os.Rename(tmp, s.cfg.StateFile); err != nil {
		log.Printf("status: discord: rename state file: %v", err)
	}
}

func parseRetryAfter(resp *http.Response, body []byte) time.Duration {
	if h := strings.TrimSpace(resp.Header.Get("Retry-After")); h != "" {
		if secs, err := strconv.ParseFloat(h, 64); err == nil && secs > 0 {
			return time.Duration(secs*float64(time.Second)) + 500*time.Millisecond
		}
	}
	var rl struct {
		RetryAfter float64 `json:"retry_after"`
	}
	if json.Unmarshal(body, &rl) == nil && rl.RetryAfter > 0 {
		return time.Duration(rl.RetryAfter*float64(time.Second)) + 500*time.Millisecond
	}
	return 30 * time.Second
}

// sync updates Discord when the status signature changes or when the heartbeat interval elapses.
func (s *discordSyncer) sync(ctx context.Context, view *pageView) error {
	now := s.now()
	if now.Before(s.retryAfter) {
		return nil
	}
	payload, sig := buildDiscordPayload(view, s.cfg.StatusURL, now)
	if s.msgID != "" && sig == s.lastSig {
		if s.cfg.Heartbeat <= 0 || now.Sub(s.lastSent) < s.cfg.Heartbeat {
			return nil
		}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	if s.msgID != "" {
		deleted, err := s.patch(ctx, s.msgID, body)
		if err == nil {
			s.lastSig, s.lastSent = sig, now
			return nil
		}
		if !deleted {
			return err
		}
		log.Printf("status: discord: message %s no longer exists; creating a new dashboard message", s.msgID)
		s.msgID = ""
	}

	id, err := s.create(ctx, body)
	if err != nil {
		return err
	}
	s.msgID = id
	s.lastSig, s.lastSent = sig, now
	s.saveMessageID(id)
	if s.cfg.MessageID != "" && s.cfg.MessageID != id {
		log.Printf("status: discord: created replacement message %s (update DISCORD_MESSAGE_ID if pinned in env)", id)
	} else {
		log.Printf("status: discord: created dashboard message %s", id)
	}
	return nil
}

func (s *discordSyncer) patch(ctx context.Context, msgID string, payload []byte) (notFound bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, s.editURL(msgID), bytes.NewReader(payload))
	if err != nil {
		return false, errors.New(s.redact(err))
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return false, errors.New(s.redact(err))
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return false, nil
	}
	if resp.StatusCode == http.StatusNotFound {
		return true, fmt.Errorf("discord patch: %s", resp.Status)
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		wait := parseRetryAfter(resp, respBody)
		s.retryAfter = s.now().Add(wait)
		return false, fmt.Errorf("discord rate limited; backing off %s", wait.Round(time.Second))
	}
	return false, fmt.Errorf("discord patch: %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
}

func (s *discordSyncer) create(ctx context.Context, payload []byte) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.createURL(), bytes.NewReader(payload))
	if err != nil {
		return "", errors.New(s.redact(err))
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return "", errors.New(s.redact(err))
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode == http.StatusTooManyRequests {
		wait := parseRetryAfter(resp, respBody)
		s.retryAfter = s.now().Add(wait)
		return "", fmt.Errorf("discord rate limited; backing off %s", wait.Round(time.Second))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if len(respBody) > 512 {
			respBody = respBody[:512]
		}
		return "", fmt.Errorf("discord post: %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &out); err != nil || out.ID == "" {
		return "", errors.New("discord post: response missing message id")
	}
	return out.ID, nil
}

// run keeps the Discord dashboard message synchronized with the cached status view.
func (s *discordSyncer) run(ctx context.Context, c *cache, gatusClient *http.Client, gatus string) {
	tick := func() {
		view, err := c.get(gatusClient, gatus)
		if err != nil {
			view = unavailableView()
		}
		if err := s.sync(ctx, view); err != nil {
			log.Printf("status: discord: %v", err)
		}
	}
	tick()
	t := time.NewTicker(refreshEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			tick()
		}
	}
}
