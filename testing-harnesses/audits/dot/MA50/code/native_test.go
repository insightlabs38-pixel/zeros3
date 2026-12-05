package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type ma50Case struct {
	l      *authLab
	target manifestV1
	data   []byte
}

func ma50Setup(tb testing.TB, grouped, authentic bool) ma50Case {
	tb.Helper()
	if grouped {
		b9Grouped(tb, 64<<10)
	} else {
		authLegacyLayout(tb)
	}
	l := newAuthLab(tb)
	var versions [][]byte
	if authentic {
		root := os.Getenv("MA50_FIXTURES")
		if root == "" {
			tb.Skip("MA50_FIXTURES missing")
		}
		a, e := os.ReadFile(filepath.Join(root, "nginx.tar"))
		if e != nil {
			tb.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(root, "lua.tar"))
		if e != nil {
			tb.Fatal(e)
		}
		seed := append(bytes.Clone(a[18141:18141+3187000]), b[1019:1019+823000]...)
		for i := range 4 {
			v := bytes.Clone(seed)
			for off := 1999 + i*189; off+7 < len(v); off += 38143 {
				for k := range 7 {
					v[off+k] ^= byte(103 + i + k)
				}
			}
			versions = append(versions, v)
		}
	} else {
		versions = authHistory(5014, 4, 3_800_000)
	}
	for i, v := range versions {
		l.put(fmt.Sprintf("history/v%02d", i), v)
	}
	l.put("duplicate/latest", versions[len(versions)-1])
	ens, e := l.s.captureSnapshotEntries("b", "history")
	if e != nil || len(ens) != 4 {
		tb.Fatalf("snapshot entries=%d err=%v", len(ens), e)
	}
	if e := l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ens}); e != nil {
		tb.Fatal(e)
	}
	rep := l.migrate(AuthPolicy{AllowDelta: true, Strategy: "forced", PriceCurrentStorage: true, NoReadCost: true, MinSaving: .01, MaxDepth: 2, Workers: 1})
	if rep.Admitted < 2 {
		tb.Fatalf("want at least two actual admissions: %+v", rep)
	}
	l.reclaim()
	l.offline(func() {})
	for i := len(versions) - 1; i >= 1; i-- {
		man := l.man(fmt.Sprintf("history/v%02d", i))
		sum, _ := decodeHexSHA256(man.ObjectSHA256)
		rec, e := l.s.authLoad(sum)
		if e != nil {
			tb.Fatal(e)
		}
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		if ma50Missing(tb, l.s, man) >= 4 {
			return ma50Case{l, man, versions[i]}
		}
	}
	tb.Fatal("actual delta must have at least four missing CDC chunks")
	return ma50Case{}
}
func ma50Missing(tb testing.TB, s *Store, m manifestV1) int {
	tb.Helper()
	n := 0
	for _, c := range m.Chunks {
		k, e := decodeHexSHA256(c.SHA256)
		if e != nil {
			tb.Fatal(e)
		}
		z, e := s.casStat(k)
		if e != nil || z != c.Length {
			n++
		}
	}
	return n
}
func ma50VerifyChunks(t *testing.T, s *Store, m manifestV1, want []byte) {
	t.Helper()
	var off int
	for _, c := range m.Chunks {
		k, e := decodeHexSHA256(c.SHA256)
		mustOK(t, e)
		v, e := s.casRead(k)
		mustOK(t, e)
		if int64(len(v)) != c.Length || sha256.Sum256(v) != k || !bytes.Equal(v, want[off:off+len(v)]) {
			t.Fatal("staged CDC chunk differs")
		}
		off += len(v)
	}
	if off != len(want) {
		t.Fatalf("CDC bytes %d want %d", off, len(want))
	}
}
func TestMA50NativeMaterialize(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	for _, group := range []bool{false, true} {
		for _, real := range []bool{false, true} {
			t.Run(fmt.Sprintf("group=%t/authentic=%t", group, real), func(t *testing.T) {
				trace := ma50Setup(t, group, real)
				l := trace.l
				miss := ma50Missing(t, l.s, trace.target)
				stats, e := l.s.computeStats(statsScope{})
				mustOK(t, e)
				if stats.Authority == nil || stats.Authority.ComponentCount == 0 || stats.Authority.DependencyOnly == nil {
					t.Fatalf("missing native physical stats %+v", stats.Authority)
				}
				raw, e := json.Marshal(stats.Authority)
				mustOK(t, e)
				t.Logf("MA50STATS grouped=%t authentic=%t missing=%d components=%d logical=%d physical=%d bytes=%x", group, real, miss, stats.Authority.ComponentCount, stats.Authority.ComponentLogical, stats.Authority.ComponentFiles, sha256.Sum256(raw))
				mustOK(t, l.s.materializeCDC(trace.target))
				ma50VerifyChunks(t, l.s, trace.target, trace.data)
				mustOK(t, l.s.materializeCDC(trace.target)) // already present path remains valid
				l.reclaim()
				if ma50Missing(t, l.s, trace.target) == 0 {
					t.Fatal("the second fixture must take the missing path again")
				}
				p, e := l.s.AuthorityRevertAll()
				mustOK(t, e)
				if p.Records == 0 || p.Retired != p.Records || p.LoweredTo == 0 {
					t.Fatalf("unexpected revert %+v", p)
				}
				l.offline(func() {})
				l.exact("after exact revert")
				l.verifyOK("after exact revert")
				ma50VerifyChunks(t, l.s, trace.target, trace.data)
				t.Logf("MA50REVERT grouped=%t authentic=%t chunks=%d records=%d materialized=%d floor=%d content=%s", group, real, len(trace.target.Chunks), p.Retired, p.Materialized, p.LoweredTo, trace.target.ObjectSHA256)
			})
		}
	}
}
func BenchmarkMA50Materialize(b *testing.B) {
	if authCommitHook != nil {
		g1Exempt.Store(true)
		b.Cleanup(func() { g1Exempt.Store(false) })
	}
	for _, real := range []bool{false, true} {
		b.Run(fmt.Sprintf("Authentic%t", real), func(b *testing.B) {
			q := ma50Setup(b, false, real)
			b.ReportAllocs()
			for b.Loop() {
				if e := q.l.s.materializeCDC(q.target); e != nil {
					b.Fatal(e)
				}
				b.StopTimer()
				q.l.reclaim()
				q.l.offline(func() {})
				if ma50Missing(b, q.l.s, q.target) == 0 {
					b.Fatal("reset didn't recreate the missing-chunk lane")
				}
				b.StartTimer()
			}
		})
	}
}
func BenchmarkMA50Storage(b *testing.B) {
	if authCommitHook != nil {
		g1Exempt.Store(true)
		b.Cleanup(func() { g1Exempt.Store(false) })
	}
	for _, group := range []bool{false, true} {
		b.Run(fmt.Sprintf("Grouped%t", group), func(b *testing.B) {
			if group {
				b9Grouped(b, 64<<10)
			} else {
				authLegacyLayout(b)
			}
			l := newAuthLab(b)
			b9SmallHistory(l, 5003, 36, 4)
			r := l.migrate(AuthPolicy{AllowDelta: true, MinSaving: .01, MaxDepth: 2, PriceCurrentStorage: true, Workers: 1, NoReadCost: true})
			if r.Admitted < 48 {
				b.Fatalf("test dataset lacks enough native records: %d", r.Admitted)
			}
			l.reclaim()
			rr, e := l.s.reachabilityScanOpts(reachOpts{dependencies: true})
			if e != nil || !rr.OK() {
				b.Fatalf("reachability failed %+v %v", rr, e)
			}
			b.ReportAllocs()
			for b.Loop() {
				h, e := l.s.authorityStorage(rr)
				if e != nil || h.ComponentCount == 0 {
					b.Fatalf("missing native metrics %+v %v", h, e)
				}
			}
		})
	}
}
