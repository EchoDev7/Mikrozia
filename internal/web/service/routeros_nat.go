package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"

	"github.com/echodev7/mikrozia/v3/internal/config"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/logger"
	"github.com/echodev7/mikrozia/v3/internal/routeros"
	"github.com/echodev7/mikrozia/v3/internal/web/entity"
)

// RouterOSNATService manages opt-in Mikrozia-owned /ip/firewall/nat rules on
// the hosting RouterOS router for local container inbounds.
type RouterOSNATService struct {
	settingService SettingService
	client         routeros.Client
}

// DetectContainerIPv4 returns the first non-loopback private IPv4 address of the container.
func DetectContainerIPv4() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil {
				continue
			}
			if addr, ok := netip.AddrFromSlice(ip.To4()); ok && addr.IsPrivate() && !addr.IsLoopback() && !addr.IsLinkLocalUnicast() {
				return addr.String()
			}
		}
	}
	return ""
}

// ProtocolsForInbound determines which RouterOS NAT protocol(s) ("tcp", "udp") an inbound requires.
func ProtocolsForInbound(inbound *model.Inbound) []string {
	if inbound == nil || inbound.Port <= 0 {
		return nil
	}
	// Remote-node inbounds do not listen on this RouterOS container.
	if inbound.NodeID != nil && *inbound.NodeID > 0 {
		return nil
	}
	// Loopback-only listen addresses are intentionally local and not externally exposed.
	listen := strings.TrimSpace(inbound.Listen)
	if listen == "127.0.0.1" || listen == "::1" || strings.EqualFold(listen, "localhost") {
		return nil
	}

	proto := strings.ToLower(strings.TrimSpace(string(inbound.Protocol)))
	switch proto {
	case "amneziawg", "wireguard", "hysteria", "hysteria2", "tuic", "masque":
		return []string{"udp"}
	case "shadowsocks", "dokodemo-door":
		return parseNetworkList(inbound.Settings)
	case "socks", "http":
		return []string{"tcp"}
	}

	// For VLESS / VMess / Trojan / MTProto etc., inspect streamSettings.network.
	var stream struct {
		Network string `json:"network"`
	}
	if strings.TrimSpace(inbound.StreamSettings) != "" {
		_ = json.Unmarshal([]byte(inbound.StreamSettings), &stream)
	}
	switch strings.ToLower(strings.TrimSpace(stream.Network)) {
	case "kcp", "quic", "hysteria":
		return []string{"udp"}
	default:
		return []string{"tcp"}
	}
}

func parseNetworkList(rawSettings string) []string {
	var cfg struct {
		Network string `json:"network"`
	}
	if strings.TrimSpace(rawSettings) != "" {
		_ = json.Unmarshal([]byte(rawSettings), &cfg)
	}
	netStr := strings.ToLower(strings.TrimSpace(cfg.Network))
	if netStr == "" {
		return []string{"tcp"}
	}
	hasTCP := strings.Contains(netStr, "tcp")
	hasUDP := strings.Contains(netStr, "udp")
	var out []string
	if hasTCP {
		out = append(out, "tcp")
	}
	if hasUDP {
		out = append(out, "udp")
	}
	if len(out) == 0 {
		return []string{"tcp"}
	}
	return out
}

