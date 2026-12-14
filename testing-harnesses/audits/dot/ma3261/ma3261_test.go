package main

import (
	"fmt"
	"sync"
	"testing"
	"unsafe"
)

type ma3261Sample struct {
	rooted, local, outside, poolFrames, poolUsed, gateQuote int64
}

func ma3261Census(c *authCtx, rec *authRecord, pool *authPiecePool) ma3261Sample {
	var out ma3261Sample
	if rec != nil {
		out.rooted = int64(rec.Depth)
		out.gateQuote = bodyProofBytes(rec)
	}
	unique := map[*xdOp]int64{}
	for _, body := range c.open {
		if d, ok := body.(*authDeltaBody); ok {
			for index, ops := range d.frames {
				if len(ops) == 0 {
					continue
				}
				key := unsafe.SliceData(ops)
				unique[key] = max(unique[key], xdFrameBytes(d.hdr.frames[index], ops))
			}
		}
	}
	for _, n := range unique {
		out.local += n
	}
	pool.mu.Lock()
	out.poolFrames, out.poolUsed = pool.fused, pool.used
	for _, elem := range pool.frames {
		ops := elem.Value.(*authPoolEnt).ops
		if len(ops) > 0 {
			delete(unique, unsafe.SliceData(ops))
		}
	}
	for _, n := range unique {
		out.outside += n
	}
	pool.mu.Unlock()
	return out
}
func TestMA3261RetainedFrameCharge(t *testing.T) {
	l := authHistoryLab(t, 3261, 12, 1300_000)
	l.migrate(AuthPolicy{MinSaving: 0.02, MaxDepth: 4, MaxBases: 2, AllowDelta: true, Order: "oldest"})
	l.reclaim()
	s := l.s
	rr := df87Scan(t, s)
	if len(rr.AuthLive) < 7 {
		t.Fatal("fixture needs a retained history", len(rr.AuthLive))
	}
	budgets := []int64{256 << 10, 3 << 20, 64 << 20}
	for _, b := range budgets {
		for _, workers := range []string{"1", "4"} {
			t.Run(fmt.Sprintf("%d/%s", b, workers), func(t *testing.T) {
				var samples []ma3261Sample
				var mu sync.Mutex
				ma3261BodyTrace = func(c *authCtx, rec *authRecord, p *authPiecePool) {
					v := ma3261Census(c, rec, p)
					mu.Lock()
					samples = append(samples, v)
					mu.Unlock()
				}
				defer func() { ma3261BodyTrace = nil }()
				n, issues := df87Bodies(t, s, rr, b, workers)
				if n != len(rr.AuthLive) || len(issues) != 0 || len(samples) != n {
					t.Fatal("body proof or census differs", n, len(samples), issues)
				}
				var local, outside, rooted, framePool, maxPool, outsideQuote int64
				for _, v := range samples {
					if v.outside > v.local || v.poolFrames > v.poolUsed {
						t.Fatal("impossible frame charge", v)
					}
					rooted = max(rooted, v.rooted)
					local = max(local, v.local)
					if v.outside > outside {
						outside = v.outside
						outsideQuote = v.gateQuote
					}
					framePool = max(framePool, v.poolFrames)
					maxPool = max(maxPool, v.poolUsed)
				}
				if rooted < 2 || local == 0 {
					t.Fatal("need nested decoded contexts", rooted, local)
				}
				t.Logf("MA3261 exact proof budget=%d workers=%s bodies=%d depth=%d local_frame_charge_peak=%d nonresident_frame_charge_peak=%d gate_quote_at_nonresident_max=%d pool_frame_charge_peak=%d pool_total_charge_peak=%d",
					b, workers, n, rooted, local, outside, outsideQuote, framePool, maxPool)
			})
		}
	}
}
