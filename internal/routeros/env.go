package routeros

import (
	"context"
	"strings"
)

// EnvSyncResult reports the outcome of reconciling one /container/envs entry on RouterOS.
type EnvSyncResult struct {
	State   string `json:"state"`
	Envlist string `json:"envlist,omitempty"`
	Action  string `json:"action,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// SyncContainerEnv reconciles a single key/value entry inside the active Mikrozia
// container's RouterOS /container/envs list (for example XUI_PORT inside MIKROZIA_ENV).
// It never modifies any other environment variable or container property.
func (c Client) SyncContainerEnv(parent context.Context, cfg NATConnConfig, containerComment, envKey, envValue string) EnvSyncResult {
	key := strings.TrimSpace(envKey)
	val := strings.TrimSpace(envValue)
	if key == "" || val == "" {
		return EnvSyncResult{State: "invalid", Detail: "environment key and value are required"}
	}

	conn, r, state := c.dialAndLoginNAT(parent, cfg)
	if state != "ok" {
		return EnvSyncResult{State: state, Detail: "RouterOS API login/connection failed: " + state}
	}
	defer conn.Close()

	if err := writeSentence(conn, []string{
		"/container/print",
		"=.proplist=.id,name,tag,remote-image,envlist,envlists,status,running,comment",
	}); err != nil {
		return EnvSyncResult{State: "unreachable", Detail: "failed to query /container/print"}
	}
	st, containers := readNATRecords(r)
	if st != "ok" {
		return EnvSyncResult{State: st, Detail: "failed to read /container/print: " + st}
	}

	envlist := findActiveMikroziaEnvlist(containers, containerComment)
	if envlist == "" {
		return EnvSyncResult{State: "not_found", Detail: "no active Mikrozia container envlist found on RouterOS"}
	}

	if err := writeSentence(conn, []string{
		"/container/envs/print",
		"=.proplist=.id,list,key,name,value",
	}); err != nil {
		return EnvSyncResult{State: "unreachable", Envlist: envlist, Detail: "failed to query /container/envs/print"}
	}
	st, envRows := readNATRecords(r)
	if st != "ok" {
		return EnvSyncResult{State: st, Envlist: envlist, Detail: "failed to read /container/envs/print: " + st}
	}

	for _, row := range envRows {
		rowList := strings.TrimSpace(row["list"])
		if rowList != envlist {
			continue
		}
		rowKey := strings.TrimSpace(row["key"])
		if rowKey == "" {
			rowKey = strings.TrimSpace(row["name"])
		}
		if rowKey != key {
			continue
		}
		if strings.TrimSpace(row["value"]) == val {
			return EnvSyncResult{State: "ok", Envlist: envlist, Action: "unchanged"}
		}
		id := strings.TrimSpace(row[".id"])
		if id == "" {
			return EnvSyncResult{State: "error", Envlist: envlist, Detail: "matched env entry missing .id"}
		}
		if err := writeSentence(conn, []string{
			"/container/envs/set",
			"=.id=" + id,
			"=value=" + val,
		}); err != nil {
			return EnvSyncResult{State: "unreachable", Envlist: envlist, Detail: "failed to send /container/envs/set"}
		}
		cmdSt, _, cmdMsg := readCommandResult(r)
		if cmdSt != "ok" {
			return EnvSyncResult{State: cmdSt, Envlist: envlist, Detail: "RouterOS /container/envs/set failed: " + cmdMsg}
		}
		return EnvSyncResult{State: "ok", Envlist: envlist, Action: "updated"}
	}

	// Entry does not exist yet in this envlist — add it cleanly.
	if err := writeSentence(conn, []string{
		"/container/envs/add",
		"=list=" + envlist,
		"=key=" + key,
		"=value=" + val,
	}); err != nil {
		return EnvSyncResult{State: "unreachable", Envlist: envlist, Detail: "failed to send /container/envs/add"}
	}
	cmdSt, _, cmdMsg := readCommandResult(r)
	if cmdSt != "ok" {
		return EnvSyncResult{State: cmdSt, Envlist: envlist, Detail: "RouterOS /container/envs/add failed: " + cmdMsg}
	}
	return EnvSyncResult{State: "ok", Envlist: envlist, Action: "added"}
}

func findActiveMikroziaEnvlist(rows []map[string]string, containerComment string) string {
	wantComment := strings.TrimSpace(containerComment)
	var fallback string
	for _, row := range rows {
		spec := rowToUpdateSpec(row)
		list := firstEnvlistName(spec.Envlist)
		if list == "" {
			continue
		}
		if wantComment != "" && spec.Comment == wantComment {
			return list
		}
		if isMikroziaSpec(spec) {
			if spec.Status == "running" {
				return list
			}
			if fallback == "" {
				fallback = list
			}
		}
	}
	return fallback
}

func firstEnvlistName(raw string) string {
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
