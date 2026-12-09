package model

// IspHealthBucket stores hourly aggregated connection-health metrics per
// (BucketHour, NodeId, InboundId, Asn, IspName, Protocol, Port).
// It combines passive Xray telemetry, MikroTik RouterOS Conntrack signals,
// User Switch-Away signals, and synced remote-node rollups without storing
// raw per-connection rows so SQLite/PostgreSQL footprint stays minimal.
type IspHealthBucket struct {
	Id               int     `json:"id" gorm:"primaryKey;autoIncrement"`
	BucketHour       int64   `json:"bucketHour" gorm:"index:idx_isp_health_bucket_hour;uniqueIndex:idx_isp_health_unique"`
	NodeId           int     `json:"nodeId" gorm:"default:0;uniqueIndex:idx_isp_health_unique"`
	NodeName         string  `json:"nodeName" gorm:"size:128"`
	InboundId        int     `json:"inboundId" gorm:"uniqueIndex:idx_isp_health_unique"`
	InboundTag       string  `json:"inboundTag" gorm:"size:128"`
	InboundRemark    string  `json:"inboundRemark" gorm:"size:255"`
	Protocol         string  `json:"protocol" gorm:"size:32;uniqueIndex:idx_isp_health_unique"`
	Transport        string  `json:"transport" gorm:"size:32"`
	Security         string  `json:"security" gorm:"size:32"`
	Port             int     `json:"port" gorm:"uniqueIndex:idx_isp_health_unique"`
	Sni              string  `json:"sni" gorm:"size:255"`
	Asn              int     `json:"asn" gorm:"uniqueIndex:idx_isp_health_unique"`
	IspName          string  `json:"ispName" gorm:"size:128;uniqueIndex:idx_isp_health_unique"`
	IspLabelFa       string  `json:"ispLabelFa" gorm:"size:128"`
	Country          string  `json:"country" gorm:"size:8"`
	LineType         string  `json:"lineType" gorm:"size:24"`
	Samples          int     `json:"samples"`
	HealthySamples   int     `json:"healthySamples"`
	UnrepliedSamples int     `json:"unrepliedSamples"`
	EarlyDropSamples int     `json:"earlyDropSamples"`
	SwitchAwayCount  int     `json:"switchAwayCount"`
	UniqueUsers      int     `json:"uniqueUsers"`
	BytesTotal       int64   `json:"bytesTotal"`
	AvgRttMs         float64 `json:"avgRttMs"`
	SourceMask       int     `json:"sourceMask"`
	UpdatedAt        int64   `json:"updatedAt"`
}

func (IspHealthBucket) TableName() string {
	return "isp_health_buckets"
}

// IspHealthEvent persists recent 24h per-user/IP/app telemetry signals so
// Mikrozia Insight drill-down tables survive container restarts and upgrades.
type IspHealthEvent struct {
	Id          int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Timestamp   int64  `json:"timestamp" gorm:"index:idx_isp_event_ts"`
	NodeId      int    `json:"nodeId" gorm:"index:idx_isp_event_lookup"`
	NodeName    string `json:"nodeName" gorm:"size:128"`
	InboundId   int    `json:"inboundId" gorm:"index:idx_isp_event_lookup"`
	Port        int    `json:"port"`
	Protocol    string `json:"protocol" gorm:"size:32"`
	Asn         int    `json:"asn" gorm:"index:idx_isp_event_lookup"`
	IspName     string `json:"ispName" gorm:"size:128"`
	ClientEmail string `json:"clientEmail" gorm:"size:128"`
	ClientIp    string `json:"clientIp" gorm:"size:64"`
	ClientApp   string `json:"clientApp" gorm:"size:64"`
	Province    string `json:"province" gorm:"size:64"`
	Signal      string `json:"signal" gorm:"size:32"`
	Detail      string `json:"detail" gorm:"size:255"`
	Bytes       int64  `json:"bytes"`
}

func (IspHealthEvent) TableName() string {
	return "isp_health_events"
}

// IspGeoCache caches /24 prefix -> Province/City metadata (30-day TTL) for
// verified subscriber IPs so Iranian province breakdowns work without external
// lookups on every request.
type IspGeoCache struct {
	Id         int    `json:"id" gorm:"primaryKey;autoIncrement"`
	Prefix24   string `json:"prefix24" gorm:"size:32;uniqueIndex"`
	Country    string `json:"country" gorm:"size:8"`
	Province   string `json:"province" gorm:"size:64"`
	ProvinceFa string `json:"provinceFa" gorm:"size:64"`
	City       string `json:"city" gorm:"size:64"`
	UpdatedAt  int64  `json:"updatedAt" gorm:"index"`
}

func (IspGeoCache) TableName() string {
	return "isp_geo_cache"
}