func (s *RouterOSNATService) loadEffectiveConfig(override *routeros.NATConnConfig) (*entity.AllSetting, routeros.NATConnConfig, string, error) {
	allSetting, err := s.settingService.GetAllSetting()
	if err != nil {
		return nil, routeros.NATConnConfig{}, "", err
	}
	cfg := routeros.NATConnConfig{
		Host:     strings.TrimSpace(allSetting.RouterosNatHost),
		Port:     allSetting.RouterosNatPort,
		Username: strings.TrimSpace(allSetting.RouterosNatUsername),
		Password: allSetting.RouterosNatPassword,
	}
	if override != nil {
		if strings.TrimSpace(override.Host) != "" {
			cfg.Host = strings.TrimSpace(override.Host)
		}
		if override.Port > 0 {
			cfg.Port = override.Port
		}
		if strings.TrimSpace(override.Username) != "" {
			cfg.Username = strings.TrimSpace(override.Username)
		}
		if override.Password != "" {
			cfg.Password = override.Password
		}
	}
	if cfg.Port <= 0 {
		cfg.Port = routeros.DefaultAPIPort
	}
	targetIP := strings.TrimSpace(allSetting.RouterosNatTargetIP)
	if targetIP == "" {
		targetIP = DetectContainerIPv4()
	}
	return allSetting, cfg, targetIP, nil
}

// TestConnection tests connectivity and read access to /ip/firewall/nat on RouterOS.
// It validates missing fields with clear detail messages before dialing.
func (s *RouterOSNATService) TestConnection(ctx context.Context, override *routeros.NATConnConfig) (routeros.NATTestResult, error) {
	_, cfg, _, err := s.loadEffectiveConfig(override)
	if err != nil {
		return routeros.NATTestResult{State: "invalid_configuration", Detail: err.Error()}, err
	}
	if detail := validateNATConnConfigDetail(cfg); detail != "" {
		return routeros.NATTestResult{State: "invalid_configuration", Detail: detail}, nil
	}
	res := s.client.TestNATConnection(ctx, cfg)
	if res.State == "connected" {
		if iface, st := s.client.DetectWANInterface(ctx, cfg); st == "ok" && iface != "" {
			res.DetectedWanInterface = iface
		}
		if ip := DetectContainerIPv4(); ip != "" {
			res.DetectedTargetIP = ip
		}
	}
	return res, nil
}

// DetectWANInterface detects the active default-route interface name on RouterOS.
func (s *RouterOSNATService) DetectWANInterface(ctx context.Context, override *routeros.NATConnConfig) (string, string, error) {
	_, cfg, _, err := s.loadEffectiveConfig(override)
	if err != nil {
		return "", "invalid_configuration", err
	}
	if detail := validateNATConnConfigDetail(cfg); detail != "" {
		return "", detail, nil
	}
	iface, state := s.client.DetectWANInterface(ctx, cfg)
	return iface, state, nil
}

func validateNATConnConfigDetail(cfg routeros.NATConnConfig) string {
	var missing []string
	if strings.TrimSpace(cfg.Host) == "" {
		missing = append(missing, "RouterOS Host")
	} else if _, ok := routeros.ValidatePrivateHost(cfg.Host); !ok {
		return "RouterOS Host must be a private IP address (e.g. 172.16.10.1 or 192.168.88.1)"
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		missing = append(missing, "API Port")
	}
	if strings.TrimSpace(cfg.Username) == "" {
		missing = append(missing, "API Username")
	}
	if cfg.Password == "" {
		missing = append(missing, "API Password")
	}
	if len(missing) > 0 {
		return "Missing required fields: " + strings.Join(missing, ", ")
	}
	return ""
}

// ListManagedRules returns live Mikrozia-owned NAT rules from RouterOS.
func (s *RouterOSNATService) ListManagedRules(ctx context.Context) ([]routeros.ManagedNATRule, error) {
	_, cfg, _, err := s.loadEffectiveConfig(nil)
	if err != nil {
		return nil, err
	}
	rules, state := s.client.ListManagedNATRules(ctx, cfg)
	if state != "ok" {
		return nil, fmt.Errorf("failed to read RouterOS NAT rules (%s)", state)
	}
	return rules, nil
}

