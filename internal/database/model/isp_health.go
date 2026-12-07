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
