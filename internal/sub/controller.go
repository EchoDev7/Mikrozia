package sub

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/insight"
	"github.com/echodev7/mikrozia/v3/internal/logger"
	"github.com/echodev7/mikrozia/v3/internal/web/service"
)

const (
	subMihomoPath      = "/mihomo/"
	subClashLegacyPath = "/clash-legacy/"

	// Which subscription format the route that rendered the page serves.
	subPageFormatRaw   = "raw"
	subPageFormatJSON  = "json"
	subPageFormatClash = "clash"
)

// writeSubError translates a service-layer result into an HTTP response.
// A nil error with no rows means the subId doesn't match anything (deleted
// client, never-existed id) and becomes 404. A real error becomes 500. No
// body — VPN clients only look at the status.
func writeSubError(c *gin.Context, err error) {
	if err == nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.Status(http.StatusInternalServerError)
}

// cachedSubTemplate holds a parsed custom subscription template together with
// the modification time of the file it was parsed from, so the cache can be
// invalidated when an admin edits the template on disk.
type cachedSubTemplate struct {
	tmpl    *template.Template
	modTime time.Time
}

// SUBController handles HTTP requests for subscription links and JSON configurations.
type SUBController struct {
	subTitle            string
	subSupportUrl       string
	subProfileMode      string
	subProfileUrl       string
	subAnnounce         string
	subEnableRouting    bool
	subRoutingRules     string
	subJsonRoutingRules string
	subHideSettings     bool
	happConfig          HappConfig
	incyConfig          IncyConfig

	subIncyEnableRouting bool
	subIncyRoutingRules  string

	subPath            string
	subJsonPath        string
	subClashPath       string
	subClashAutoDetect bool
	clashUserAgent     *regexp.Regexp
	jsonAutoDetect     bool
	jsonUserAgent      *regexp.Regexp
	jsonAlwaysArray    bool
	jsonEnabled        bool
	clashEnabled       bool
	subEncrypt         bool
	updateInterval     string

	subService      *SubService
	subJsonService  *SubJsonService
	subClashService *SubClashService
	clientService   service.ClientService
	settingService  service.SettingService

	subTemplateMu    sync.RWMutex
	subTemplateCache map[string]*cachedSubTemplate

	releaseSettingsCache func()

	rateLimiter       *subRateLimiter
	trustedProxyCIDRs string
}

type subControllerConfig struct {
	subPath      string
	subJsonPath  string
	subClashPath string

	subClashAutoDetect     bool
	subClashUserAgentRegex string
	subJsonAutoDetect      bool
	subJsonUserAgentRegex  string
	subJsonAlwaysArray     bool
	subJsonEnabled         bool
	subClashEnabled        bool

	subEncrypt     bool
	remarkTemplate string
	updateInterval string

	subJsonMux            string
	subJsonRules          string
	subJsonRoutingRules   string
	subJsonDns            string
	subJsonFinalMask      string
	subJsonObservatory    string
	subClashEnableRouting bool
	subClashRules         string
	subClashRemoteDNS     bool

	subTitle         string
	subSupportURL    string
	subProfileMode   string
	subProfileURL    string
	subAnnounce      string
	subEnableRouting bool
	subRoutingRules  string
	subHideSettings  bool
	happConfig       HappConfig
	incyConfig       IncyConfig

	subIncyEnableRouting bool
	subIncyRoutingRules  string

	rateLimiter       *subRateLimiter
	trustedProxyCIDRs string
}

type SUBControllerOption func(*subControllerConfig)

// WithSUBRateLimit installs the per-client subscription rate limit guard.
// A nil limiter keeps the historical unlimited behavior.
func WithSUBRateLimit(limiter *subRateLimiter, trustedProxyCIDRs string) SUBControllerOption {
	return func(c *subControllerConfig) {
		c.rateLimiter = limiter
		c.trustedProxyCIDRs = trustedProxyCIDRs
	}
}

func WithSUBPath(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subPath = value }
}

func WithSUBJsonPath(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subJsonPath = value }
}

func WithSUBClashPath(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subClashPath = value }
}

func WithSUBClashAutoDetect(value bool) SUBControllerOption {
	return func(config *subControllerConfig) { config.subClashAutoDetect = value }
}

func WithSUBClashUserAgentRegex(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subClashUserAgentRegex = value }
}

func WithSUBJsonAutoDetect(value bool) SUBControllerOption {
	return func(config *subControllerConfig) { config.subJsonAutoDetect = value }
}

func WithSUBJsonUserAgentRegex(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subJsonUserAgentRegex = value }
}

func WithSUBJsonAlwaysArray(value bool) SUBControllerOption {
	return func(config *subControllerConfig) { config.subJsonAlwaysArray = value }
}

func WithSUBJsonEnabled(value bool) SUBControllerOption {
	return func(config *subControllerConfig) { config.subJsonEnabled = value }
}

func WithSUBClashEnabled(value bool) SUBControllerOption {
	return func(config *subControllerConfig) { config.subClashEnabled = value }
}

func WithSUBEncryption(value bool) SUBControllerOption {
	return func(config *subControllerConfig) { config.subEncrypt = value }
}

func WithSUBRemarkTemplate(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.remarkTemplate = value }
}

func WithSUBUpdateInterval(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.updateInterval = value }
}

func WithSUBJsonMux(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subJsonMux = value }
}

func WithSUBJsonRules(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subJsonRules = value }
}

func WithSUBJsonRoutingRules(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subJsonRoutingRules = value }
}

func WithSUBJsonDns(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subJsonDns = value }
}

func WithSUBJsonFinalMask(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subJsonFinalMask = value }
}

func WithSUBJsonObservatory(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subJsonObservatory = value }
}

func WithSUBClashEnableRouting(value bool) SUBControllerOption {
	return func(config *subControllerConfig) { config.subClashEnableRouting = value }
}

func WithSUBClashRules(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subClashRules = value }
}

func WithSUBClashRemoteDNS(value bool) SUBControllerOption {
	return func(config *subControllerConfig) { config.subClashRemoteDNS = value }
}

func WithSUBTitle(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subTitle = value }
}

func WithSUBSupportURL(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subSupportURL = value }
}

func WithSUBProfileURL(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subProfileURL = value }
}

func WithSUBProfileMode(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subProfileMode = value }
}

func WithSUBAnnounce(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subAnnounce = value }
}

func WithSUBEnableRouting(value bool) SUBControllerOption {
	return func(config *subControllerConfig) { config.subEnableRouting = value }
}

