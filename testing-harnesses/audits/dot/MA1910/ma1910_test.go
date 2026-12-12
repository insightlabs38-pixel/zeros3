//go:build linux

package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma1910OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1910CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1910OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1910RetirementMembership(t *testing.T) {
	defer func() { ma1910Mode = 0 }()
	for _, plan := range []struct {
		name      string
		n, stride int
		cluster   bool
	}{
		{"none", 32768, 0, false}, {"sparse", 131072, 128, false}, {"dense-striped", 131072, 2, false}, {"dense-clustered", 131072, 2, true},
	} {
		t.Run(plan.name, func(t *testing.T) {
			root := t.TempDir()
			f, e := os.Create(filepath.Join(root, "catalog.zsc"))
			ma1910OK(t, e)
			h := sha256.New()
			w := bufio.NewWriter(io.MultiWriter(f, h))
			header := binary.LittleEndian.AppendUint64([]byte("ZSC1"), 999)
			_, e = w.Write(header)
			ma1910OK(t, e)
			live := newAuthDigestTable(plan.n)
			var expected []uint32
			prior := authSimilarityStageReport{Directory: root, Generation: 999, Objects: uint32(plan.n)}
			for i := 1; i <= plan.n; i++ {
				var row [44]byte
				binary.LittleEndian.PutUint32(row[:4], uint32(i))
				key := sha256.Sum256(row[:4])
				copy(row[4:36], key[:])
				binary.LittleEndian.PutUint64(row[36:], uint64(8+(i%19)))
				_, e = w.Write(row[:])
				ma1910OK(t, e)
				retired := plan.stride > 0 && ((!plan.cluster && i%plan.stride == 0) || (plan.cluster && i <= plan.n/plan.stride))
				reactivated := retired && i%13 == 0
				if retired {
					prior.retired = append(prior.retired, uint32(i))
				}
				if retired && !reactivated {
					expected = append(expected, uint32(i))
				}
				if !retired || reactivated {
					live.put(key, int64(8+(i%19)))
				}
			}
			ma1910OK(t, w.Flush())
			ma1910OK(t, f.Close())
			prior.CatalogSHA = fmt.Sprintf("%x", h.Sum(nil))
			f, e = os.Open(filepath.Join(root, "catalog.zsc"))
			ma1910OK(t, e)
			ma1910OK(t, verifyAuthSimilarityCatalog(f, prior))
			ma1910OK(t, f.Close())
			ma1910OK(t, writeAuthSimilarityTombstones(root, &prior))
			prior.retired = nil
			ma1910OK(t, readAuthSimilarityTombstones(root, &prior))
			var outHash []byte
			for rep := range 4 {
				for step := range 3 {
					mode := (rep + step) % 3
					ma1910Mode = mode
					runtime.GC()
					var mem0, mem1 runtime.MemStats
					runtime.ReadMemStats(&mem0)
					c := ma1910CPU(t)
					at := time.Now()
					content := newAuthDigestTable(plan.n)
					sink := sha256.New()
					var got []uint32
					ma1910OK(t, reuseAuthSimilarityCatalog(prior, root, sink, content, live, true, &got))
					wall := time.Since(at).Nanoseconds()
					cpu := ma1910CPU(t) - c
					runtime.ReadMemStats(&mem1)
					if !slices.Equal(got, expected) {
						t.Fatal("retirement/reactivation order changed")
					}
					digest := sink.Sum(nil)
					if outHash == nil {
						outHash = digest
					} else if !slices.Equal(outHash, digest) {
						t.Fatal("catalog row bytes changed")
					}
					for i := 1; i <= plan.n; i++ {
						var id [4]byte
						binary.LittleEndian.PutUint32(id[:], uint32(i))
						key := sha256.Sum256(id[:])
						x, ok := content.get(key)
						y, want := live.get(key)
						if ok != want || x != y {
							t.Fatal("live catalog changed")
						}
					}
					t.Logf("MA1910 row lane=%s mode=%d rep=%d rows=%d prior_retired=%d alloc=%d cpu_ns=%d wall_ns=%d", plan.name, mode, rep, plan.n, len(prior.retired), mem1.TotalAlloc-mem0.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}
