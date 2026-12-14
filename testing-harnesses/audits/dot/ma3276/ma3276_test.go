package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestMA3276FlatProofsStillValidate(t *testing.T) {
	for _, damage := range []string{"none", "missing", "body"} {
		t.Run(damage, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			var rr reachabilityResult
			var sums [10][32]byte
			for i := range sums {
				body := bytes.Repeat([]byte{byte(i + 1)}, 4000)
				p, e := s.authWritePieces(context.Background(), body)
				mustOK(t, e)
				sha := sha256.Sum256(body)
				sums[i] = sha
				want := p
				if i == 3 && damage == "body" {
					want, e = s.authWritePieces(context.Background(), bytes.Repeat([]byte{0xaa}, len(body)))
					mustOK(t, e)
				}
				mustOK(t, s.authPublish(&authRecord{SHA: sha, Size: int64(len(body)), Gen: 1, Form: authFormPin, Pieces: want}))
				rr.AuthLive = append(rr.AuthLive, hex.EncodeToString(sha[:]))
			}
			if damage == "missing" {
				authDropRecord(t, s, sums[5])
				s.authInvalidate()
			}
			wantN, want := df87BodiesIncumbent(s, rr)
			if (damage == "none" && wantN != 10) || (damage != "none" && (wantN != 9 || len(want) != 1)) {
				t.Fatalf("invalid fixture state: verified=%d issues=%v", wantN, want)
			}
			for _, budget := range []int64{256 << 10, 2 << 20} {
				for _, workers := range []string{"1", "4"} {
					n, got := df87Bodies(t, s, rr, budget, workers)
					if n != wantN || df87Fmt(got) != df87Fmt(want) {
						t.Fatalf("budget/workers %d/%s: %d/%d %v / %v", budget, workers, n, wantN, got, want)
					}
				}
			}
			t.Logf("MA3276 exact flat state=%s full-proofs=%d issues=%d", damage, wantN, len(want))
		})
	}
}
