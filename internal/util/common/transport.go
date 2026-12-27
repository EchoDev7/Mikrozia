package common

import "strings"

// IsTCPTransport reports whether network selects Xray's raw TCP transport
// ("tcp" or its Xray-core v25+ alias "raw").
func IsTCPTransport(network string) bool {
	return strings.EqualFold(network, "tcp") || strings.EqualFold(network, "raw")
}
