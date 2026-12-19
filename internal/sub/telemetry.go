package sub

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"

	"github.com/gin-gonic/gin"
)

var (
	subTelemetryMu      sync.Mutex
	subProbeLastSeen    = make(map[string]int64) // key: "ip|subid" -> unix sec
	subFeedbackLastSeen = make(map[string]int64) // key: "ip|subid" -> unix sec
)

func trimQuotedHint(v string) string {
	s := strings.TrimSpace(v)
	s = strings.Trim(s, `"`)
	return strings.TrimSpace(s)
}

// resolveRequestProbeURL returns "<scheme>://<host><subPath><subid>/probe"
// when subProbeEnable is enabled in settings, or "" otherwise.
func (a *SUBController) resolveRequestProbeURL(c *gin.Context, subId string) string {
	if c == nil || c.Request == nil || strings.TrimSpace(subId) == "" {
		return ""
	}
	db := database.GetDB()
	if db == nil {
		return ""
	}
	var st model.Setting
	if err := db.Where("key = ?", "subProbeEnable").First(&st).Error; err != nil ||
		!strings.EqualFold(strings.TrimSpace(st.Value), "true") {
		return ""
	}
	host := strings.TrimSpace(c.Request.Host)
	if host == "" {
		return ""
	}
	scheme := "http"
	if c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	subPath := a.subPath
	if !strings.HasPrefix(subPath, "/") {
		subPath = "/" + subPath
	}
	if !strings.HasSuffix(subPath, "/") {
		subPath += "/"
	}
	return scheme + "://" + host + subPath + strings.TrimSpace(subId) + "/probe"
}

// recordBrowserDeviceHints captures modern Browser Client Hints (Sec-CH-UA-Model,
// Sec-CH-UA-Platform, Sec-CH-UA-Platform-Version) when a subscriber opens the
// HTML Subscription Page on a mobile browser (e.g. Samsung Chrome / iPhone Safari)
// so non-HWID devices appear accurately in User Lookup.
func (a *SUBController) recordBrowserDeviceHints(c *gin.Context, subId string) {
	if c == nil || c.Request == nil || strings.TrimSpace(subId) == "" {
		return
	}
	db := database.GetDB()
	if db == nil {
		return
	}
	modelHint := trimQuotedHint(c.GetHeader("Sec-CH-UA-Model"))
	platformHint := trimQuotedHint(c.GetHeader("Sec-CH-UA-Platform"))
	platformVer := trimQuotedHint(c.GetHeader("Sec-CH-UA-Platform-Version"))
	ua := c.Request.UserAgent()
	if modelHint == "" && platformHint == "" && ua == "" {
		return
	}
	var emails []string
	_ = db.Table("clients").Where("sub_id = ?", strings.TrimSpace(subId)).Pluck("email", &emails).Error
	if len(emails) == 0 {
		return
	}
	clientIP := strings.TrimSpace(c.ClientIP())
	evStore := insight.DefaultEventStore()
	for _, em := range emails {
		if em = strings.TrimSpace(em); em != "" {
			evStore.RecordClientDevice(em, clientIP, ua, platformHint, platformVer, modelHint)
		}
	}
}

// subProbe handles GET/HEAD <subPath>:subid/probe — an ultra-lightweight 204
// endpoint used optionally as probeURL in Clash url-test/fallback and Xray JSON
// observatory so Mikrozia Insight can observe real client-side reachability
// without writing to SQLite per probe.
func (a *SUBController) subProbe(c *gin.Context) {
	subId := strings.TrimSpace(c.Param("subid"))
	clientIP := strings.TrimSpace(c.ClientIP())
	if subId != "" && clientIP != "" {
		now := time.Now().Unix()
		key := clientIP + "|" + subId
		shouldRecord := false
		subTelemetryMu.Lock()
		if len(subProbeLastSeen) > 4096 {
			cutoff := now - 300
			for k, ts := range subProbeLastSeen {
				if ts < cutoff {
					delete(subProbeLastSeen, k)
				}
			}
		}
		if prev := subProbeLastSeen[key]; now-prev >= 60 {
			subProbeLastSeen[key] = now
			shouldRecord = true
		}
		subTelemetryMu.Unlock()

		if shouldRecord {
			isp := insight.DefaultResolver().Lookup(clientIP)
			if isp.LineType != "private" {
				email := ""
				if db := database.GetDB(); db != nil {
					_ = db.Table("clients").Where("sub_id = ?", subId).Limit(1).Pluck("email", &email).Error
				}
				prov := insight.NormalizeProvince(insight.DefaultGeoResolver().Lookup(clientIP).Province)
				rttMs := 0
				if rawRtt := strings.TrimSpace(c.Query("rtt")); rawRtt != "" {
					if v, err := strconv.Atoi(rawRtt); err == nil && v >= 1 && v <= 5000 {
						rttMs = v
					}
				}
				detail := "Client probe 204 OK"
				if rttMs > 0 {
					detail = fmt.Sprintf("Client probe 204 OK (%d ms)", rttMs)
				}
				insight.DefaultEventStore().Record(insight.ConnectionEvent{
					Timestamp:   now,
					NodeId:      0,
					NodeName:    "Local",
					ASN:         isp.ASN,
					ISPName:     isp.Name,
					ClientEmail: strings.TrimSpace(email),
					ClientIP:    clientIP,
					Province:    prov,
					Signal:      "client_probe",
					Detail:      detail,
				})
			}
		}
	}
	c.Status(http.StatusNoContent)
}

