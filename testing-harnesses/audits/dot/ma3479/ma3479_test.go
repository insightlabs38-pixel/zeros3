package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"
)

func TestMA3479ReadPricedApply(t *testing.T) {
	useProductionLayout(t)
	defer ma3472Bound.Store(false)
	old, base, newer := df16History(3479, 880<<10)
	r0, r1 := df25Reloc(3479, 512<<10)
	rounds := 3
	if os.Getenv("MA3479_RACE") == "1" {
		rounds = 1
	}
	for _, p := range []struct {
		name          string
		whole, sparse float64
	}{
		{"archive", 0, 0}, {"read-priced", .5, 3},
	} {
		t.Run(p.name, func(t *testing.T) {
			var exercised bool
			for round := 0; round < rounds; round++ {
				var state [2]OptimizeState
				var records [2]map[string]*authRecord
				var payload [2]map[[32]byte][]byte
				var written [2]int64
				for _, arm := range []int{round % 2, 1 - round%2} {
					func() {
						l := newAuthLab(t)
						defer l.close()
						for i, body := range [][]byte{old, base, newer, r0, r1} {
							l.put(fmt.Sprintf("v%d", i), body)
						}
						pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .01, Workers: 2}, Profile: "archive", WholeWeight: p.whole, ReadWeight: p.sparse}
						ma3472Bound.Store(arm != 0)
						ma3479Frames.Store(0)
						ma3479Tighter.Store(0)
						st := time.Now()
						rep := l.optimize(pol)
						ns := time.Since(st).Nanoseconds()
						if rep.Failed != 0 || rep.Applied == 0 {
							t.Fatalf("native optimize did not apply selected deltas: %+v", rep)
						}
						state[arm], written[arm] = rep.Planned, rep.Written
						records[arm] = map[string]*authRecord{}
						payload[arm] = map[[32]byte][]byte{}
						frames, tighter := ma3479Frames.Load(), ma3479Tighter.Load()
						if p.whole > 0 && frames > 0 && tighter > 0 {
							exercised = true
						}
						if p.whole == 0 && tighter != 0 {
							t.Fatal("zero-price policy should not tighten")
						}
						l.close()
						l.open()
						creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
						const region = "us-east-1"
						ts := httptest.NewServer(NewServer(l.s, creds, region))
						defer ts.Close()
						for k, want := range l.want {
							got := getSyncObjectBytes(t, ts, creds, region, "b", k)
							if !bytes.Equal(got, want) {
								t.Fatal("signed source output changed")
							}
							rec, e := l.s.authLoad(sha256.Sum256(want))
							mustOK(t, e)
							records[arm][k] = rec
							if rec == nil {
								continue
							}
							for _, piece := range rec.Pieces {
								data, e := l.s.casRead(piece.SHA)
								mustOK(t, e)
								if data2 := payload[arm][piece.SHA]; data2 != nil && !bytes.Equal(data, data2) {
									t.Fatal("published component is unstable")
								}
								payload[arm][piece.SHA] = bytes.Clone(data)
							}
						}
						t.Logf("MA3479 price profile=%s r=%d mode=%d ns=%d frames=%d tighter=%d actualWritten=%d deltas=%d applied=%d", p.name, round, arm, ns, frames, tighter, rep.Written, rep.Planned.Deltas, rep.Applied)
					}()
				}
				if written[0] != written[1] || !reflect.DeepEqual(state[0], state[1]) || !reflect.DeepEqual(records[0], records[1]) || !reflect.DeepEqual(payload[0], payload[1]) {
					t.Fatalf("applied plans, records or piece bytes changed in %s with %d/%d written", p.name, written[0], written[1])
				}
			}
			if p.whole > 0 && !exercised {
				t.Fatal("weighted optimizer did not exercise tighter attempts")
			}
		})
	}
	t.Log("MA3479 exact native applied optimizer and signed readback")
}
