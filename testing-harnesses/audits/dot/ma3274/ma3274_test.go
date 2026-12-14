package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

func ma3274Pins(t *testing.T, shared bool) (*Store, reachabilityResult) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	t.Cleanup(func() { s.Close() })
	var rr reachabilityResult
	common := bytes.Repeat([]byte{0x72}, 16*xdPieceSize)
	for j := range 8 {
		x := bytes.Clone(common)
		if !shared {
			for i := 0; i < len(x); i += xdPieceSize {
				binary.LittleEndian.PutUint64(x[i:], uint64(j*4096+i/xdPieceSize))
			}
		} else {
			// Canonicalize each common chunk identically across every body.
			for i := 0; i < len(x); i += xdPieceSize {
				binary.LittleEndian.PutUint64(x[i:], uint64(i/xdPieceSize))
			}
		}
		x = append(x, bytes.Repeat([]byte{byte(j + 1)}, 4096)...)
		pieces, e := s.authWritePieces(context.Background(), x)
		mustOK(t, e)
		h := sha256.Sum256(x)
		mustOK(t, s.authPublish(&authRecord{SHA: h, Size: int64(len(x)), Gen: 1, Form: authFormPin, Pieces: pieces}))
		rr.AuthLive = append(rr.AuthLive, hex.EncodeToString(h[:]))
	}
	return s, rr
}

func TestMA3274AppliedPieceSharing(t *testing.T) {
	defer ma3270Share.Store(false)
	for _, shape := range []string{"shared-pins", "disjoint-pins", "deep-delta"} {
		t.Run(shape, func(t *testing.T) {
			var s *Store
			var rr reachabilityResult
			if shape == "deep-delta" {
				l := authHistoryLab(t, 3274, 8, 900_000)
				l.migrate(AuthPolicy{MinSaving: 0.02, MaxDepth: 4, MaxBases: 2, AllowDelta: true, Order: "oldest"})
				l.reclaim()
				s = l.s
				rr = df87Scan(t, s)
			} else {
				s, rr = ma3274Pins(t, shape == "shared-pins")
			}
			if len(rr.AuthLive) < 6 {
				t.Fatal("too few genuine proof jobs", len(rr.AuthLive))
			}
			for _, budget := range []int64{256 << 10, 2 << 20} {
				for _, workers := range []string{"1", "4"} {
					var ref []VerifyIssue
					for arm := range 3 {
						ma3270Share.Store(arm == 1)
						var reads, ownedBytes atomic.Int64
						ma3264BeforePieceStorage = func(_ *authCtx, p authPiece) { reads.Add(1); ownedBytes.Add(p.Len) }
						start := time.Now()
						n, issues := df87Bodies(t, s, rr, budget, workers)
						elapsed := time.Since(start)
						ma3264BeforePieceStorage = nil
						if arm == 0 {
							ref = issues
						}
						if n != len(rr.AuthLive) || len(issues) != 0 || !reflect.DeepEqual(ref, issues) {
							t.Fatal("proof result changed", n, issues, ref)
						}
						if reads.Load() == 0 {
							t.Fatal("no physical-reader path called")
						}
						t.Logf("MA3274 exact applied shape=%s budget=%d workers=%s arm=%d proofs=%d reads=%d read_claimed_bytes=%d elapsed_ns=%d",
							shape, budget, workers, arm, n, reads.Load(), ownedBytes.Load(), elapsed.Nanoseconds())
					}
				}
			}
		})
	}
}