func WithSUBRoutingRules(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subRoutingRules = value }
}

func WithSUBHideSettings(value bool) SUBControllerOption {
	return func(config *subControllerConfig) { config.subHideSettings = value }
}

func WithSUBIncyEnableRouting(value bool) SUBControllerOption {
	return func(config *subControllerConfig) { config.subIncyEnableRouting = value }
}

func WithSUBIncyRoutingRules(value string) SUBControllerOption {
	return func(config *subControllerConfig) { config.subIncyRoutingRules = value }
}

func WithSUBHappConfig(value HappConfig) SUBControllerOption {
	return func(config *subControllerConfig) { config.happConfig = value }
}

func WithSUBIncyConfig(value IncyConfig) SUBControllerOption {
	return func(config *subControllerConfig) { config.incyConfig = value }
}

func defaultSUBControllerConfig() subControllerConfig {
	return subControllerConfig{
		subPath:        "/sub/",
		subJsonPath:    "/json/",
		subClashPath:   "/clash/",
		subEncrypt:     true,
		remarkTemplate: service.DefaultRemarkTemplate,
		updateInterval: "12",
		subProfileMode: service.SubProfileModeNone,
	}
}

// Close unhooks the controller's settings cache from panel mutations.
func (a *SUBController) Close() {
	a.releaseSettingsCache()
}

// NewSUBController creates a new subscription controller with the given configuration.
func NewSUBController(g *gin.RouterGroup, options ...SUBControllerOption) *SUBController {
	config := defaultSUBControllerConfig()
	for _, option := range options {
		option(&config)
	}

	sub := NewSubService(config.remarkTemplate)
	releaseSettingsCache := sub.enableSettingsCache()
	subJsonSvc := NewSubJsonService(config.subJsonMux, config.subJsonRules, config.subJsonFinalMask, config.subJsonRoutingRules, sub)
	subJsonSvc.SetObservatoryConfig(config.subJsonObservatory)
	subJsonSvc.SetDnsConfig(config.subJsonDns)
	a := &SUBController{
		subTitle:            config.subTitle,
		subSupportUrl:       config.subSupportURL,
		subProfileMode:      config.subProfileMode,
		subProfileUrl:       config.subProfileURL,
		subAnnounce:         config.subAnnounce,
		subEnableRouting:    config.subEnableRouting,
		subRoutingRules:     config.subRoutingRules,
		subJsonRoutingRules: config.subJsonRoutingRules,
		subHideSettings:     config.subHideSettings,
		happConfig:          config.happConfig,
		incyConfig:          config.incyConfig,

		subIncyEnableRouting: config.subIncyEnableRouting,
		subIncyRoutingRules:  config.subIncyRoutingRules,

		subPath:            config.subPath,
		subJsonPath:        config.subJsonPath,
		subClashPath:       config.subClashPath,
		subClashAutoDetect: config.subClashAutoDetect,
		clashUserAgent:     compileUserAgentRegex("Clash/Mihomo", config.subClashUserAgentRegex, service.DefaultSubClashUserAgentRegex),
		jsonAutoDetect:     config.subJsonAutoDetect,
		jsonUserAgent:      compileUserAgentRegex("Xray JSON", config.subJsonUserAgentRegex, service.DefaultSubJsonUserAgentRegex),
		jsonAlwaysArray:    config.subJsonAlwaysArray,
		jsonEnabled:        config.subJsonEnabled,
		clashEnabled:       config.subClashEnabled,
		subEncrypt:         config.subEncrypt,
		updateInterval:     config.updateInterval,

		subService:      sub,
		subJsonService:  subJsonSvc,
		subClashService: NewSubClashService(config.subClashEnableRouting, config.subClashRules, config.subClashRemoteDNS, sub),

		subTemplateCache:     map[string]*cachedSubTemplate{},
		releaseSettingsCache: releaseSettingsCache,

		rateLimiter:       config.rateLimiter,
		trustedProxyCIDRs: config.trustedProxyCIDRs,
	}
	a.initRouter(g)
	return a
}

// initRouter registers HTTP routes for subscription links and JSON endpoints
// on the provided router group.
func (a *SUBController) initRouter(g *gin.RouterGroup) {
	// Static assets mount on the engine outside this group: cheap, no DB reads, intentionally unguarded.
	g.Use(subRateLimitGuard(a.rateLimiter, a.trustedProxyCIDRs))
	gLink := g.Group(a.subPath, setNoCacheHeaders)
	gLink.GET(":subid", a.subs)
	gLink.HEAD(":subid", a.subs)
	gLink.GET(":subid/hwid-status", a.hwidStatus)
	gLink.HEAD(":subid/hwid-status", a.hwidStatus)
	gLink.GET(":subid/probe", a.subProbe)
	gLink.HEAD(":subid/probe", a.subProbe)
	gLink.POST(":subid/feedback", a.subFeedback)
	jsonRouteRegistered := false
	if a.subJsonPath != "" && !sameSubscriptionPath(a.subJsonPath, a.subPath) {
		gJson := g.Group(a.subJsonPath, setNoCacheHeaders)
		gJson.GET(":subid", a.subJsons)
		gJson.HEAD(":subid", a.subJsons)
		jsonRouteRegistered = true
	}
	if a.subClashPath != "" && !sameSubscriptionPath(a.subClashPath, a.subPath) && (!jsonRouteRegistered || !sameSubscriptionPath(a.subClashPath, a.subJsonPath)) {
		gClash := g.Group(a.subClashPath, setNoCacheHeaders)
		gClash.GET(":subid", a.subClashs)
		gClash.HEAD(":subid", a.subClashs)
		if sameSubscriptionPath(a.subClashPath, subMihomoPath) {
			// The configured Clash path already provides the full Mihomo profile.
		} else if owner := a.configuredSubscriptionPathOwner(subMihomoPath); owner != "" {
			logger.Warningf("Mihomo subscription alias %q is unavailable because it conflicts with the configured %s path", subMihomoPath, owner)
		} else {
			gMihomo := g.Group(subMihomoPath, setNoCacheHeaders)
			gMihomo.GET(":subid", a.subClashs)
			gMihomo.HEAD(":subid", a.subClashs)
		}
		if owner := a.configuredSubscriptionPathOwner(subClashLegacyPath); owner != "" {
			logger.Warningf("Legacy Clash subscription alias %q is unavailable because it conflicts with the configured %s path", subClashLegacyPath, owner)
		} else {
			gLegacy := g.Group(subClashLegacyPath, setNoCacheHeaders)
			gLegacy.GET(":subid", a.subClashLegacy)
			gLegacy.HEAD(":subid", a.subClashLegacy)
		}
	}
}

