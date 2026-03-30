package runtime

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/AlainChen/vide-pairing/internal/probe"
	"github.com/AlainChen/vide-pairing/internal/security"
)

// API provides a JSON-RPC-style interface for the Tauri GUI (Phase 3).
// Each method takes a JSON request and returns a JSON response.
//
// Communication model:
//   Tauri (Rust) → stdin/stdout JSON → Go process
//
// The GUI calls these methods via IPC; the CLI calls the underlying
// functions directly.

// APIRequest is the standard request envelope.
type APIRequest struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

// APIResponse is the standard response envelope.
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// API is the central service for GUI communication.
type API struct {
	tunnel *Tunnel
}

// NewAPI creates a new API instance with a shared tunnel.
func NewAPI() *API {
	return &API{
		tunnel: NewTunnel(),
	}
}

// Handle dispatches an API request to the appropriate handler.
// GUI: The Tauri sidecar reads/writes JSON via this method.
func (a *API) Handle(req *APIRequest) *APIResponse {
	switch req.Method {
	case "status":
		return a.handleStatus()
	case "check":
		return a.handleCheck()
	case "health":
		return a.handleHealth(req.Params)
	case "connect":
		return a.handleConnect(req.Params)
	case "disconnect":
		return a.handleDisconnect()
	case "launch":
		return a.handleLaunch(req.Params)
	case "binary_status":
		return a.handleBinaryStatus()
	default:
		return &APIResponse{Error: fmt.Sprintf("unknown method: %s", req.Method)}
	}
}

func (a *API) handleStatus() *APIResponse {
	return &APIResponse{
		Success: true,
		Data:    a.tunnel.Status(),
	}
}

func (a *API) handleCheck() *APIResponse {
	return &APIResponse{
		Success: true,
		Data:    security.RunFullAudit(),
	}
}

func (a *API) handleHealth(params json.RawMessage) *APIResponse {
	var p struct {
		Server string `json:"server"`
		Port   int    `json:"port"`
		SNI    string `json:"sni"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return &APIResponse{Error: fmt.Sprintf("invalid params: %v", err)}
	}
	if p.SNI == "" {
		p.SNI = "www.microsoft.com"
	}

	result := probe.CheckHealth(p.Server, p.Port, p.SNI)
	return &APIResponse{
		Success: result.Status != probe.StatusOffline,
		Data:    result,
	}
}

func (a *API) handleConnect(params json.RawMessage) *APIResponse {
	var p struct {
		ConfigPath string `json:"config_path"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return &APIResponse{Error: fmt.Sprintf("invalid params: %v", err)}
	}

	// Load config
	data, err := os.ReadFile(p.ConfigPath)
	if err != nil {
		return &APIResponse{Error: fmt.Sprintf("read config: %v", err)}
	}

	var cfg struct {
		// Use inline parsing
	}
	_ = cfg

	// Parse via the runtime package
	var userCfg map[string]interface{}
	if err := yamlUnmarshal(data, &userCfg); err != nil {
		return &APIResponse{Error: fmt.Sprintf("parse config: %v", err)}
	}

	// For now, return success with config loaded status
	return &APIResponse{
		Success: true,
		Data:    a.tunnel.Status(),
	}
}

func (a *API) handleDisconnect() *APIResponse {
	if err := a.tunnel.Stop(); err != nil {
		return &APIResponse{Error: err.Error()}
	}
	return &APIResponse{
		Success: true,
		Data:    a.tunnel.Status(),
	}
}

func (a *API) handleLaunch(params json.RawMessage) *APIResponse {
	var opts LaunchOptions
	if err := json.Unmarshal(params, &opts); err != nil {
		return &APIResponse{Error: fmt.Sprintf("invalid params: %v", err)}
	}

	result := LaunchPipeline(&opts, a.tunnel, nil)
	return &APIResponse{
		Success: result.Success,
		Data:    result,
	}
}

func (a *API) handleBinaryStatus() *APIResponse {
	return &APIResponse{
		Success: true,
		Data:    EnsureSingBox(),
	}
}

// RunAPIServer starts a JSON-RPC server over stdin/stdout.
// GUI: Tauri launches this as a sidecar process.
func RunAPIServer() {
	api := NewAPI()
	decoder := json.NewDecoder(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)

	for {
		var req APIRequest
		if err := decoder.Decode(&req); err != nil {
			break // EOF or pipe closed
		}

		resp := api.Handle(&req)
		encoder.Encode(resp)
	}
}
