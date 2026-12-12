//go:build linux

package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1919OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1919CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1919OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1919FullSimilarityReuseStage(t *testing.T) {
	defer func() { ma1919Mode = 0 }()
	data, e := os.ReadFile(os.Getenv("MA1919_CORPUS"))
	ma1919OK(t, e)
	s, e := OpenStore(t.TempDir())
	ma1919OK(t, e)
	defer s.Close()
	ma1919OK(t, s.CreateBucket("b"))
	s.setRepMode(repModeOff)
	const n, sz = 2048, 4096
	for i := range n {
		off := (i * 97879) % (len(data) - sz)
		b := bytes.Clone(data[off : off+sz])
		binary.LittleEndian.PutUint64(b[:8], uint64(i))
		_, e := s.PutObject("b", fmt.Sprintf("v-%06d", i), b, "application/octet-stream", nil)
		ma1919OK(t, e)
	}
	ma1919Mode = 0
	base, e := s.buildAuthSimilarityStage()
	ma1919OK(t, e)
	if base.Objects != n || len(base.Runs) == 0 {
		t.Fatal("missing source generation", base)
	}
	catalog, e := os.ReadFile(filepath.Join(base.Directory, "catalog.zsc"))
	ma1919OK(t, e)
	for _, lane := range []string{"striped", "clustered"} {
		t.Run(lane, func(t *testing.T) {
			// Freeze the valid earlier catalog and runs. Choose a deterministic
			// retired subset and explicitly reactivate some of it; no pointer changes.
			prior := base
			all := newAuthDigestTable(n)
			for i := uint32(1); i <= n; i++ {
				row := catalog[12+44*(i-1) : 12+44*i]
				var key [32]byte
				copy(key[:], row[4:36])
				small := lane == "striped" && i%2 == 0 || lane == "clustered" && i <= n/2
				if small {
					prior.retired = append(prior.retired, i)
				}
				if !small || i%13 == 0 {
					all.put(key, int64(binary.LittleEndian.Uint64(row[36:])))
				}
			}
			ma1919OK(t, writeAuthSimilarityTombstones(prior.Directory, &prior))
			prior.retired = nil
			ma1919OK(t, readAuthSimilarityTombstones(prior.Directory, &prior))
			next := authSimilarityStageReport{Version: prior.Version, Profile: prior.Profile, StoreID: prior.StoreID, Generation: 991919, JournalEnd: prior.JournalEnd, JournalSeq: prior.JournalSeq, JournalSHA: prior.JournalSHA, SnapshotSHA: prior.SnapshotSHA, Objects: prior.Objects}
			var want []byte
			for rep := range 4 {
				for step := range 2 {
					mode := ((rep + step) % 2) * 3
					ma1919Mode = mode
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma1919CPU(t)
					start := time.Now()
					o, e := s.writeAuthSimilarityStage(next, &authRoots{}, &prior, all, true)
					ma1919OK(t, e)
					wall := time.Since(start).Nanoseconds()
					cpu := ma1919CPU(t) - c
					runtime.ReadMemStats(&b)
					if o.Objects != n || o.Tombstones == 0 || len(o.Runs) != len(prior.Runs) {
						t.Fatal("invalid stage report")
					}
					stage := o.Directory
					raw, e := os.ReadFile(filepath.Join(stage, "catalog.zsc"))
					ma1919OK(t, e)
					if !bytes.Equal(raw[12:], catalog[12:]) {
						t.Fatal("catalog row bytes changed")
					}
					var checked authSimilarityStageReport = o
					checked.retired = nil
					ma1919OK(t, readAuthSimilarityTombstones(stage, &checked))
					o.Directory = ""
					v, e := json.Marshal(o)
					ma1919OK(t, e)
					if want == nil {
						want = v
					} else if !bytes.Equal(want, v) {
						t.Fatal("catalog report changed")
					}
					if filepath.Dir(stage) != filepath.Join(s.root, "similarity-index") {
						t.Fatal("unexpected stage directory")
					}
					ma1919OK(t, os.RemoveAll(stage))
					t.Logf("MA1919 row lane=%s mode=%d rep=%d objects=%d tombstones=%d runs=%d alloc=%d cpu_ns=%d wall_ns=%d", lane, mode, rep, o.Objects, o.Tombstones, len(o.Runs), b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}