func sameSubscriptionPath(left, right string) bool {
	return strings.Trim(left, "/") == strings.Trim(right, "/")
}

func (a *SUBController) configuredSubscriptionPathOwner(candidate string) string {
	if sameSubscriptionPath(candidate, a.subPath) {
		return "raw subscription"
	}
	if a.subJsonPath != "" && sameSubscriptionPath(candidate, a.subJsonPath) {
		return "JSON subscription"
	}
	if a.subClashPath != "" && sameSubscriptionPath(candidate, a.subClashPath) {
		return "Clash subscription"
	}
	return ""
}

// maybeServeSubPage renders the HTML info page when the request comes from a
// browser (Accept: text/html) or explicitly asks for it (?html=1 or ?view=html).
// It reports whether the request was handled. The remark template's per-client
// info is for the content a client app imports — the raw subscription body. A
// browser viewing the HTML info page gets clean, name-only remarks (usage is
// shown in the page summary).
func (a *SUBController) maybeServeSubPage(c *gin.Context, format string) bool {
	accept := c.GetHeader("Accept")
	wantsHTML := strings.Contains(strings.ToLower(accept), "text/html") || c.Query("html") == "1" || strings.EqualFold(c.Query("view"), "html")
	if !wantsHTML {
		return false
	}
	c.Writer.Header().Set("Accept-CH", "Sec-CH-UA-Model, Sec-CH-UA-Platform, Sec-CH-UA-Platform-Version")
	a.recordBrowserDeviceHints(c, c.Param("subid"))
	page, ok := a.buildSubPageData(c)
	if !ok {
		return true
	}
	page.Format = format
	a.serveSubPage(c, page.BasePath, page)
	return true
}

func (a *SUBController) maybeServeSubInfo(c *gin.Context) bool {
	if !strings.EqualFold(c.Query("format"), "info") {
		return false
	}
	page, ok := a.buildSubPageData(c)
	if !ok {
		return true
	}
	info := a.subPageContext(page)
	delete(info, "links")
	delete(info, "subFormat")
	info["emails"] = dedupeEmails(page.Emails)
	c.JSON(http.StatusOK, info)
	return true
}

func (a *SUBController) buildSubPageData(c *gin.Context) (PageData, bool) {
	subId := c.Param("subid")
	_, host, _, hostHeader := a.subService.ResolveRequest(c)
	subReq := a.subService.ForRequest(host)
	subReq.SetClientIP(c.ClientIP())
	subReq.subscriptionBody = false
	subs, emails, lastOnline, traffic, err := subReq.getSubs(subId)
	if err != nil || subs == nil {
		writeSubError(c, err)
		return PageData{}, false
	}
	subURL, subJsonURL, subClashURL := subReq.BuildURLs(a.subPath, a.subJsonPath, a.subClashPath, subId)
	if !a.jsonEnabled {
		subJsonURL = ""
	}
	if !a.clashEnabled {
		subClashURL = ""
	}
	basePath, exists := c.Get("base_path")
	if !exists {
		basePath = "/"
	}
	basePathStr := basePath.(string)
	metadata := a.metadataForSubRequest(func() *SubService { return subReq }, subId, "")
	page := subReq.BuildPageData(subId, hostHeader, traffic, lastOnline, subs, emails, subURL, subJsonURL, subClashURL, basePathStr, metadata.Title, metadata.SupportURL)
	page.SubAnnounce = metadata.Announce
	page.DetectedIsp = subReq.detectedISP.Name
	page.DetectedIspFa = subReq.detectedISP.LabelFa
	page.IspBestRemark = subReq.ispBestRemark
	return page, true
}

func dedupeEmails(emails []string) []string {
	out := make([]string, 0, len(emails))
	seen := make(map[string]struct{}, len(emails))
	for _, email := range emails {
		if email == "" {
			continue
		}
		if _, dup := seen[email]; dup {
			continue
		}
		seen[email] = struct{}{}
		out = append(out, email)
	}
	return out
}

// effectiveClashAutoDetect returns the live Clash auto-detect and enabled flags.
// If they were already true at startup, it returns immediately; otherwise it
// checks persisted settings so auto-enabling Clash on inbound creation takes
// effect without a panel restart.
func (a *SUBController) effectiveClashAutoDetect() (bool, bool) {
	if a.subClashAutoDetect && a.clashEnabled {
		return true, true
	}
	if database.GetDB() == nil {
		return a.subClashAutoDetect, a.clashEnabled
	}
	var ss service.SettingService
	enabled := a.clashEnabled
	if !enabled {
		if v, err := ss.GetSubClashEnable(); err == nil && v {
			enabled = true
		}
	}
	autoDetect := a.subClashAutoDetect
	if !autoDetect {
		if v, err := ss.GetSubClashAutoDetect(); err == nil && v {
			autoDetect = true
		}
	}
	return autoDetect, enabled
}

// effectiveJsonAutoDetect mirrors effectiveClashAutoDetect for Xray JSON
// subscription auto-detection (e.g., auto-enabled when creating a MASQUE inbound).
func (a *SUBController) effectiveJsonAutoDetect() (bool, bool) {
	if a.jsonAutoDetect && a.jsonEnabled {
		return true, true
	}
	if database.GetDB() == nil {
		return a.jsonAutoDetect, a.jsonEnabled
	}
	var ss service.SettingService
	enabled := a.jsonEnabled
	if !enabled {
		if v, err := ss.GetSubJsonEnable(); err == nil && v {
			enabled = true
		}
	}
	autoDetect := a.jsonAutoDetect
	if !autoDetect {
		if v, err := ss.GetSubJsonAutoDetect(); err == nil && v {
			autoDetect = true
		}
	}
	return autoDetect, enabled
}

