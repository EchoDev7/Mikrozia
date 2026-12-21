package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/amneziawg"
	"github.com/echodev7/mikrozia/v3/internal/amneziawgnet"
	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"
	"github.com/echodev7/mikrozia/v3/internal/logger"
	"github.com/echodev7/mikrozia/v3/internal/routeros"
	"github.com/echodev7/mikrozia/v3/internal/web/runtime"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const ispHealthRetentionHours = 14 * 24 // keep 14 days of hourly rollups

// IspHealthColumn describes one (Node, Inbound) column in the ISP Health Matrix.
type IspHealthColumn struct {
	Key       string `json:"key"`
	NodeId    int    `json:"nodeId"`
	NodeName  string `json:"nodeName"`
	InboundId int    `json:"inboundId"`
	Tag       string `json:"tag"`
	Remark    string `json:"remark"`
	Protocol  string `json:"protocol"`
	Transport string `json:"transport"`
	Security  string `json:"security"`
	Port      int    `json:"port"`
	Sni       string `json:"sni"`
	NetProto  string `json:"netProto"` // "tcp" or "udp"
}

// IspHealthCell holds aggregated metrics and composite health score for one
// (ISP, Node+Inbound) intersection.
type IspHealthCell struct {
	Score            int                  `json:"score"`
	Confidence       int                  `json:"confidence"`
	Status           insight.HealthStatus `json:"status"`
	PassRate         float64              `json:"passRate"`
	UnrepliedRate    float64              `json:"unrepliedRate"`
	EarlyDropRate    float64              `json:"earlyDropRate"`
	Samples          int                  `json:"samples"`
	HealthySamples   int                  `json:"healthySamples"`
	UnrepliedSamples int                  `json:"unrepliedSamples"`
	EarlyDropSamples int                  `json:"earlyDropSamples"`
	SwitchAwayCount  int                  `json:"switchAwayCount"`
	UniqueUsers      int                  `json:"uniqueUsers"`
	BytesTotal       int64                `json:"bytesTotal"`
	AvgRttMs         float64              `json:"avgRttMs"`
	SourceMask       int                  `json:"sourceMask"`
	ScoreDelta       int                  `json:"scoreDelta"`
	HasDelta         bool                 `json:"hasDelta"`
}

// IspHealthRow holds one ISP/operator row across all monitored columns.
type IspHealthRow struct {
	Key           string                   `json:"key"`
	Asn           int                      `json:"asn"`
	IspName       string                   `json:"ispName"`
	IspLabelFa    string                   `json:"ispLabelFa"`
	Country       string                   `json:"country"`
	LineType      string                   `json:"lineType"`
	TotalSamples  int                      `json:"totalSamples"`
	BestColumnKey string                   `json:"bestColumnKey"`
	BestScore     int                      `json:"bestScore"`
	Provinces     []string                 `json:"provinces,omitempty"`
	ProvincesFa   []string                 `json:"provincesFa,omitempty"`
	ClientApps    []string                 `json:"clientApps,omitempty"`
	Cells         map[string]IspHealthCell `json:"cells"`
}

// IspHealthSummary summarizes matrix-wide counts and active telemetry sources.
type IspHealthSummary struct {
	Hours              int   `json:"hours"`
	TotalIsps          int   `json:"totalIsps"`
	ScannerIspsHidden  int   `json:"scannerIspsHidden"`
	TotalPaths         int   `json:"totalPaths"`
	HealthyPaths       int   `json:"healthyPaths"`
	DegradedPaths      int   `json:"degradedPaths"`
	BlockedPaths       int   `json:"blockedPaths"`
	InsufficientPaths  int   `json:"insufficientPaths"`
	XrayActive         bool  `json:"xrayActive"`
	ConntrackActive    bool  `json:"conntrackActive"`
	MultiNodeActive    bool  `json:"multiNodeActive"`
	PrivateIpOnlyCount int   `json:"privateIpOnlyCount"`
	LastCollectedAt    int64 `json:"lastCollectedAt"`
}

// IspClientAppStat summarizes global adoption and connection stability for one
// detected VPN client application across all monitored nodes and ISPs.
type IspClientAppStat struct {
	App         string               `json:"app"`
	UniqueUsers int                  `json:"uniqueUsers"`
	SharePct    float64              `json:"sharePct"`
	Samples     int                  `json:"samples"`
	Healthy     int                  `json:"healthy"`
	Issues      int                  `json:"issues"`
	SwitchAways int                  `json:"switchAways"`
	Score       int                  `json:"score"`
	PassRate    float64              `json:"passRate"`
	Status      insight.HealthStatus `json:"status"`
	MostUsed    bool                 `json:"mostUsed,omitempty"`
	MostStable  bool                 `json:"mostStable,omitempty"`
}

// IspHealthMatrixResponse is returned by GET /panel/api/insight/matrix.
type IspHealthMatrixResponse struct {
	Summary        IspHealthSummary   `json:"summary"`
	Columns        []IspHealthColumn  `json:"columns"`
	Rows           []IspHealthRow     `json:"rows"`
	HourlyTimeline []IspHourlyPoint   `json:"hourlyTimeline,omitempty"`
	AppStats       []IspClientAppStat `json:"appStats,omitempty"`
}

// IspHealthCollectResult is returned by POST /panel/api/insight/collect.
type IspHealthCollectResult struct {
	XraySamples      int   `json:"xraySamples"`
	ConntrackSamples int   `json:"conntrackSamples"`
	SwitchAways      int   `json:"switchAways"`
	NodesSynced      int   `json:"nodesSynced"`
	CollectedAt      int64 `json:"collectedAt"`
}

type conntrackFlowSnap struct {
	bytes  int64
	seenAt int64
}

type awgPeerSnap struct {
	lastHandshake int64
	rxBytes       uint64
	txBytes       uint64
	staleRecorded bool
	seenAt        int64
}

var (
	ispHealthSwitchTracker     = insight.NewSwitchAwayTracker(35 * time.Second)
	ispHealthStateMu           sync.RWMutex
	ispHealthLastCollected     int64
	ispHealthLastConntrack     bool
	ispHealthLastXray          bool
	ispHealthPrivateIpOnlySeen int
	ispHealthResetAt           int64

	ispHealthFlowMu      sync.Mutex
	conntrackFlowHistory = make(map[string]conntrackFlowSnap)
	awgPeerHistory       = make(map[string]awgPeerSnap)
	syncedRemoteNodesAt  = make(map[int]int64)
)

// computeConntrackByteDelta converts cumulative RouterOS Conntrack byte
// counters into per-poll deltas so long-lived flows are not double-counted
// across 30s polling ticks.
func computeConntrackByteDelta(key string, curBytes, nowUnix int64) int64 {
	if curBytes <= 0 {
		return 0
	}
	ispHealthFlowMu.Lock()
	defer ispHealthFlowMu.Unlock()
	if len(conntrackFlowHistory) > 8192 {
		cutoff := nowUnix - 600
		for k, v := range conntrackFlowHistory {
			if v.seenAt < cutoff {
				delete(conntrackFlowHistory, k)
			}
		}
	}
	prev, ok := conntrackFlowHistory[key]
	conntrackFlowHistory[key] = conntrackFlowSnap{bytes: curBytes, seenAt: nowUnix}
	if !ok {
		return curBytes
	}
	delta := curBytes - prev.bytes
	if delta < 0 {
		// Flow tuple reused by a new connection.
		return curBytes
	}
	return delta
}

// IspHealthService collects passive Xray + RouterOS Conntrack + remote Node
// connection telemetry and aggregates it into an ISP × Inbound health matrix.
type IspHealthService struct {
	xrayService    XrayService
	nodeService    NodeService
	routerosClient routeros.Client
}

type bucketDelta struct {
	nodeId        int
	nodeName      string
	inboundId     int
	inboundTag    string
	inboundRemark string
	protocol      string
	transport     string
	security      string
	port          int
	sni           string
	isp           insight.ISPInfo
	samples       int
	healthy       int
	unreplied     int
	earlyDrop     int
	switchAway    int
	uniqueSet     map[string]struct{}
	bytes         int64
	sourceMask    int
}

type bucketDeltaKey struct {
	nodeId    int
	inboundId int
	protocol  string
	port      int
	asn       int
	ispName   string
}

type inboundMeta struct {
	id        int
	tag       string
	remark    string
	protocol  string
	transport string
	security  string
	port      int
	sni       string
	netProto  string // "tcp" or "udp"
}

