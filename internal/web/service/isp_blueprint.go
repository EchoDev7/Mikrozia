package service

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/echodev7/mikrozia/v3/internal/database"
	"github.com/echodev7/mikrozia/v3/internal/database/model"
	"github.com/echodev7/mikrozia/v3/internal/insight"
	"github.com/echodev7/mikrozia/v3/internal/util/random"
)

// ParameterRank summarizes empirical performance of one configuration dimension
// value (e.g. port "443/TCP", protocol "vless", security "reality").
type ParameterRank struct {
	Value         string  `json:"value"`
	AvgScore      int     `json:"avgScore"`
	Samples       int     `json:"samples"`
	PassRate      float64 `json:"passRate"`
	UnrepliedRate float64 `json:"unrepliedRate"`
}

// BlueprintSpec captures every configuration option needed to build a stable
// inbound matching the winning empirical profile.
type BlueprintSpec struct {
	NodeId          int    `json:"nodeId"`
	NodeName        string `json:"nodeName"`
	SourceInboundId int    `json:"sourceInboundId"`
	Remark          string `json:"remark"`
	Protocol        string `json:"protocol"`
	Port            int    `json:"port"`
	NetProto        string `json:"netProto"`
	Transport       string `json:"transport"`
	Security        string `json:"security"`
	Flow            string `json:"flow,omitempty"`
	Sni             string `json:"sni,omitempty"`
	Target          string `json:"target,omitempty"`
	Fingerprint     string `json:"fingerprint,omitempty"`
	Alpn            string `json:"alpn,omitempty"`
	Path            string `json:"path,omitempty"`
	XhttpMode       string `json:"xhttpMode,omitempty"`
	XmuxEnabled     bool   `json:"xmuxEnabled,omitempty"`
	Salamander      bool   `json:"salamander,omitempty"`
}

// ConfigBlueprint is a complete, data-backed recommendation for building a
// stable config globally or for a specific ISP/operator.
type ConfigBlueprint struct {
	Id            string        `json:"id"`
	Scope         string        `json:"scope"` // "global" or "isp"
	Asn           int           `json:"asn"`
	IspName       string        `json:"ispName"`
	IspLabelFa    string        `json:"ispLabelFa"`
	ExpectedScore int           `json:"expectedScore"`
	Confidence    int           `json:"confidence"`
	TotalSamples  int           `json:"totalSamples"`
	AlreadyExists bool          `json:"alreadyExists"`
	Spec          BlueprintSpec `json:"spec"`
	ReasonsEn     []string      `json:"reasonsEn"`
	ReasonsFa     []string      `json:"reasonsFa"`
	WarningsEn    []string      `json:"warningsEn"`
	WarningsFa    []string      `json:"warningsFa"`
}

// IspBlueprintResponse is returned by GET /panel/api/insight/blueprints.
type IspBlueprintResponse struct {
	Hours      int               `json:"hours"`
	Blueprints []ConfigBlueprint `json:"blueprints"`
	Dimensions struct {
		Protocols  []ParameterRank `json:"protocols"`
		Ports      []ParameterRank `json:"ports"`
		Transports []ParameterRank `json:"transports"`
		Securities []ParameterRank `json:"securities"`
		Nodes      []ParameterRank `json:"nodes"`
	} `json:"dimensions"`
}

// ApplyBlueprintRequest is accepted by POST /panel/api/insight/apply-blueprint.
type ApplyBlueprintRequest struct {
	Spec      BlueprintSpec `json:"spec"`
	GroupName string        `json:"groupName,omitempty"`
}

// ApplyBlueprintResult is returned after creating a new inbound from a blueprint.
type ApplyBlueprintResult struct {
	InboundId       int    `json:"inboundId"`
	Remark          string `json:"remark"`
	Port            int    `json:"port"`
	Protocol        string `json:"protocol"`
	NodeId          int    `json:"nodeId"`
	AttachedClients int    `json:"attachedClients"`
}

type richInboundProfile struct {
	spec BlueprintSpec
}

