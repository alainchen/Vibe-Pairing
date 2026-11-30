package runtime

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/alainchen/vibe-pairing/internal/probe"
	"github.com/alainchen/vibe-pairing/internal/security"
)

// API provides a JSON-RPC interface over stdin/stdout for headless mode (`vibe api`).
// This enables integration with external tools and future MCP (Model Context Protocol) support.
// For the GUI, use Wails v3 bindings in gui/vibe-pairing-gui/app.go instead.
type APIRequest struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type API struct {
	tunnel *Tunnel
}

func NewAPI() *API {
	return &API{tunnel: NewTunnel()}
}

func (a *API) Handle(req *APIRequest) *APIResponse {
	switch req.Method {
	case "status":
		return &APIResponse{Success: true, Data: a.tunnel.Status()}
	case "check":
		return &APIResponse{Success: true, Data: security.RunFullAudit()}
	case "health":
		return a.handleHealth(req.Params)
	case "connect":
		return a.handleConnect(req.Params)
	case "disconnect":
		return a.handleDisconnect()
	case "launch":
		return a.handleLaunch(req.Params)
	case "binary_status":
		return &APIResponse{Success: true, Data: EnsureSingBox()}
	default:
		return &APIResponse{Error: fmt.Sprintf("unknown method: %s", req.Method)}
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
	return &APIResponse{Success: result.Status != probe.StatusOffline, Data: result}
}

func (a *API) handleConnect(params json.RawMessage) *APIResponse {
	var p struct {
		ConfigPath string `json:"config_path"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return &APIResponse{Error: fmt.Sprintf("invalid params: %v", err)}
	}
	data, err := os.ReadFile(p.ConfigPath)
	if err != nil {
		return &APIResponse{Error: fmt.Sprintf("read config: %v", err)}
	}
	var userCfg map[string]interface{}
	if err := yamlUnmarshal(data, &userCfg); err != nil {
		return &APIResponse{Error: fmt.Sprintf("parse config: %v", err)}
	}
	return &APIResponse{Success: true, Data: a.tunnel.Status()}
}

func (a *API) handleDisconnect() *APIResponse {
	if err := a.tunnel.Stop(); err != nil {
		return &APIResponse{Error: err.Error()}
	}
	return &APIResponse{Success: true, Data: a.tunnel.Status()}
}

func (a *API) handleLaunch(params json.RawMessage) *APIResponse {
	var opts LaunchOptions
	if err := json.Unmarshal(params, &opts); err != nil {
		return &APIResponse{Error: fmt.Sprintf("invalid params: %v", err)}
	}
	result := LaunchPipeline(&opts, a.tunnel, nil)
	return &APIResponse{Success: result.Success, Data: result}
}

// RunAPIServer starts a JSON-RPC server over stdin/stdout for Tauri GUI.
func RunAPIServer() {
	api := NewAPI()
	decoder := json.NewDecoder(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)
	for {
		var req APIRequest
		if err := decoder.Decode(&req); err != nil {
			break
		}
		resp := api.Handle(&req)
		encoder.Encode(resp)
	}
}