// CollectLocal samples local MikroTik RouterOS Conntrack + local Xray online
// users, updates the current hour's IspHealthBucket rollups, and prunes
// buckets older than 14 days.
func (s *IspHealthService) CollectLocal(ctx context.Context) IspHealthCollectResult {
	ensureEventStorePersistence()
	now := time.Now()
	bucketHour := (now.Unix() / 3600) * 3600
	res := IspHealthCollectResult{CollectedAt: now.Unix()}

	db := database.GetDB()
	var localInbounds []model.Inbound
	if err := db.Where("enable = ? AND (node_id IS NULL OR node_id = 0)", true).Find(&localInbounds).Error; err != nil {
		logger.Debug("[IspHealth] failed to load local inbounds:", err)
		return res
	}
	if len(localInbounds) == 0 {
		return res
	}

	metaByID := make(map[int]inboundMeta, len(localInbounds))
	metaByProtoPort := make(map[string]inboundMeta, len(localInbounds))
	trackedPorts := make(map[string]bool, len(localInbounds))
	for _, ib := range localInbounds {
		m := extractInboundMeta(ib)
		metaByID[m.id] = m
		key := m.netProto + ":" + strconv.Itoa(m.port)
		metaByProtoPort[key] = m
		trackedPorts[key] = true
	}

	resolver := insight.DefaultResolver()
	excludedIPs := loadExcludedOwnNodeIPs(ctx, db)
	purgeOwnNodeTelemetryOnce(db, excludedIPs)
	deltas := make(map[bucketDeltaKey]*bucketDelta)
	getDelta := func(m inboundMeta, isp insight.ISPInfo) *bucketDelta {
		k := bucketDeltaKey{
			nodeId:    0,
			inboundId: m.id,
			protocol:  m.protocol,
			port:      m.port,
			asn:       isp.ASN,
			ispName:   isp.Name,
		}
		d, ok := deltas[k]
		if !ok {
			d = &bucketDelta{
				nodeId:        0,
				nodeName:      "Local",
				inboundId:     m.id,
				inboundTag:    m.tag,
				inboundRemark: m.remark,
				protocol:      m.protocol,
				transport:     m.transport,
				security:      m.security,
				port:          m.port,
				sni:           m.sni,
				isp:           isp,
				uniqueSet:     make(map[string]struct{}),
			}
			deltas[k] = d
		}
		return d
	}

	// Preload IP -> Email mapping from persisted inbound_client_ips and live
	// Xray online sessions so Conntrack events can be attributed to real users.
	ipToEmail := make(map[string]string)
	var persistedIPRows []model.InboundClientIps
	_ = db.Find(&persistedIPRows).Error
	for _, r := range persistedIPRows {
		if strings.TrimSpace(r.ClientEmail) == "" {
			continue
		}
		for _, ip := range parseStoredIPList(r.Ips) {
			ipToEmail[ip] = r.ClientEmail
		}
	}
	var liveOnlineUsers []struct {
		Email string
		IPs   []string
	}
	xrayOK := false
	if onlineUsers, ok, err := s.xrayService.GetOnlineUsers(); err == nil && ok {
		xrayOK = true
		for _, u := range onlineUsers {
			ips := make([]string, 0, len(u.IPs))
			for _, e := range u.IPs {
				if e.IP != "" {
					ipToEmail[e.IP] = u.Email
					ips = append(ips, e.IP)
				}
			}
			liveOnlineUsers = append(liveOnlineUsers, struct {
				Email string
				IPs   []string
			}{Email: u.Email, IPs: ips})
		}
	}

	// 1. MikroTik RouterOS Conntrack (read-only over persistent API session),
	// or Linux /proc/net/{nf_conntrack,tcp,tcp6} on non-MikroTik hosts (e.g. AWS/VPS).
	conntrackOK := false
	events := insight.DefaultEventStore()
	conntrackInboundsByIP := make(map[string][]inboundMeta)
	seenCTInbound := make(map[string]bool)
	conntrackHealthyIPInbound := make(map[string]bool)
	addConntrackInbound := func(ip string, m inboundMeta) {
		k := ip + ":" + strconv.Itoa(m.id)
		if !seenCTInbound[k] {
			seenCTInbound[k] = true
			conntrackInboundsByIP[ip] = append(conntrackInboundsByIP[ip], m)
		}
	}
	rosCfg := resolveRouterOSAPIConfig()
	if rosCfg.State == "connecting" {
		targetIP := ""
		if configuredIP, err := (&SettingService{}).getString("routerosNatTargetIP"); err == nil && strings.TrimSpace(configuredIP) != "" {
			targetIP = strings.TrimSpace(configuredIP)
		} else {
			targetIP = DetectContainerIPv4()
		}
		cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
		entries, state := s.routerosClient.ReadConntrackSummary(cctx, routeros.NATConnConfig{
			Host:     rosCfg.Host,
			Port:     rosCfg.Port,
			Username: rosCfg.Username,
			Password: rosCfg.Password,
		}, targetIP, trackedPorts)
		cancel()
		if state == "ok" {
			conntrackOK = true
			// First pass: map each public client IP to all inbounds where it currently
			// holds a healthy, non-throttled connection in this tick so concurrent
			// multi-inbound apps (V2Box/Happ) do not trigger false switch_away ping-pong.
			activeHealthyByIP := make(map[string]map[int]bool)
			for _, e := range entries {
				m, ok := metaByProtoPort[e.Protocol+":"+strconv.Itoa(e.DstPort)]
				if !ok {
					continue
				}
				if excludedIPs[e.SrcIP] || resolver.Lookup(e.SrcIP).LineType == "private" {
					continue
				}
				if healthy, _, _ := e.Classify(); healthy && !e.IsThrottled() {
					if activeHealthyByIP[e.SrcIP] == nil {
						activeHealthyByIP[e.SrcIP] = make(map[int]bool, 2)
					}
					activeHealthyByIP[e.SrcIP][m.id] = true
				}
			}
			observedSwitchPair := make(map[string]bool)

			for _, e := range entries {
				m, ok := metaByProtoPort[e.Protocol+":"+strconv.Itoa(e.DstPort)]
				if !ok {
					continue
				}
				if excludedIPs[e.SrcIP] {
					continue
				}
				isp := resolver.Lookup(e.SrcIP)
				if isp.LineType == "private" {
					continue
				}
				addConntrackInbound(e.SrcIP, m)
				d := getDelta(m, isp)
				d.samples++
				healthy, unreplied, earlyDrop := e.Classify()
				signal := "healthy"
				detail := ""
				if healthy {
					if e.IsThrottled() {
						// Penalize throttled flows so DPI-throttled paths visibly degrade
						// instead of scoring 99/100.
						d.earlyDrop++
						signal = "throttled"
						detail = fmt.Sprintf("Low throughput (%d B / %d pkts)", e.OrigBytes+e.ReplBytes, e.OrigPackets+e.ReplPackets)
					} else {
						d.healthy++
						conntrackHealthyIPInbound[e.SrcIP+":"+strconv.Itoa(m.id)] = true
					}
				}
				if unreplied {
					d.unreplied++
					signal = "unreplied"
					detail = strings.ToUpper(e.Protocol) + " unreplied (no return packets)"
				}
				if earlyDrop {
					d.earlyDrop++
					signal = "early_drop"
					if e.TCPState != "" {
						detail = "Early drop (" + e.TCPState + ")"
					} else {
						detail = "Early drop (<200B reply)"
					}
				}
				curBytes := int64(e.OrigBytes + e.ReplBytes)
				flowKey := fmt.Sprintf("%s:%s:%d:%d", e.Protocol, e.SrcIP, e.SrcPort, e.DstPort)
				deltaBytes := computeConntrackByteDelta(flowKey, curBytes, now.Unix())
				d.bytes += deltaBytes
				d.uniqueSet[e.SrcIP] = struct{}{}
				d.sourceMask |= insight.SourceConntrack
				res.ConntrackSamples++

				clientEmail := ipToEmail[e.SrcIP]
				prov := ""
				if clientEmail != "" {
					prov = insight.NormalizeProvince(insight.DefaultGeoResolver().Lookup(e.SrcIP).Province)
				}
				events.Record(insight.ConnectionEvent{
					Timestamp:   now.Unix(),
					NodeId:      0,
					NodeName:    "Local",
					InboundId:   m.id,
					Port:        m.port,
					Protocol:    m.protocol,
					ASN:         isp.ASN,
					ISPName:     isp.Name,
					ClientEmail: clientEmail,
					ClientIP:    e.SrcIP,
					Province:    prov,
					Signal:      signal,
					Detail:      detail,
					Bytes:       deltaBytes,
				})

				// Track rapid IP-based switch-away and #1 subscription bypass when healthy
				// (once per distinct (SrcIP, inboundID) in this tick).
				if healthy && !e.IsThrottled() {
					pairKey := e.SrcIP + ":" + strconv.Itoa(m.id)
					if !observedSwitchPair[pairKey] {
						observedSwitchPair[pairKey] = true
						if sw := ispHealthSwitchTracker.ObserveWithActive("ip:"+e.SrcIP, m.id, m.port, isp, now, activeHealthyByIP[e.SrcIP]); sw != nil {
							if prevMeta, ok := metaByID[sw.AbandonedInboundID]; ok {
								pd := getDelta(prevMeta, sw.ISP)
								pd.switchAway++
								pd.sourceMask |= insight.SourceConntrack
								res.SwitchAways++
								events.Record(insight.ConnectionEvent{
									Timestamp:   now.Unix(),
									NodeId:      0,
									NodeName:    "Local",
									InboundId:   prevMeta.id,
									Port:        prevMeta.port,
									Protocol:    prevMeta.protocol,
									ASN:         sw.ISP.ASN,
									ISPName:     sw.ISP.Name,
									ClientEmail: clientEmail,
									ClientIP:    e.SrcIP,
									Province:    prov,
									Signal:      "switch_away",
									Detail:      fmt.Sprintf("Switched to %s:%d", m.protocol, m.port),
								})
							}
						}
					}
					if bp := events.CheckSubBypass(e.SrcIP, 0, m.id, now); bp != nil && bp.BypassedNodeID == 0 {
						if prevMeta, ok := metaByID[bp.BypassedInboundID]; ok {
							pd := getDelta(prevMeta, bp.ISP)
							pd.switchAway++
							pd.sourceMask |= insight.SourceSubProbe
							res.SwitchAways++
							events.Record(insight.ConnectionEvent{
								Timestamp:   now.Unix(),
								NodeId:      0,
								NodeName:    "Local",
								InboundId:   prevMeta.id,
								Port:        prevMeta.port,
								Protocol:    prevMeta.protocol,
								ASN:         bp.ISP.ASN,
								ISPName:     bp.ISP.Name,
								ClientEmail: clientEmail,
								ClientIP:    e.SrcIP,
								Province:    prov,
								Signal:      "sub_bypass",
								Detail:      fmt.Sprintf("Skipped #1 sub config, connected to %s:%d", m.protocol, m.port),
							})
						}
					}
				}
			}
		}
	} else if sockSamples, ok := insight.ReadLinuxSockets(trackedPorts); ok {
		conntrackOK = true
		for _, e := range sockSamples {
			m, ok := metaByProtoPort[e.Protocol+":"+strconv.Itoa(e.DstPort)]
			if !ok {
				continue
			}
			isp := resolver.Lookup(e.SrcIP)
			if isp.LineType == "private" {
				continue
			}
			addConntrackInbound(e.SrcIP, m)
			d := getDelta(m, isp)
			d.samples++
			signal := "healthy"
			detail := "Linux socket established"
			if e.Healthy {
				d.healthy++
				conntrackHealthyIPInbound[e.SrcIP+":"+strconv.Itoa(m.id)] = true
			}
			if e.Unreplied {
				d.unreplied++
				signal = "unreplied"
				detail = "Linux conntrack UNREPLIED"
			}
			if e.EarlyDrop {
				d.earlyDrop++
				signal = "early_drop"
				detail = "Linux socket SYN_RECV / early drop"
			}
			flowKey := fmt.Sprintf("linux:%s:%s:%d:%d", e.Protocol, e.SrcIP, e.SrcPort, e.DstPort)
			deltaBytes := computeConntrackByteDelta(flowKey, int64(e.Bytes), now.Unix())
			d.bytes += deltaBytes
			d.uniqueSet[e.SrcIP] = struct{}{}
			d.sourceMask |= insight.SourceConntrack
			res.ConntrackSamples++

			clientEmail := ipToEmail[e.SrcIP]
			prov := ""
			if clientEmail != "" {
				prov = insight.NormalizeProvince(insight.DefaultGeoResolver().Lookup(e.SrcIP).Province)
			}
			events.Record(insight.ConnectionEvent{
				Timestamp:   now.Unix(),
				NodeId:      0,
				NodeName:    "Local",
				InboundId:   m.id,
				Port:        m.port,
				Protocol:    m.protocol,
				ASN:         isp.ASN,
				ISPName:     isp.Name,
				ClientEmail: clientEmail,
				ClientIP:    e.SrcIP,
				Province:    prov,
				Signal:      signal,
				Detail:      detail,
				Bytes:       deltaBytes,
			})
		}
	}

	// 1b. Native AmneziaWG live peer telemetry (endpoint IP + handshake health + Rx/Tx).
	for _, ib := range localInbounds {
		if ib.Protocol != model.AmneziaWG {
			continue
		}
		inst, ok := amneziawg.InstanceFromInbound(&ib)
		if !ok {
			continue
		}
		diag := amneziawgnet.Diagnose(ib.Id, inst.Peers)
		if !diag.Running {
			continue
		}
		m := metaByID[ib.Id]
		for _, peer := range diag.Clients {
			if peer.Endpoint == "" {
				continue
			}
			peerIP := peer.Endpoint
			if host, _, err := net.SplitHostPort(peer.Endpoint); err == nil {
				peerIP = host
			}
			isp := resolver.Lookup(peerIP)
			if isp.LineType == "private" {
				continue
			}
			age := now.Sub(peer.LastHandshake)
			hsUnix := peer.LastHandshake.Unix()
			peerKey := fmt.Sprintf("%d:%s", ib.Id, peer.Endpoint)
			totalBytes := int64(peer.RxBytes + peer.TxBytes)

			ispHealthFlowMu.Lock()
			prevSnap, hadSnap := awgPeerHistory[peerKey]
			var deltaBytes int64
			if hadSnap && peer.RxBytes >= prevSnap.rxBytes && peer.TxBytes >= prevSnap.txBytes {
				deltaBytes = int64((peer.RxBytes - prevSnap.rxBytes) + (peer.TxBytes - prevSnap.txBytes))
			} else if peer.Connected() && age <= 5*time.Minute {
				deltaBytes = totalBytes
			}

			ctHealthy := conntrackHealthyIPInbound[peerIP+":"+strconv.Itoa(m.id)]
			skipPeer := false
			signal := "healthy"
			detail := "AmneziaWG handshake active"
			// Treat peer as actively healthy whenever Conntrack confirms live bidirectional
			// UDP traffic or bytes increased since the last tick, preventing false
			// "AmneziaWG stale handshake" early_drop emissions alongside healthy Conntrack ticks.
			if (peer.Connected() && age <= 5*time.Minute && totalBytes > 0) || ctHealthy || deltaBytes > 0 {
				awgPeerHistory[peerKey] = awgPeerSnap{
					lastHandshake: hsUnix, rxBytes: peer.RxBytes, txBytes: peer.TxBytes,
					staleRecorded: false, seenAt: now.Unix(),
				}
			} else if peer.TxBytes > 0 && peer.RxBytes == 0 {
				if hadSnap && peer.TxBytes == prevSnap.txBytes {
					skipPeer = true
				} else {
					signal = "unreplied"
					detail = "AmneziaWG Tx>0 / Rx=0 (UDP blocked)"
					awgPeerHistory[peerKey] = awgPeerSnap{
						lastHandshake: hsUnix, rxBytes: peer.RxBytes, txBytes: peer.TxBytes,
						staleRecorded: true, seenAt: now.Unix(),
					}
				}
			} else {
				// Disconnected peer whose old handshake remains cached by wg show:
				// record at most once when it first goes stale (5m..10m), never loop.
				if (hadSnap && prevSnap.staleRecorded && prevSnap.lastHandshake == hsUnix && prevSnap.rxBytes == peer.RxBytes && prevSnap.txBytes == peer.TxBytes) || age > 10*time.Minute {
					skipPeer = true
				} else {
					signal = "early_drop"
					detail = "AmneziaWG stale handshake"
					deltaBytes = 0
					awgPeerHistory[peerKey] = awgPeerSnap{
						lastHandshake: hsUnix, rxBytes: peer.RxBytes, txBytes: peer.TxBytes,
						staleRecorded: true, seenAt: now.Unix(),
					}
				}
			}
			ispHealthFlowMu.Unlock()
			if skipPeer {
				continue
			}

			d := getDelta(m, isp)
			key := peer.Email
			if key == "" {
				key = peerIP
			}
			d.uniqueSet[key] = struct{}{}
			d.sourceMask |= insight.SourceXray
			alreadyCountedByCT := signal == "healthy" && ctHealthy
			if !alreadyCountedByCT {
				d.samples++
				d.bytes += deltaBytes
				switch signal {
				case "healthy":
					d.healthy++
				case "unreplied":
					d.unreplied++
				default:
					d.earlyDrop++
				}
				res.XraySamples++
			}

			// When Conntrack already recorded this healthy AmneziaWG session in the
			// same tick, avoid emitting a redundant 0-byte duplicate event.
			if alreadyCountedByCT {
				continue
			}

			geoInfo := insight.DefaultGeoResolver().Lookup(peerIP)
			events.Record(insight.ConnectionEvent{
				Timestamp:   now.Unix(),
				NodeId:      0,
				NodeName:    "Local",
				InboundId:   m.id,
				Port:        m.port,
				Protocol:    m.protocol,
				ASN:         isp.ASN,
				ISPName:     isp.Name,
				ClientEmail: peer.Email,
				ClientIP:    peerIP,
				Province:    insight.NormalizeProvince(geoInfo.Province),
				Signal:      signal,
				Detail:      detail,
				Bytes:       deltaBytes,
			})
		}
	}

	// 2. Local Xray Online Users (access-log-free gRPC online-stats API),
	// correlated against live Conntrack ports for exact per-inbound attribution.
	privateOnlyCount := 0
	seenLocalEmails := make(map[string]bool)
	if xrayOK {
		emailInbounds := loadEmailInboundMap(db, metaByID)
		for _, u := range liveOnlineUsers {
			ibIDs := emailInbounds[u.Email]
			if len(ibIDs) == 0 {
				continue
			}
			allowedSet := make(map[int]bool, len(ibIDs))
			for _, id := range ibIDs {
				allowedSet[id] = true
			}
			userHasPublic := false
			userHasPrivate := false
			for _, ipStr := range u.IPs {
				isp := resolver.Lookup(ipStr)
				if isp.LineType == "private" {
					userHasPrivate = true
					continue
				}
				userHasPublic = true
				// Prefer exact inbound(s) observed in Conntrack for this IP;
				// fall back to the client's first allowed local inbound.
				var targets []inboundMeta
				for _, cm := range conntrackInboundsByIP[ipStr] {
					if allowedSet[cm.id] {
						targets = append(targets, cm)
					}
				}
				if len(targets) == 0 {
					if m, ok := metaByID[ibIDs[0]]; ok {
						targets = append(targets, m)
					}
				}
				geoInfo := insight.DefaultGeoResolver().Lookup(ipStr)
				for _, m := range targets {
					d := getDelta(m, isp)
					d.uniqueSet[u.Email] = struct{}{}
					d.sourceMask |= insight.SourceXray
					seenLocalEmails[u.Email] = true
					if !conntrackHealthyIPInbound[ipStr+":"+strconv.Itoa(m.id)] {
						d.samples++
						d.healthy++
						res.XraySamples++
					}
					events.Record(insight.ConnectionEvent{
						Timestamp:   now.Unix(),
						NodeId:      0,
						NodeName:    "Local",
						InboundId:   m.id,
						Port:        m.port,
						Protocol:    m.protocol,
						ASN:         isp.ASN,
						ISPName:     isp.Name,
						ClientEmail: u.Email,
						ClientIP:    ipStr,
						Province:    insight.NormalizeProvince(geoInfo.Province),
						Signal:      "healthy",
						Detail:      "Xray active session",
					})
					if bp := events.CheckSubBypass(ipStr, 0, m.id, now); bp != nil && bp.BypassedNodeID == 0 {
						if prevMeta, ok := metaByID[bp.BypassedInboundID]; ok {
							pd := getDelta(prevMeta, bp.ISP)
							pd.switchAway++
							pd.sourceMask |= insight.SourceSubProbe
							res.SwitchAways++
							events.Record(insight.ConnectionEvent{
								Timestamp:   now.Unix(),
								NodeId:      0,
								NodeName:    "Local",
								InboundId:   prevMeta.id,
								Port:        prevMeta.port,
								Protocol:    prevMeta.protocol,
								ASN:         bp.ISP.ASN,
								ISPName:     bp.ISP.Name,
								ClientEmail: u.Email,
								ClientIP:    ipStr,
								Province:    geoInfo.Province,
								Signal:      "sub_bypass",
								Detail:      fmt.Sprintf("Skipped #1 sub config, connected to %s:%d", m.protocol, m.port),
							})
						}
					}
				}
			}
			if userHasPrivate && !userHasPublic {
				privateOnlyCount++
			}
		}
	}

	// 3. Online clients across remote nodes (and local persisted IPs) via
	// node_client_ips / inbound_client_ips so the ISP Health Matrix populates
	// immediately even when users are connected to remote nodes running older
	// Mikrozia versions without /insight/node-export.
	res.XraySamples += collectOnlinePersistedClientIPs(db, resolver, deltas, seenLocalEmails)

	if len(deltas) > 0 {
		if err := upsertIspHealthDeltas(db, bucketHour, now.Unix(), deltas); err != nil {
			logger.Warning("[IspHealth] upsert local buckets failed:", err)
		}
	}

	// Prune rollups older than 14 days and events older than 24 hours.
	cutoff := bucketHour - int64(ispHealthRetentionHours)*3600
	_ = db.Where("bucket_hour < ?", cutoff).Delete(&model.IspHealthBucket{}).Error
	_ = db.Where("timestamp < ?", now.Add(-24*time.Hour).Unix()).Delete(&model.IspHealthEvent{}).Error

	ispHealthStateMu.Lock()
	ispHealthLastCollected = now.Unix()
	ispHealthLastConntrack = conntrackOK
	ispHealthLastXray = xrayOK
	ispHealthPrivateIpOnlySeen = privateOnlyCount
	ispHealthStateMu.Unlock()

	return res
}