// isSubNotifyWindowActive reports whether the admin triggered Notify Sub Update
// within the last 24 hours.
func isSubNotifyWindowActive() bool {
	db := database.GetDB()
	if db == nil {
		return false
	}
	var st model.Setting
	if err := db.Where("key = ?", "subNotifyUpdateUntil").First(&st).Error; err != nil {
		return false
	}
	until, err := strconv.ParseInt(strings.TrimSpace(st.Value), 10, 64)
	return err == nil && until > time.Now().Unix()
}

// isClientISPDegraded reports whether the requesting client's ISP currently
// has any degraded or blocked path in the last 6 hours, allowing Adaptive Sub
// Update Interval to temporarily shorten Profile-Update-Interval to 1h.
func isClientISPDegraded(clientIP string) bool {
	ip := strings.TrimSpace(clientIP)
	if ip == "" {
		return false
	}
	isp := insight.DefaultResolver().Lookup(ip)
	if isp.LineType == "private" || (isp.ASN == 0 && isp.Name == "") {
		return false
	}
	db := database.GetDB()
	if db == nil {
		return false
	}
	cutoff := ((time.Now().Unix() / 3600) - 6) * 3600
	var buckets []model.IspHealthBucket
	q := db.Where("bucket_hour >= ?", cutoff)
	if isp.ASN > 0 {
		q = q.Where("asn = ?", isp.ASN)
	} else {
		q = q.Where("isp_name = ?", isp.Name)
	}
	if err := q.Find(&buckets).Error; err != nil || len(buckets) == 0 {
		return false
	}
	type agg struct {
		samples, healthy, unreplied, earlyDrop, switchAway int
	}
	byCol := make(map[string]*agg)
	for _, b := range buckets {
		k := fmt.Sprintf("%d:%s:%d", b.NodeId, b.Protocol, b.Port)
		a := byCol[k]
		if a == nil {
			a = &agg{}
			byCol[k] = a
		}
		a.samples += b.Samples
		a.healthy += b.HealthySamples
		a.unreplied += b.UnrepliedSamples
		a.earlyDrop += b.EarlyDropSamples
		a.switchAway += b.SwitchAwayCount
	}
	for _, a := range byCol {
		if a.samples < 3 {
			continue
		}
		sc := insight.ComputeScore(insight.MetricsInput{
			Samples:          a.samples,
			HealthySamples:   a.healthy,
			UnrepliedSamples: a.unreplied,
			EarlyDropSamples: a.earlyDrop,
			SwitchAwayCount:  a.switchAway,
		})
		if sc.Status == insight.StatusBlocked || sc.Status == insight.StatusDegraded {
			return true
		}
	}
	return false
}

// subFeedback handles POST <subPath>:subid/feedback — 1-click subscriber
// feedback from the Subscription Page ("My connection is slow/blocked — find
// best config"). Rate-limited to 1 report per 60s per (IP, subId).
func (a *SUBController) subFeedback(c *gin.Context) {
	subId := strings.TrimSpace(c.Param("subid"))
	if subId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "msg": "invalid subscription"})
		return
	}
	db := database.GetDB()
	if db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"success": false, "msg": "database unavailable"})
		return
	}
	var emails []string
	if err := db.Table("clients").Where("sub_id = ?", subId).Pluck("email", &emails).Error; err != nil || len(emails) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "msg": "subscription not found"})
		return
	}

	a.recordBrowserDeviceHints(c, subId)
	clientIP := strings.TrimSpace(c.ClientIP())
	isp := insight.DefaultResolver().Lookup(clientIP)

	// Recompute best config for this subscriber's current ISP on a per-request copy.
	subReq := a.subService.ForRequest(c.Request.Host)
	subReq.SetClientIP(clientIP)
	_, _, _, _, _ = subReq.GetSubs(subId, c.Request.Host)
	bestRemark := subReq.ispBestRemark

	recorded := false
	if clientIP != "" && isp.LineType != "private" {
		now := time.Now().Unix()
		key := clientIP + "|" + subId
		subTelemetryMu.Lock()
		if len(subFeedbackLastSeen) > 4096 {
			cutoff := now - 600
			for k, ts := range subFeedbackLastSeen {
				if ts < cutoff {
					delete(subFeedbackLastSeen, k)
				}
			}
		}
		if prev := subFeedbackLastSeen[key]; now-prev >= 60 {
			subFeedbackLastSeen[key] = now
			recorded = true
		}
		subTelemetryMu.Unlock()

		if recorded {
			prov := insight.NormalizeProvince(insight.DefaultGeoResolver().Lookup(clientIP).Province)
			insight.DefaultEventStore().Record(insight.ConnectionEvent{
				Timestamp:   now,
				NodeId:      0,
				NodeName:    "Local",
				ASN:         isp.ASN,
				ISPName:     isp.Name,
				ClientEmail: strings.TrimSpace(emails[0]),
				ClientIP:    clientIP,
				Province:    prov,
				Signal:      "user_report",
				Detail:      "Subscriber reported slow/blocked connection from Sub Page",
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"obj": gin.H{
			"recorded":      recorded,
			"detectedIsp":   isp.Name,
			"detectedIspFa": isp.LabelFa,
			"bestRemark":    bestRemark,
		},
	})
}
