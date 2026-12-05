package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"syscall"
	"testing"
	"time"
)

func TestMA49NativePublish(t *testing.T) {
	for _, shape := range []struct {
		group bool
		price bool
	}{{false, true}, {false, false}, {true, true}, {true, false}} {
		name := fmt.Sprintf("group=%t/current=%t", shape.group, shape.price)
		t.Run(name, func(t *testing.T) {
			g1CDCSpecific(t, "cdcbaseline")
			if shape.group {
				b9Grouped(t, 8<<10)
			}
			l := newAuthLab(t)
			_, _, target, _, bases, _ := ma49BestFixture(t, "authentic", 1)
			const key = "archive/version"
			snapshots := make([]manifestV1, 0, 3)
			for j, b := range bases {
				data := b.data
				if j == 2 && shape.group {
					data = bytes.Clone(b.data)
					data[51] ^= 1
				}
				l.put(key, data)
				entries, e := l.s.captureSnapshotEntries("b", "archive")
				mustOK(t, e)
				if len(entries) != 1 {
					t.Fatalf("unexpected entries %d", len(entries))
				}
				snapshots = append(snapshots, l.man(key))
				mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
			}
			l.put(key, target)
			l.offline(func() {})
			pol := AuthPolicy{AllowDelta: true, NoReadCost: true, MinSaving: .01, MaxDepth: 3, MaxBases: 2, Order: "oldest", Strategy: "forced", Candidates: 8, Workers: 1, PriceCurrentStorage: shape.price}
			sha := sha256.Sum256(target)
			for _, apply := range []bool{false, true} {
				pol.Apply = apply
				r, e := l.s.AuthorityMigrateContext(context.Background(), pol)
				mustOK(t, e)
				var chosen *AuthPlan
				for i := range r.Plans {
					if r.Plans[i].SHA == fmt.Sprintf("%x", sha) {
						chosen = &r.Plans[i]
						break
					}
				}
				if chosen == nil || len(chosen.Bases) != 2 || (apply && chosen.Form != "delta") || (!apply && chosen.Form != "delta?") {
					t.Fatalf("native target not admitted as two-base delta apply=%t plan=%+v", apply, chosen)
				}
				plans, e := json.Marshal(r.Plans)
				mustOK(t, e)
				t.Logf("MA49PUBLISH grouped=%t current=%t apply=%t plans=%d targetBases=%v targetPrice=%d planSHA=%x", shape.group, shape.price, apply, len(r.Plans), chosen.Bases, chosen.AddedBytes, sha256.Sum256(plans))
			}
			l.offline(func() {})
			if grouped := l.s.agOn(); grouped != shape.group {
				t.Fatalf("authority storage mode got grouped=%t want %t", grouped, shape.group)
			}
			l.exact("durable multi-base range")
			l.verifyOK("durable multi-base verify")
			rec, e := l.s.authLoad(sha)
			mustOK(t, e)
			if rec == nil || len(rec.Bases) != 2 {
				t.Fatalf("lost native delta after reopen %+v", rec)
			}
			for i, m := range snapshots {
				expected := bases[i].data
				if i == 2 && shape.group {
					expected = bytes.Clone(expected)
					expected[51] ^= 1
				}
				got := repReadAll(t, l.s, m, byteRange{0, int64(len(expected)) - 1})
				if !bytes.Equal(got, expected) {
					t.Fatalf("native snapshot %d differs", i)
				}
			}
			b, e := rec.marshal()
			mustOK(t, e)
			t.Logf("MA49STORED grouped=%t pieces=%d recordSHA=%x roots=4", shape.group, len(rec.Pieces), sha256.Sum256(b))
		})
	}
}

func ma49ProcessNS(tb testing.TB) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		tb.Fatal(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3
}

func BenchmarkMA49NativePlans(b *testing.B) {
	if authCommitHook != nil {
		g1Exempt.Store(true)
		b.Cleanup(func() { g1Exempt.Store(false) })
	}
	for _, n := range []int{4, 12} {
		for _, current := range []bool{false, true} {
			b.Run(fmt.Sprintf("Targets%d/Current%t", n, current), func(b *testing.B) {
				l := newAuthLab(b)
				_, _, target, _, bases, _ := ma49BestFixture(b, "authentic", 1)
				const key = "sequence/object"
				for _, base := range bases {
					l.put(key, base.data)
					entries, e := l.s.captureSnapshotEntries("b", "sequence")
					if e != nil || len(entries) != 1 {
						b.Fatalf("capture: %v/%d", e, len(entries))
					}
					if e := l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
						b.Fatal(e)
					}
				}
				for k := range n {
					v := bytes.Clone(target)
					for off := 7911 + k*211; off < len(v); off += 17989 {
						v[off] ^= byte(k + 77)
					}
					l.put(fmt.Sprintf("sequence/final-%02d", k), v)
				}
				l.offline(func() {})
				pol := AuthPolicy{AllowDelta: true, NoReadCost: true, MinSaving: .01, MaxDepth: 3, MaxBases: 2, Order: "oldest", Strategy: "forced", Candidates: 8, Workers: 1, PriceCurrentStorage: current}
				b.ReportAllocs()
				begin := ma49ProcessNS(b)
				for b.Loop() {
					r, e := l.s.AuthorityMigrateContext(context.Background(), pol)
					if e != nil || r.Admitted == 0 {
						b.Fatalf("no real native admission: %v/%d", e, r.Admitted)
					}
				}
				b.ReportMetric(float64(ma49ProcessNS(b)-begin)/float64(b.N), "cpu-ns/op")
			})
		}
	}
}