// SyncRemoteNodes pulls hourly ISP health rollups from every enabled online
// remote node and merges them into the Master's isp_health_buckets table.
func (s *IspHealthService) SyncRemoteNodes(ctx context.Context, hours int) int {
	ensureEventStorePersistence()
	if hours <= 0 {
		hours = 24
	}
	nodes, err := s.nodeService.GetAll()
	if err != nil || len(nodes) == 0 {
		return 0
	}

	db := database.GetDB()
	now := time.Now().Unix()
	ispHealthStateMu.RLock()
	resetAt := ispHealthResetAt
	ispHealthStateMu.RUnlock()
	synced := 0
	for _, n := range nodes {
		if !n.Enable || n.Status == "offline" {
			continue
		}
		nctx, cancel := context.WithTimeout(ctx, 6*time.Second)
		var remoteBuckets []model.IspHealthBucket
		var fetchErr error
		if n.OutboundTag == "" {
			remoteBuckets, fetchErr = runtime.NewRemote(n, nil).ExportIspHealthBuckets(nctx, hours)
		} else {
			s.nodeService.withOutboundBridge(n.Id, n.OutboundTag, func(proxyURL string) {
				remoteBuckets, fetchErr = runtime.NewRemote(n, staticEgressResolver(proxyURL)).ExportIspHealthBuckets(nctx, hours)
			})
		}
		cancel()
		if fetchErr != nil {
			logger.Debug("[IspHealth] node export skipped for", n.Name, ":", fetchErr)
			continue
		}
		synced++
		ispHealthFlowMu.Lock()
		syncedRemoteNodesAt[n.Id] = now
		ispHealthFlowMu.Unlock()
		// Map remote (protocol, port) to Master's matching inbound ID so multi-node
		// buckets align seamlessly with Master's inbounds table.
		masterIBByProtoPort := map[string]model.Inbound{}
		var nodeInbounds []model.Inbound
		_ = db.Where("node_id = ?", n.Id).Find(&nodeInbounds).Error
		for _, mib := range nodeInbounds {
			k := strings.ToLower(string(mib.Protocol)) + ":" + strconv.Itoa(mib.Port)
			masterIBByProtoPort[k] = mib
		}
		for _, b := range remoteBuckets {
			// Never re-import pre-reset buckets from a remote node that missed or
			// predates a Master Clear History action.
			if resetAt > 0 && b.UpdatedAt > 0 && b.UpdatedAt < resetAt {
				continue
			}
			inboundID := b.InboundId
			inboundTag := b.InboundTag
			inboundRemark := b.InboundRemark
			if mib, ok := masterIBByProtoPort[strings.ToLower(b.Protocol)+":"+strconv.Itoa(b.Port)]; ok {
				inboundID = mib.Id
				if mib.Tag != "" {
					inboundTag = mib.Tag
				}
				if mib.Remark != "" {
					inboundRemark = mib.Remark
				}
			}
			row := model.IspHealthBucket{
				BucketHour:       b.BucketHour,
				NodeId:           n.Id,
				NodeName:         n.Name,
				InboundId:        inboundID,
				InboundTag:       inboundTag,
				InboundRemark:    inboundRemark,
				Protocol:         b.Protocol,
				Transport:        b.Transport,
				Security:         b.Security,
				Port:             b.Port,
				Sni:              b.Sni,
				Asn:              b.Asn,
				IspName:          b.IspName,
				IspLabelFa:       b.IspLabelFa,
				Country:          b.Country,
				LineType:         b.LineType,
				Samples:          b.Samples,
				HealthySamples:   b.HealthySamples,
				UnrepliedSamples: b.UnrepliedSamples,
				EarlyDropSamples: b.EarlyDropSamples,
				SwitchAwayCount:  b.SwitchAwayCount,
				UniqueUsers:      b.UniqueUsers,
				BytesTotal:       b.BytesTotal,
				AvgRttMs:         b.AvgRttMs,
				SourceMask:       b.SourceMask | insight.SourceNodeSync,
				UpdatedAt:        now,
			}
			_ = db.Clauses(clause.OnConflict{
				Columns: []clause.Column{
					{Name: "bucket_hour"},
					{Name: "node_id"},
					{Name: "inbound_id"},
					{Name: "protocol"},
					{Name: "port"},
					{Name: "asn"},
					{Name: "isp_name"},
				},
				DoUpdates: clause.AssignmentColumns([]string{
					"node_name", "inbound_tag", "inbound_remark", "transport", "security", "sni",
					"isp_label_fa", "country", "line_type",
					"samples", "healthy_samples", "unreplied_samples", "early_drop_samples",
					"switch_away_count", "unique_users", "bytes_total", "avg_rtt_ms", "source_mask", "updated_at",
				}),
			}).Create(&row).Error
		}

		// Best-effort sync of recent live per-user/IP session events from this
		// remote node so Master's Cell Detail modals and User Lookup show full
		// remote-node visibility (older nodes without /node-events are skipped).
		ectx, ecancel := context.WithTimeout(ctx, 6*time.Second)
		var remoteEvents []model.IspHealthEvent
		var evErr error
		if n.OutboundTag == "" {
			remoteEvents, evErr = runtime.NewRemote(n, nil).ExportIspHealthEvents(ectx, hours, 300)
		} else {
			s.nodeService.withOutboundBridge(n.Id, n.OutboundTag, func(proxyURL string) {
				remoteEvents, evErr = runtime.NewRemote(n, staticEgressResolver(proxyURL)).ExportIspHealthEvents(ectx, hours, 300)
			})
		}
		ecancel()
		if evErr == nil && len(remoteEvents) > 0 {
			var maxStoredTs int64
			_ = db.Model(&model.IspHealthEvent{}).
				Where("node_id = ?", n.Id).
				Select("COALESCE(MAX(timestamp), 0)").
				Scan(&maxStoredTs).Error
			existingAtMax := make(map[string]bool)
			if maxStoredTs > 0 {
				var sameTsRows []model.IspHealthEvent
				_ = db.Where("node_id = ? AND timestamp = ?", n.Id, maxStoredTs).Find(&sameTsRows).Error
				for _, sr := range sameTsRows {
					existingAtMax[fmt.Sprintf("%d:%s:%s", sr.InboundId, sr.ClientIp, sr.Signal)] = true
				}
			}
			evStore := insight.DefaultEventStore()
			// Remote events come newest-first; iterate oldest-first to preserve order.
			for i := len(remoteEvents) - 1; i >= 0; i-- {
				re := remoteEvents[i]
				if resetAt > 0 && re.Timestamp < resetAt {
					continue
				}
				if re.Timestamp < maxStoredTs {
					continue
				}
				inboundID := re.InboundId
				if mib, ok := masterIBByProtoPort[strings.ToLower(re.Protocol)+":"+strconv.Itoa(re.Port)]; ok {
					inboundID = mib.Id
				}
				if re.Timestamp == maxStoredTs && existingAtMax[fmt.Sprintf("%d:%s:%s", inboundID, re.ClientIp, re.Signal)] {
					continue
				}
				evStore.Record(insight.ConnectionEvent{
					Timestamp:   re.Timestamp,
					NodeId:      n.Id,
					NodeName:    n.Name,
					InboundId:   inboundID,
					Port:        re.Port,
					Protocol:    re.Protocol,
					ASN:         re.Asn,
					ISPName:     re.IspName,
					ClientEmail: re.ClientEmail,
					ClientIP:    re.ClientIp,
					ClientApp:   re.ClientApp,
					Province:    insight.NormalizeProvince(re.Province),
					Signal:      re.Signal,
					Detail:      re.Detail,
					Bytes:       re.Bytes,
				})
			}
		}
	}
	return synced
}