// subs handles HTTP requests for subscription links, returning either HTML page or base64-encoded subscription data.
func (a *SUBController) subs(c *gin.Context) {
	userAgent := c.GetHeader("User-Agent")
	if a.maybeServeSubInfo(c) {
		logSubscriptionRoute(userAgent, "info")
		return
	}
	if a.maybeServeSubPage(c, subPageFormatRaw) {
		logSubscriptionRoute(userAgent, "html")
		return
	}
	clashAutoDetect, clashEnabled := a.effectiveClashAutoDetect()
	jsonAutoDetect, jsonEnabled := a.effectiveJsonAutoDetect()
	format := hwidLinks
	if shouldAutoServeClash(clashAutoDetect, clashEnabled, false, userAgent, a.clashUserAgent) {
		format = hwidClash
	} else if shouldAutoServeJson(jsonAutoDetect, jsonEnabled, false, userAgent, a.jsonUserAgent) {
		format = hwidJSONArray
	}
	if !a.enforceHwid(c, format) {
		return
	}
	if format == hwidClash && a.serveClashBody(c, false, false) {
		a.recordSubscriptionFetch(c)
		logSubscriptionRoute(userAgent, "clash")
		return
	}
	if shouldAutoServeJson(jsonAutoDetect, jsonEnabled, false, userAgent, a.jsonUserAgent) && a.serveJsonBody(c, true, "application/json; charset=utf-8", false) {
		a.recordSubscriptionFetch(c)
		logSubscriptionRoute(userAgent, "json")
		return
	}
	logSubscriptionRoute(userAgent, "raw")
	subId := c.Param("subid")
	scheme, host, hostWithPort, _ := a.subService.ResolveRequest(c)
	subReq := a.subService.ForRequest(host)
	subReq.SetClientIP(c.ClientIP())
	subReq.subscriptionBody = true
	subs, _, _, traffic, err := subReq.getSubs(subId)
	if err != nil || subs == nil {
		writeSubError(c, err)
	} else {
		var result strings.Builder
		for _, sub := range subs {
			result.WriteString(sub)
			result.WriteString("\n")
		}

		// Add headers
		header := subReq.subscriptionUserinfo(traffic)
		metadata := a.metadataForSubRequest(func() *SubService { return subReq }, subId, builtinProfileURL(c, scheme, hostWithPort))
		a.ApplyCommonHeaders(c, header, a.updateInterval, metadata.Title, metadata.SupportURL, metadata.ProfileURL, metadata.Announce, a.subEnableRouting, a.subRoutingRules, a.subHideSettings)

		// Incy's profile rides the raw body; other clients must not see that line (#6062).
		if IsIncyClient(userAgent) && a.subIncyEnableRouting && a.subIncyRoutingRules != "" {
			incyRules, _, err := resolveIncyRoutingSource(a.subIncyRoutingRules)
			if err == nil && strings.TrimSpace(incyRules) != "" {
				result.WriteString(incyRules)
				result.WriteString("\n")
				// INCY ranks a Routing header above a body line, so the shared
				// profile must not override INCY's own one here.
				c.Writer.Header().Del("Routing")
			}
		}

		if a.subEncrypt {
			c.String(200, base64.StdEncoding.EncodeToString([]byte(result.String())))
		} else {
			c.String(200, result.String())
		}
		a.recordSubscriptionFetch(c)
	}
}

func (a *SUBController) recordSubscriptionFetch(c *gin.Context) {
	if c.Request == nil || c.Request.Method != http.MethodGet || c.Writer.Status() != http.StatusOK {
		return
	}
	subId := c.Param("subid")
	if err := a.subService.RecordSubscriptionFetch(subId); err != nil {
		logger.Warning("Failed to record subscription fetch:", err)
	}
	clientIP := strings.TrimSpace(c.ClientIP())
	ua := c.Request.UserAgent()
	evStore := insight.DefaultEventStore()
	// Associate detected client app with every subscriber email sharing subId so
	// app attribution survives mobile IP rotation and enriches remote-node events.
	if subId != "" && ua != "" {
		deviceOS := c.GetHeader("X-Device-OS")
		osVer := c.GetHeader("X-Ver-OS")
		deviceModel := c.GetHeader("X-Device-Model")
		if db := database.GetDB(); db != nil {
			var emails []string
			_ = db.Table("clients").Where("sub_id = ?", subId).Pluck("email", &emails).Error
			for _, em := range emails {
				if em = strings.TrimSpace(em); em != "" {
					evStore.RecordClientApp(em, clientIP, ua)
					evStore.RecordClientDevice(em, clientIP, ua, deviceOS, osVer, deviceModel)
				}
			}
		}
	}
	if clientIP != "" {
		isp := insight.DefaultResolver().Lookup(clientIP)
		if isp.LineType != "private" {
			evStore.ObserveSubFetch(clientIP, subId, ua, isp, time.Now())
		}
	}
}

func shouldAutoServeClash(autoDetect, clashEnabled, wantsHTML bool, userAgent string, userAgentRegex *regexp.Regexp) bool {
	return shouldAutoServeFormat(autoDetect, clashEnabled, wantsHTML, userAgent, userAgentRegex)
}

func shouldAutoServeJson(autoDetect, jsonEnabled, wantsHTML bool, userAgent string, userAgentRegex *regexp.Regexp) bool {
	return shouldAutoServeFormat(autoDetect, jsonEnabled, wantsHTML, userAgent, userAgentRegex)
}

func shouldAutoServeFormat(autoDetect, formatEnabled, wantsHTML bool, userAgent string, userAgentRegex *regexp.Regexp) bool {
	if !autoDetect || !formatEnabled || wantsHTML || userAgentRegex == nil {
		return false
	}
	return userAgentRegex.MatchString(userAgent)
}

func logSubscriptionRoute(userAgent, branch string) {
	logger.Debugf("Subscription request routed: branch=%s user_agent=%q", branch, sanitizeUserAgentForLog(userAgent))
}

func sanitizeUserAgentForLog(userAgent string) string {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, userAgent)
	runes := []rune(clean)
	if len(runes) > 512 {
		return string(runes[:512])
	}
	return clean
}

func compileUserAgentRegex(name, pattern, defaultPattern string) *regexp.Regexp {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		pattern = strings.TrimSpace(defaultPattern)
	}
	if pattern == "" {
		return nil
	}
	compiled, err := regexp.Compile(pattern)
	if err == nil {
		return compiled
	}
	logger.Warningf("Invalid %s User-Agent regex %q; falling back to default %q: %v", name, pattern, defaultPattern, err)
	if strings.TrimSpace(defaultPattern) == "" {
		return nil
	}
	return regexp.MustCompile(defaultPattern)
}