func extractRichInboundProfile(ib model.Inbound, nodeName string) richInboundProfile {
	m := extractInboundMeta(ib)
	spec := BlueprintSpec{
		NodeId:          0,
		NodeName:        nodeName,
		SourceInboundId: ib.Id,
		Remark:          m.remark,
		Protocol:        m.protocol,
		Port:            m.port,
		NetProto:        m.netProto,
		Transport:       m.transport,
		Security:        m.security,
		Sni:             m.sni,
	}
	if ib.NodeID != nil {
		spec.NodeId = *ib.NodeID
	}
	if spec.NodeName == "" {
		spec.NodeName = "Local"
	}

	if strings.TrimSpace(ib.StreamSettings) != "" {
		var ss struct {
			Network     string `json:"network"`
			Security    string `json:"security"`
			TlsSettings struct {
				ServerName string   `json:"serverName"`
				Alpn       []string `json:"alpn"`
				Settings   struct {
					Fingerprint string `json:"fingerprint"`
				} `json:"settings"`
			} `json:"tlsSettings"`
			RealitySettings struct {
				Target      string   `json:"target"`
				ServerNames []string `json:"serverNames"`
				Settings    struct {
					Fingerprint string `json:"fingerprint"`
				} `json:"settings"`
			} `json:"realitySettings"`
			WsSettings struct {
				Path string `json:"path"`
			} `json:"wsSettings"`
			XhttpSettings struct {
				Path  string `json:"path"`
				Mode  string `json:"mode"`
				Extra struct {
					Xmux map[string]any `json:"xmux"`
				} `json:"extra"`
			} `json:"xhttpSettings"`
			HysteriaSettings struct {
				Obfs struct {
					Type string `json:"type"`
				} `json:"obfs"`
			} `json:"hysteriaSettings"`
		}
		if err := json.Unmarshal([]byte(ib.StreamSettings), &ss); err == nil {
			if ss.Network != "" {
				spec.Transport = strings.ToLower(ss.Network)
			}
			if ss.Security != "" {
				spec.Security = strings.ToLower(ss.Security)
			}
			switch ss.Security {
			case "reality":
				spec.Target = ss.RealitySettings.Target
				if len(ss.RealitySettings.ServerNames) > 0 && ss.RealitySettings.ServerNames[0] != "" {
					spec.Sni = ss.RealitySettings.ServerNames[0]
				}
				spec.Fingerprint = ss.RealitySettings.Settings.Fingerprint
				if spec.Fingerprint == "" {
					spec.Fingerprint = "chrome"
				}
				if spec.Protocol == "vless" && (spec.Transport == "tcp" || spec.Transport == "raw") {
					spec.Flow = "xtls-rprx-vision"
				}
			case "tls":
				if ss.TlsSettings.ServerName != "" {
					spec.Sni = ss.TlsSettings.ServerName
				}
				if len(ss.TlsSettings.Alpn) > 0 {
					spec.Alpn = strings.Join(ss.TlsSettings.Alpn, ",")
				}
				spec.Fingerprint = ss.TlsSettings.Settings.Fingerprint
			}
			if ss.WsSettings.Path != "" {
				spec.Path = ss.WsSettings.Path
			}
			if ss.XhttpSettings.Path != "" {
				spec.Path = ss.XhttpSettings.Path
			}
			if ss.XhttpSettings.Mode != "" {
				spec.XhttpMode = ss.XhttpSettings.Mode
			}
			if len(ss.XhttpSettings.Extra.Xmux) > 0 {
				spec.XmuxEnabled = true
			}
			if strings.EqualFold(ss.HysteriaSettings.Obfs.Type, "salamander") {
				spec.Salamander = true
			}
		}
	}
	return richInboundProfile{spec: spec}
}

