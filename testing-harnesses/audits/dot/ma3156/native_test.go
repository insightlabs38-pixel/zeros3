package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma3156CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA3156WholeRealArchive(t *testing.T) {
	root := os.Getenv("MA3156_FIXTURES")
	if root == "" {
		t.Fatal("pinned fixtures required")
	}
	defer ma3144Enabled.Store(false)
	exact := 0
	for _, lane := range []struct {
		name  string
		paths []string
		apply bool
	}{
		{"curl", []string{"lr735/fixture/curl-8.23.0.tar.gz", "lr735/fixture/curl-8.24.0.tar.gz"}, true},
		{"libarchive", []string{"lr803/fixture/libarchive-3.8.7.tar.gz", "lr803/fixture/libarchive-3.8.8.tar.gz", "lr803/fixture/libarchive-3.8.9.tar.gz"}, true},
		{"plain-control", []string{"lr735/fixture/curl-8.24.0.tar.gz"}, false},
	} {
		t.Run(lane.name, func(t *testing.T) {
			ma3144Enabled.Store(false)
			l := newAuthLab(t)
			var keys []string
			for _, pth := range lane.paths {
				f, e := os.Open(filepath.Join(root, pth))
				mustOK(t, e)
				gr, e := gzip.NewReader(f)
				mustOK(t, e)
				v, e := io.ReadAll(io.LimitReader(gr, 64<<20))
				mustOK(t, e)
				if len(v) == 0 || len(v) >= 64<<20 {
					t.Fatal("invalid release size")
				}
				mustOK(t, gr.Close())
				mustOK(t, f.Close())
				key := filepath.Base(pth)
				keys = append(keys, key)
				l.put(key, v)
			}
			if lane.apply {
				mustOK(t, l.s.ensureFeature(agFeature))
				p := df3Policy("joint-no-cohort")
				p.Oracle = false
				p.MigrationWeight = .20
				res, e := l.s.AuthorityOptimize(t.Context(), p)
				mustOK(t, e)
				if res.Failed != 0 || res.Planned.Deltas == 0 || res.Applied == 0 {
					t.Fatal("no eligible actual archived materialization")
				}
			}
			l.close()
			l.open()
			key := keys[len(keys)-1]
			if lane.apply {
				found := false
				for _, name := range keys {
					rec, e := l.s.authLoad(sha256.Sum256(l.want[name]))
					mustOK(t, e)
					if rec != nil && rec.Form == authFormDelta {
						key = name
						found = true
						break
					}
				}
				if !found {
					t.Fatal("optimizer did not install an authoritative delta")
				}
			}
			man := l.man(key)
			want := l.want[key]
			wantSum := sha256.Sum256(want)
			for i := 0; i < 2; i++ {
				b, e := l.s.manifestBytes(man)
				mustOK(t, e)
				if !bytes.Equal(b, want) {
					t.Fatal("warm fixture could not read original bytes")
				}
			}
			for rep, order := range [5][3]int{{0, 1, 2}, {2, 1, 0}, {1, 2, 0}, {0, 2, 1}, {2, 0, 1}} {
				for _, arm := range order {
					runtime.GC()
					ma3144Enabled.Store(arm == 1)
					ma3144Direct.Store(0)
					ma3144Copies.Store(0)
					var data [3][]byte
					var failures [3]error
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					cpu := ma3156CPU()
					start := time.Now()
					for j := range data {
						data[j], failures[j] = l.s.manifestBytes(man)
					}
					wall := time.Since(start).Nanoseconds()
					cpu = ma3156CPU() - cpu
					runtime.ReadMemStats(&after)
					direct, copied := ma3144Direct.Load(), ma3144Copies.Load()
					for j, b := range data {
						mustOK(t, failures[j])
						if sha256.Sum256(b) != wantSum {
							t.Fatal("repeated real whole output changed")
						}
						exact++
					}
					if direct+copied != int64(len(want)*len(data)) || ((arm == 1 && lane.apply) != (direct > 0)) {
						t.Fatalf("unexpected route %s = %d/%d", lane.name, direct, copied)
					}
					t.Logf("MA3156_LANE family=%s round=%d arm=%d size=%d alloc=%d direct=%d copied=%d cpu=%d wall=%d", lane.name, rep, arm, len(want), after.TotalAlloc-before.TotalAlloc, direct, copied, cpu, wall)
				}
			}
		})
	}
	t.Logf("MA3156 exact real whole-source outputs=%d", exact)
}
