package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA3264IndependentProofsDuplicateOnePieceRead(t *testing.T) {
	const bodies = 8
	for _, parallel := range []bool{false, true} {
		t.Run(fmt.Sprint(parallel), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			common := bytes.Repeat([]byte{0x63}, 80<<10)
			parts, e := s.authWritePieces(context.Background(), common)
			mustOK(t, e)
			if len(parts) != 1 {
				t.Fatal("shared payload not one real physical piece")
			}
			var bodiesSHA [bodies][32]byte
			for i := range bodies {
				suffix := bytes.Repeat([]byte{byte(i + 7)}, 4096)
				extra, e := s.authWritePieces(context.Background(), suffix)
				mustOK(t, e)
				if len(extra) != 1 {
					t.Fatal("tail not one piece")
				}
				sum := sha256.Sum256(append(bytes.Clone(common), suffix...))
				bodiesSHA[i] = sum
				mustOK(t, s.authPublish(&authRecord{SHA: sum, Size: int64(len(common) + len(suffix)), Gen: 1, Form: authFormPin, Pieces: []authPiece{parts[0], extra[0]}}))
			}
			pool := newAuthPiecePool(1 << 20)
			seen := make(chan struct{}, bodies)
			gate := make(chan struct{})
			open := func() {
				select {
				case <-gate:
				default:
					close(gate)
				}
			}
			defer open()
			var storage atomic.Int64
			ma3264BeforePieceStorage = func(c *authCtx, p authPiece) {
				if c.vp == pool && p.SHA == parts[0].SHA {
					storage.Add(1)
					if parallel {
						seen <- struct{}{}
						<-gate
					}
				}
			}
			defer func() { ma3264BeforePieceStorage = nil }()
			prove := func(i int) error {
				ctx := s.newAuthScanCtx()
				defer ctx.close()
				ctx.vp, ctx.fp = pool, pool
				ctx.sizeForProof(int64(len(common) + 4096))
				return s.verifyBodyIn(ctx, bodiesSHA[i], make([]byte, authReadPiece))
			}
			if parallel {
				done := make(chan error, bodies)
				for i := range bodies {
					go func() { done <- prove(i) }()
				}
				// Stop waiting if a future implementation shares the read. Always
				// release the shared storage barrier and collect all proofs first.
				timeout := time.NewTimer(2 * time.Second)
				reached := 0
				for reached < bodies {
					select {
					case <-seen:
						reached++
					case <-timeout.C:
						reached = bodies
					}
				}
				timeout.Stop()
				open()
				var firstErr error
				for range bodies {
					if e := <-done; e != nil && firstErr == nil {
						firstErr = e
					}
				}
				mustOK(t, firstErr)
			} else {
				for i := range bodies {
					mustOK(t, prove(i))
				}
			}
			expected := int64(1)
			if parallel {
				expected = bodies
			}
			if got := storage.Load(); got != expected {
				t.Fatalf("proofs=%d parallel=%v shared-piece storage calls=%d want=%d", bodies, parallel, got, expected)
			}
			t.Logf("MA3264 exact proofs=%d parallel=%v shared_piece_storage_calls=%d pool_cap=%d", bodies, parallel, storage.Load(), pool.cap)
		})
	}
}