// CleanupOrphanedRules removes only Mikrozia-owned NAT rules whose inbound no longer exists locally.
func (s *RouterOSNATService) CleanupOrphanedRules(ctx context.Context, inbounds []*model.Inbound) (int, error) {
	allSetting, cfg, _, err := s.loadEffectiveConfig(nil)
	if err != nil {
		return 0, err
	}
	if !allSetting.RouterosNatEnable {
		return 0, fmt.Errorf("RouterOS Managed NAT is disabled")
	}
	valid := make(map[int]bool, len(inbounds))
	for _, ib := range inbounds {
		if ib == nil || (ib.NodeID != nil && *ib.NodeID > 0) {
			continue
		}
		valid[ib.Id] = true
	}
	removed, state, detail := s.client.CleanupOrphanedNAT(ctx, cfg, valid)
	if state != "ok" {
		if detail != "" {
			return removed, fmt.Errorf("RouterOS NAT cleanup failed (%s): %s", state, detail)
		}
		return removed, fmt.Errorf("RouterOS NAT cleanup failed (%s)", state)
	}
	return removed, nil
}

// RunDiagnostics runs read-only RouterOS pre-flight checks for the container and local inbounds.
func (s *RouterOSNATService) RunDiagnostics(ctx context.Context, inbounds []*model.Inbound) (routeros.DiagnosticsResult, error) {
	allSetting, cfg, targetIP, err := s.loadEffectiveConfig(nil)
	if err != nil {
		return routeros.DiagnosticsResult{State: "invalid_configuration"}, err
	}
	var checks []routeros.InboundPortCheck
	if allSetting != nil {
		panelPort := allSetting.WebPort
		if envPort, configured, envErr := config.GetPortOverride(); configured && envErr == nil {
			panelPort = envPort
		}
		if panelPort > 0 {
			checks = append(checks, routeros.InboundPortCheck{InboundID: 0, Protocol: "tcp", Port: panelPort})
		}
		if allSetting.SubEnable && allSetting.SubPort > 0 {
			checks = append(checks, routeros.InboundPortCheck{InboundID: 0, Protocol: "tcp", Port: allSetting.SubPort})
		}
	}
	for _, ib := range inbounds {
		if ib == nil || !ib.Enable || (ib.NodeID != nil && *ib.NodeID > 0) {
			continue
		}
		for _, proto := range ProtocolsForInbound(ib) {
			checks = append(checks, routeros.InboundPortCheck{
				InboundID: ib.Id,
				Protocol:  proto,
				Port:      ib.Port,
			})
		}
	}
	res := s.client.RunDiagnostics(ctx, cfg, targetIP, checks)
	if res.State != "ok" {
		return res, fmt.Errorf("RouterOS diagnostics failed (%s)", res.State)
	}
	return res, nil
}

// NATSyncOverride allows manual sync actions from the UI to use unsaved form values
// (falling back to stored settings for blank password/host/etc.).
type NATSyncOverride struct {
	Host        string
	Port        int
	Username    string
	Password    string
	TargetIP    string
	InInterface string
	ForceEnable bool
}

