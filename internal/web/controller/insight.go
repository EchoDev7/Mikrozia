package controller

import (
	"context"
	"strconv"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/web/service"

	"github.com/gin-gonic/gin"
)

// InsightController exposes Mikrozia Insight endpoints for the ISP Health
// Matrix, manual on-demand collection, and multi-node rollup export.
type InsightController struct {
	ispHealthService service.IspHealthService
}

func NewInsightController(g *gin.RouterGroup) *InsightController {
	c := &InsightController{}
	c.initRouter(g)
	return c
}

func (a *InsightController) initRouter(g *gin.RouterGroup) {
	g.GET("/matrix", a.getMatrix)
	g.GET("/cell-detail", a.getCellDetail)
	g.GET("/blueprints", a.getBlueprints)
	g.GET("/alerts", a.getAlerts)
	g.GET("/sub-preview", a.getSubPreview)
	g.GET("/sub-inspect", a.inspectSubForISP)
	g.GET("/user-lookup", a.lookupUserHealth)
	g.GET("/performance-audit", a.getPerformanceAudit)
	g.POST("/performance-audit/fix", a.applyPerformanceAuditFix)
	g.GET("/isp-profiles", a.getIspProfiles)
	g.POST("/isp-profiles", a.saveIspProfiles)
	g.GET("/settings", a.getInsightSettings)
	g.POST("/settings", a.saveInsightSettings)
	g.POST("/notify-sub-update", a.notifySubUpdate)
	g.POST("/apply-blueprint", a.applyBlueprint)
	g.POST("/rotate-inbound", a.rotateInbound)
	g.POST("/reset-telemetry", a.resetTelemetry)
	g.POST("/collect", a.collectNow)
	g.GET("/node-export", a.exportLocalBuckets)
	g.GET("/node-events", a.exportLocalEvents)
}

func (a *InsightController) getMatrix(c *gin.Context) {
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))
	transport := c.DefaultQuery("transport", "all")
	country := c.DefaultQuery("country", "all")
	includeScanners := c.Query("includeScanners") == "true"

	matrix, err := a.ispHealthService.GetMatrixFiltered(hours, transport, country, includeScanners)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, matrix, nil)
}

func (a *InsightController) getCellDetail(c *gin.Context) {
	nodeId, _ := strconv.Atoi(c.DefaultQuery("nodeId", "0"))
	inboundId, _ := strconv.Atoi(c.DefaultQuery("inboundId", "0"))
	asn, _ := strconv.Atoi(c.DefaultQuery("asn", "0"))
	ispName := c.Query("ispName")
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))

	detail, err := a.ispHealthService.GetCellDetail(nodeId, inboundId, asn, ispName, hours)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, detail, nil)
}

func (a *InsightController) getBlueprints(c *gin.Context) {
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "168"))
	asn, _ := strconv.Atoi(c.DefaultQuery("asn", "0"))
	bp, err := a.ispHealthService.GetBlueprints(hours, asn)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, bp, nil)
}

func (a *InsightController) getAlerts(c *gin.Context) {
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "6"))
	res, err := a.ispHealthService.GetAlertsAndProbing(hours)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, res, nil)
}

func (a *InsightController) applyBlueprint(c *gin.Context) {
	var req service.ApplyBlueprintRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.applyFailed"), err)
		return
	}
	res, err := a.ispHealthService.ApplyBlueprint(req)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.applyFailed"), err)
		return
	}
	jsonObj(c, res, nil)
}

func (a *InsightController) collectNow(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 12*time.Second)
	defer cancel()

	res := a.ispHealthService.CollectLocal(ctx)
	res.NodesSynced = a.ispHealthService.SyncRemoteNodes(ctx, 24)
	jsonObj(c, res, nil)
}

func (a *InsightController) exportLocalBuckets(c *gin.Context) {
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))
	buckets, err := a.ispHealthService.ExportLocalBuckets(hours)
	if err != nil {
		jsonMsg(c, "export failed", err)
		return
	}
	jsonObj(c, buckets, nil)
}

func (a *InsightController) exportLocalEvents(c *gin.Context) {
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "300"))
	events, err := a.ispHealthService.ExportLocalEvents(hours, limit)
	if err != nil {
		jsonMsg(c, "export events failed", err)
		return
	}
	jsonObj(c, events, nil)
}