// GetBlueprints correlates every inbound parameter (protocol, port, transport,
// security, SNI, fingerprint, node) against observed ISP health buckets and
// produces complete, data-backed stable config blueprints.
func (s *IspHealthService) GetBlueprints(hours int, asnFilter int) (*IspBlueprintResponse, error) {
	if hours <= 0 || hours > 168 {
		hours = 168
	}
	db := database.GetDB()
	cutoff := ((time.Now().Unix() / 3600) - int64(hours)) * 3600

	query := db.Where("bucket_hour >= ?", cutoff)
	if asnFilter > 0 {
		query = query.Where("asn = ?", asnFilter)
	}
	var buckets []model.IspHealthBucket
	if err := query.Find(&buckets).Error; err != nil {
		return nil, err
	}

	nodeNameByID := map[int]string{0: "Local"}
	var nodes []model.Node
	_ = db.Find(&nodes).Error
	for _, n := range nodes {
		nodeNameByID[n.Id] = n.Name
	}

	var inbounds []model.Inbound
	_ = db.Find(&inbounds).Error
	profileByLocalID := make(map[int]richInboundProfile, len(inbounds))
	profileByNodeProtoPort := make(map[string]richInboundProfile, len(inbounds))
	for _, ib := range inbounds {
		nodeID := 0
		if ib.NodeID != nil {
			nodeID = *ib.NodeID
		}
		p := extractRichInboundProfile(ib, nodeNameByID[nodeID])
		if nodeID == 0 {
			profileByLocalID[ib.Id] = p
		}
		key := fmt.Sprintf("%d:%s:%d", nodeID, strings.ToLower(string(ib.Protocol)), ib.Port)
		profileByNodeProtoPort[key] = p
	}

	type dimAgg struct {
		samples   int
		healthy   int
		unreplied int
		earlyDrop int
		sw        int
	}
	addDim := func(m map[string]*dimAgg, key string, b model.IspHealthBucket) {
		if strings.TrimSpace(key) == "" {
			return
		}
		a := m[key]
		if a == nil {
			a = &dimAgg{}
			m[key] = a
		}
		a.samples += b.Samples
		a.healthy += b.HealthySamples
		a.unreplied += b.UnrepliedSamples
		a.earlyDrop += b.EarlyDropSamples
		a.sw += b.SwitchAwayCount
	}

	dimProto := map[string]*dimAgg{}
	dimPort := map[string]*dimAgg{}
	dimTransport := map[string]*dimAgg{}
	dimSecurity := map[string]*dimAgg{}
	dimNode := map[string]*dimAgg{}

	type pathAgg struct {
		spec       BlueprintSpec
		samples    int
		healthy    int
		unreplied  int
		earlyDrop  int
		switchAway int
		bytesTotal int64
	}
	globalPaths := map[string]*pathAgg{}
	ispPaths := map[string]map[string]*pathAgg{}
	ispMeta := map[string]struct {
		asn     int
		name    string
		labelFa string
	}{}

	verifiedASNs, verifiedNames := loadVerifiedSubscriberISPs(db)
	hasVerified := len(verifiedASNs) > 0 || len(verifiedNames) > 0

	for _, b := range buckets {
		if b.Samples <= 0 {
			continue
		}
		if hasVerified && !isVerifiedSubscriberISP(b.Asn, b.IspName, verifiedASNs, verifiedNames) {
			continue
		}
		// Exclude datacenter/VPS/hosting ASNs from Blueprints unless the caller
		// explicitly filtered for a specific ASN, matching Tab 1's Hide Datacenters default.
		if asnFilter == 0 {
			lt := b.LineType
			if canon, ok := insight.CanonicalISP(b.Asn); ok {
				lt = canon.LineType
			} else if lt == "" || lt == "fixed" {
				lt = insight.GuessLineType(b.IspName)
			}
			if lt == "datacenter" || lt == "private" {
				continue
			}
		}
		var spec BlueprintSpec
		if b.NodeId == 0 {
			if p, ok := profileByLocalID[b.InboundId]; ok {
				spec = p.spec
			}
		}
		if spec.Protocol == "" {
			if p, ok := profileByNodeProtoPort[fmt.Sprintf("%d:%s:%d", b.NodeId, strings.ToLower(b.Protocol), b.Port)]; ok {
				spec = p.spec
			}
		}
		if spec.Protocol == "" {
			netP := protocolNetKind(b.Protocol)
			nodeName := b.NodeName
			if nodeName == "" {
				nodeName = nodeNameByID[b.NodeId]
			}
			if nodeName == "" {
				nodeName = "Local"
			}
			spec = BlueprintSpec{
				NodeId:          b.NodeId,
				NodeName:        nodeName,
				SourceInboundId: b.InboundId,
				Remark:          b.InboundRemark,
				Protocol:        strings.ToLower(b.Protocol),
				Port:            b.Port,
				NetProto:        netP,
				Transport:       b.Transport,
				Security:        b.Security,
				Sni:             b.Sni,
			}
		}

		addDim(dimProto, strings.ToUpper(spec.Protocol), b)
		addDim(dimPort, fmt.Sprintf("%d/%s", spec.Port, strings.ToUpper(spec.NetProto)), b)
		addDim(dimTransport, strings.ToUpper(spec.Transport), b)
		secLabel := strings.ToUpper(spec.Security)
		if secLabel == "" || secLabel == "NONE" {
			switch strings.ToLower(spec.Protocol) {
			case "amneziawg":
				secLabel = "NOISE/AWG"
			case "wireguard":
				secLabel = "NOISE/WG"
			default:
				secLabel = "NONE"
			}
		}
		if spec.Sni != "" {
			secLabel = fmt.Sprintf("%s (%s)", secLabel, spec.Sni)
		}
		addDim(dimSecurity, secLabel, b)
		addDim(dimNode, spec.NodeName, b)

		pathKey := fmt.Sprintf("%d:%s:%d", spec.NodeId, spec.Protocol, spec.Port)
		gp := globalPaths[pathKey]
		if gp == nil {
			gp = &pathAgg{spec: spec}
			globalPaths[pathKey] = gp
		}
		gp.samples += b.Samples
		gp.healthy += b.HealthySamples
		gp.unreplied += b.UnrepliedSamples
		gp.earlyDrop += b.EarlyDropSamples
		gp.switchAway += b.SwitchAwayCount
		gp.bytesTotal += b.BytesTotal

		ispName := insight.CleanISPName(b.IspName)
		labelFa := b.IspLabelFa
		if canon, ok := insight.CanonicalISP(b.Asn); ok {
			ispName = canon.Name
			labelFa = canon.LabelFa
		} else if labelFa == b.IspName || labelFa == "" {
			labelFa = ispName
		}
		ispKey := fmt.Sprintf("%d:%s", b.Asn, ispName)
		if _, ok := ispPaths[ispKey]; !ok {
			ispPaths[ispKey] = map[string]*pathAgg{}
			ispMeta[ispKey] = struct {
				asn     int
				name    string
				labelFa string
			}{asn: b.Asn, name: ispName, labelFa: labelFa}
		}
		ip := ispPaths[ispKey][pathKey]
		if ip == nil {
			ip = &pathAgg{spec: spec}
			ispPaths[ispKey][pathKey] = ip
		}
		ip.samples += b.Samples
		ip.healthy += b.HealthySamples
		ip.unreplied += b.UnrepliedSamples
		ip.earlyDrop += b.EarlyDropSamples
		ip.switchAway += b.SwitchAwayCount
		ip.bytesTotal += b.BytesTotal
	}

	rankDim := func(m map[string]*dimAgg) []ParameterRank {
		out := make([]ParameterRank, 0, len(m))
		for k, a := range m {
			sc := insight.ComputeScore(insight.MetricsInput{
				Samples:          a.samples,
				HealthySamples:   a.healthy,
				UnrepliedSamples: a.unreplied,
				EarlyDropSamples: a.earlyDrop,
				SwitchAwayCount:  a.sw,
			})
			out = append(out, ParameterRank{
				Value:         k,
				AvgScore:      sc.Score,
				Samples:       a.samples,
				PassRate:      sc.PassRate,
				UnrepliedRate: sc.UnrepliedRate,
			})
		}
		sort.Slice(out, func(i, j int) bool {
			rI := insight.EffectiveRankScore(out[i].AvgScore, out[i].Samples)
			rJ := insight.EffectiveRankScore(out[j].AvgScore, out[j].Samples)
			if rI != rJ {
				return rI > rJ
			}
			if out[i].AvgScore != out[j].AvgScore {
				return out[i].AvgScore > out[j].AvgScore
			}
			return out[i].Samples > out[j].Samples
		})
		return out
	}

	buildBlueprint := func(id, scope string, asn int, ispName, ispLabelFa string, paths map[string]*pathAgg) *ConfigBlueprint {
		type scoredPath struct {
			agg *pathAgg
			sc  insight.ScoreResult
		}
		var list []scoredPath
		totalSamples := 0
		for _, p := range paths {
			totalSamples += p.samples
			sc := insight.ComputeScore(insight.MetricsInput{
				Samples:          p.samples,
				HealthySamples:   p.healthy,
				UnrepliedSamples: p.unreplied,
				EarlyDropSamples: p.earlyDrop,
				SwitchAwayCount:  p.switchAway,
			})
			if sc.Status != insight.StatusInsufficient {
				list = append(list, scoredPath{agg: p, sc: sc})
			}
		}
		if len(list) == 0 {
			return nil
		}
		sort.Slice(list, func(i, j int) bool {
			rI := insight.EffectiveRankFair(list[i].sc.ExactScore, list[i].agg.samples, list[i].agg.bytesTotal, 0)
			rJ := insight.EffectiveRankFair(list[j].sc.ExactScore, list[j].agg.samples, list[j].agg.bytesTotal, 0)
			if rI != rJ {
				return rI > rJ
			}
			if list[i].sc.Score != list[j].sc.Score {
				return list[i].sc.Score > list[j].sc.Score
			}
			return list[i].agg.bytesTotal > list[j].agg.bytesTotal
		})

		best := list[0]
		if scope == "isp" && (best.sc.Score < 50 || best.agg.samples < 5) {
			return nil
		}
		spec := best.agg.spec
		prefix := "Stable"
		if scope == "isp" && ispName != "" {
			prefix = strings.Fields(ispName)[0]
		}
		spec.Remark = fmt.Sprintf("%s-%s-%d", prefix, strings.ToUpper(spec.Protocol), spec.Port)

		stackParts := []string{strings.ToUpper(spec.Protocol), strings.ToUpper(spec.Transport)}
		if sec := strings.ToUpper(strings.TrimSpace(spec.Security)); sec != "" && sec != "NONE" {
			stackParts = append(stackParts, sec)
		}
		stackLabel := strings.Join(stackParts, " / ")

		reasonsEn := []string{
			fmt.Sprintf(
				"Highest empirical score: %d/100 (%d%% pass rate across %d samples on %s).",
				best.sc.Score, int(best.sc.PassRate), best.agg.samples, spec.NodeName,
			),
			fmt.Sprintf(
				"Winning stack: %s on port %d/%s (Conntrack unreplied: %.1f%%, Switch-Aways: %d).",
				stackLabel,
				spec.Port, strings.ToUpper(spec.NetProto), best.sc.UnrepliedRate, best.agg.switchAway,
			),
		}
		reasonsFa := []string{
			fmt.Sprintf(
				"بالاترین امتیاز واقعی: %d از ۱۰۰ (نرخ موفقیت %d%% در %d نمونه روی نود \u2066\u200e%s\u200e\u2069).",
				best.sc.Score, int(best.sc.PassRate), best.agg.samples, spec.NodeName,
			),
			fmt.Sprintf(
				"ترکیب برنده: \u2066\u200e%s\u200e\u2069 روی پورت \u2066\u200e%d/%s\u200e\u2069 (بی\u200cپاسخ Conntrack: %.1f%%، پرش کاربر: %d).",
				stackLabel,
				spec.Port, strings.ToUpper(spec.NetProto), best.sc.UnrepliedRate, best.agg.switchAway,
			),
		}

		var warningsEn, warningsFa []string
		for i := len(list) - 1; i >= 1 && len(warningsEn) < 2; i-- {
			w := list[i]
			if w.sc.Status == insight.StatusBlocked || w.sc.UnrepliedRate >= 30 {
				warningsEn = append(warningsEn, fmt.Sprintf(
					"Avoid %s (%d/%s): score %d/100, %.1f%% Conntrack unreplied, %d switch-aways.",
					w.agg.spec.Remark, w.agg.spec.Port, strings.ToUpper(w.agg.spec.NetProto),
					w.sc.Score, w.sc.UnrepliedRate, w.agg.switchAway,
				))
				warningsFa = append(warningsFa, fmt.Sprintf(
					"پرهیز از %s (پورت %d/%s): امتیاز %d از ۱۰۰، %.1f%% بی\u200cپاسخ در Conntrack و %d پرش کاربر.",
					w.agg.spec.Remark, w.agg.spec.Port, strings.ToUpper(w.agg.spec.NetProto),
					w.sc.Score, w.sc.UnrepliedRate, w.agg.switchAway,
				))
			}
		}

		return &ConfigBlueprint{
			Id:            id,
			Scope:         scope,
			Asn:           asn,
			IspName:       ispName,
			IspLabelFa:    ispLabelFa,
			ExpectedScore: best.sc.Score,
			Confidence:    best.sc.Confidence,
			TotalSamples:  totalSamples,
			AlreadyExists: spec.SourceInboundId > 0,
			Spec:          spec,
			ReasonsEn:     reasonsEn,
			ReasonsFa:     reasonsFa,
			WarningsEn:    warningsEn,
			WarningsFa:    warningsFa,
		}
	}

	resp := &IspBlueprintResponse{
		Hours:      hours,
		Blueprints: make([]ConfigBlueprint, 0),
	}
	resp.Dimensions.Protocols = rankDim(dimProto)
	resp.Dimensions.Ports = rankDim(dimPort)
	resp.Dimensions.Transports = rankDim(dimTransport)
	resp.Dimensions.Securities = rankDim(dimSecurity)
	resp.Dimensions.Nodes = rankDim(dimNode)

	if asnFilter == 0 {
		if globalBP := buildBlueprint("global", "global", 0, "All Observed ISPs", "همه اپراتورها", globalPaths); globalBP != nil {
			resp.Blueprints = append(resp.Blueprints, *globalBP)
		}
	}

	var ispBPs []ConfigBlueprint
	for ispKey, paths := range ispPaths {
		meta := ispMeta[ispKey]
		if bp := buildBlueprint("isp:"+ispKey, "isp", meta.asn, meta.name, meta.labelFa, paths); bp != nil {
			ispBPs = append(ispBPs, *bp)
		}
	}
	sort.Slice(ispBPs, func(i, j int) bool {
		if ispBPs[i].TotalSamples != ispBPs[j].TotalSamples {
			return ispBPs[i].TotalSamples > ispBPs[j].TotalSamples
		}
		return ispBPs[i].ExpectedScore > ispBPs[j].ExpectedScore
	})
	resp.Blueprints = append(resp.Blueprints, ispBPs...)

	return resp, nil
}

