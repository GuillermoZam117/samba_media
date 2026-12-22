package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// EnrollRequest is the device enrollment payload (POST /v1/device/enroll).
type EnrollRequest struct {
	EnrollmentCode  string         `json:"enrollmentCode"`
	Hostname        string         `json:"hostname"`
	OS              string         `json:"os"`
	Arch            string         `json:"arch"`
	AgentVersion    string         `json:"agentVersion"`
	ProtocolVersion string         `json:"protocolVersion,omitempty"`
	PlayerVersion   string         `json:"playerVersion,omitempty"`
	Capabilities    map[string]any `json:"capabilities,omitempty"`
}

// EnrollResponse is returned once on successful enrollment.
type EnrollResponse struct {
	DeviceID        string `json:"deviceId"`
	TenantID        string `json:"tenantId,omitempty"`
	Token           string `json:"token"`
	DesiredRevision int64  `json:"desiredRevision"`
}

// HeartbeatRequest is sent periodically to POST /v1/device/heartbeat.
type HeartbeatRequest struct {
	AgentVersion    string         `json:"agentVersion"`
	ProtocolVersion string         `json:"protocolVersion,omitempty"`
	BootID          string         `json:"bootId"`
	UptimeSeconds   int            `json:"uptimeSeconds,omitempty"`
	AppliedRevision *int64         `json:"appliedRevision,omitempty"`
	PlayerVersion   string         `json:"playerVersion,omitempty"`
	Capabilities    map[string]any `json:"capabilities,omitempty"`
}

// PendingCommand is a signed command delivered in the heartbeat response.
type PendingCommand struct {
	CommandID string         `json:"commandId"`
	DeviceID  string         `json:"deviceId"`
	TenantID  string         `json:"tenantId"`
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	ExpiresAt time.Time      `json:"expiresAt"`
	IssuedAt  time.Time      `json:"issuedAt"`
	Nonce     string         `json:"nonce"`
	Signature string         `json:"signature"`
	KeyID     string         `json:"keyId"`
}

// HeartbeatResponse is the server acknowledgement.
type HeartbeatResponse struct {
	Acknowledged    bool             `json:"acknowledged"`
	DesiredRevision int64            `json:"desiredRevision"`
	DesiredStateURL string           `json:"desiredStateUrl,omitempty"`
	PendingCommands []PendingCommand `json:"pendingCommands,omitempty"`
}

// CommandResult is the outcome reported for an executed or rejected command.
type CommandResult struct {
	Status     string     `json:"status"`
	ExitCode   *int       `json:"exitCode,omitempty"`
	OutputText string     `json:"outputText,omitempty"`
	ErrorText  string     `json:"errorText,omitempty"`
	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
}

// APIError is a structured non-2xx response. It never includes the request token.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("api error: status=%d code=%s", e.StatusCode, e.Code)
	}
	return fmt.Sprintf("api error: status=%d", e.StatusCode)
}

// Client is a small outbound HTTPS/HTTP JSON client for the central API.
type Client struct {
	baseURL   string
	http      *http.Client
	userAgent string
}

// NewClient builds a client from the agent configuration.
func NewClient(cfg Config) *Client {
	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = DefaultRequestTimeout
	}
	return &Client{
		baseURL:   strings.TrimRight(cfg.APIURL, "/"),
		http:      &http.Client{Timeout: timeout},
		userAgent: "samba-agent/" + cfg.Version,
	}
}

// Enroll exchanges a one-time enrollment code for a device token.
func (c *Client) Enroll(ctx context.Context, req EnrollRequest) (*EnrollResponse, error) {
	var out EnrollResponse
	if err := c.doJSON(ctx, http.MethodPost, "/v1/device/enroll", "", req, &out); err != nil {
		return nil, err
	}
	if out.DeviceID == "" || out.Token == "" {
		return nil, errors.New("enroll response is missing deviceId or token")
	}
	return &out, nil
}

// Heartbeat reports liveness and version/capability metadata.
func (c *Client) Heartbeat(ctx context.Context, token string, req HeartbeatRequest) (*HeartbeatResponse, error) {
	if token == "" {
		return nil, errors.New("device token is required")
	}
	var out HeartbeatResponse
	if err := c.doJSON(ctx, http.MethodPost, "/v1/device/heartbeat", token, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AckCommand acknowledges a dispatched command before execution.
func (c *Client) AckCommand(ctx context.Context, token, commandID string) error {
	if token == "" || commandID == "" {
		return errors.New("device token and command id are required")
	}
	path := "/v1/commands/" + url.PathEscape(commandID) + "/ack"
	return c.doJSON(ctx, http.MethodPost, path, token, struct{}{}, nil)
}

// ReportCommandResult sends the final terminal status for a command.
func (c *Client) ReportCommandResult(ctx context.Context, token, commandID string, result CommandResult) error {
	if token == "" || commandID == "" {
		return errors.New("device token and command id are required")
	}
	path := "/v1/commands/" + url.PathEscape(commandID) + "/result"
	return c.doJSON(ctx, http.MethodPost, path, token, result, nil)
}

func (c *Client) doJSON(ctx context.Context, method, path, token string, in, out any) error {
	payload, err := json.Marshal(in)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", c.userAgent)
	if token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return fmt.Errorf("request %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{StatusCode: resp.StatusCode}
		var env struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(body, &env) == nil {
			apiErr.Code = env.Error.Code
		}
		return apiErr
	}
	if out != nil && len(body) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}
