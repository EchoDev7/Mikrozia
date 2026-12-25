package controller

import (
	"html"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/web/service"

	"github.com/gin-gonic/gin"
)

// SmartDnsController exposes Mikrozia's native Smart DNS, AdBlock, Optimistic
// Cache, and RAM-only per-client Domain/App Activity APIs under /panel/api/smart-dns.
type SmartDnsController struct {
	BaseController
	svc *service.SmartDnsService
}

func NewSmartDnsController(g *gin.RouterGroup) *SmartDnsController {
	c := &SmartDnsController{
		svc: service.DefaultSmartDnsService(),
	}
	c.initRouter(g)
	return c
}

func (a *SmartDnsController) initRouter(g *gin.RouterGroup) {
	g.GET("/status", a.getStatus)
	g.GET("/settings", a.getSettings)
	g.POST("/settings", a.saveSettings)
	g.POST("/start", a.startEngine)
	g.POST("/stop", a.stopEngine)
	g.POST("/restart", a.restartEngine)
	g.POST("/protection", a.setProtection)
	g.POST("/cache-clear", a.clearCache)
	g.POST("/stats/reset", a.resetStats)
	g.POST("/stats/config", a.setStatsConfig)
	g.POST("/test-upstreams", a.testUpstreams)

	g.GET("/filtering", a.getFiltering)
	g.POST("/filtering/add-url", a.addBlocklist)
	g.POST("/filtering/remove-url", a.removeBlocklist)
	g.POST("/filtering/toggle-url", a.toggleBlocklist)
	g.POST("/filtering/refresh", a.refreshBlocklists)
	g.POST("/filtering/config", a.setFilteringConfig)
	g.POST("/filtering/rules", a.setCustomRules)
	g.GET("/filtering/check-host", a.checkHost)

	g.GET("/protection-modules", a.getProtectionModules)
	g.POST("/protection-modules", a.setProtectionModules)

	g.GET("/blocked-services", a.getBlockedServices)
	g.POST("/blocked-services", a.updateBlockedServices)

	g.GET("/clients", a.getClients)
	g.POST("/clients/add", a.addClient)
	g.POST("/clients/update", a.updateClient)
	g.POST("/clients/delete", a.deleteClient)

	g.GET("/rewrites", a.getRewrites)
	g.POST("/rewrites/add", a.addRewrite)
	g.POST("/rewrites/update", a.updateRewrite)
	g.POST("/rewrites/delete", a.deleteRewrite)
	g.POST("/rewrites/preset", a.applyPreset)
	g.POST("/rewrites/preset/remove", a.removePreset)

	g.GET("/sni-proxy/status", a.getSniProxyStatus)
	g.POST("/sni-proxy/test", a.testSniProxyDomain)

	g.GET("/dynamic-auth", a.getDynamicAuth)
	g.POST("/dynamic-auth/tokens", a.createAuthToken)
	g.POST("/dynamic-auth/tokens/toggle", a.toggleAuthToken)
	g.POST("/dynamic-auth/tokens/delete", a.deleteAuthToken)
	g.POST("/dynamic-auth/ddns", a.addDdnsEntry)
	g.POST("/dynamic-auth/ddns/delete", a.deleteDdnsEntry)
	g.POST("/dynamic-auth/ddns/refresh", a.refreshDdnsEntries)

	g.GET("/tls", a.getTls)
	g.POST("/tls", a.configureTls)
	g.POST("/tls/validate", a.validateTls)
	g.GET("/apple-profile", a.getAppleProfile)

	g.GET("/querylog", a.getQueryLog)
	g.POST("/querylog/clear", a.clearQueryLog)

	g.GET("/activity", a.getActivity)
	g.POST("/activity/clear", a.clearActivity)
	g.GET("/node-activity", a.exportNodeActivity)
	g.POST("/node-activity", a.syncNodeActivity)
}

func (a *SmartDnsController) getStatus(c *gin.Context) {
	jsonObj(c, a.svc.GetStatus(c.Request.Context()), nil)
}

func (a *SmartDnsController) getSettings(c *gin.Context) {
	jsonObj(c, a.svc.GetSettings(), nil)
}

func (a *SmartDnsController) saveSettings(c *gin.Context) {
	var req service.SmartDnsSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	saved, err := a.svc.SaveSettings(req)
	jsonObj(c, saved, err)
}

func (a *SmartDnsController) startEngine(c *gin.Context) {
	st := a.svc.GetSettings()
	st.Enabled = true
	_, err := a.svc.SaveSettings(st)
	jsonMsg(c, "Smart DNS started", err)
}