// serveSubPage renders internal/web/dist/subpage.html for the current subscription
// request. The Vite-built SPA reads window.__SUB_PAGE_DATA__ on mount —
// we inject that here, along with window.X_UI_BASE_PATH so the
// page's static asset references resolve correctly when the panel runs
// behind a URL prefix.
func (a *SUBController) serveSubPage(c *gin.Context, basePath string, page PageData) {
	var body []byte
	if diskBody, diskErr := os.ReadFile("internal/web/dist/subpage.html"); diskErr == nil {
		body = diskBody
	} else {
		readBody, err := fs.ReadFile(distFS, "dist/subpage.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "missing embedded subpage")
			return
		}
		body = readBody
	}

	// Vite emits absolute asset URLs (`/assets/...`); when the panel is
	// installed under a custom URL prefix, rewrite them so the bundle
	// loads from `<basePath>assets/...` where the static handler is
	// actually mounted.
	if basePath != "/" && basePath != "" {
		body = bytes.ReplaceAll(body, []byte(`src="/assets/`), []byte(`src="`+basePath+`assets/`))
		body = bytes.ReplaceAll(body, []byte(`href="/assets/`), []byte(`href="`+basePath+`assets/`))
	}

	subData := a.subPageContext(page)

	// When an admin has configured a custom subscription theme, render it
	// instead of the default SPA. We render into a buffer first so a template
	// that fails mid-execution can't leave a partially-written (corrupt)
	// response — on any error we log and fall through to the default page.
	if themeDir, _ := a.settingService.GetSubThemeDir(); themeDir != "" {
		if tmpl, err := a.loadSubTemplate(themeDir); err != nil {
			logger.Error("sub: custom template parse failed, using default page:", err)
		} else if tmpl == nil {
			logger.Warning("sub: subThemeDir set but no usable template found, using default page:", themeDir)
		} else {
			var buf bytes.Buffer
			if execErr := tmpl.Execute(&buf, subData); execErr != nil {
				logger.Error("sub: custom template execution failed, using default page:", execErr)
			} else {
				out := injectCustomThemeFeedbackWidget(buf.Bytes())
				c.Data(http.StatusOK, "text/html; charset=utf-8", out)
				return
			}
		}
	}

	subDataJSON, err := json.Marshal(subData)
	if err != nil {
		subDataJSON = []byte("{}")
	}

	// Defense-in-depth string-escape for the basePath embed — admin-
	// controlled but cheap to harden.
	jsEscape := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"\n", `\n`,
		"\r", `\r`,
		"<", `<`,
		">", `>`,
		"&", `&`,
	)
	escapedBase := jsEscape.Replace(basePath)

	inject := []byte(`<script>window.X_UI_BASE_PATH="` + escapedBase + `";` +
		`window.__SUB_PAGE_DATA__=` + string(subDataJSON) + `;</script></head>`)
	out := bytes.Replace(body, []byte("</head>"), inject, 1)

	c.Data(http.StatusOK, "text/html; charset=utf-8", out)
}

// subPageContext builds the shared view-model map: the template context for
// custom sub themes, the window.__SUB_PAGE_DATA__ payload the SPA reads, and
// (without links) the ?format=info JSON body. The panel's "Calendar Type"
// setting decides whether dates render Gregorian or Jalali — surfaced here so
// consumers match the rest of the panel without a round-trip.
func (a *SUBController) subPageContext(page PageData) map[string]any {
	datepicker, _ := a.settingService.GetDatepicker()
	if datepicker == "" {
		datepicker = "gregorian"
	}
	subUpdates, _ := a.settingService.GetSubUpdates()
	updateHours, _ := strconv.Atoi(subUpdates)

	return map[string]any{
		"sId":           page.SId,
		"enabled":       page.Enabled,
		"isOnline":      page.IsOnline,
		"download":      page.Download,
		"upload":        page.Upload,
		"total":         page.Total,
		"used":          page.Used,
		"remained":      page.Remained,
		"expire":        page.Expire,
		"lastOnline":    page.LastOnline,
		"downloadByte":  page.DownloadByte,
		"uploadByte":    page.UploadByte,
		"totalByte":     page.TotalByte,
		"subUrl":        page.SubUrl,
		"subJsonUrl":    page.SubJsonUrl,
		"subClashUrl":   page.SubClashUrl,
		"subFormat":     page.Format,
		"subTitle":      page.SubTitle,
		"subSupportUrl": page.SubSupportUrl,
		"subUpdates":    updateHours,
		"links":         page.Result,
		"emails":        page.Emails,
		"datepicker":    datepicker,
		"announce":      page.SubAnnounce,
		"detectedIsp":   page.DetectedIsp,
		"detectedIspFa": page.DetectedIspFa,
		"ispBestRemark": page.IspBestRemark,
	}
}

func (a *SUBController) enforceHwid(c *gin.Context, format hwidResponseFormat) bool {
	result, err := a.clientService.EnforceHwidForSubID(c.Param("subid"), service.HwidRequest{
		Hwid:        c.GetHeader("X-HWID"),
		UserAgent:   c.GetHeader("User-Agent"),
		DeviceOS:    c.GetHeader("X-Device-OS"),
		OsVersion:   c.GetHeader("X-Ver-OS"),
		DeviceModel: c.GetHeader("X-Device-Model"),
	})
	if err != nil {
		writeSubError(c, err)
		return false
	}
	if !result.Allowed {
		a.writeHwidRejection(c, result, format)
		return false
	}
	applyHwidHeaders(c, result)
	return true
}

func applyHwidHeaders(c *gin.Context, result service.HwidGateResult) {
	if result.Active {
		c.Header("X-Hwid-Active", "true")
	}
	if result.Blocked {
		c.Header("X-Hwid-Blocked", "true")
	}
	if result.NotSupported {
		c.Header("X-Hwid-Not-Supported", "true")
	}
	if result.LimitReached {
		c.Header("X-Hwid-Limit", "true")
	}
	if result.MaxDevicesReached {
		c.Header("X-Hwid-Max-Devices-Reached", "true")
	}
}

// hwidStatus serves read-only device-slot counters for a subscription. It
// deliberately skips enforceHwid: asking about slots must not consume one.
func (a *SUBController) hwidStatus(c *gin.Context) {
	status, found, err := a.clientService.HwidSlotStatusForSubID(c.Param("subid"))
	if err != nil || !found {
		writeSubError(c, err)
		return
	}
	c.JSON(http.StatusOK, status)
}

// setNoCacheHeaders runs on every subscription route group: each one serves a per-subscriber body
// with live traffic, expiry and routing headers that no cache may keep.
func setNoCacheHeaders(c *gin.Context) {
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")
}

