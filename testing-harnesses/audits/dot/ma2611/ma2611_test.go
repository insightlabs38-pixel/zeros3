package main

import (
	"slices"
	"testing"
	"time"
)

func TestMA2611BodyProofCapsInventory(t *testing.T) {
	for _, shape := range []struct {
		label        string
		size, stride int
	}{{"ordinary", 2 << 20, 0}, {"edits-96", 2 << 20, 96}, {"edits-1536", 12 << 20, 1536}} {
		t.Run(shape.label, func(t *testing.T) {
			var l *authLab
			if shape.stride == 0 {
				l = authHistoryLab(t, 260600, 4, shape.size)
			} else {
				l = newAuthLab(t)
				data := genRandomBytes(260601, shape.size)
				l.put("k0", slices.Clone(data))
				for v, k := range []string{"k1", "k2", "k3"} {
					for i := v*19 + 17; i < len(data); i += shape.stride {
						data[i] ^= byte(31 + v)
					}
					l.put(k, slices.Clone(data))
				}
			}
			l.migrate(AuthPolicy{MinSaving: .05, MaxDepth: 3, AllowDelta: true})
			l.reclaim()
			rr := df87Scan(t, l.s)
			if len(rr.AuthLive) == 0 {
				t.Fatal("no naturally migrated authority bodies")
			}
			sawDelta := false
			for _, hx := range rr.AuthLive {
				sha, e := decodeHexSHA256(hx)
				mustOK(t, e)
				rec, e := l.s.authLoad(sha)
				mustOK(t, e)
				for rep := range 3 {
					for k := range 3 {
						arm := (rep + k) % 3
						ctx := l.s.newAuthScanCtx()
						ctx.sizeForProof(rec.Size)
						ctx.pieceCap = authScanPieceBytes
						if arm == 2 && proofFrameLimit(rec) > 0 {
							ctx.proofFrames = &authProofFrameBudget{limit: proofFrameLimit(rec)}
						}
						read := make([]byte, authReadPiece)
						start := time.Now()
						e = l.s.verifyBodyIn(ctx, sha, read)
						elapsed := time.Since(start)
						ctx.close()
						mustOK(t, e)
						var frames, local, windows int64
						var count int
						for _, b := range ctx.open {
							if d, ok := b.(*authDeltaBody); ok {
								count++
								frames += d.held
							}
						}
						local = ctx.pieceBytes
						if ctx.wc != nil {
							windows = ctx.wc.used
						}
						charge := bodyProofBytes(rec)
						known := local + frames + windows + int64(len(read))
						sawDelta = sawDelta || count > 0
						t.Logf("MA2611 rep=%d arm=%d fixture=%s id=%s form=%d bases=%d open_delta=%d charge=%d local=%d frames=%d windows=%d known=%d delta=%d programs=%d ns=%d", rep, arm, shape.label, hx[:12], rec.Form, len(rec.Bases), count, charge, local, frames, windows, known, known-charge, ctx.st.progs.Load(), elapsed.Nanoseconds())
						if arm == 2 && (frames > proofFrameLimit(rec) || ctx.proofFrames != nil && frames != ctx.proofFrames.used) {
							t.Fatalf("retained frames %d over cap %d", frames, proofFrameLimit(rec))
						}
					}
				}
			}
			if !sawDelta {
				t.Log("all naturally selected bodies were controls, no decoded delta arm")
			}
		})
	}
}