func (a *InsightController) getSubPreview(c *gin.Context) {
	asn, _ := strconv.Atoi(c.DefaultQuery("asn", "0"))
	ispName := c.Query("ispName")
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))
	res, err := a.ispHealthService.GetSubPreview(asn, ispName, hours)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, res, nil)
}

func (a *InsightController) lookupUserHealth(c *gin.Context) {
	q := c.Query("q")
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))
	res, err := a.ispHealthService.LookupUserHealth(q, hours)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, res, nil)
}

func (a *InsightController) getInsightSettings(c *gin.Context) {
	jsonObj(c, a.ispHealthService.GetInsightSettings(), nil)
}

func (a *InsightController) saveInsightSettings(c *gin.Context) {
	var req struct {
		TgAlertsEnabled      bool  `json:"tgAlertsEnabled" form:"tgAlertsEnabled"`
		AutoQuarantine       bool  `json:"autoQuarantine" form:"autoQuarantine"`
		IspHealthSortEnabled *bool `json:"ispHealthSortEnabled" form:"ispHealthSortEnabled"`
		SubBestBadge         *bool `json:"subBestBadge" form:"subBestBadge"`
		SubJsonAutoBalancer  *bool `json:"subJsonAutoBalancer" form:"subJsonAutoBalancer"`
		SubProbeEnable       *bool `json:"subProbeEnable" form:"subProbeEnable"`
		SubHideOfflineNodes  *bool `json:"subHideOfflineNodes" form:"subHideOfflineNodes"`
	}
	if err := c.ShouldBind(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	if err := a.ispHealthService.SaveInsightSettings(
		req.TgAlertsEnabled,
		req.AutoQuarantine,
		req.IspHealthSortEnabled,
		req.SubBestBadge,
		req.SubJsonAutoBalancer,
		req.SubProbeEnable,
	); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	if req.SubHideOfflineNodes != nil {
		if err := a.ispHealthService.SaveSubHideOfflineNodes(*req.SubHideOfflineNodes); err != nil {
			jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
			return
		}
	}
	jsonObj(c, a.ispHealthService.GetInsightSettings(), nil)
}

func (a *InsightController) notifySubUpdate(c *gin.Context) {
	until, err := a.ispHealthService.NotifySubUpdate()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, gin.H{"subNotifyUntil": until}, nil)
}

func (a *InsightController) rotateInbound(c *gin.Context) {
	var req service.RotateInboundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.rotateFailed"), err)
		return
	}
	res, err := a.ispHealthService.RotateInbound(req)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.rotateFailed"), err)
		return
	}
	jsonObj(c, res, nil)
}

func (a *InsightController) resetTelemetry(c *gin.Context) {
	var req struct {
		InboundId int  `json:"inboundId" form:"inboundId"`
		LocalOnly bool `json:"localOnly" form:"localOnly"`
	}
	_ = c.ShouldBind(&req)
	if err := a.ispHealthService.ResetTelemetryWithOptions(req.InboundId, req.LocalOnly); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, gin.H{"cleared": true}, nil)
}

func (a *InsightController) getPerformanceAudit(c *gin.Context) {
	report, err := a.ispHealthService.GetPerformanceAudit()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, report, nil)
}

func (a *InsightController) applyPerformanceAuditFix(c *gin.Context) {
	var req struct {
		InboundId int    `json:"inboundId" form:"inboundId"`
		Code      string `json:"code" form:"code"`
	}
	if err := c.ShouldBind(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.saveFailed"), err)
		return
	}
	if err := a.ispHealthService.ApplyPerformanceAuditFix(req.InboundId, req.Code); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.saveFailed"), err)
		return
	}
	jsonObj(c, gin.H{"fixed": true}, nil)
}

func (a *InsightController) inspectSubForISP(c *gin.Context) {
	asn, _ := strconv.Atoi(c.DefaultQuery("asn", "0"))
	ispName := c.Query("ispName")
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))
	res, err := a.ispHealthService.InspectSubForISP(asn, ispName, hours)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, res, nil)
}

func (a *InsightController) getIspProfiles(c *gin.Context) {
	profiles, err := a.ispHealthService.GetIspSubProfiles()
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, profiles, nil)
}

func (a *InsightController) saveIspProfiles(c *gin.Context) {
	var req struct {
		Profiles []service.IspSubProfile `json:"profiles"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.saveFailed"), err)
		return
	}
	saved, err := a.ispHealthService.SaveIspSubProfiles(req.Profiles)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.saveFailed"), err)
		return
	}
	jsonObj(c, saved, nil)
}