// ExportLocalBuckets returns local-only (NodeId == 0) hourly buckets for the
// requested time window so a Master panel can aggregate this node's telemetry.
func (s *IspHealthService) ExportLocalBuckets(hours int) ([]model.IspHealthBucket, error) {
	if hours <= 0 || hours > 168 {
		hours = 24
	}
	cutoff := ((time.Now().Unix() / 3600) - int64(hours)) * 3600
	var rows []model.IspHealthBucket
	err := database.GetDB().
		Where("node_id = 0 AND bucket_hour >= ?", cutoff).
		Order("bucket_hour DESC").
		Find(&rows).Error
	return rows, err
}

// ExportLocalEvents returns recent local-only (NodeId == 0) per-user/IP
// connection events so a Master panel can populate remote-node Cell Detail
// modals and User Lookup results.
func (s *IspHealthService) ExportLocalEvents(hours, limit int) ([]model.IspHealthEvent, error) {
	if hours <= 0 || hours > 24 {
		hours = 24
	}
	if limit <= 0 || limit > 500 {
		limit = 300
	}
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour).Unix()
	var rows []model.IspHealthEvent
	err := database.GetDB().
		Where("node_id = 0 AND timestamp >= ?", cutoff).
		Order("timestamp DESC").
		Limit(limit).
		Find(&rows).Error
	return rows, err
}

// GetMatrix aggregates isp_health_buckets over the requested window and returns
// the verified-subscriber ISP × (Node + Inbound) health heatmap matrix.
func (s *IspHealthService) GetMatrix(hours int, transportFilter, countryFilter string) (*IspHealthMatrixResponse, error) {
	return s.GetMatrixFiltered(hours, transportFilter, countryFilter, false)
}

