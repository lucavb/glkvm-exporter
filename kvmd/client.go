package kvmd

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"github.com/lucavb/glkvm-exporter/config"
)

// ErrTwoStepLogin is returned when the device requires on-device 2FA approval.
var ErrTwoStepLogin = fmt.Errorf("kvmd: two-step login required; cannot automate")

// Client talks to the KVMD HTTP API.
type Client struct {
	base    string
	user    string
	pass    string
	auth    config.AuthMode
	http    *http.Client

	mu      sync.Mutex
	token   string
}

// NewClient builds a KVMD client from exporter configuration.
func NewClient(cfg *config.Config) *Client {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: cfg.KVMInsecureSkipVerify, //nolint:gosec // user-controlled for self-signed / Tailscale
		},
	}
	return &Client{
		base: cfg.KVMURL,
		user: cfg.KVMUser,
		pass: cfg.KVMPassword,
		auth: cfg.Auth,
		http: &http.Client{Transport: transport},
	}
}

// Collect fetches all exporter endpoints under ctx.
func (c *Client) Collect(ctx context.Context) (*Snapshot, error) {
	if err := c.ensureAuth(ctx); err != nil {
		return nil, err
	}

	var snap Snapshot
	if err := c.getJSON(ctx, "/api/upgrade/version", &snap.Version); err != nil {
		return nil, fmt.Errorf("upgrade/version: %w", err)
	}
	if err := c.getJSON(ctx, "/api/info", &snap.Info); err != nil {
		return nil, fmt.Errorf("info: %w", err)
	}
	if err := c.getJSON(ctx, "/api/streamer", &snap.Streamer); err != nil {
		return nil, fmt.Errorf("streamer: %w", err)
	}
	if err := c.getJSON(ctx, "/api/hid", &snap.HID); err != nil {
		return nil, fmt.Errorf("hid: %w", err)
	}
	if err := c.getJSON(ctx, "/api/atx", &snap.ATX); err != nil {
		return nil, fmt.Errorf("atx: %w", err)
	}
	if err := c.getJSON(ctx, "/api/msd", &snap.MSD); err != nil {
		return nil, fmt.Errorf("msd: %w", err)
	}
	if err := c.getJSON(ctx, "/api/gpio", &snap.GPIO); err != nil {
		return nil, fmt.Errorf("gpio: %w", err)
	}
	return &snap, nil
}

func (c *Client) ensureAuth(ctx context.Context) error {
	if c.auth == config.AuthBasic {
		return nil
	}
	c.mu.Lock()
	token := c.token
	c.mu.Unlock()
	if token != "" {
		return nil
	}
	return c.login(ctx)
}

func (c *Client) login(ctx context.Context) error {
	form := url.Values{}
	form.Set("user", c.user)
	form.Set("passwd", c.pass)
	form.Set("expire", "0")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/auth/login", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("login rate limited: %s", trimBody(body))
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("login HTTP %d: %s", resp.StatusCode, trimBody(body))
	}

	var env Envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return err
	}
	if !env.OK {
		return fmt.Errorf("login not ok: %s", env.ErrorMsg)
	}

	var lr LoginResult
	if err := json.Unmarshal(env.Result, &lr); err != nil {
		return err
	}
	if lr.TwoStepRequired {
		return ErrTwoStepLogin
	}
	if lr.Token == "" {
		return fmt.Errorf("login returned empty token")
	}

	c.mu.Lock()
	c.token = lr.Token
	c.mu.Unlock()
	return nil
}

func (c *Client) getJSON(ctx context.Context, path string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return err
	}
	c.authorize(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode == http.StatusUnauthorized && c.auth == config.AuthToken {
		c.mu.Lock()
		c.token = ""
		c.mu.Unlock()
		if err := c.login(ctx); err != nil {
			return err
		}
		return c.getJSON(ctx, path, dest)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, trimBody(body))
	}

	var env Envelope
	if err := json.Unmarshal(body, &env); err != nil {
		return err
	}
	if !env.OK {
		if env.ErrorMsg != "" {
			return fmt.Errorf("%s", env.ErrorMsg)
		}
		return fmt.Errorf("response not ok")
	}
	if err := json.Unmarshal(env.Result, dest); err != nil {
		return err
	}
	return nil
}

func (c *Client) authorize(req *http.Request) {
	switch c.auth {
	case config.AuthBasic:
		req.SetBasicAuth(c.user, c.pass)
	default:
		c.mu.Lock()
		token := c.token
		c.mu.Unlock()
		if token != "" {
			req.Header.Set("Token", token)
		}
	}
}

func trimBody(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 200 {
		return s[:200] + "..."
	}
	return s
}