// SyncServicePorts reconciles Mikrozia-owned NAT rules for the Panel (webPort) and
// Subscription (subPort) services when opt-in RouterosNatManageServices is enabled.
// Returns the number of active service ports synced (1 for panel, 2 for panel + sub).
func (s *RouterOSNATService) SyncServicePorts(ctx context.Context, override *NATSyncOverride) (int, error) {
	var connOverride *routeros.NATConnConfig
	if override != nil {
		connOverride = &routeros.NATConnConfig{
			Host:     override.Host,
			Port:     override.Port,
			Username: override.Username,
			Password: override.Password,
		}
	}
	allSetting, cfg, targetIP, err := s.loadEffectiveConfig(connOverride)
	if err != nil {
		return 0, err
	}
	forceEnable := override != nil && override.ForceEnable
	if !forceEnable && (!allSetting.RouterosNatEnable || !allSetting.RouterosNatManageServices) {
		return 0, fmt.Errorf("RouterOS service port NAT management is disabled")
	}
	if detail := validateNATConnConfigDetail(cfg); detail != "" {
		return 0, fmt.Errorf("%s", detail)
	}
	if override != nil && strings.TrimSpace(override.TargetIP) != "" {
		targetIP = strings.TrimSpace(override.TargetIP)
	}
	if targetIP == "" {
		return 0, fmt.Errorf("RouterOS NAT target container IP is not configured and could not be auto-detected")
	}
	inIface := strings.TrimSpace(allSetting.RouterosNatInInterface)
	if override != nil {
		inIface = strings.TrimSpace(override.InInterface)
	}
	panelPort := allSetting.WebPort
	if envPort, configured, envErr := config.GetPortOverride(); configured && envErr == nil {
		panelPort = envPort
	}
	panelRes := s.client.ReconcileServiceNAT(ctx, cfg, "panel", panelPort, targetIP, inIface, false)
	if panelRes.State != "ok" {
		if panelRes.Detail != "" {
			return 0, fmt.Errorf("panel port NAT sync failed (%s): %s", panelRes.State, panelRes.Detail)
		}
		return 0, fmt.Errorf("panel port NAT sync failed (%s)", panelRes.State)
	}
	synced := 1
	if allSetting.SubPort > 0 && allSetting.SubPort != panelPort {
		subRes := s.client.ReconcileServiceNAT(ctx, cfg, "sub", allSetting.SubPort, targetIP, inIface, !allSetting.SubEnable)
		if subRes.State != "ok" {
			if subRes.Detail != "" {
				return synced, fmt.Errorf("subscription port NAT sync failed (%s): %s", subRes.State, subRes.Detail)
			}
			return synced, fmt.Errorf("subscription port NAT sync failed (%s)", subRes.State)
		}
		if allSetting.SubEnable {
			synced++
		}
	}
	return synced, nil
}

// FindStaleContainerPortRules checks for enabled unmarked dst-nat rules still forwarding
// oldPort to the Mikrozia container IP after a panel/subscription port change.
func (s *RouterOSNATService) FindStaleContainerPortRules(ctx context.Context, oldPort int) ([]routeros.StaleNATRule, error) {
	if oldPort < 1 || oldPort > 65535 {
		return nil, nil
	}
	allSetting, cfg, targetIP, err := s.loadEffectiveConfig(nil)
	if err != nil || allSetting == nil || targetIP == "" {
		return nil, err
	}
	panelPort := allSetting.WebPort
	if envPort, configured, envErr := config.GetPortOverride(); configured && envErr == nil {
		panelPort = envPort
	}
	if oldPort == panelPort || (allSetting.SubEnable && oldPort == allSetting.SubPort) {
		return nil, nil
	}
	rules, state := s.client.FindUnmarkedContainerPortRules(ctx, cfg, targetIP, oldPort)
	if state != "ok" {
		return nil, fmt.Errorf("failed to inspect RouterOS NAT rules (%s)", state)
	}
	return rules, nil
}

// RemoveStaleContainerPortRule removes one explicitly confirmed unmarked dst-nat rule
// forwarding an old unused port to the Mikrozia container IP.
func (s *RouterOSNATService) RemoveStaleContainerPortRule(ctx context.Context, ruleID string, port int) error {
	allSetting, cfg, targetIP, err := s.loadEffectiveConfig(nil)
	if err != nil {
		return err
	}
	if detail := validateNATConnConfigDetail(cfg); detail != "" {
		return fmt.Errorf("%s", detail)
	}
	if targetIP == "" {
		return fmt.Errorf("RouterOS NAT target container IP is not configured")
	}
	panelPort := allSetting.WebPort
	if envPort, configured, envErr := config.GetPortOverride(); configured && envErr == nil {
		panelPort = envPort
	}
	if port == panelPort || (allSetting.SubEnable && port == allSetting.SubPort) {
		return fmt.Errorf("refusing to remove NAT rule for an active panel or subscription port (%d)", port)
	}
	if err := s.client.RemoveUnmarkedContainerPortRule(ctx, cfg, ruleID, targetIP, port); err.State != "ok" {
		if err.Detail != "" {
			return fmt.Errorf("%s", err.Detail)
		}
		return fmt.Errorf("failed to remove stale NAT rule (%s)", err.State)
	}
	return nil
}

