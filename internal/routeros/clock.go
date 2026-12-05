package routeros

import (
	"context"
	"strings"
)

// ClockSnapshot captures read-only /system/clock attributes from RouterOS.
type ClockSnapshot struct {
	State        string `json:"state"`
	Date         string `json:"date,omitempty"`
	Time         string `json:"time,omitempty"`
	TimeZoneName string `json:"timeZoneName,omitempty"`
	GmtOffset    string `json:"gmtOffset,omitempty"`
}

// GetSystemClock queries /system/clock/print on RouterOS without mutating router state.
func (c Client) GetSystemClock(parent context.Context, cfg NATConnConfig) ClockSnapshot {
	conn, r, state := c.dialAndLoginNAT(parent, cfg)
	if state != "ok" {
		return ClockSnapshot{State: state}
	}
	defer conn.Close()

	if err := writeSentence(conn, []string{
		"/system/clock/print",
		"=.proplist=date,time,time-zone-name,gmt-offset",
	}); err != nil {
		return ClockSnapshot{State: "unreachable"}
	}
	st, rows := readNATRecords(r)
	if st != "ok" {
		return ClockSnapshot{State: st}
	}
	if len(rows) == 0 {
		return ClockSnapshot{State: "invalid_reply"}
	}
	row := rows[0]
	return ClockSnapshot{
		State:        "ok",
		Date:         strings.TrimSpace(row["date"]),
		Time:         strings.TrimSpace(row["time"]),
		TimeZoneName: strings.TrimSpace(row["time-zone-name"]),
		GmtOffset:    strings.TrimSpace(row["gmt-offset"]),
	}
}