// ApplyBlueprint creates a real, ready-to-use Inbound from a BlueprintSpec
// (using either the user-supplied port/remark or safe non-conflicting defaults),
// automatically generating fresh REALITY keys or using the active panel TLS cert.
func (s *IspHealthService) ApplyBlueprint(req ApplyBlueprintRequest) (*ApplyBlueprintResult, error) {
	spec := req.Spec
	proto := strings.ToLower(strings.TrimSpace(spec.Protocol))
	if proto == "" {
		proto = "vless"
	}
	if spec.Port < 1 || spec.Port > 65535 {
		return nil, errors.New("invalid blueprint port")
	}
	remark := strings.TrimSpace(spec.Remark)
	if remark == "" {
		remark = fmt.Sprintf("Blueprint-%s-%d", strings.ToUpper(proto), spec.Port)
	}

	inbound := &model.Inbound{
		Remark:   remark,
		Enable:   true,
		Protocol: model.Protocol(proto),
		Port:     spec.Port,
		Tag:      fmt.Sprintf("inbound-%d-%s", spec.Port, random.Seq(4)),
		Sniffing: `{"enabled":true,"destOverride":["http","tls","quic","fakedns"],"metadataOnly":false,"routeOnly":false}`,
	}
	if spec.NodeId > 0 {
		nid := spec.NodeId
		inbound.NodeID = &nid
	}

	// Build protocol-specific settings JSON.
	switch model.Protocol(proto) {
	case model.VLESS:
		inbound.Settings = `{"clients":[],"decryption":"none","fallbacks":[]}`
	case model.Trojan:
		inbound.Settings = `{"clients":[],"fallbacks":[]}`
	case model.VMESS:
		inbound.Settings = `{"clients":[]}`
	case model.Hysteria:
		inbound.Settings = `{"version":2,"clients":[]}`
	default:
		inbound.Settings = `{"clients":[]}`
	}

	// Build StreamSettings JSON matching every recommended blueprint option.
	stream := map[string]any{
		"network":  spec.Transport,
		"security": spec.Security,
	}
	if stream["network"] == "" {
		if protocolNetKind(proto) == "udp" {
			stream["network"] = "udp"
		} else {
			stream["network"] = "tcp"
		}
	}
	if stream["security"] == "" {
		stream["security"] = "none"
	}

	switch spec.Security {
	case "reality":
		ecdhKey, err := ecdh.X25519().GenerateKey(rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("generate reality keypair: %w", err)
		}
		privKey := base64.RawURLEncoding.EncodeToString(ecdhKey.Bytes())
		pubKey := base64.RawURLEncoding.EncodeToString(ecdhKey.PublicKey().Bytes())
		shortIDBytes := make([]byte, 4)
		_, _ = rand.Read(shortIDBytes)
		sni := strings.TrimSpace(spec.Sni)
		if sni == "" {
			sni = "aws.amazon.com"
		}
		target := strings.TrimSpace(spec.Target)
		if target == "" {
			target = sni + ":443"
		}
		fp := strings.TrimSpace(spec.Fingerprint)
		if fp == "" {
			fp = "chrome"
		}
		stream["realitySettings"] = map[string]any{
			"show":        false,
			"xver":        0,
			"target":      target,
			"serverNames": []string{sni},
			"privateKey":  privKey,
			"shortIds":    []string{hex.EncodeToString(shortIDBytes)},
			"settings": map[string]any{
				"publicKey":   pubKey,
				"fingerprint": fp,
				"spiderX":     "/" + random.Seq(12),
			},
		}
	case "tls":
		settingSvc := SettingService{}
		certFile, _ := settingSvc.GetCertFile()
		keyFile, _ := settingSvc.GetKeyFile()
		alpn := []string{"h2", "http/1.1"}
		if strings.TrimSpace(spec.Alpn) != "" {
			parts := strings.Split(spec.Alpn, ",")
			alpn = make([]string, 0, len(parts))
			for _, p := range parts {
				if trimmed := strings.TrimSpace(p); trimmed != "" {
					alpn = append(alpn, trimmed)
				}
			}
		}
		tlsObj := map[string]any{
			"serverName": spec.Sni,
			"alpn":       alpn,
			"settings": map[string]any{
				"fingerprint": spec.Fingerprint,
			},
		}
		if certFile != "" && keyFile != "" {
			tlsObj["certificates"] = []map[string]any{
				{
					"certificateFile": certFile,
					"keyFile":         keyFile,
					"ocspStapling":    3600,
				},
			}
		}
		stream["tlsSettings"] = tlsObj
	}

	switch strings.ToLower(spec.Transport) {
	case "ws":
		path := spec.Path
		if path == "" {
			path = "/" + random.Seq(8) + "?ed=2048"
		}
		stream["wsSettings"] = map[string]any{
			"path": path,
		}
	case "xhttp":
		path := spec.Path
		if path == "" {
			path = "/" + random.Seq(8)
		}
		mode := spec.XhttpMode
		if mode == "" {
			mode = "packet-up"
		}
		xh := map[string]any{
			"path": path,
			"mode": mode,
		}
		if spec.XmuxEnabled {
			xh["extra"] = map[string]any{
				"xmux": map[string]any{
					"maxConcurrency":   "8-16",
					"cMaxReuseTimes":   "32-64",
					"hMaxRequestTimes": "200-400",
					"hMaxReusableSecs": "300-600",
					"hKeepAlivePeriod": 15,
				},
			}
		}
		stream["xhttpSettings"] = xh
	}

	if model.Protocol(proto) == model.Hysteria && spec.Salamander {
		stream["hysteriaSettings"] = map[string]any{
			"version": 2,
			"obfs": map[string]any{
				"type":     "salamander",
				"password": random.Seq(16),
			},
		}
	}

	rawStream, err := json.Marshal(stream)
	if err != nil {
		return nil, err
	}
	inbound.StreamSettings = string(rawStream)

	inboundSvc := InboundService{}
	created, needRestart, err := inboundSvc.AddInbound(inbound)
	if err != nil {
		return nil, err
	}

	attached := 0
	if groupName := strings.TrimSpace(req.GroupName); groupName != "" {
		db := database.GetDB()
		var members []model.ClientRecord
		if db != nil && db.Where("group_name = ?", groupName).Find(&members).Error == nil {
			clientSvc := ClientService{}
			for _, m := range members {
				if restart, aErr := clientSvc.Attach(&inboundSvc, m.Id, []int{created.Id}); aErr == nil {
					attached++
					if restart {
						needRestart = true
					}
				}
			}
		}
	}

	if needRestart {
		(&XrayService{}).SetToNeedRestart()
	}

	nodeId := 0
	if created.NodeID != nil {
		nodeId = *created.NodeID
	}
	return &ApplyBlueprintResult{
		InboundId:       created.Id,
		Remark:          created.Remark,
		Port:            created.Port,
		Protocol:        string(created.Protocol),
		NodeId:          nodeId,
		AttachedClients: attached,
	}, nil
}
