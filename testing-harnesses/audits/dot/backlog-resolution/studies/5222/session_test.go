package sidecar

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestExactProofSessions5222(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_RECEIPT5216"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 65536), 4<<20)
	caps := []int{0, 16384, 65536}
	type pair struct {
		s *sendSession5222
		r *recvSession5222
	}
	sessions := map[int]map[string]pair{}
	for _, c := range caps {
		sessions[c] = map[string]pair{}
	}
	cases := 0
	for sc.Scan() {
		var x struct {
			Store, Phase string
			Rows         []struct{ Key, SHA string }
		}
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		var wantAll []rangeRow5216
		var ops []operation
		for _, r := range x.Rows {
			b, e := hex.DecodeString(r.SHA)
			if e != nil || len(b) != 32 {
				t.Fatal(e)
			}
			var d digest
			copy(d[:], b)
			wantAll = append(wantAll, rangeRow5216{r.Key, d})
			ops = append(ops, makeOp(r.Key+"\x00", d, false))
		}
		slices.SortFunc(wantAll, func(a, b rangeRow5216) int { return strings.Compare(a.Key, b.Key) })
		srv := newSidecar()
		if e = srv.apply(ops); e != nil {
			t.Fatal(e)
		}
		if _, e = srv.commit(); e != nil {
			t.Fatal(e)
		}
		n := len(wantAll)
		k := func(i int) string {
			if i == n {
				return ""
			}
			return wantAll[i].Key
		}
		for _, cap := range caps {
			z, ok := sessions[cap][x.Store]
			if !ok {
				z.s, z.r = newSessions5222(1, cap)
				sessions[cap][x.Store] = z
			}
			ordinary, total, requestBytes, retryBytes, resetBytes := 0, 0, 0, 0, 0
			for round := 0; round < 3; round++ {
				for qi, q := range [][2]string{{k(n / 4), k(n/4 + 8)}, {k(n/4 + 4), k(n/4 + 12)}, {k(n / 2), k(n/2 + 32)}, {k(n / 3), k(n/3 + 64)}, {k(n / 4), k(n/4 + 8)}, {"bytes/", "bytes0"}, {"~", ""}} {
					p, e := rangeBuild5216(srv, q[0], q[1])
					if e != nil {
						t.Fatal(e)
					}
					var want []rangeRow5216
					for _, r := range wantAll {
						if r.Key >= q[0] && (q[1] == "" || r.Key < q[1]) {
							want = append(want, r)
						}
					}
					frame, req, e := z.s.begin(p, q[0], q[1])
					if e != nil {
						t.Fatal(e)
					}
					if _, _, e = z.s.begin(p, q[0], q[1]); e == nil {
						t.Fatal("concurrent unacknowledged request")
					}
					got, ack, dup, e := z.r.receive(frame, req, p.Root, q[0], q[1])
					if e != nil || dup || !slices.Equal(got, want) {
						t.Fatal(cap, x.Phase, qi, e, len(got), len(want))
					}
					ackWire := encodeAck5222(ack)
					ackDecoded, e := decodeAck5222(ackWire)
					if e != nil || ackDecoded != ack {
						t.Fatal("ack wire", e)
					}
					if _, e = decodeAck5222(ackWire[:len(ackWire)-1]); e == nil {
						t.Fatal("short ack")
					}
					wrong := ackDecoded
					wrong.Hash[0] ^= 1
					if e = z.s.ack(wrong); e == nil || z.s.pending == nil {
						t.Fatal("invalid ack accepted")
					}
					if x.Phase == "changed" && round == 0 && qi == 1 {
						retry, req2, e := z.s.retry()
						if e != nil || !slices.Equal(frame, retry) || !slices.Equal(req, req2) {
							t.Fatal("retry bytes")
						}
						_, a, duplicate, e := z.r.receive(retry, req2, p.Root, q[0], q[1])
						if e != nil || !duplicate || a != ack {
							t.Fatal("lost ack duplicate", e)
						}
						retryBytes += len(retry) + len(req2) + len(encodeAck5222(a))
					}
					if e = z.s.ack(ackDecoded); e != nil || !synchronized5222(z.s, z.r) {
						t.Fatal("shadow diverged", e)
					}
					ordinary += len(rangeEncode5216(p))
					requestBytes += len(req)
					total += len(frame) + len(ackWire)
					if x.Phase == "remove" && round == 0 && qi == 1 {
						// Simulated receiver loss and explicit new epoch. No stale shadow
						// can produce a successful cached response against the empty receiver.
						oldEpoch := z.s.epoch
						z.s, z.r = newSessions5222(oldEpoch+1, cap)
						sessions[cap][x.Store] = z
						if _, _, _, e = z.r.receive(frame, req, p.Root, q[0], q[1]); e == nil {
							t.Fatal("old session accepted")
						}
						reset, rr, e := z.s.begin(p, q[0], q[1])
						if e != nil {
							t.Fatal(e)
						}
						got, a, dup, e := z.r.receive(reset, rr, p.Root, q[0], q[1])
						if e != nil || dup || !slices.Equal(got, want) {
							t.Fatal("full new epoch", e)
						}
						if e = z.s.ack(a); e != nil || !synchronized5222(z.s, z.r) {
							t.Fatal("reset states", e)
						}
						resetBytes += len(reset) + len(rr) + len(encodeAck5222(a))
					}
				}
			}
			fmt.Printf("session store=%s phase=%s cap=%d ordinary=%d compact_frame_ack=%d request=%d lost_ack_retry=%d full_reset=%d exact=true\n", x.Store, x.Phase, cap, ordinary, total, requestBytes, retryBytes, resetBytes)
		}
		cases++
	}
	if sc.Err() != nil || cases != 10 {
		t.Fatal(cases, sc.Err())
	}
}