// IsRouterOSAPIConfigured reports whether valid RouterOS API connection settings
// are currently saved in Panel Settings (enabling live /container/envs sync).
func (s *RouterOSNATService) IsRouterOSAPIConfigured() bool {
	_, cfg, _, err := s.loadEffectiveConfig(nil)
	if err != nil {
		return false
	}
	return validateNATConnConfigDetail(cfg) == ""
}

// SyncAdminCredentialsWithRouterOS updates MIKROZIA_ADMIN_USERNAME and
// MIKROZIA_ADMIN_PASSWORD in the active Mikrozia container's RouterOS /container/envs
// list so credentials changed from the UI survive restarts and image updates.
// Plaintext secrets are never included in returned error messages or logs.
func (s *RouterOSNATService) SyncAdminCredentialsWithRouterOS(ctx context.Context, newUsername, newPassword string) error {
	newUsername = strings.TrimSpace(newUsername)
	if newUsername == "" || newPassword == "" {
		return fmt.Errorf("username and password must not be empty")
	}
	allSetting, cfg, _, err := s.loadEffectiveConfig(nil)
	if err != nil {
		return err
	}
	if detail := validateNATConnConfigDetail(cfg); detail != "" {
		return fmt.Errorf("RouterOS API is not configured: %s", detail)
	}
	comment := ""
	if allSetting != nil {
		comment = strings.TrimSpace(allSetting.RouterosContainerComment)
	}

	userRes := s.client.SyncContainerEnv(ctx, cfg, comment, config.AdminUsernameEnv, newUsername)
	if userRes.State != "ok" {
		return fmt.Errorf("failed to sync %s on RouterOS (%s): %s", config.AdminUsernameEnv, userRes.State, userRes.Detail)
	}
	passRes := s.client.SyncContainerEnv(ctx, cfg, comment, config.AdminPasswordEnv, newPassword)
	if passRes.State != "ok" {
		return fmt.Errorf("failed to sync %s on RouterOS (%s)", config.AdminPasswordEnv, passRes.State)
	}
	return nil
}

// SyncPanelPortWithRouterOS keeps RouterOS /container/envs (XUI_PORT) and the opt-in
// mikrozia:managed:service:panel NAT rule synchronized with a newly saved Listen Port.
func (s *RouterOSNATService) SyncPanelPortWithRouterOS(ctx context.Context, newPort int) error {
	if newPort <= 0 || newPort > 65535 {
		return fmt.Errorf("invalid panel port: %d", newPort)
	}
	allSetting, cfg, targetIP, err := s.loadEffectiveConfig(nil)
	if err != nil {
		return err
	}
	if cfg.Host == "" || cfg.Username == "" || cfg.Password == "" {
		return nil
	}

	envRes := s.client.SyncContainerEnv(ctx, cfg, allSetting.RouterosContainerComment, "XUI_PORT", strconv.Itoa(newPort))
	if envRes.State == "ok" {
		logger.Infof("Synced RouterOS /container/envs (%s) XUI_PORT=%d (%s)", envRes.Envlist, newPort, envRes.Action)
	} else if envRes.State != "not_found" {
		logger.Warningf("RouterOS /container/envs XUI_PORT sync skipped/failed (%s): %s", envRes.State, envRes.Detail)
	}

	if allSetting.RouterosNatEnable && allSetting.RouterosNatManageServices {
		if targetIP == "" {
			return fmt.Errorf("RouterOS NAT target container IP is not configured and could not be auto-detected")
		}
		inIface := strings.TrimSpace(allSetting.RouterosNatInInterface)
		panelRes := s.client.ReconcileServiceNAT(ctx, cfg, "panel", newPort, targetIP, inIface, false)
		if panelRes.State != "ok" {
			return fmt.Errorf("panel port NAT sync failed (%s): %s", panelRes.State, panelRes.Detail)
		}
	}
	return nil
}

