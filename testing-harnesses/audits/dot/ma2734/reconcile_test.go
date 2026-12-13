package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"testing"
)

func ma2734Stock(doomed []packUsage, skip map[int32]bool, ids []carryPackID, compact bool) []packUsage {
	for _, id := range ids {
		for i, u := range doomed {
			if u.ID == id.id && u.tier == id.t && skip[u.idx] {
				delete(skip, u.idx)
				doomed = append(doomed[:i:i], doomed[i+1:]...)
				break
			}
		}
	}
	if compact {
		return slices.DeleteFunc(doomed, func(u packUsage) bool { return !skip[u.idx] })
	}
	return doomed
}

func TestMA2734ReconciliationExact(t *testing.T) {
	r := rand.New(rand.NewSource(2734))
	for z := 0; z < 900; z++ {
		n, m := r.Intn(1024), r.Intn(128)
		if z%4 == 0 {
			n, m = r.Intn(36), r.Intn(13)
		}
		incoming := make([]packUsage, n)
		skip := map[int32]bool{}
		compact := false
		for i := range incoming {
			incoming[i] = packUsage{idx: int32(2*i + 1), ID: fmt.Sprintf("%064x", r.Intn(max(1, n/3))), tier: tier(r.Intn(int(numTiers)))}
			if r.Intn(8) != 0 {
				skip[incoming[i].idx] = true
			} else {
				compact = true
			}
		}
		ids := make([]carryPackID, m)
		for i := range ids {
			ids[i] = carryPackID{fmt.Sprintf("%064x", r.Intn(max(1, n/2))), tier(r.Intn(int(numTiers)))}
		}
		a, b := maps.Clone(skip), maps.Clone(skip)
		wa := ma2734Stock(slices.Clone(incoming), a, ids, compact)
		wb := reconcileCarryPacks(slices.Clone(incoming), b, ids, compact)
		if !slices.Equal(wa, wb) || !maps.Equal(a, b) {
			t.Fatalf("case %d input=%d outputs=%d", z, n, m)
		}
	}
}

func TestMA2734PhysicalIdenticalAndChanged(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	ref := map[string]bool{}
	payload := map[[32]byte][]byte{}
	initial := map[string]bool{}
	for i := 0; i < 28; i++ {
		level := tier(i / 14)
		b, e := s.newPackBuilder(level, nil, 2)
		mustOK(t, e)
		for j := 0; j < 2; j++ {
			v := genRandomBytes(int64(2734000+2*i+j), 32768)
			if i%2 != 0 {
				v = bytes.Repeat([]byte{byte(i), byte(j), 0xA5, 0x39}, 8192)
			}
			d := sha256.Sum256(v)
			b.Add(d, v)
			ref[hex.EncodeToString(d[:])] = true
			payload[d] = v
		}
		p, entries, e := b.Finish()
		mustOK(t, e)
		info, e := s.publishPackExact(level, p, entries, &b.sum)
		mustOK(t, e)
		initial[level.String()+"/"+info.id] = i%2 == 0
	}
	rr := reachabilityResult{ReferencedChunks: ref, JournalOK: true}
	report, e := s.repack(&rr, repackOptions{TargetBytes: 60 << 10, MaxLivePercent: 50, Compress: true, Recompress: true})
	mustOK(t, e)
	if report.PacksSelected != 28 || report.PacksWritten != 28 || report.PacksDeleted != 14 || report.PacksKeptUnchanged != 0 {
		t.Fatalf("unexpected path: selected=%d written=%d deleted=%d kept=%d", report.PacksSelected, report.PacksWritten, report.PacksDeleted, report.PacksKeptUnchanged)
	}
	after := map[string]bool{}
	for _, u := range s.packUsages(ref) {
		after[u.Tier+"/"+u.ID] = true
	}
	if len(after) != 28 {
		t.Fatal("wrong physical count", len(after))
	}
	for k, v := range initial {
		if after[k] != v {
			t.Fatal("unchanged pack removed or obsolete pack retained", k, v)
		}
	}
	dir := s.root
	mustOK(t, s.Close())
	r, e := OpenStore(dir)
	mustOK(t, e)
	defer r.Close()
	for k, v := range payload {
		got, e := r.casRead(k)
		if e != nil || !bytes.Equal(got, v) {
			t.Fatal("survivor wrong", k, e)
		}
	}
	t.Logf("MA2734 selected=%d written=%d deleted=%d preserved_original=14 survivors=%d", report.PacksSelected, report.PacksWritten, report.PacksDeleted, len(payload))
}

func BenchmarkMA2734CarryReconcile(b *testing.B) {
	for _, scenario := range []struct {
		n, m int
		hits bool
	}{{24, 4, false}, {2000, 16, false}, {32768, 256, false}, {32768, 256, true}} {
		incoming := make([]packUsage, scenario.n)
		s := make(map[int32]bool, scenario.n)
		for i := range incoming {
			incoming[i] = packUsage{idx: int32(i), ID: fmt.Sprintf("%064x", i), tier: tier(i % 3)}
			s[int32(i)] = true
		}
		ids := make([]carryPackID, scenario.m)
		for i := range ids {
			if scenario.hits {
				u := incoming[(i*12345)%scenario.n]
				ids[i] = carryPackID{u.ID, u.tier}
			} else {
				ids[i] = carryPackID{fmt.Sprintf("%064x", i+scenario.n), tier(i % 3)}
			}
		}
		for _, fast := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/%d/hits_%v/fast_%v", scenario.n, scenario.m, scenario.hits, fast), func(b *testing.B) {
				b.ReportAllocs()
				in := make([]packUsage, len(incoming))
				skip := maps.Clone(s)
				for i := 0; i < b.N; i++ {
					if scenario.hits {
						b.StopTimer()
						copy(in, incoming)
						for k := range s {
							skip[k] = true
						}
						b.StartTimer()
					} else {
						in = incoming
					}
					var out []packUsage
					if fast {
						out = reconcileCarryPacks(in, skip, ids, false)
					} else {
						out = ma2734Stock(in, skip, ids, false)
					}
					if len(out) != len(incoming) && !scenario.hits {
						b.Fatal("unmatched pack disappeared")
					}
				}
			})
		}
	}
}
