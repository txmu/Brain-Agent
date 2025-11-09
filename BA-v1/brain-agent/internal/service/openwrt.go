package service

import (
	"brain-agent/internal/config"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

const ubusSessionID = "00000000000000000000000000000000"

// OpenWrtStatus holds general status info from the device.
type OpenWrtStatus struct {
	WANIP   string    `json:"wan_ip"`
	Uptime  int       `json:"uptime"`
	LoadAvg []float64 `json:"load_avg"`
}

// DHCPLease holds information about a single DHCP client.
type DHCPLease struct {
	Hostname   string `json:"hostname"`
	IPAddress  string `json:"ip_address"`
	MACAddress string `json:"mac_address"`
}

// OpenWrtService provides methods for interacting with the OpenWrt ubus API.
type OpenWrtService struct {
	apiURL     string
	username   string
	password   string
	sessionID  string
	httpClient *http.Client
	logger     *slog.Logger
}

// ubusRequest represents the JSON-RPC request structure.
type ubusRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      int           `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

// ubusResponse represents the JSON-RPC response structure.
type ubusResponse struct {
	Result []json.RawMessage `json:"result"`
}

// NewOpenWrtService creates a new service and authenticates with the ubus API.
func NewOpenWrtService(cfg *config.OpenWrtConfig, logger *slog.Logger) (*OpenWrtService, error) {
	svc := &OpenWrtService{
		apiURL:   cfg.APIURL,
		username: cfg.Username,
		password: cfg.Password,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}

	if err := svc.login(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to login to OpenWrt ubus API: %w", err)
	}

	logger.Info("successfully connected to OpenWrt ubus API")
	return svc, nil
}

// login authenticates and gets a session ID.
func (s *OpenWrtService) login(ctx context.Context) error {
	params := []interface{}{s.username, s.password}
	var result []struct {
		UbusRpcSession string `json:"ubus_rpc_session"`
	}
	err := s.call(ctx, ubusSessionID, "session", "login", params, &result)
	if err != nil {
		return err
	}
	if len(result) == 0 || result[0].UbusRpcSession == "" {
		return fmt.Errorf("authentication failed, received empty session ID")
	}
	s.sessionID = result[0].UbusRpcSession
	return nil
}

// call is a generic helper to make a ubus RPC call.
func (s *OpenWrtService) call(ctx context.Context, session, object, method string, params []interface{}, result interface{}) error {
	reqBody := ubusRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "call",
		Params:  []interface{}{session, object, method, params},
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal ubus request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.apiURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create ubus http request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("ubus http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ubus API returned non-200 status code: %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read ubus response body: %w", err)
	}

	var ubusResp ubusResponse
	if err := json.Unmarshal(bodyBytes, &ubusResp); err != nil {
		return fmt.Errorf("failed to unmarshal ubus response: %w", err)
	}

	if len(ubusResp.Result) < 2 {
		return fmt.Errorf("invalid ubus response format: 'result' array is too short")
	}

	return json.Unmarshal(ubusResp.Result[1], result)
}

// GetStatus retrieves WAN IP, uptime, and load average.
func (s *OpenWrtService) GetStatus(ctx context.Context) (*OpenWrtStatus, error) {
	var systemInfo struct {
		Uptime int   `json:"uptime"`
		Load   []int `json:"load"`
	}
	if err := s.call(ctx, s.sessionID, "system", "info", nil, &systemInfo); err != nil {
		return nil, err
	}

	var wanStatus struct {
		IPV4Address []struct {
			Address string `json:"address"`
		} `json:"ipv4-address"`
	}
	if err := s.call(ctx, s.sessionID, "network.interface.wan", "status", nil, &wanStatus); err != nil {
		s.logger.Warn("could not get wan status, IP will be empty", "error", err)
	}

	wanIP := "N/A"
	if len(wanStatus.IPV4Address) > 0 {
		wanIP = wanStatus.IPV4Address[0].Address
	}

	loadAvg := make([]float64, 3)
	for i, l := range systemInfo.Load {
		if i < 3 {
			loadAvg[i] = float64(l) / 65536.0
		}
	}

	return &OpenWrtStatus{
		WANIP:   wanIP,
		Uptime:  systemInfo.Uptime,
		LoadAvg: loadAvg,
	}, nil
}

// GetDHCPLeases retrieves all active DHCP leases.
func (s *OpenWrtService) GetDHCPLeases(ctx context.Context) ([]DHCPLease, error) {
	// [FIXED] Corrected receiver type from OpenWTService to OpenWrtService
	var result struct {
		Device map[string]struct {
			Leases []struct {
				Hostname string `json:"hostname"`
				IPAddr   string `json:"ipaddr"`
				MACAddr  string `json:"macaddr"`
			} `json:"leases"`
		} `json:"device"`
	}

	if err := s.call(ctx, s.sessionID, "network.rrd", "get_leases", nil, &result); err != nil {
		s.logger.Warn("get_leases from network.rrd failed, trying fallback to dnsmasq.get_leases", "error", err)
		if err := s.call(ctx, s.sessionID, "dnsmasq", "get_leases", nil, &result); err != nil {
			return nil, fmt.Errorf("failed to get DHCP leases from both network.rrd and dnsmasq: %w", err)
		}
	}

	var leases []DHCPLease
	for _, dev := range result.Device {
		for _, lease := range dev.Leases {
			leases = append(leases, DHCPLease{
				Hostname:   lease.Hostname,
				IPAddress:  lease.IPAddr,
				MACAddress: lease.MACAddr,
			})
		}
	}
	return leases, nil
}

// RebootDevice issues a reboot command.
func (s *OpenWrtService) RebootDevice(ctx context.Context) error {
	var resultCode struct {
		Code int `json:"code"`
	}
	return s.call(ctx, s.sessionID, "system", "reboot", nil, &resultCode)
}