// GetMatrixFiltered aggregates isp_health_buckets over the requested window.
// When includeScanners is false (default), unauthenticated Conntrack-only
// scanner/bot ISPs are hidden while keeping all verified subscriber ISPs (and
// node-relay IPs with authenticated sessions) plus their Conntrack signals.
func (s *IspHealthService) GetMatrixFiltered(hours int, transportFilter, countryFilter string, includeScanners bool) (*IspHealthMatrixResponse, error) {
	ensureEventStorePersistence()
	if hours <= 0 || hours > 168 {
		hours = 24
	}
	transportFilter = strings.ToLower(strings.TrimSpace(transportFilter))
	countryFilter = strings.ToUpper(strings.TrimSpace(countryFilter))

	cutoff := ((time.Now().Unix() / 3600) - int64(hours)) * 3600
	db := database.GetDB()

	var buckets []model.IspHealthBucket
	if err := db.Where("bucket_hour >= ?", cutoff).Find(&buckets).Error; err != nil {
		return nil, err
	}

	verifiedASNs, verifiedNames := loadVerifiedSubscriberISPs(db)
	hasVerified := len(verifiedASNs) > 0 || len(verifiedNames) > 0
	hiddenScannerSet := make(map[string]struct{})

	// Build province & client-app lists per ISP from persisted 24h subscriber
	// events, dynamically resolving any missing province via the cached /24 GeoIP
	// resolver and missing client apps via EventStore email/IP attribution.
	provincesByISP := make(map[string]map[string]struct{})
	appsByISP := make(map[string]map[string]struct{})
	var evProvRows []struct {
		Asn         int
		IspName     string
		Province    string
		ClientIp    string
		ClientApp   string
		ClientEmail string
	}
	_ = db.Model(&model.IspHealthEvent{}).
		Select("DISTINCT asn, isp_name, province, client_ip, client_app, client_email").
		Where("timestamp >= ?", time.Now().Add(-24*time.Hour).Unix()).
		Limit(2000).
		Scan(&evProvRows).Error
	geoResolver := insight.DefaultGeoResolver()
	evStore := insight.DefaultEventStore()
	hwidAppByEmail := loadSingleHWIDAppByEmail(db)
	for _, r := range evProvRows {
		evName := insight.CleanISPName(r.IspName)
		if canon, ok := insight.CanonicalISP(r.Asn); ok {
			evName = canon.Name
		}
		rk := fmt.Sprintf("%d:%s", r.Asn, evName)

		prov := strings.TrimSpace(r.Province)
		if prov == "" && r.ClientIp != "" && (!hasVerified || isVerifiedSubscriberISP(r.Asn, r.IspName, verifiedASNs, verifiedNames)) {
			prov = geoResolver.Lookup(r.ClientIp).Province
		}
		if prov != "" {
			prov = insight.NormalizeProvince(prov)
			if provincesByISP[rk] == nil {
				provincesByISP[rk] = make(map[string]struct{})
			}
			provincesByISP[rk][prov] = struct{}{}
		}

		app := strings.TrimSpace(r.ClientApp)
		if app == "" {
			app = evStore.LookupClientAppForUser(r.ClientEmail, r.ClientIp)
		}
		if app == "" && strings.TrimSpace(r.ClientEmail) != "" {
			app = hwidAppByEmail[strings.ToLower(strings.TrimSpace(r.ClientEmail))]
		}
		if app != "" {
			if appsByISP[rk] == nil {
				appsByISP[rk] = make(map[string]struct{})
			}
			appsByISP[rk][app] = struct{}{}
		}
	}

	// Hourly overall health timeline across visible buckets.
	type hourAgg struct {
		samples, healthy, unreplied, earlyDrop, switchAway int
		bytes                                              int64
	}
	hourlyMap := make(map[int64]*hourAgg)

	// Load current enabled inbounds (local + remote) so columns always show
	// all active paths even before traffic arrives.
	colMap := make(map[string]IspHealthColumn)
	nodeNameByID := map[int]string{0: "Local"}
	var nodes []model.Node
	_ = db.Find(&nodes).Error
	for _, n := range nodes {
		nodeNameByID[n.Id] = n.Name
	}

	var inbounds []model.Inbound
	_ = db.Where("enable = ?", true).Find(&inbounds).Error
	for _, ib := range inbounds {
		nodeID := 0
		if ib.NodeID != nil {
			nodeID = *ib.NodeID
		}
		m := extractInboundMeta(ib)
		if !matchesTransportFilter(m.netProto, transportFilter) {
			continue
		}
		colKey := fmt.Sprintf("%d:%s:%d", nodeID, m.protocol, m.port)
		colMap[colKey] = IspHealthColumn{
			Key:       colKey,
			NodeId:    nodeID,
			NodeName:  nodeNameByID[nodeID],
			InboundId: m.id,
			Tag:       m.tag,
			Remark:    m.remark,
			Protocol:  m.protocol,
			Transport: m.transport,
			Security:  m.security,
			Port:      m.port,
			Sni:       m.sni,
			NetProto:  m.netProto,
		}
	}

	type cellAgg struct {
		samples     int
		healthy     int
		unreplied   int
		earlyDrop   int
		switchAway  int
		rSamples    int
		rHealthy    int
		rUnreplied  int
		rEarlyDrop  int
		rSwitchAway int
		uniqueUsers int
		bytesTotal  int64
		rttWeighted float64
		rttCount    int
		sourceMask  int
	}
	recent6hCutoff := ((time.Now().Unix() / 3600) - 6) * 3600
	type rowAgg struct {
		asn          int
		ispName      string
		ispLabelFa   string
		country      string
		lineType     string
		totalSamples int
		cells        map[string]*cellAgg
	}

	rowMap := make(map[string]*rowAgg)
	hasMultiNode := false
	hasConntrack := false
	hasXray := false

	for _, b := range buckets {
		netProto := protocolNetKind(b.Protocol)
		if !matchesTransportFilter(netProto, transportFilter) {
			continue
		}
		if countryFilter == "IR" && !strings.EqualFold(b.Country, "IR") {
			continue
		}
		if countryFilter == "OTHER" && strings.EqualFold(b.Country, "IR") {
			continue
		}
		if hasVerified && !isVerifiedSubscriberISP(b.Asn, b.IspName, verifiedASNs, verifiedNames) {
			hiddenScannerSet[fmt.Sprintf("%d:%s", b.Asn, b.IspName)] = struct{}{}
			if !includeScanners {
				continue
			}
		}

		ha := hourlyMap[b.BucketHour]
		if ha == nil {
			ha = &hourAgg{}
			hourlyMap[b.BucketHour] = ha
		}
		ha.samples += b.Samples
		ha.healthy += b.HealthySamples
		ha.unreplied += b.UnrepliedSamples
		ha.earlyDrop += b.EarlyDropSamples
		ha.switchAway += b.SwitchAwayCount
		ha.bytes += b.BytesTotal

		if b.NodeId > 0 || (b.SourceMask&insight.SourceNodeSync) != 0 {
			hasMultiNode = true
		}
		if (b.SourceMask & insight.SourceConntrack) != 0 {
			hasConntrack = true
		}
		if (b.SourceMask & insight.SourceXray) != 0 {
			hasXray = true
		}

		colKey := fmt.Sprintf("%d:%s:%d", b.NodeId, strings.ToLower(b.Protocol), b.Port)
		if _, exists := colMap[colKey]; !exists {
			nodeName := b.NodeName
			if nodeName == "" {
				nodeName = nodeNameByID[b.NodeId]
			}
			if nodeName == "" {
				nodeName = "Local"
			}
			colMap[colKey] = IspHealthColumn{
				Key:       colKey,
				NodeId:    b.NodeId,
				NodeName:  nodeName,
				InboundId: b.InboundId,
				Tag:       b.InboundTag,
				Remark:    b.InboundRemark,
				Protocol:  b.Protocol,
				Transport: b.Transport,
				Security:  b.Security,
				Port:      b.Port,
				Sni:       b.Sni,
				NetProto:  netProto,
			}
		}

		ispName := insight.CleanISPName(b.IspName)
		labelFa := b.IspLabelFa
		country := b.Country
		lineType := b.LineType
		if canon, ok := insight.CanonicalISP(b.Asn); ok {
			ispName = canon.Name
			labelFa = canon.LabelFa
			country = canon.Country
			lineType = canon.LineType
		} else {
			if labelFa == b.IspName || labelFa == "" {
				labelFa = ispName
			}
			if (lineType == "" || lineType == "fixed") && insight.GuessLineType(b.IspName) == "datacenter" {
				lineType = "datacenter"
			}
		}
		rowKey := fmt.Sprintf("%d:%s", b.Asn, ispName)
		ra, ok := rowMap[rowKey]
		if !ok {
			ra = &rowAgg{
				asn:        b.Asn,
				ispName:    ispName,
				ispLabelFa: labelFa,
				country:    country,
				lineType:   lineType,
				cells:      make(map[string]*cellAgg),
			}
			rowMap[rowKey] = ra
		}
		ra.totalSamples += b.Samples

		ca, ok := ra.cells[colKey]
		if !ok {
			ca = &cellAgg{}
			ra.cells[colKey] = ca
		}
		ca.samples += b.Samples
		ca.healthy += b.HealthySamples
		ca.unreplied += b.UnrepliedSamples
		ca.earlyDrop += b.EarlyDropSamples
		ca.switchAway += b.SwitchAwayCount
		if b.BucketHour >= recent6hCutoff {
			ca.rSamples += b.Samples
			ca.rHealthy += b.HealthySamples
			ca.rUnreplied += b.UnrepliedSamples
			ca.rEarlyDrop += b.EarlyDropSamples
			ca.rSwitchAway += b.SwitchAwayCount
		}
		if b.UniqueUsers > ca.uniqueUsers {
			ca.uniqueUsers = b.UniqueUsers
		}
		ca.bytesTotal += b.BytesTotal
		if b.AvgRttMs > 0 && b.Samples > 0 {
			ca.rttWeighted += b.AvgRttMs * float64(b.Samples)
			ca.rttCount += b.Samples
		}
		ca.sourceMask |= b.SourceMask
	}

	columns := make([]IspHealthColumn, 0, len(colMap))
	for _, col := range colMap {
		columns = append(columns, col)
	}
	sort.Slice(columns, func(i, j int) bool {
		if columns[i].NodeId != columns[j].NodeId {
			return columns[i].NodeId < columns[j].NodeId
		}
		if columns[i].Port != columns[j].Port {
			return columns[i].Port < columns[j].Port
		}
		return columns[i].Remark < columns[j].Remark
	})

	ispHealthStateMu.RLock()
	lastCol := ispHealthLastCollected
	lastCT := ispHealthLastConntrack
	lastXR := ispHealthLastXray
	lastPriv := ispHealthPrivateIpOnlySeen
	ispHealthStateMu.RUnlock()

	summary := IspHealthSummary{
		Hours:              hours,
		XrayActive:         hasXray || lastXR,
		ConntrackActive:    hasConntrack || lastCT,
		MultiNodeActive:    hasMultiNode || len(nodes) > 0,
		PrivateIpOnlyCount: lastPriv,
		LastCollectedAt:    lastCol,
	}

	rows := make([]IspHealthRow, 0, len(rowMap))
	for rowKey, ra := range rowMap {
		cells := make(map[string]IspHealthCell, len(ra.cells))
		bestKey := ""
		bestScore := -1
		bestRank := -1.0
		bestHasBytes := false
		bestSamples := -1
		bestBytes := int64(-1)

		for colKey, ca := range ra.cells {
			avgRtt := 0.0
			if ca.rttCount > 0 {
				avgRtt = ca.rttWeighted / float64(ca.rttCount)
			}
			sc := insight.ComputeScore(insight.MetricsInput{
				Samples:          ca.samples,
				HealthySamples:   ca.healthy,
				UnrepliedSamples: ca.unreplied,
				EarlyDropSamples: ca.earlyDrop,
				SwitchAwayCount:  ca.switchAway,
				AvgRttMs:         avgRtt,
			})
			scoreDelta := 0
			hasDelta := false
			if hours >= 12 && sc.Status != insight.StatusInsufficient && ca.rSamples >= 10 {
				rSc := insight.ComputeScore(insight.MetricsInput{
					Samples:          ca.rSamples,
					HealthySamples:   ca.rHealthy,
					UnrepliedSamples: ca.rUnreplied,
					EarlyDropSamples: ca.rEarlyDrop,
					SwitchAwayCount:  ca.rSwitchAway,
					AvgRttMs:         avgRtt,
				})
				if rSc.Status != insight.StatusInsufficient {
					// Compare recent 6h against the non-overlapping earlier window
					// (when enough prior samples exist) and clamp delta so the implied
					// baseline (sc.Score - scoreDelta) always stays within [0, 100].
					baseline := sc.Score
					prevSamples := ca.samples - ca.rSamples
					if prevSamples >= 10 {
						prevSc := insight.ComputeScore(insight.MetricsInput{
							Samples:          prevSamples,
							HealthySamples:   max(0, ca.healthy-ca.rHealthy),
							UnrepliedSamples: max(0, ca.unreplied-ca.rUnreplied),
							EarlyDropSamples: max(0, ca.earlyDrop-ca.rEarlyDrop),
							SwitchAwayCount:  max(0, ca.switchAway-ca.rSwitchAway),
							AvgRttMs:         avgRtt,
						})
						if prevSc.Status != insight.StatusInsufficient {
							baseline = prevSc.Score
						}
					}
					rawDelta := rSc.Score - baseline
					if sc.Score-rawDelta > 100 {
						rawDelta = sc.Score - 100
					}
					if sc.Score-rawDelta < 0 {
						rawDelta = sc.Score
					}
					scoreDelta = rawDelta
					hasDelta = true
				}
			}
			cells[colKey] = IspHealthCell{
				Score:            sc.Score,
				Confidence:       sc.Confidence,
				Status:           sc.Status,
				PassRate:         sc.PassRate,
				UnrepliedRate:    sc.UnrepliedRate,
				EarlyDropRate:    sc.EarlyDropRate,
				Samples:          ca.samples,
				HealthySamples:   ca.healthy,
				UnrepliedSamples: ca.unreplied,
				EarlyDropSamples: ca.earlyDrop,
				SwitchAwayCount:  ca.switchAway,
				UniqueUsers:      ca.uniqueUsers,
				BytesTotal:       ca.bytesTotal,
				AvgRttMs:         avgRtt,
				SourceMask:       ca.sourceMask,
				ScoreDelta:       scoreDelta,
				HasDelta:         hasDelta,
			}

			summary.TotalPaths++
			switch sc.Status {
			case insight.StatusHealthy:
				summary.HealthyPaths++
			case insight.StatusDegraded:
				summary.DegradedPaths++
			case insight.StatusBlocked:
				summary.BlockedPaths++
			default:
				summary.InsufficientPaths++
			}

			if sc.Status != insight.StatusInsufficient {
				// Protocol-fair ranking: continuous ExactScore + capped Bayesian
				// sample weight (250) + proven throughput bonus + real client RTT.
				rank := insight.EffectiveRankFair(sc.ExactScore, ca.samples, ca.bytesTotal, avgRtt)
				hasBytes := ca.bytesTotal > 0
				better := false
				switch {
				case bestKey == "":
					better = true
				case rank != bestRank:
					better = rank > bestRank
				case sc.Score != bestScore:
					better = sc.Score > bestScore
				case hasBytes != bestHasBytes:
					better = hasBytes
				case ca.samples != bestSamples:
					better = ca.samples > bestSamples
				case ca.bytesTotal != bestBytes:
					better = ca.bytesTotal > bestBytes
				default:
					better = colKey < bestKey
				}
				if better {
					bestRank = rank
					bestScore = sc.Score
					bestHasBytes = hasBytes
					bestSamples = ca.samples
					bestBytes = ca.bytesTotal
					bestKey = colKey
				}
			}
		}

		if bestScore < 0 {
			bestScore = 0
		}
		var provs, provsFa []string
		if pset := provincesByISP[rowKey]; len(pset) > 0 {
			provs = make([]string, 0, len(pset))
			for p := range pset {
				provs = append(provs, p)
			}
			sort.Strings(provs)
			provsFa = make([]string, 0, len(provs))
			for _, p := range provs {
				if fa := insight.IranProvinceFa(p); fa != "" {
					provsFa = append(provsFa, fa)
				} else {
					provsFa = append(provsFa, p)
				}
			}
		}
		var clientApps []string
		if aset := appsByISP[rowKey]; len(aset) > 0 {
			clientApps = make([]string, 0, len(aset))
			for app := range aset {
				clientApps = append(clientApps, app)
			}
			sort.Strings(clientApps)
		}
		rows = append(rows, IspHealthRow{
			Key:           rowKey,
			Asn:           ra.asn,
			IspName:       ra.ispName,
			IspLabelFa:    ra.ispLabelFa,
			Country:       ra.country,
			LineType:      ra.lineType,
			TotalSamples:  ra.totalSamples,
			BestColumnKey: bestKey,
			BestScore:     bestScore,
			Provinces:     provs,
			ProvincesFa:   provsFa,
			ClientApps:    clientApps,
			Cells:         cells,
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].TotalSamples != rows[j].TotalSamples {
			return rows[i].TotalSamples > rows[j].TotalSamples
		}
		return rows[i].IspName < rows[j].IspName
	})
	summary.TotalIsps = len(rows)
	summary.ScannerIspsHidden = len(hiddenScannerSet)

	hKeys := make([]int64, 0, len(hourlyMap))
	for hk := range hourlyMap {
		hKeys = append(hKeys, hk)
	}
	sort.Slice(hKeys, func(i, j int) bool { return hKeys[i] < hKeys[j] })
	timeline := make([]IspHourlyPoint, 0, len(hKeys))
	for _, hk := range hKeys {
		a := hourlyMap[hk]
		sc := insight.ComputeScore(insight.MetricsInput{
			Samples:          a.samples,
			HealthySamples:   a.healthy,
			UnrepliedSamples: a.unreplied,
			EarlyDropSamples: a.earlyDrop,
			SwitchAwayCount:  a.switchAway,
		})
		avgBytes := int64(0)
		if a.samples > 0 {
			avgBytes = a.bytes / int64(a.samples)
		}
		timeline = append(timeline, IspHourlyPoint{
			BucketHour:        hk,
			Score:             sc.Score,
			Samples:           a.samples,
			PassRate:          sc.PassRate,
			UnrepliedRate:     sc.UnrepliedRate,
			EarlyDropRate:     sc.EarlyDropRate,
			BytesTotal:        a.bytes,
			AvgBytesPerSample: avgBytes,
		})
	}

	return &IspHealthMatrixResponse{
		Summary:        summary,
		Columns:        columns,
		Rows:           rows,
		HourlyTimeline: timeline,
		AppStats:       computeClientAppStats(db, evStore, hours),
	}, nil
}

