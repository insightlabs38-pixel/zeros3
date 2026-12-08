package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func ma616Policy() tierPolicy {
	return tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Prefix: "cold/", Tier: "cold"}, {Scope: "current", Bucket: "b", Prefix: "warm/", Tier: "warm"}, {Scope: "snapshot", Bucket: "b", Tier: "cold"}}}
}

func TestMA616ExportTierGold(t *testing.T) {
	out := os.Getenv("MA616_EXPORT")
	if out == "" {
		t.Skip("provide owned export")
	}
	g1CDCSpecific(t, "cdcbaseline")
	for _, n := range []int{256, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, dir := df49LooseStore(t)
			closed := false
			defer func() {
				if !closed {
					s.Close()
				}
			}()
			key := func(i int) string {
				p := []string{"cold/", "warm/", "hot/"}[i%3]
				return fmt.Sprintf("%sk-%05d", p, i)
			}
			var chunks [][]byte
			for i := range n {
				b := b4Body(616000+i, 1024)
				_, e := s.PutObject("b", key(i), b, "application/octet-stream", nil)
				mustOK(t, e)
				chunks = append(chunks, b)
			}
			entries, e := s.captureSnapshotEntries("b", "")
			mustOK(t, e)
			if len(entries) != n {
				t.Fatal("not the intended native gold")
			}
			mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: "0190a000-0000-7000-8000-000000000616", CreatedAt: time.Unix(1810000000, 0).UTC(), SourceBucket: "b", Entries: entries}))
			for i := range 32 {
				b := b4Body(626000+i, 1024)
				if i%2 == 0 {
					b = chunks[(i+32)%n]
				}
				_, e := s.PutObject("b", key(i), b, "application/octet-stream", nil)
				mustOK(t, e)
				if i%2 != 0 {
					chunks = append(chunks, b)
				}
			}
			for i := range 192 {
				chunks = append(chunks, b4Body(646000+i, 1024))
			}
			for i := 0; i < len(chunks); i += 64 {
				fb07AddRawPack(t, s, chunks[i:min(i+64, len(chunks))]...)
			}
			mustOK(t, s.prepareTier(tierWarm))
			b, e := s.newPackBuilder(tierWarm, nil, 64)
			mustOK(t, e)
			for i := 0; i < 192; i += 3 {
				v := chunks[i+1]
				b.Add(sha256.Sum256(v), v)
			}
			p, rows, e := b.Finish()
			mustOK(t, e)
			_, e = s.publishPackExact(tierWarm, p, rows, &b.sum)
			mustOK(t, e)
			up, e := s.CreateMultipartUpload("b", "hot/upload", "application/octet-stream", nil)
			mustOK(t, e)
			_, e = s.UploadPart("b", "hot/upload", up, 1, b4Body(656000, 4096))
			mustOK(t, e)
			// Exercise actual offline tier CLI policy loading from this native file.
			mustOK(t, saveTierPolicy(dir, ma616Policy()))
			rr, e := s.computeReachability(true)
			mustOK(t, e)
			if !rr.OK() || rr.CurrentRootCount != n || rr.SnapshotRootCount != n || rr.MultipartRootCount != 1 || rr.HistoricalRootCount < 32 {
				t.Fatal("incorrect authorized root shapes")
			}
			mustOK(t, s.Close())
			closed = true
			dest := filepath.Join(out, fmt.Sprint(n))
			if _, e := os.Stat(dest); !os.IsNotExist(e) {
				t.Fatalf("refuse export overwrite: %v", e)
			}
			mustOK(t, os.CopyFS(dest, os.DirFS(dir)))
		})
	}
}
func TestMA616WholeOfflineDry(t *testing.T) {
	gold := os.Getenv("MA616_GOLD")
	if gold == "" {
		t.Skip("native paired golden fixture required")
	}
	g1CDCSpecific(t, "cdcbaseline")
	for _, n := range []int{256, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			mustOK(t, os.CopyFS(dir, os.DirFS(filepath.Join(gold, fmt.Sprint(n)))))
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			p, e := loadTierPolicy(dir)
			mustOK(t, e)
			rs := p.resolver()
			opt := rebalanceOptions{TargetBytes: defaultPackTargetBytes}
			for _, full := range []bool{false, true} {
				for j := range 8 {
					runtime.GC()
					const reps = 4
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					cpu, wall := ma483CPU(t), time.Now()
					for range reps {
						rr, tg, e := ma616Observe(s, rs)
						mustOK(t, e)
						if !rr.OK() || rr.CurrentRootCount != n || rr.SnapshotRootCount != n || rr.MultipartRootCount != 1 {
							t.Fatal("live native scan mismatch")
						}
						if full {
							r, e := s.rebalance(rr, tg, opt)
							mustOK(t, e)
							if !r.DryRun || !r.LiveSetOK || r.MisplacedChunks == 0 || r.PacksTotal == 0 {
								t.Fatal("did not finish a native dry-run")
							}
						}
					}
					p, q := ma483CPU(t)-cpu, time.Since(wall)
					runtime.ReadMemStats(&b)
					t.Logf("MA616 n=%d full=%t sample=%d reps=%d cpuNS=%d wallNS=%d allocB=%d", n, full, j, reps, p, q, b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