// loadSubTemplate returns the parsed custom subscription template located in
// themeDir, preferring sub.html over index.html. Parsed templates are cached and
// only re-parsed when the underlying file's modification time changes, so admin
// edits are picked up without paying a disk read + HTML parse on every request.
//
// It returns (nil, nil) when themeDir is not a usable directory or contains no
// template file — the caller should fall back to the default page. A non-nil
// error means a template file exists but failed to parse.
func (a *SUBController) loadSubTemplate(themeDir string) (*template.Template, error) {
	info, err := os.Stat(themeDir)
	if err != nil || !info.IsDir() {
		return nil, nil
	}

	templatePath := filepath.Join(themeDir, "index.html")
	if _, err := os.Stat(filepath.Join(themeDir, "sub.html")); err == nil {
		templatePath = filepath.Join(themeDir, "sub.html")
	}

	fi, err := os.Stat(templatePath)
	if err != nil {
		return nil, nil
	}
	modTime := fi.ModTime()

	a.subTemplateMu.RLock()
	cached := a.subTemplateCache[templatePath]
	a.subTemplateMu.RUnlock()
	if cached != nil && cached.modTime.Equal(modTime) {
		return cached.tmpl, nil
	}

	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return nil, err
	}

	a.subTemplateMu.Lock()
	a.subTemplateCache[templatePath] = &cachedSubTemplate{tmpl: tmpl, modTime: modTime}
	a.subTemplateMu.Unlock()
	return tmpl, nil
}

