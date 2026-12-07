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
	g.GET("/blueprints", a.getBlueprints)
	g.GET("/alerts", a.getAlerts)
	g.POST("/apply-blueprint", a.applyBlueprint)
	g.POST("/collect", a.collectNow)
	g.GET("/node-export", a.exportLocalBuckets)
}

func (a *InsightController) getMatrix(c *gin.Context) {
	hours, _ := strconv.Atoi(c.DefaultQuery("hours", "24"))
	transport := c.DefaultQuery("transport", "all")
	country := c.DefaultQuery("country", "all")

	matrix, err := a.ispHealthService.GetMatrix(hours, transport, country)
	if err != nil {
		jsonMsg(c, I18nWeb(c, "pages.insight.loadFailed"), err)
		return
	}
	jsonObj(c, matrix, nil)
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
