package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestReplicaGroupedWire1909(t *testing.T) {
	mk := func(n int) *replicaRecord {
		r := &replicaRecord{Format: "zeros3-replica", Version: 1, Series: "series-\u2028-\"<>☀", Source: "source & <>", Replica: "destination"}
		for i := 0; i < n; i++ {
			p := ReplicaProof{Generation: uint64(i + 1), Commitment: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(i)))), At: time.Unix(int64(i)*60, 1234).UTC(), Chunks: int64(i), Bytes: int64(i) * 8192}
			if i%2 == 0 {
				p.Since = uint64(i)
				p.OldestRead = time.Unix(1, 0).UTC()
			}
			if i%17 == 0 {
				p.Commitment = "escape \"\\\n☀\u2028<&>"
			}
			r.Proofs = append(r.Proofs, p)
		}
		return r
	}
	dir := t.TempDir()
	for _, n := range []int{0, 1, 64, 1024, 4096, 16384} {
		r := mk(n)
		for _, v := range []bool{false, true} {
			if v {
				r.Source = ""
				if n == 0 {
					r.Proofs = []ReplicaProof{}
				}
			}
			b, e := json.MarshalIndent(r, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			var w bytes.Buffer
			if e = groupedProofRecord(&w, r, 128); e != nil || !bytes.Equal(w.Bytes(), append(b, '\n')) {
				t.Fatal("raw wire differs", n, e)
			}
		}
	}
	prior := []byte("existing committed record\n")
	path := filepath.Join(dir, "error.json")
	if e := os.WriteFile(path, prior, 0600); e != nil {
		t.Fatal(e)
	}
	bad := mk(2048)
	bad.Proofs[2047].At = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
	if e := groupedProofWrite(bad, path, 128); e == nil {
		t.Fatal("invalid time published")
	}
	b, e := os.ReadFile(path)
	if e != nil || !bytes.Equal(b, prior) {
		t.Fatal("late failure changed committed record")
	}
	entries, e := os.ReadDir(dir)
	if e != nil || len(entries) != 1 {
		t.Fatal("staged file leak", entries, e)
	}
	cpu := func() int64 {
		var u syscall.Rusage
		_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
		return u.Utime.Nano() + u.Stime.Nano()
	}
	for _, n := range []int{256, 2048, 8192, 32768} {
		r := mk(n)
		want, e := json.MarshalIndent(r, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		want = append(want, '\n')
		hash := sha256.Sum256(want)
		for p := 0; p < 5; p++ {
			for arm := 0; arm < 4; arm++ {
				armID := (p + arm) % 4
				old := armID == 0
				path := filepath.Join(dir, "record.json")
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c := cpu()
				start := time.Now()
				if old {
					e = r.write(path)
				} else {
					e = groupedProofWrite(r, path, []int{0, 32, 128, 512}[armID])
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&z)
				if e != nil {
					t.Fatal(e)
				}
				b, e := os.ReadFile(path)
				if e != nil || sha256.Sum256(b) != hash || !bytes.Equal(b, want) {
					t.Fatal("actual staged wire")
				}
				t.Logf("rows=%d pair=%d old=%t group=%d bytes=%d wall=%d cpu=%d alloc=%d exact=%x", n, p, old, []int{0, 32, 128, 512}[armID], len(want), elapsed.Nanoseconds(), cpu()-c, z.TotalAlloc-a.TotalAlloc, hash)
			}
		}
	}
}