// SyncSubPortWithRouterOS keeps the opt-in mikrozia:managed:service:sub NAT rule
// synchronized when SubPort or SubEnable changes in Panel Settings.
func (s *RouterOSNATService) SyncSubPortWithRouterOS(ctx context.Context, newPort int, enabled bool) error {
	allSetting, cfg, targetIP, err := s.loadEffectiveConfig(nil)
	if err != nil {
		return err
	}
	if cfg.Host == "" || cfg.Username == "" || cfg.Password == "" {
		return nil
	}
	if !allSetting.RouterosNatEnable || !allSetting.RouterosNatManageServices {
		return nil
	}
	if newPort <= 0 || newPort > 65535 {
		if !enabled {
			return nil
		}
		return fmt.Errorf("invalid subscription port: %d", newPort)
	}
	panelPort := allSetting.WebPort
	if envPort, configured, envErr := config.GetPortOverride(); configured && envErr == nil {
		panelPort = envPort
	}
	if newPort == panelPort {
		return nil
	}
	if targetIP == "" {
		return fmt.Errorf("RouterOS NAT target container IP is not configured and could not be auto-detected")
	}
	inIface := strings.TrimSpace(allSetting.RouterosNatInInterface)
	subRes := s.client.ReconcileServiceNAT(ctx, cfg, "sub", newPort, targetIP, inIface, !enabled)
	if subRes.State != "ok" {
		if subRes.Detail != "" {
			return fmt.Errorf("subscription port NAT sync failed (%s): %s", subRes.State, subRes.Detail)
		}
		return fmt.Errorf("subscription port NAT sync failed (%s)", subRes.State)
	}
	return nil
}

// SyncInbound reconciles the RouterOS NAT rule(s) owned by one inbound when Managed NAT is enabled.
func (s *RouterOSNATService) SyncInbound(ctx context.Context, inbound *model.Inbound) error {
	return s.syncInboundWithConfig(ctx, inbound, nil)
}

func (s *RouterOSNATService) syncInboundWithConfig(ctx context.Context, inbound *model.Inbound, override *NATSyncOverride) error {
	if inbound == nil || inbound.Id <= 0 {
		return nil
	}
	var connOverride *routeros.NATConnConfig
	if override != nil {
		connOverride = &routeros.NATConnConfig{
			Host:     override.Host,
			Port:     override.Port,
			Username: override.Username,
			Password: override.Password,
		}
	}
	allSetting, cfg, targetIP, err := s.loadEffectiveConfig(connOverride)
	if err != nil {
		return err
	}
	forceEnable := override != nil && override.ForceEnable
	if !forceEnable && !allSetting.RouterosNatEnable {
		return nil
	}
	protos := ProtocolsForInbound(inbound)
	if len(protos) == 0 {
		// Inbound no longer needs local exposure (e.g. switched to loopback); remove any owned NAT rules.
		res := s.client.DeleteInboundNAT(ctx, cfg, inbound.Id)
		if res.State != "ok" {
			return fmt.Errorf("RouterOS NAT cleanup failed (%s): %s", res.State, res.Detail)
		}
		return nil
	}
	if override != nil && strings.TrimSpace(override.TargetIP) != "" {
		targetIP = strings.TrimSpace(override.TargetIP)
	}
	if targetIP == "" {
		return fmt.Errorf("RouterOS NAT target container IP is not configured and could not be auto-detected")
	}
	inIface := strings.TrimSpace(allSetting.RouterosNatInInterface)
	if override != nil {
		inIface = strings.TrimSpace(override.InInterface)
	}

	specs := make([]routeros.NATRuleSpec, 0, len(protos))
	for _, p := range protos {
		specs = append(specs, routeros.NATRuleSpec{
			InboundID:       inbound.Id,
			Protocol:        p,
			DstPort:         inbound.Port,
			ToAddress:       targetIP,
			ToPort:          inbound.Port,
			InInterface:     inIface,
			InInterfaceList: "",
			Disabled:        !inbound.Enable,
		})
	}
	res := s.client.ReconcileInboundNAT(ctx, cfg, inbound.Id, specs)
	if res.State != "ok" {
		logger.Warningf("RouterOS NAT sync failed for inbound %d: state=%s rolledBack=%v detail=%s", inbound.Id, res.State, res.RolledBack, res.Detail)
		if res.Detail != "" {
			return fmt.Errorf("RouterOS NAT sync failed (%s): %s", res.State, res.Detail)
		}
		return fmt.Errorf("RouterOS NAT sync failed (%s)", res.State)
	}
	return nil
}

