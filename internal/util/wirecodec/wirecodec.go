// Package wirecodec holds the shared envelope codec for node-to-node config
// transport: zstd (de)compression, SHA-256 integrity hashing, and the header /
// capability constants both the panel (sender) and node (receiver) agree on.
package wirecodec

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"runtime"

	"github.com/klauspost/compress/zstd"
)

const (
	// HashHeader carries the lowercase-hex SHA-256 of the (uncompressed) body.
	HashHeader = "X-Config-Sha256"
	// CapsHeader is set by a node on its API responses to advertise support.
	CapsHeader = "X-3x-Node-Caps"
	// MasterPushHeader marks a request as a master's push, whatever its token scope.
	MasterPushHeader = "X-3x-Master-Push"
	// EncodingZstd is the Content-Encoding value for a zstd-compressed body.
	EncodingZstd = "zstd"
	// CapZstd is the capability token advertised in CapsHeader.
	CapZstd = "zstd"
	// NodeCaps is the full CapsHeader value this build advertises.
	NodeCaps = CapZstd

	// maxDecodeBytes bounds in-memory decompression to defuse a zstd bomb from
	// an (authenticated) node-API caller.
	maxDecodeBytes = 16 << 20

	// Node requests reuse a small history and keep a fixed upper bound on
	// retained encoder workspaces (~10 MiB instead of 70-280 MiB on MikroTik).
	encoderWindow     = 1 << 20
	maxEncoderWorkers = 4
)

// EncodeAll/DecodeAll on these shared instances are safe for concurrent use.
var (
	encoderWorkers = min(maxEncoderWorkers, runtime.GOMAXPROCS(0))
	encoderSlots   = make(chan struct{}, encoderWorkers)
	zstdEncoder, _ = zstd.NewWriter(
		nil,
		zstd.WithWindowSize(encoderWindow),
		zstd.WithEncoderConcurrency(encoderWorkers),
		zstd.WithLowerEncoderMem(true),
	)
	decoderWorkers = min(maxEncoderWorkers, runtime.GOMAXPROCS(0))
	zstdDecoder, _ = zstd.NewReader(
		nil,
		zstd.WithDecoderMaxMemory(maxDecodeBytes),
		zstd.WithDecoderConcurrency(decoderWorkers),
	)
)

// Compress zstd-compresses b.
func Compress(b []byte) []byte {
	out, _ := CompressContext(context.Background(), b)
	return out
}

// CompressContext lets a caller cancel while waiting for a bounded encoder slot.
func CompressContext(ctx context.Context, b []byte) ([]byte, error) {
	select {
	case encoderSlots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-encoderSlots }()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return zstdEncoder.EncodeAll(b, nil), nil
}

// Decompress zstd-decompresses src, rejecting output larger than maxOut (and any
// input that would blow the in-memory bomb ceiling).
func Decompress(src []byte, maxOut int) ([]byte, error) {
	out, err := zstdDecoder.DecodeAll(src, nil)
	if err != nil {
		return nil, err
	}
	if maxOut > 0 && len(out) > maxOut {
		return nil, errors.New("wirecodec: decompressed body exceeds limit")
	}
	return out, nil
}

// Sha256Hex returns the lowercase-hex SHA-256 of b.
func Sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
