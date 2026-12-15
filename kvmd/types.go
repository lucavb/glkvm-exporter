package kvmd

import "encoding/json"

// Envelope is the standard KVMD JSON API wrapper.
type Envelope struct {
	OK       bool            `json:"ok"`
	Result   json.RawMessage `json:"result"`
	Error    string          `json:"error"`
	ErrorMsg string          `json:"error_msg"`
}

// LoginResult is returned from POST /api/auth/login.
type LoginResult struct {
	Token           string `json:"token"`
	TwoStepRequired bool   `json:"two_step_required"`
	TwoStepToken    string `json:"two_step_token"`
}

// VersionResult from GET /api/upgrade/version.
type VersionResult struct {
	Model   string `json:"model"`
	Version string `json:"version"`
}

// InfoResult from GET /api/info (partial).
type InfoResult struct {
	Health map[string]any `json:"health"`
	System map[string]any `json:"system"`
}

// StreamerAPIResult from GET /api/streamer.
type StreamerAPIResult struct {
	Streamer map[string]any `json:"streamer"`
}

// Snapshot bundles all subsystem JSON for one collect.
type Snapshot struct {
	Version  VersionResult
	Info     InfoResult
	Streamer StreamerAPIResult
	HID      map[string]any
	ATX      map[string]any
	MSD      map[string]any
	GPIO     map[string]any
}