// DeleteInbound removes only Mikrozia-owned RouterOS NAT rules for inboundID when Managed NAT is enabled.
func (s *RouterOSNATService) DeleteInbound(ctx context.Context, inboundID int) error {
	if inboundID <= 0 {
		return nil
	}
	allSetting, cfg, _, err := s.loadEffectiveConfig(nil)
	if err != nil {
		return err
	}
	if !allSetting.RouterosNatEnable {
		return nil
	}
	res := s.client.DeleteInboundNAT(ctx, cfg, inboundID)
	if res.State != "ok" {
		logger.Warningf("RouterOS NAT delete failed for inbound %d: state=%s detail=%s", inboundID, res.State, res.Detail)
		if res.Detail != "" {
			return fmt.Errorf("RouterOS NAT delete failed (%s): %s", res.State, res.Detail)
		}
		return fmt.Errorf("RouterOS NAT delete failed (%s)", res.State)
	}
	return nil
}

type RouterOSNATSyncAllResult struct {
	Synced int      `json:"synced"`
	Failed int      `json:"failed"`
	Errors []string `json:"errors,omitempty"`
}

// SyncAllInbounds reconciles Managed RouterOS NAT rules for all provided local inbounds.
func (s *RouterOSNATService) SyncAllInbounds(ctx context.Context, inbounds []*model.Inbound, override *NATSyncOverride) (RouterOSNATSyncAllResult, error) {
	var connOverride *routeros.NATConnConfig
	if override != nil {
		connOverride = &routeros.NATConnConfig{
			Host:     override.Host,
			Port:     override.Port,
			Username: override.Username,
			Password: override.Password,
		}
	}
	allSetting, cfg, _, err := s.loadEffectiveConfig(connOverride)
	if err != nil {
		return RouterOSNATSyncAllResult{}, err
	}
	forceEnable := override != nil && override.ForceEnable
	if !forceEnable && !allSetting.RouterosNatEnable {
		return RouterOSNATSyncAllResult{}, fmt.Errorf("RouterOS Managed NAT is disabled")
	}
	if detail := validateNATConnConfigDetail(cfg); detail != "" {
		return RouterOSNATSyncAllResult{}, fmt.Errorf("%s", detail)
	}
	var out RouterOSNATSyncAllResult
	for _, ib := range inbounds {
		if ib == nil || (ib.NodeID != nil && *ib.NodeID > 0) {
			continue
		}
		if err := s.syncInboundWithConfig(ctx, ib, override); err != nil {
			out.Failed++
			out.Errors = append(out.Errors, fmt.Sprintf("inbound %d (%s): %v", ib.Id, ib.Tag, err))
		} else {
			out.Synced++
		}
	}
	return out, nil
}

// JoinErrors joins non-empty error messages into a single error.
func JoinErrors(msgs []string) error {
	return fmt.Errorf("%s", strings.Join(msgs, "; "))
}