// computeClientAppStats aggregates global client-app adoption (unique users &
// share %) and connection stability (composite health score & pass rate) across
// all monitored nodes and ISPs worldwide.
func computeClientAppStats(db *gorm.DB, evStore *insight.EventStore, hours int) []IspClientAppStat {
	if db == nil {
		return nil
	}
	evHours := hours
	if evHours <= 0 || evHours > 24 {
		evHours = 24
	}
	cutoff := time.Now().Add(-time.Duration(evHours) * time.Hour).Unix()
	var rows []struct {
		ClientApp   string
		ClientEmail string
		ClientIp    string
		Signal      string
		Cnt         int
	}
	if err := db.Model(&model.IspHealthEvent{}).
		Select("client_app, client_email, client_ip, signal, COUNT(*) AS cnt").
		Where("timestamp >= ?", cutoff).
		Group("client_app, client_email, client_ip, signal").
		Scan(&rows).Error; err != nil || len(rows) == 0 {
		return nil
	}

	// Resolve IP -> Email for events missing client_email, and count distinct
	// HWID devices per (email, app) so multi-device accounts are counted
	// accurately while mobile CGNAT IP rotation never inflates uniqueUsers.
	ipToEmail := make(map[string]string)
	var localIPRows []model.InboundClientIps
	_ = db.Find(&localIPRows).Error
	for _, r := range localIPRows {
		if em := strings.ToLower(strings.TrimSpace(r.ClientEmail)); em != "" {
			for _, ip := range parseStoredIPList(r.Ips) {
				ipToEmail[ip] = em
			}
		}
	}
	var nodeIPRows []model.NodeClientIp
	_ = db.Find(&nodeIPRows).Error
	for _, r := range nodeIPRows {
		if em := strings.ToLower(strings.TrimSpace(r.Email)); em != "" {
			for _, ip := range parseStoredIPList(r.Ips) {
				ipToEmail[ip] = em
			}
		}
	}
	hwidDevicesByEmailApp := make(map[string]int)
	var hwidRows []struct {
		Email     string
		UserAgent string
		HwidHash  string
	}
	cutoffMs := cutoff * 1000
	_ = db.Table("client_hwids").
		Select("clients.email AS email, client_hwids.user_agent AS user_agent, client_hwids.hwid_hash AS hwid_hash").
		Joins("JOIN clients ON clients.sub_id = client_hwids.sub_id").
		Where("client_hwids.blocked = ? AND client_hwids.user_agent != '' AND client_hwids.last_seen >= ?", false, cutoffMs).
		Scan(&hwidRows).Error
	seenHwidKey := make(map[string]bool, len(hwidRows))
	hwidAppsByEmail := make(map[string]map[string]struct{})
	for _, hr := range hwidRows {
		em := strings.ToLower(strings.TrimSpace(hr.Email))
		app := insight.ParseClientApp(hr.UserAgent)
		if em == "" || app == "" || hr.HwidHash == "" {
			continue
		}
		if hwidAppsByEmail[em] == nil {
			hwidAppsByEmail[em] = make(map[string]struct{})
		}
		hwidAppsByEmail[em][app] = struct{}{}
		hk := em + "\x00" + app + "\x00" + hr.HwidHash
		if !seenHwidKey[hk] {
			seenHwidKey[hk] = true
			hwidDevicesByEmailApp[em+"\x00"+app]++
		}
	}
	// For single-app accounts (only 1 active HWID app in the window), safely
	// attribute unlabelled events of that account to their sole app.
	singleHwidAppByEmail := make(map[string]string, len(hwidAppsByEmail))
	for em, appSet := range hwidAppsByEmail {
		if len(appSet) == 1 {
			for app := range appSet {
				singleHwidAppByEmail[em] = app
			}
		}
	}

	type appAcc struct {
		app        string
		emails     map[string]struct{}
		samples    int
		healthy    int
		unreplied  int
		earlyDrop  int
		switchAway int
		issues     int
	}
	byApp := make(map[string]*appAcc)
	for _, r := range rows {
		app := strings.TrimSpace(r.ClientApp)
		em := strings.ToLower(strings.TrimSpace(r.ClientEmail))
		if em == "" {
			em = ipToEmail[strings.TrimSpace(r.ClientIp)]
		}
		if app == "" && evStore != nil {
			app = evStore.LookupClientAppForUser(em, r.ClientIp)
		}
		if app == "" && em != "" {
			app = singleHwidAppByEmail[em]
		}
		if app == "" {
			continue
		}
		a := byApp[app]
		if a == nil {
			a = &appAcc{
				app:    app,
				emails: make(map[string]struct{}),
			}
			byApp[app] = a
		}
		if em != "" {
			a.emails[em] = struct{}{}
		}
		switch r.Signal {
		case "healthy":
			a.samples += r.Cnt
			a.healthy += r.Cnt
		case "unreplied":
			a.samples += r.Cnt
			a.unreplied += r.Cnt
			a.issues += r.Cnt
		case "early_drop", "throttled":
			a.samples += r.Cnt
			a.earlyDrop += r.Cnt
			a.issues += r.Cnt
		case "switch_away", "sub_retry", "sub_bypass":
			a.switchAway += r.Cnt
		default:
			a.samples += r.Cnt
			a.issues += r.Cnt
		}
	}
	if len(byApp) == 0 {
		return nil
	}

	totalUserMentions := 0
	totalSamples := 0
	out := make([]IspClientAppStat, 0, len(byApp))
	for _, a := range byApp {
		sc := insight.ComputeScore(insight.MetricsInput{
			Samples:          a.samples,
			HealthySamples:   a.healthy,
			UnrepliedSamples: a.unreplied,
			EarlyDropSamples: a.earlyDrop,
			SwitchAwayCount:  a.switchAway,
		})
		uCount := 0
		for em := range a.emails {
			if devCnt := hwidDevicesByEmailApp[em+"\x00"+a.app]; devCnt > 1 {
				uCount += devCnt
			} else {
				uCount++
			}
		}
		if uCount == 0 && a.samples > 0 {
			uCount = 1
		}
		totalUserMentions += uCount
		totalSamples += a.samples
		out = append(out, IspClientAppStat{
			App:         a.app,
			UniqueUsers: uCount,
			Samples:     a.samples,
			Healthy:     a.healthy,
			Issues:      a.issues,
			SwitchAways: a.switchAway,
			Score:       sc.Score,
			PassRate:    sc.PassRate,
			Status:      sc.Status,
		})
	}

	for i := range out {
		if totalUserMentions > 0 {
			out[i].SharePct = math.Round((float64(out[i].UniqueUsers)/float64(totalUserMentions))*1000) / 10
		} else if totalSamples > 0 {
			out[i].SharePct = math.Round((float64(out[i].Samples)/float64(totalSamples))*1000) / 10
		}
	}

	// Sort primarily by actual usage volume (samples), then unique devices, then stability.
	sort.Slice(out, func(i, j int) bool {
		if out[i].Samples != out[j].Samples {
			return out[i].Samples > out[j].Samples
		}
		if out[i].UniqueUsers != out[j].UniqueUsers {
			return out[i].UniqueUsers > out[j].UniqueUsers
		}
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].App < out[j].App
	})

	if len(out) > 0 {
		out[0].MostUsed = true
	}
	// Mark the most stable proven app. Prefer apps with >= 30 samples so a tiny
	// 3-sample burst never beats a proven 10,000-sample app; fall back to >= 3
	// only when no app has reached 30 samples yet.
	minStableSamples := 30
	hasProvenApp := false
	for i := range out {
		if out[i].Status != insight.StatusInsufficient && out[i].Samples >= minStableSamples {
			hasProvenApp = true
			break
		}
	}
	if !hasProvenApp {
		minStableSamples = 3
	}
	bestStableIdx := -1
	for i := range out {
		if out[i].Status == insight.StatusInsufficient || out[i].Samples < minStableSamples {
			continue
		}
		if bestStableIdx == -1 ||
			out[i].Score > out[bestStableIdx].Score ||
			(out[i].Score == out[bestStableIdx].Score && out[i].PassRate > out[bestStableIdx].PassRate) ||
			(out[i].Score == out[bestStableIdx].Score && out[i].PassRate == out[bestStableIdx].PassRate && out[i].Samples > out[bestStableIdx].Samples) {
			bestStableIdx = i
		}
	}
	if bestStableIdx >= 0 {
		out[bestStableIdx].MostStable = true
	}
	return out
}