func (a *SmartDnsController) stopEngine(c *gin.Context) {
	st := a.svc.GetSettings()
	st.Enabled = false
	_, err := a.svc.SaveSettings(st)
	jsonMsg(c, "Smart DNS stopped", err)
}

func (a *SmartDnsController) restartEngine(c *gin.Context) {
	jsonMsg(c, "Smart DNS restarted", a.svc.Restart())
}

func (a *SmartDnsController) setProtection(c *gin.Context) {
	var req struct {
		Enabled    bool  `json:"enabled"`
		DurationMs int64 `json:"durationMs"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	jsonMsg(c, "Protection updated", a.svc.SetProtection(c.Request.Context(), req.Enabled, req.DurationMs))
}

func (a *SmartDnsController) clearCache(c *gin.Context) {
	jsonMsg(c, "DNS cache cleared", a.svc.ClearCache(c.Request.Context()))
}

func (a *SmartDnsController) resetStats(c *gin.Context) {
	jsonMsg(c, "DNS statistics reset", a.svc.ResetStats(c.Request.Context()))
}

func (a *SmartDnsController) setStatsConfig(c *gin.Context) {
	var req struct {
		Days int `json:"days"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	jsonMsg(c, "Statistics retention updated", a.svc.SetStatsInterval(c.Request.Context(), req.Days))
}

func (a *SmartDnsController) testUpstreams(c *gin.Context) {
	var req struct {
		Upstreams    []string `json:"upstreams"`
		BootstrapDns []string `json:"bootstrapDns"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	res, err := a.svc.TestUpstreams(c.Request.Context(), req.Upstreams, req.BootstrapDns)
	jsonObj(c, res, err)
}

func (a *SmartDnsController) getFiltering(c *gin.Context) {
	res, err := a.svc.GetFiltering(c.Request.Context())
	jsonObj(c, res, err)
}

func (a *SmartDnsController) addBlocklist(c *gin.Context) {
	var req struct {
		Name      string `json:"name"`
		URL       string `json:"url"`
		Whitelist bool   `json:"whitelist"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.URL) == "" {
		pureJsonMsg(c, http.StatusBadRequest, false, "blocklist URL is required")
		return
	}
	jsonMsg(c, "Filter list added", a.svc.AddBlocklist(c.Request.Context(), req.Name, req.URL, req.Whitelist))
}

func (a *SmartDnsController) removeBlocklist(c *gin.Context) {
	var req struct {
		URL       string `json:"url"`
		Whitelist bool   `json:"whitelist"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.URL) == "" {
		pureJsonMsg(c, http.StatusBadRequest, false, "blocklist URL is required")
		return
	}
	jsonMsg(c, "Filter list removed", a.svc.RemoveBlocklist(c.Request.Context(), req.URL, req.Whitelist))
}

func (a *SmartDnsController) toggleBlocklist(c *gin.Context) {
	var req struct {
		Name      string `json:"name"`
		URL       string `json:"url"`
		NewURL    string `json:"newUrl"`
		Enabled   bool   `json:"enabled"`
		Whitelist bool   `json:"whitelist"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.URL) == "" {
		pureJsonMsg(c, http.StatusBadRequest, false, "blocklist URL is required")
		return
	}
	jsonMsg(c, "Filter list updated", a.svc.ToggleBlocklist(c.Request.Context(), req.Name, req.URL, req.NewURL, req.Enabled, req.Whitelist))
}

func (a *SmartDnsController) refreshBlocklists(c *gin.Context) {
	var req struct {
		Whitelist bool `json:"whitelist"`
	}
	_ = c.ShouldBindJSON(&req)
	jsonMsg(c, "Filter lists refreshed", a.svc.RefreshBlocklists(c.Request.Context(), req.Whitelist))
}

func (a *SmartDnsController) setFilteringConfig(c *gin.Context) {
	var req struct {
		Enabled  bool `json:"enabled"`
		Interval int  `json:"interval"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	jsonMsg(c, "Filtering config updated", a.svc.SetFilteringConfig(c.Request.Context(), req.Enabled, req.Interval))
}

func (a *SmartDnsController) getProtectionModules(c *gin.Context) {
	res, err := a.svc.GetProtectionModules(c.Request.Context())
	jsonObj(c, res, err)
}

func (a *SmartDnsController) setProtectionModules(c *gin.Context) {
	var req service.SmartDnsProtectionModules
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	jsonMsg(c, "Protection modules updated", a.svc.SetProtectionModules(c.Request.Context(), req))
}

func (a *SmartDnsController) getBlockedServices(c *gin.Context) {
	res, err := a.svc.GetBlockedServices(c.Request.Context())
	jsonObj(c, res, err)
}

func (a *SmartDnsController) updateBlockedServices(c *gin.Context) {
	var req struct {
		IDs      []string       `json:"ids"`
		Schedule map[string]any `json:"schedule"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	jsonMsg(c, "Blocked services updated", a.svc.UpdateBlockedServices(c.Request.Context(), req.IDs, req.Schedule))
}

func (a *SmartDnsController) getClients(c *gin.Context) {
	res, err := a.svc.GetClients(c.Request.Context())
	jsonObj(c, res, err)
}

func (a *SmartDnsController) addClient(c *gin.Context) {
	var req map[string]any
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	jsonMsg(c, "Client added", a.svc.AddClient(c.Request.Context(), req))
}

func (a *SmartDnsController) updateClient(c *gin.Context) {
	var req struct {
		Name string         `json:"name"`
		Data map[string]any `json:"data"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		pureJsonMsg(c, http.StatusBadRequest, false, "client name is required")
		return
	}
	jsonMsg(c, "Client updated", a.svc.UpdateClient(c.Request.Context(), req.Name, req.Data))
}

func (a *SmartDnsController) deleteClient(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		pureJsonMsg(c, http.StatusBadRequest, false, "client name is required")
		return
	}
	jsonMsg(c, "Client deleted", a.svc.DeleteClient(c.Request.Context(), req.Name))
}

func (a *SmartDnsController) setCustomRules(c *gin.Context) {
	var req struct {
		Rules []string `json:"rules"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	jsonMsg(c, "Custom rules saved", a.svc.SetCustomRules(c.Request.Context(), req.Rules))
}

func (a *SmartDnsController) checkHost(c *gin.Context) {
	host := strings.TrimSpace(c.Query("host"))
	if host == "" {
		pureJsonMsg(c, http.StatusBadRequest, false, "host parameter is required")
		return
	}
	res, err := a.svc.CheckHost(c.Request.Context(), host)
	jsonObj(c, res, err)
}

func (a *SmartDnsController) getRewrites(c *gin.Context) {
	res, err := a.svc.GetRewrites(c.Request.Context())
	jsonObj(c, res, err)
}

func (a *SmartDnsController) addRewrite(c *gin.Context) {
	var req struct {
		Domain string `json:"domain"`
		Answer string `json:"answer"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Domain) == "" || strings.TrimSpace(req.Answer) == "" {
		pureJsonMsg(c, http.StatusBadRequest, false, "domain and answer are required")
		return
	}
	jsonMsg(c, "Rewrite rule added", a.svc.AddRewrite(c.Request.Context(), req.Domain, req.Answer))
}

func (a *SmartDnsController) deleteRewrite(c *gin.Context) {
	var req struct {
		Domain string `json:"domain"`
		Answer string `json:"answer"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Domain) == "" {
		pureJsonMsg(c, http.StatusBadRequest, false, "domain is required")
		return
	}
	jsonMsg(c, "Rewrite rule deleted", a.svc.DeleteRewrite(c.Request.Context(), req.Domain, req.Answer))
}

func (a *SmartDnsController) updateRewrite(c *gin.Context) {
	var req struct {
		Target map[string]any `json:"target"`
		Update map[string]any `json:"update"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Target) == 0 || len(req.Update) == 0 {
		pureJsonMsg(c, http.StatusBadRequest, false, "target and update are required")
		return
	}
	jsonMsg(c, "Rewrite rule updated", a.svc.UpdateRewrite(c.Request.Context(), req.Target, req.Update))
}

func (a *SmartDnsController) getTls(c *gin.Context) {
	res, err := a.svc.GetTlsStatus(c.Request.Context())
	jsonObj(c, res, err)
}

func (a *SmartDnsController) configureTls(c *gin.Context) {
	var req map[string]any
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	res, err := a.svc.ConfigureTls(c.Request.Context(), req)
	jsonObj(c, res, err)
}

func (a *SmartDnsController) validateTls(c *gin.Context) {
	var req map[string]any
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	res, err := a.svc.ValidateTls(c.Request.Context(), req)
	jsonObj(c, res, err)
}

func (a *SmartDnsController) getAppleProfile(c *gin.Context) {
	kind := c.DefaultQuery("type", "doh")
	host := c.Query("host")
	raw, err := a.svc.GetAppleProfile(c.Request.Context(), kind, host)
	if err != nil {
		pureJsonMsg(c, http.StatusBadGateway, false, err.Error())
		return
	}
	fname := "mikrozia-doh.mobileconfig"
	if strings.EqualFold(kind, "dot") {
		fname = "mikrozia-dot.mobileconfig"
	}
	c.Header("Content-Disposition", `attachment; filename="`+fname+`"`)
	c.Data(http.StatusOK, "application/x-apple-aspen-config", raw)
}

func (a *SmartDnsController) applyPreset(c *gin.Context) {
	var req struct {
		PresetID string `json:"presetId"`
		TargetIP string `json:"targetIp"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.PresetID) == "" || strings.TrimSpace(req.TargetIP) == "" {
		pureJsonMsg(c, http.StatusBadRequest, false, "presetId and targetIp are required")
		return
	}
	added, err := a.svc.ApplyPreset(c.Request.Context(), req.PresetID, req.TargetIP)
	jsonObj(c, map[string]any{"added": added}, err)
}

func (a *SmartDnsController) removePreset(c *gin.Context) {
	var req struct {
		PresetID string `json:"presetId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.PresetID) == "" {
		pureJsonMsg(c, http.StatusBadRequest, false, "presetId is required")
		return
	}
	removed, err := a.svc.RemovePreset(c.Request.Context(), req.PresetID)
	jsonObj(c, map[string]any{"removed": removed}, err)
}

func (a *SmartDnsController) getQueryLog(c *gin.Context) {
	search := c.Query("search")
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	res, err := a.svc.GetQueryLog(c.Request.Context(), search, status, limit)
	jsonObj(c, res, err)
}

func (a *SmartDnsController) clearQueryLog(c *gin.Context) {
	jsonMsg(c, "Query log cleared", a.svc.ClearQueryLog(c.Request.Context()))
}

func (a *SmartDnsController) getActivity(c *gin.Context) {
	email := c.Query("email")
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))
	jsonObj(c, a.svc.GetClientActivity(c.Request.Context(), email, hours), nil)
}

func (a *SmartDnsController) clearActivity(c *gin.Context) {
	service.DefaultDomainActivityStore().Clear()
	jsonMsg(c, "Activity cleared", nil)
}

func (a *SmartDnsController) exportNodeActivity(c *gin.Context) {
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "6"))
	jsonObj(c, a.svc.ExportNodeActivity(c.Request.Context(), hours), nil)
}

func (a *SmartDnsController) syncNodeActivity(c *gin.Context) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	jsonMsg(c, "Node activity monitor synced", a.svc.SetNodeActivityMonitor(req.Enabled))
}

func (a *SmartDnsController) getSniProxyStatus(c *gin.Context) {
	jsonObj(c, a.svc.GetSniProxyStatus(), nil)
}

func (a *SmartDnsController) testSniProxyDomain(c *gin.Context) {
	var req struct {
		Domain string `json:"domain"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Domain) == "" {
		pureJsonMsg(c, http.StatusBadRequest, false, "domain is required")
		return
	}
	jsonObj(c, a.svc.TestSniProxyDomain(c.Request.Context(), req.Domain), nil)
}

func (a *SmartDnsController) getDynamicAuth(c *gin.Context) {
	jsonObj(c, a.svc.GetDynamicAuth(), nil)
}

func (a *SmartDnsController) createAuthToken(c *gin.Context) {
	var req struct {
		Label      string `json:"label"`
		ExpireDays int    `json:"expireDays"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	tok, err := a.svc.CreateAuthToken(req.Label, req.ExpireDays)
	jsonObj(c, tok, err)
}

func (a *SmartDnsController) toggleAuthToken(c *gin.Context) {
	var req struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	jsonMsg(c, "Auth token updated", a.svc.ToggleAuthToken(c.Request.Context(), req.ID, req.Enabled))
}

func (a *SmartDnsController) deleteAuthToken(c *gin.Context) {
	var req struct {
		ID string `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	jsonMsg(c, "Auth token deleted", a.svc.DeleteAuthToken(c.Request.Context(), req.ID))
}

func (a *SmartDnsController) addDdnsEntry(c *gin.Context) {
	var req struct {
		Label    string `json:"label"`
		Hostname string `json:"hostname"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	entry, err := a.svc.AddDdnsEntry(c.Request.Context(), req.Label, req.Hostname)
	jsonObj(c, entry, err)
}

func (a *SmartDnsController) deleteDdnsEntry(c *gin.Context) {
	var req struct {
		ID string `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		pureJsonMsg(c, http.StatusBadRequest, false, err.Error())
		return
	}
	jsonMsg(c, "DDNS entry deleted", a.svc.DeleteDdnsEntry(c.Request.Context(), req.ID))
}

func (a *SmartDnsController) refreshDdnsEntries(c *gin.Context) {
	changed, err := a.svc.RefreshAllDdns(c.Request.Context())
	jsonObj(c, map[string]int{"changed": changed}, err)
}

// ServeSmartDnsMagicActivate handles the public, unauthenticated 1-click "Activate My IP"
// Magic Link (GET/POST <basePath>/dns-auth/:token). Invalid or disabled tokens return 404.
func ServeSmartDnsMagicActivate(c *gin.Context) {
	token := strings.TrimSpace(c.Param("token"))
	clientIP := strings.TrimSpace(c.ClientIP())
	res, err := service.DefaultSmartDnsService().ActivateMagicToken(c.Request.Context(), token, clientIP)
	if err != nil {
		if strings.Contains(c.GetHeader("Accept"), "application/json") || c.Request.Method == http.MethodPost {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "msg": "Invalid or expired activation link"})
			return
		}
		c.Data(http.StatusNotFound, "text/html; charset=utf-8", []byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Smart DNS Activation</title><style>body{font-family:system-ui,-apple-system,sans-serif;background:#0f172a;color:#e2e8f0;display:flex;align-items:center;justify-content:center;min-height:100vh;margin:0;padding:16px}.card{background:#1e293b;border:1px solid #334155;border-radius:16px;padding:28px;max-width:420px;width:100%;text-align:center}h1{font-size:20px;margin:0 0 8px;color:#f87171}p{color:#94a3b8;font-size:14px;margin:0}</style></head><body><div class="card"><h1>Link Invalid or Expired</h1><p>This Smart DNS activation link is no longer valid. Please ask your administrator for a new link.</p></div></body></html>`))
		return
	}

	if strings.Contains(c.GetHeader("Accept"), "application/json") || c.Request.Method == http.MethodPost {
		c.JSON(http.StatusOK, gin.H{"success": true, "obj": res})
		return
	}

	dnsHint := strings.TrimSpace(res.DnsServerHint)
	if dnsHint == "" {
		hostOnly := strings.Split(c.Request.Host, ":")[0]
		if ip := net.ParseIP(hostOnly); ip != nil {
			dnsHint = ip.String()
		} else if ips, lErr := net.DefaultResolver.LookupIPAddr(c.Request.Context(), hostOnly); lErr == nil {
			for _, ipAddr := range ips {
				if v4 := ipAddr.IP.To4(); v4 != nil {
					dnsHint = v4.String()
					break
				}
			}
		}
		if dnsHint == "" {
			dnsHint = hostOnly
		}
	}
	ts := time.Unix(res.ActivatedAt, 0).UTC().Format("2006-01-02 15:04:05 UTC")
	page := `<!doctype html><html lang="fa" dir="rtl"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Smart DNS Activated</title><style>body{font-family:system-ui,-apple-system,sans-serif;background:#0f172a;color:#f8fafc;display:flex;align-items:center;justify-content:center;min-height:100vh;margin:0;padding:16px}.card{background:#1e293b;border:1px solid #334155;border-radius:16px;padding:28px;max-width:440px;width:100%;text-align:center;box-shadow:0 20px 40px rgba(0,0,0,.35)}.badge{display:inline-block;background:#064e3b;color:#34d399;padding:6px 14px;border-radius:999px;font-weight:700;font-size:13px;margin-bottom:14px}h1{font-size:20px;margin:0 0 8px}p{color:#94a3b8;font-size:13px;margin:0 0 18px}.box{background:#0f172a;border:1px solid #334155;border-radius:12px;padding:14px;margin-bottom:12px;text-align:left;direction:ltr}.row{display:flex;justify-content:space-between;font-size:13px;padding:4px 0}.k{color:#94a3b8}.v{font-family:ui-monospace,monospace;color:#38bdf8;font-weight:600}.sub{font-size:12px;color:#64748b;margin-top:8px}</style></head><body><div class="card"><div class="badge">✓ IP Activated / فعال شد</div><h1>` + html.EscapeString(res.Label) + `</h1><p>آی&#8204;پی اینترنت شما با موفقیت برای DNS گیمینگ و ضدتحریم فعال شد.<br>Your network IP is now authorized for Smart DNS &amp; Gaming Consoles.</p><div class="box"><div class="row"><span class="k">Authorized IP</span><span class="v">` + html.EscapeString(res.ActivatedIP) + `</span></div><div class="row"><span class="k">Primary DNS</span><span class="v">` + html.EscapeString(dnsHint) + `</span></div><div class="row"><span class="k">Updated</span><span class="v">` + html.EscapeString(ts) + `</span></div></div><div class="sub">PS5 / Xbox / Smart TV: Set Primary DNS to ` + html.EscapeString(dnsHint) + `</div></div></body></html>`
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(page))
}