// subJsons handles HTTP requests for JSON subscription configurations. The
// device limit is enforced on every body route, ?view=raw included (#GHSA-7ww3).
func (a *SUBController) subJsons(c *gin.Context) {
	if _, enabled := a.effectiveJsonAutoDetect(); !enabled {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	if strings.EqualFold(c.Query("view"), "raw") {
		if !a.enforceHwid(c, hwidJSON) {
			return
		}
		if !a.serveJsonBody(c, a.jsonAlwaysArray, "application/json; charset=utf-8", true) {
			writeSubError(c, nil)
		}
		a.recordSubscriptionFetch(c)
		return
	}
	if a.maybeServeSubPage(c, subPageFormatJSON) {
		return
	}
	if !a.enforceHwid(c, hwidJSON) {
		return
	}
	a.serveJson(c, a.jsonAlwaysArray, "text/plain; charset=utf-8")
}

func (a *SUBController) serveJson(c *gin.Context, alwaysReturnArray bool, contentType string) {
	if !a.serveJsonBody(c, alwaysReturnArray, contentType, false) {
		writeSubError(c, nil)
	}
	a.recordSubscriptionFetch(c)
}

func (a *SUBController) serveJsonBody(c *gin.Context, alwaysReturnArray bool, contentType string, rawDownload bool) bool {
	subId := c.Param("subid")
	scheme, host, hostWithPort, _ := a.subService.ResolveRequest(c)
	jsonSub, header, err := a.subJsonService.GetJsonForIPWithProbe(subId, host, c.ClientIP(), a.resolveRequestProbeURL(c, subId), alwaysReturnArray)
	if err != nil {
		writeSubError(c, err)
		return true
	}
	if len(jsonSub) == 0 && header == "" {
		return false
	}
	var subReq *SubService
	metadata := a.metadataForSubRequest(func() *SubService {
		if subReq == nil {
			subReq = a.subService.ForRequest(host)
		}
		return subReq
	}, subId, builtinProfileURL(c, scheme, hostWithPort))
	a.ApplyCommonHeaders(c, header, a.updateInterval, metadata.Title, metadata.SupportURL, metadata.ProfileURL, metadata.Announce, a.subEnableRouting, a.subRoutingRules, a.subHideSettings)
	if rawDownload {
		c.Writer.Header().Set("Content-Disposition", `attachment; filename="subscription.json"`)
	}

	c.Data(200, contentType, []byte(jsonSub))
	return true
}

func (a *SUBController) subClashs(c *gin.Context) {
	a.subClash(c, false)
}

func (a *SUBController) subClashLegacy(c *gin.Context) {
	a.subClash(c, true)
}

func (a *SUBController) subClash(c *gin.Context, legacy bool) {
	if _, enabled := a.effectiveClashAutoDetect(); !enabled {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	if strings.EqualFold(c.Query("view"), "raw") {
		if !a.enforceHwid(c, hwidClash) {
			return
		}
		if !a.serveClashBody(c, true, legacy) {
			writeSubError(c, nil)
		}
		a.recordSubscriptionFetch(c)
		return
	}
	if a.maybeServeSubPage(c, subPageFormatClash) {
		return
	}
	if !a.enforceHwid(c, hwidClash) {
		return
	}
	if !a.serveClashBody(c, false, legacy) {
		writeSubError(c, nil)
	}
	a.recordSubscriptionFetch(c)
}

func (a *SUBController) serveClashBody(c *gin.Context, rawDownload bool, legacy bool) bool {
	subId := c.Param("subid")
	scheme, host, hostWithPort, _ := a.subService.ResolveRequest(c)
	var clashSub, header string
	var err error
	if legacy {
		clashSub, header, err = a.subClashService.GetClashLegacyForIP(subId, host, c.ClientIP())
	} else {
		clashSub, header, err = a.subClashService.GetClashForIPWithProbe(subId, host, c.ClientIP(), a.resolveRequestProbeURL(c, subId))
	}
	if err != nil {
		if errors.Is(err, errNoLegacyClashProxies) {
			c.String(http.StatusUnprocessableEntity, err.Error())
			return true
		}
		writeSubError(c, err)
		return true
	}
	if len(clashSub) == 0 && header == "" {
		return false
	}
	var subReq *SubService
	metadata := a.metadataForSubRequest(func() *SubService {
		if subReq == nil {
			subReq = a.subService.ForRequest(host)
		}
		return subReq
	}, subId, builtinProfileURL(c, scheme, hostWithPort))
	a.ApplyCommonHeaders(c, header, a.updateInterval, metadata.Title, metadata.SupportURL, metadata.ProfileURL, metadata.Announce, a.subEnableRouting, a.subRoutingRules, a.subHideSettings)
	if rawDownload {
		c.Writer.Header().Set("Content-Disposition", `attachment; filename="subscription.yaml"`)
	} else if metadata.Title != "" {
		// Clash clients commonly use Content-Disposition to choose the imported profile name.
		c.Writer.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename*=UTF-8''%s`, url.PathEscape(metadata.Title)))
	}
	c.Data(200, "application/yaml; charset=utf-8", []byte(clashSub))
	return true
}

func builtinProfileURL(c *gin.Context, scheme, hostWithPort string) string {
	// Drop download/format selectors so the opt-in link always opens the HTML page.
	return fmt.Sprintf("%s://%s%s?html=1", scheme, hostWithPort, c.Request.URL.EscapedPath())
}

// ApplyCommonHeaders sets common HTTP headers for subscription responses including user info, update interval, and profile title.
func (a *SUBController) ApplyCommonHeaders(
	c *gin.Context,
	header,
	updateInterval,
	profileTitle string,
	profileSupportUrl string,
	profileUrl string,
	profileAnnounce string,
	profileEnableRouting bool,
	profileRoutingRules string,
	profileHideSettings bool,
) {
	// Adaptive Sub Update Interval & Notify Sub Update:
	// 1. If admin triggered Notify Sub Update within the last 24h -> 1h interval + announce banner.
	// 2. Else if subscriber's ISP currently shows degraded/blocked paths -> 1h interval.
	// 3. Else -> admin's normal configured updateInterval.
	effectiveInterval := updateInterval
	effectiveAnnounce := profileAnnounce
	if isSubNotifyWindowActive() {
		effectiveInterval = "1"
		if effectiveAnnounce == "" {
			effectiveAnnounce = "⚡ Updated server configs are ready — please refresh your subscription."
		}
	}
	if effectiveInterval != "1" && c != nil && c.Request != nil && isClientISPDegraded(c.ClientIP()) {
		effectiveInterval = "1"
	}

	c.Writer.Header().Set("Subscription-Userinfo", header)
	c.Writer.Header().Set("Profile-Update-Interval", effectiveInterval)
	if c != nil && c.Request != nil {
		if prof := resolveClientIspProfile(c.ClientIP()); prof != nil {
			c.Writer.Header().Set("X-Mikrozia-ISP-Profile", prof.Name)
		}
	}

	// Basics
	if profileTitle != "" {
		c.Writer.Header().Set("Profile-Title", "base64:"+base64.StdEncoding.EncodeToString([]byte(profileTitle)))
	}
	if profileSupportUrl != "" {
		c.Writer.Header().Set("Support-Url", profileSupportUrl)
	}
	if profileUrl != "" {
		c.Writer.Header().Set("Profile-Web-Page-Url", profileUrl)
	}
	if effectiveAnnounce != "" {
		c.Writer.Header().Set("Announce", "base64:"+base64.StdEncoding.EncodeToString([]byte(effectiveAnnounce)))
	}

	// The Happ tab is Happ-only, so INCY reads it as blank and gets the shared
	// JSON profile instead; INCY takes a routing link of any scheme (#6062).
	incyClient := c.Request != nil && IsIncyClient(c.GetHeader("User-Agent"))
	if incyClient {
		profileEnableRouting, profileRoutingRules = false, ""
	}
	rules, remote, routingErr := resolveRoutingSource(remoteRoutingHapp, profileRoutingRules)
	if strings.TrimSpace(profileRoutingRules) == "" {
		// Happ/INCY fetch the geo files the baked rules reference through this
		// header; unlike the documents, it keeps the profile's own DNS servers.
		rules, remote, routingErr = jsonRoutingHeaderSource(a.subJsonRoutingRules), false, nil
	}
	// The off values undo a previously pushed setting, so they ride the same
	// opt-in as every other Happ header rather than reaching every Happ client.
	happManaged := a.happConfig.AutoDetect && c.Request != nil && IsHappClient(c.GetHeader("User-Agent"))
	if profileEnableRouting {
		c.Writer.Header().Set("Routing-Enable", "true")
	} else if happManaged {
		c.Writer.Header().Set("Routing-Enable", "0")
	}
	if (routingErr == nil || !remote) && strings.TrimSpace(rules) != "" {
		c.Writer.Header().Set("Routing", rules)
	}
	if profileHideSettings {
		c.Writer.Header().Set("Hide-Settings", "1")
	} else if happManaged {
		c.Writer.Header().Set("Hide-Settings", "0")
	}

	ApplyHappHeaders(c, a.happConfig, happManaged)
	ApplyIncyHeaders(c, a.incyConfig, a.incyConfig.AutoDetect && incyClient)

	if c.Request != nil && IsKaringClient(c.GetHeader("User-Agent")) {
		if profileTitle != "" {
			c.Writer.Header().Set("isp-name", url.PathEscape(profileTitle))
		}
		if profileUrl != "" {
			c.Writer.Header().Set("isp-url", profileUrl)
		}
		if profileSupportUrl != "" {
			c.Writer.Header().Set("isp-faq", profileSupportUrl)
		}
	}
}

// IsKaringClient reports whether the subscription User-Agent belongs to the Karing client app.
func IsKaringClient(userAgent string) bool {
	return strings.Contains(strings.ToLower(userAgent), "karing")
}

// injectCustomThemeFeedbackWidget appends a lightweight, self-contained 1-click
// "Report Issue / Best Config" button to custom disk subscription themes (such
// as aurora-bento) unless the theme already wires its own /feedback endpoint.
// All dynamic server fields are rendered via textContent (never innerHTML).
func injectCustomThemeFeedbackWidget(html []byte) []byte {
	lower := bytes.ToLower(html)
	if bytes.Contains(lower, []byte("/feedback")) {
		return html
	}
	idx := bytes.LastIndex(lower, []byte("</body>"))
	if idx < 0 {
		return html
	}
	const widget = `
<style id="mkz-fb-style">
#mkz-fb-wrap{position:fixed;bottom:18px;inset-inline-end:18px;z-index:9999;font-family:inherit;max-width:340px}
#mkz-fb-actions{display:flex;align-items:center;gap:8px;flex-wrap:wrap;justify-content:flex-end}
#mkz-fb-btn,#mkz-ping-btn{display:inline-flex;align-items:center;gap:6px;padding:10px 14px;border-radius:999px;border:1px solid rgba(255,255,255,.18);color:#fff;font-size:13px;font-weight:600;cursor:pointer;box-shadow:0 8px 24px rgba(15,23,42,.35);transition:transform .15s,opacity .15s}
#mkz-fb-btn{background:linear-gradient(135deg,#0ea5e9,#6366f1)}
#mkz-ping-btn{background:rgba(15,23,42,.88);backdrop-filter:blur(8px)}
#mkz-fb-btn:hover,#mkz-ping-btn:hover{transform:translateY(-1px)}
#mkz-fb-btn:disabled,#mkz-ping-btn:disabled{opacity:.65;cursor:wait}
#mkz-fb-card{margin-top:8px;padding:12px 14px;border-radius:14px;background:rgba(15,23,42,.94);color:#f8fafc;border:1px solid rgba(148,163,184,.25);box-shadow:0 12px 32px rgba(0,0,0,.45);font-size:12.5px;line-height:1.5;backdrop-filter:blur(10px);display:none}
#mkz-fb-card.open{display:block}
#mkz-fb-head{display:flex;justify-content:space-between;align-items:center;gap:8px;margin-bottom:6px;font-weight:700}
#mkz-fb-close{background:none;border:none;color:#94a3b8;font-size:16px;cursor:pointer;padding:0 4px}
#mkz-fb-best{margin-top:8px;padding:8px 10px;border-radius:10px;background:rgba(16,185,129,.14);border:1px solid rgba(16,185,129,.35);display:none}
#mkz-fb-copy{margin-top:8px;width:100%;padding:7px 10px;border-radius:8px;border:none;background:#10b981;color:#fff;font-weight:600;font-size:12px;cursor:pointer}
</style>
<div id="mkz-fb-wrap">
  <div id="mkz-fb-actions">
    <button id="mkz-ping-btn" type="button"></button>
    <button id="mkz-fb-btn" type="button"></button>
  </div>
  <div id="mkz-fb-card" role="status" aria-live="polite">
    <div id="mkz-fb-head"><span id="mkz-fb-title"></span><button id="mkz-fb-close" type="button" aria-label="Close">&times;</button></div>
    <div id="mkz-fb-msg"></div>
    <div id="mkz-fb-best"><div id="mkz-fb-remark"></div><button id="mkz-fb-copy" type="button"></button></div>
  </div>
</div>
<script id="mkz-fb-script">(function(){
var rtl=(document.documentElement.dir||'').toLowerCase()==='rtl'||/^fa/i.test(document.documentElement.lang||'');
var T=rtl?{
  btn:'⚡ گزارش قطعی / بهترین کانفیگ',
  pingBtn:'📶 تست پینگ',
  pingBusy:'در حال تست...',
  pingFail:'پاسخ دریافت نشد',
  pingGreat:'عالی',
  pingGood:'خوب',
  pingSlow:'کند',
  busy:'در حال بررسی اپراتور شما...',
  title:'گزارش ثبت شد',
  err:'ارسال گزارش ناموفق بود. لطفاً دوباره تلاش کنید.',
  ok:'گزارش شما برای بهینه\u200cسازی مسیر اپراتور ثبت شد.',
  ispPrefix:'اپراتور: ',
  bestPrefix:'بهترین کانفیگ فعلی: ',
  copy:'کپی بهترین کانفیگ',
  copied:'کپی شد ✓'
}:{
  btn:'⚡ Report Issue / Best Config',
  pingBtn:'📶 Ping Test',
  pingBusy:'Testing...',
  pingFail:'Unreachable',
  pingGreat:'Great',
  pingGood:'Good',
  pingSlow:'Slow',
  busy:'Checking your ISP...',
  title:'Feedback Recorded',
  err:'Could not submit feedback. Please try again.',
  ok:'Your report was recorded to optimize routing for your ISP.',
  ispPrefix:'ISP: ',
  bestPrefix:'Healthiest config now: ',
  copy:'Copy Best Config',
  copied:'Copied ✓'
};
var btn=document.getElementById('mkz-fb-btn'),pingBtn=document.getElementById('mkz-ping-btn'),card=document.getElementById('mkz-fb-card'),
    title=document.getElementById('mkz-fb-title'),msg=document.getElementById('mkz-fb-msg'),
    bestBox=document.getElementById('mkz-fb-best'),remark=document.getElementById('mkz-fb-remark'),
    copyBtn=document.getElementById('mkz-fb-copy'),closeBtn=document.getElementById('mkz-fb-close');
if(!btn||!card)return;
btn.textContent=T.btn;
if(pingBtn)pingBtn.textContent=T.pingBtn;
title.textContent=T.title;
copyBtn.textContent=T.copy;
var bestLink='';
closeBtn.addEventListener('click',function(){card.classList.remove('open');});
if(pingBtn){
  pingBtn.addEventListener('click',function(){
    pingBtn.disabled=true;pingBtn.textContent=T.pingBusy;
    var probeUrl=window.location.pathname.replace(/\/+$/,'')+'/probe';
    var samples=[];
    var run=function(n){
      if(n<=0){
        if(!samples.length){pingBtn.textContent=T.pingFail;}
        else{
          samples.sort(function(a,b){return a-b;});
          var ms=Math.round(samples[Math.floor(samples.length/2)]);
          var q=ms<120?T.pingGreat:(ms<250?T.pingGood:T.pingSlow);
          pingBtn.textContent='📶 '+ms+' ms ('+q+')';
        }
        pingBtn.disabled=false;
        return;
      }
      var t0=performance.now();
      fetch(probeUrl,{method:'HEAD',cache:'no-store'})
        .then(function(r){if(r.ok||r.status===204)samples.push(performance.now()-t0);})
        .catch(function(){})
        .finally(function(){run(n-1);});
    };
    run(3);
  });
}
copyBtn.addEventListener('click',function(){
  if(!bestLink)return;
  if(navigator.clipboard&&navigator.clipboard.writeText){
    navigator.clipboard.writeText(bestLink).then(function(){copyBtn.textContent=T.copied;setTimeout(function(){copyBtn.textContent=T.copy;},2000);});
  }
});
btn.addEventListener('click',function(){
  btn.disabled=true;btn.textContent=T.busy;
  var url=window.location.pathname.replace(/\/+$/,'')+'/feedback';
  fetch(url,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({reason:'user_report'})})
    .then(function(r){return r.json();})
    .then(function(d){
      card.classList.add('open');
      if(!d||!d.ok){msg.textContent=T.err;bestBox.style.display='none';return;}
      msg.textContent=d.ispName?(T.ispPrefix+d.ispName+' — '+T.ok):T.ok;
      if(d.bestLink){
        bestLink=d.bestLink;
        remark.textContent=T.bestPrefix+(d.bestRemark||'');
        bestBox.style.display='block';
      }else{bestBox.style.display='none';}
    })
    .catch(function(){card.classList.add('open');msg.textContent=T.err;bestBox.style.display='none';})
    .finally(function(){btn.disabled=false;btn.textContent=T.btn;});
});
})();</script>`
	out := make([]byte, 0, len(html)+len(widget))
	out = append(out, html[:idx]...)
	out = append(out, widget...)
	out = append(out, html[idx:]...)
	return out
}