func upsertIspHealthDeltas(db *gorm.DB, bucketHour, now int64, deltas map[bucketDeltaKey]*bucketDelta) error {
	for _, d := range deltas {
		row := model.IspHealthBucket{
			BucketHour:       bucketHour,
			NodeId:           d.nodeId,
			NodeName:         d.nodeName,
			InboundId:        d.inboundId,
			InboundTag:       d.inboundTag,
			InboundRemark:    d.inboundRemark,
			Protocol:         d.protocol,
			Transport:        d.transport,
			Security:         d.security,
			Port:             d.port,
			Sni:              d.sni,
			Asn:              d.isp.ASN,
			IspName:          d.isp.Name,
			IspLabelFa:       d.isp.LabelFa,
			Country:          d.isp.Country,
			LineType:         d.isp.LineType,
			Samples:          d.samples,
			HealthySamples:   d.healthy,
			UnrepliedSamples: d.unreplied,
			EarlyDropSamples: d.earlyDrop,
			SwitchAwayCount:  d.switchAway,
			UniqueUsers:      len(d.uniqueSet),
			BytesTotal:       d.bytes,
			SourceMask:       d.sourceMask,
			UpdatedAt:        now,
		}
		if err := db.Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "bucket_hour"},
				{Name: "node_id"},
				{Name: "inbound_id"},
				{Name: "protocol"},
				{Name: "port"},
				{Name: "asn"},
				{Name: "isp_name"},
			},
			DoUpdates: clause.Assignments(map[string]any{
				"node_name":          d.nodeName,
				"inbound_tag":        d.inboundTag,
				"inbound_remark":     d.inboundRemark,
				"transport":          d.transport,
				"security":           d.security,
				"sni":                d.sni,
				"isp_label_fa":       d.isp.LabelFa,
				"country":            d.isp.Country,
				"line_type":          d.isp.LineType,
				"samples":            gorm.Expr("isp_health_buckets.samples + ?", d.samples),
				"healthy_samples":    gorm.Expr("isp_health_buckets.healthy_samples + ?", d.healthy),
				"unreplied_samples":  gorm.Expr("isp_health_buckets.unreplied_samples + ?", d.unreplied),
				"early_drop_samples": gorm.Expr("isp_health_buckets.early_drop_samples + ?", d.earlyDrop),
				"switch_away_count":  gorm.Expr("isp_health_buckets.switch_away_count + ?", d.switchAway),
				"unique_users":       gorm.Expr("CASE WHEN isp_health_buckets.unique_users < ? THEN ? ELSE isp_health_buckets.unique_users END", len(d.uniqueSet), len(d.uniqueSet)),
				"bytes_total":        gorm.Expr("isp_health_buckets.bytes_total + ?", d.bytes),
				"source_mask":        gorm.Expr("isp_health_buckets.source_mask | ?", d.sourceMask),
				"updated_at":         now,
			}),
		}).Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func loadEmailInboundMap(db *gorm.DB, localMeta map[int]inboundMeta) map[string][]int {
	var pairs []struct {
		Email     string
		InboundId int
	}
	_ = db.Table("client_inbounds").
		Select("clients.email AS email, client_inbounds.inbound_id AS inbound_id").
		Joins("JOIN clients ON clients.id = client_inbounds.client_id").
		Scan(&pairs).Error
	out := make(map[string][]int, len(pairs))
	for _, p := range pairs {
		if _, ok := localMeta[p.InboundId]; ok {
			out[p.Email] = append(out[p.Email], p.InboundId)
		}
	}
	return out
}

