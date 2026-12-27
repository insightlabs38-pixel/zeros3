package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu2093() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogExactArrayMatcher2093(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2093"
	var manifest struct {
		Files []struct {
			File   string
			Size   int
			SHA256 string
		}
	}
	b, e := os.ReadFile(filepath.Join(dir, "numeric-manifest.json"))
	must(e)
	must(json.Unmarshal(b, &manifest))
	if len(manifest.Files) < 8 {
		t.Fatal("missing actual fixtures")
	}
	type item struct {
		name string
		raw  []byte
	}
	var real, synthetic []item
	for _, f := range manifest.Files {
		v, e := os.ReadFile(filepath.Join(dir, "numeric", f.File))
		must(e)
		h := sha256.Sum256(v)
		if len(v) != f.Size || hex.EncodeToString(h[:]) != f.SHA256 {
			t.Fatal("actual source hash", f.File)
		}
		real = append(real, item{f.File, v})
	}
	rng := rand.New(rand.NewSource(2093))
	raw := make([]byte, 512<<10)
	rng.Read(raw)
	synthetic = append(synthetic, item{"random", raw})
	repeated := bytes.Repeat([]byte("abcdefghijklmno1234567890"), 21000)
	synthetic = append(synthetic, item{"repeated", repeated})
	mixed := bytes.Repeat(raw[:512], 1024)
	for i := 0; i < len(mixed); i += 513 {
		mixed[i] ^= byte(i >> 9)
	}
	synthetic = append(synthetic, item{"near-match", mixed}, item{"all-zero", make([]byte, 512<<10)}, item{"empty", nil})
	all := append(append([]item{}, real...), synthetic...)
	compare := func(q item) {
		t.Helper()
		for _, sum := range []bool{false, true} {
			old := stockArrayZstd2093(q.raw, sum)
			got := arrayZstd(q.raw, sum)
			if !bytes.Equal(old, got) {
				t.Fatalf("%s exact zstd output changed", q.name)
			}
			v, e := arrayUnzstd(got, int64(len(q.raw)))
			must(e)
			if !bytes.Equal(v, q.raw) {
				t.Fatal("native exact decode", q.name)
			}
			c := exec.Command("zstd", "-q", "-d", "-c")
			c.Stdin = bytes.NewReader(got)
			v, e = c.Output()
			must(e)
			if !bytes.Equal(v, q.raw) {
				t.Fatal("independent libzstd", q.name)
			}
		}
	}
	for _, q := range all {
		compare(q)
	}
	// Exhaustive sampled actual matcher state with input-relative exact same
	// insertion contexts and repeated offsets, not just completed frames.
	for _, q := range all {
		if len(q.raw) < 4 {
			continue
		}
		a, b := newArrayMatcher(q.raw), stockNewArrayMatcher2093(q.raw)
		for i := 0; i+4 <= len(q.raw); i++ {
			if i%13 == 0 {
				rep := 1
				if i > 16 {
					rep = 1 + i%16
				}
				lit := max(0, i-11)
				end := min(len(q.raw), i+300+(i%211))
				s1, n1 := a.find(i, end, lit, rep)
				s2, n2 := b.find(i, end, lit, rep)
				if s1 != s2 || n1 != n2 {
					t.Fatalf("%s exact match %d: %d/%d vs %d/%d", q.name, i, s1, n1, s2, n2)
				}
			}
			a.insert(i)
			b.insert(i)
		}
	}
	for _, group := range []struct {
		name  string
		items []item
	}{{"actual", real}, {"structured", synthetic}} {
		for pair := 0; pair < 6; pair++ {
			for step := 0; step < 2; step++ {
				candidate := (pair+step)%2 == 1
				runtime.GC()
				var m, n runtime.MemStats
				runtime.ReadMemStats(&m)
				start, ct := time.Now(), cpu2093()
				var size, logical int
				for _, q := range group.items {
					var v []byte
					if candidate {
						v = arrayZstd(q.raw, true)
					} else {
						v = stockArrayZstd2093(q.raw, true)
					}
					size += len(v)
					logical += len(q.raw)
				}
				wall, cpu := time.Since(start), cpu2093()-ct
				runtime.ReadMemStats(&n)
				t.Logf("actual %s pair=%d candidate=%t frames=%d logical=%d encoded=%d cpu=%d wall=%d alloc=%d", group.name, pair, candidate, len(group.items), logical, size, cpu, wall.Nanoseconds(), n.TotalAlloc-m.TotalAlloc)
			}
		}
	}
	t.Logf("actual exact frame controls %d real + %d synthetic; external %s", len(real), len(synthetic), fmt.Sprint(exec.Command("zstd", "--version").Run() == nil))
}