// collectOnlinePersistedClientIPs supplements live local Xray gRPC stats with
// synced node_client_ips and inbound_client_ips for currently online clients,
// allowing Master to observe ISP health across both Local and Remote Nodes
// immediately (even if a remote node has not upgraded to /insight/node-export).
func collectOnlinePersistedClientIPs(
	db *gorm.DB,
	resolver *insight.Resolver,
	deltas map[bucketDeltaKey]*bucketDelta,
	seenLocalEmails map[string]bool,
) int {
	inboundSvc := &InboundService{}
	onlineByGuid := inboundSvc.GetOnlineClientsByGuid()
	if len(onlineByGuid) == 0 {
		return 0
	}

	var nodes []model.Node
	_ = db.Find(&nodes).Error
	nodeByGuid := make(map[string]model.Node, len(nodes))
	for _, n := range nodes {
		if n.Guid != "" {
			nodeByGuid[n.Guid] = n
		}
	}

	var allInbounds []model.Inbound
	if err := db.Where("enable = ?", true).Find(&allInbounds).Error; err != nil || len(allInbounds) == 0 {
		return 0
	}
	metaByID := make(map[int]inboundMeta, len(allInbounds))
	nodeIDByInbound := make(map[int]int, len(allInbounds))
	for _, ib := range allInbounds {
		metaByID[ib.Id] = extractInboundMeta(ib)
		nid := 0
		if ib.NodeID != nil {
			nid = *ib.NodeID
		}
		nodeIDByInbound[ib.Id] = nid
	}

	// Build (nodeID, email) -> first matching inbound meta
	type nodeEmailKey struct {
		nodeID int
		email  string
	}
	var pairs []struct {
		Email     string
		InboundId int
	}
	_ = db.Table("client_inbounds").
		Select("clients.email AS email, client_inbounds.inbound_id AS inbound_id").
		Joins("JOIN clients ON clients.id = client_inbounds.client_id").
		Scan(&pairs).Error
	inboundByNodeEmail := make(map[nodeEmailKey]inboundMeta, len(pairs))
	for _, p := range pairs {
		m, ok := metaByID[p.InboundId]
		if !ok {
			continue
		}
		k := nodeEmailKey{nodeID: nodeIDByInbound[p.InboundId], email: p.Email}
		if _, exists := inboundByNodeEmail[k]; !exists {
			inboundByNodeEmail[k] = m
		}
	}

	// Load synced remote-node client IPs and local inbound_client_ips.
	var nodeIPRows []model.NodeClientIp
	_ = db.Find(&nodeIPRows).Error
	nodeIPsByGuidEmail := make(map[string][]string, len(nodeIPRows))
	for _, r := range nodeIPRows {
		if ips := parseStoredIPList(r.Ips); len(ips) > 0 {
			nodeIPsByGuidEmail[r.NodeGuid+"\x00"+r.Email] = ips
		}
	}

	var localIPRows []model.InboundClientIps
	_ = db.Find(&localIPRows).Error
	localIPsByEmail := make(map[string][]string, len(localIPRows))
	for _, r := range localIPRows {
		if ips := parseStoredIPList(r.Ips); len(ips) > 0 {
			localIPsByEmail[r.ClientEmail] = ips
		}
	}

	added := 0
	syncCutoff := time.Now().Unix() - 3600
	for guid, emails := range onlineByGuid {
		nodeID := 0
		nodeName := "Local"
		srcMask := insight.SourceXray
		if n, isRemote := nodeByGuid[guid]; isRemote {
			nodeID = n.Id
			nodeName = n.Name
			srcMask |= insight.SourceNodeSync
			// Skip legacy fallback for remote nodes that are actively syncing real
			// per-inbound buckets via SyncRemoteNodes (prevents phantom 0-byte
			// samples on the node's first inbound).
			ispHealthFlowMu.Lock()
			lastSync := syncedRemoteNodesAt[nodeID]
			ispHealthFlowMu.Unlock()
			if lastSync >= syncCutoff {
				continue
			}
		}

		for _, email := range emails {
			if nodeID == 0 && seenLocalEmails[email] {
				continue
			}
			m, ok := inboundByNodeEmail[nodeEmailKey{nodeID: nodeID, email: email}]
			if !ok {
				continue
			}
			var ips []string
			if nodeID > 0 {
				ips = nodeIPsByGuidEmail[guid+"\x00"+email]
			}
			if len(ips) == 0 {
				ips = localIPsByEmail[email]
			}
			for _, rawIP := range ips {
				isp := resolver.Lookup(rawIP)
				if isp.LineType == "private" {
					continue
				}
				_ = insight.DefaultGeoResolver().Lookup(rawIP)
				k := bucketDeltaKey{
					nodeId:    nodeID,
					inboundId: m.id,
					protocol:  m.protocol,
					port:      m.port,
					asn:       isp.ASN,
					ispName:   isp.Name,
				}
				d, exists := deltas[k]
				if !exists {
					d = &bucketDelta{
						nodeId:        nodeID,
						nodeName:      nodeName,
						inboundId:     m.id,
						inboundTag:    m.tag,
						inboundRemark: m.remark,
						protocol:      m.protocol,
						transport:     m.transport,
						security:      m.security,
						port:          m.port,
						sni:           m.sni,
						isp:           isp,
						uniqueSet:     make(map[string]struct{}),
					}
					deltas[k] = d
				}
				d.samples++
				d.healthy++
				d.uniqueSet[email] = struct{}{}
				d.sourceMask |= srcMask
				added++
			}
		}
	}
	return added
}

func parseStoredIPList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "[]" || raw == "null" {
		return nil
	}
	var entries []model.ClientIpEntry
	if err := json.Unmarshal([]byte(raw), &entries); err == nil && len(entries) > 0 {
		out := make([]string, 0, len(entries))
		for _, e := range entries {
			if ip := strings.TrimSpace(e.IP); ip != "" {
				out = append(out, ip)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	var arr []string
	if err := json.Unmarshal([]byte(raw), &arr); err == nil {
		return arr
	}
	// Fallback: newline or comma-separated IPs
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '\n' || r == ',' || r == ';' || r == ' '
	})
	return fields
}

func protocolNetKind(proto string) string {
	switch strings.ToLower(strings.TrimSpace(proto)) {
	case "hysteria", "hysteria2", "masque", "amneziawg", "wireguard", "tuic":
		return "udp"
	default:
		return "tcp"
	}
}

func matchesTransportFilter(netProto, filter string) bool {
	if filter == "" || filter == "all" {
		return true
	}
	return netProto == filter
}

func extractInboundMeta(ib model.Inbound) inboundMeta {
	proto := strings.ToLower(string(ib.Protocol))
	m := inboundMeta{
		id:       ib.Id,
		tag:      ib.Tag,
		remark:   ib.Remark,
		protocol: proto,
		port:     ib.Port,
		netProto: protocolNetKind(proto),
	}
	if m.remark == "" {
		m.remark = m.tag
	}
	if m.netProto == "udp" {
		m.transport = "udp"
	} else {
		m.transport = "tcp"
	}
	if strings.TrimSpace(ib.StreamSettings) == "" {
		return m
	}
	var ss struct {
		Network     string `json:"network"`
		Security    string `json:"security"`
		TlsSettings struct {
			ServerName string `json:"serverName"`
		} `json:"tlsSettings"`
		RealitySettings struct {
			ServerNames []string `json:"serverNames"`
			Target      string   `json:"target"`
		} `json:"realitySettings"`
	}
	if err := json.Unmarshal([]byte(ib.StreamSettings), &ss); err == nil {
		if ss.Network != "" {
			m.transport = strings.ToLower(ss.Network)
		}
		if ss.Security != "" {
			m.security = strings.ToLower(ss.Security)
		}
		if ss.TlsSettings.ServerName != "" {
			m.sni = ss.TlsSettings.ServerName
		} else if len(ss.RealitySettings.ServerNames) > 0 && ss.RealitySettings.ServerNames[0] != "" {
			m.sni = ss.RealitySettings.ServerNames[0]
		} else if ss.RealitySettings.Target != "" {
			m.sni = ss.RealitySettings.Target
		}
	}
	return m
}

var (
	ownNodeIPMu      sync.Mutex
	ownNodeIPCache   map[string]bool
	ownNodeIPUpdated time.Time
	ownNodePurgeOnce sync.Once
)

// loadExcludedOwnNodeIPs resolves all configured remote node addresses (and
// panel public IP if cached) with a 10-minute cache so inter-node sync or relay
// traffic never pollutes subscriber ISP Health telemetry.
func loadExcludedOwnNodeIPs(ctx context.Context, db *gorm.DB) map[string]bool {
	ownNodeIPMu.Lock()
	if ownNodeIPCache != nil && time.Since(ownNodeIPUpdated) < 10*time.Minute {
		cached := ownNodeIPCache
		ownNodeIPMu.Unlock()
		return cached
	}
	ownNodeIPMu.Unlock()

	excluded := make(map[string]bool)
	if db != nil {
		var nodes []model.Node
		if err := db.Select("address").Find(&nodes).Error; err == nil {
			rctx, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			for _, n := range nodes {
				addr := strings.TrimSpace(n.Address)
				if addr == "" {
					continue
				}
				if host, _, err := net.SplitHostPort(addr); err == nil {
					addr = host
				}
				if ip := net.ParseIP(addr); ip != nil {
					excluded[ip.String()] = true
					continue
				}
				if ips, err := net.DefaultResolver.LookupIPAddr(rctx, addr); err == nil {
					for _, ip := range ips {
						if ip.IP != nil {
							excluded[ip.IP.String()] = true
						}
					}
				}
			}
		}
	}

	ownNodeIPMu.Lock()
	ownNodeIPCache = excluded
	ownNodeIPUpdated = time.Now()
	ownNodeIPMu.Unlock()
	return excluded
}

// purgeOwnNodeTelemetryOnce removes historical IspHealthEvent rows belonging
// to configured remote node IPs once per process lifetime so polluted AWS/node
// IPs (like remote node relay addresses) do not linger in User Lookup.
func purgeOwnNodeTelemetryOnce(db *gorm.DB, excludedIPs map[string]bool) {
	if db == nil || len(excludedIPs) == 0 {
		return
	}
	ownNodePurgeOnce.Do(func() {
		ips := make([]string, 0, len(excludedIPs))
		for ip := range excludedIPs {
			ips = append(ips, ip)
		}
		_ = db.Where("client_ip IN ?", ips).Delete(&model.IspHealthEvent{}).Error
	})
}
