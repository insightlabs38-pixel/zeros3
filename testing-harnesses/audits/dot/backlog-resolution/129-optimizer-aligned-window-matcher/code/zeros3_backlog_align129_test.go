package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func align129Read(t *testing.T, p string) []byte {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func align129Pair(t *testing.T, b, q []byte) {
	t.Helper()
	if len(b) < 4096 || len(q) < 4096 {
		t.Fatal("short fixture")
	}
	n := min(len(b), len(q))
	var eq1, eq4 int
	for i := 0; i < 4096; i++ {
		p := i * (n - 4) / 4095
		if b[p] == q[p] {
			eq1++
		}
		if bytes.Equal(b[p:p+4], q[p:p+4]) {
			eq4++
		}
	}
	bs, qs := sha256.Sum256(b), sha256.Sum256(q)
	wp := authWParams(2, int64(len(b)))
	wp.Coded = true
	wp.Locality = rgDefaultLocality
	at, cpu := time.Now(), heat93CPU()
	index, e := dwDcoreBuildWIndex(dwDcore_mem(b), int64(len(b)), wp.Anchor, wp.Workers, &bs)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("base=%d target=%d byte_equal=%d/4096 quad_equal=%d/4096 baseSHA=%x targetSHA=%x indexCPU=%s wall=%s", len(b), len(q), eq1, eq4, bs, qs, heat93CPU()-cpu, time.Since(at))
	for _, aligned := range []bool{false, true, true, false} {
		p := wp
		p.Aligned = aligned
		var w bytes.Buffer
		at, cpu := time.Now(), heat93CPU()
		_, e := dwDcoreWEncode(&w, dwDcore_mem(q), int64(len(q)), dwDcore_mem(b), int64(len(b)), index, p)
		if e != nil {
			t.Fatal(e)
		}
		encCPU, encWall := heat93CPU()-cpu, time.Since(at)
		r, e := dwDcoreOpenWRecord(bytes.NewReader(w.Bytes()), int64(w.Len()))
		if e != nil {
			t.Fatal(e)
		}
		at, cpu = time.Now(), heat93CPU()
		out := sha256.New()
		_, e = r.Decode(io.MultiWriter(out), dwDcore_mem(b), p)
		if e != nil || !bytes.Equal(out.Sum(nil), qs[:]) {
			t.Fatalf("native whole %v", e)
		}
		fullCPU := heat93CPU() - cpu
		rng := rand.New(rand.NewPCG(129, 2))
		at, cpu = time.Now(), heat93CPU()
		for range 8 {
			off := rng.Int64N(int64(len(q)) - 4096 + 1)
			out, _, e := r.DecodeRange(dwDcore_mem(b), p, off, 4096)
			if e != nil || !bytes.Equal(out, q[off:off+4096]) {
				t.Fatalf("native selected range %v", e)
			}
		}
		t.Logf("aligned=%v envelope=%d encodeCPU=%s encodeWall=%s proofCPU=%s rangeCPU=%s envelopeSHA=%x", aligned, w.Len(), encCPU, encWall, fullCPU, heat93CPU()-cpu, sha256.Sum256(w.Bytes()))
	}
}
func TestBacklogAlign129(t *testing.T) {
	root := os.Getenv("ZEROS3_ALIGN129_ROOT")
	if root == "" {
		t.Fatal("root")
	}
	for _, c := range []struct{ name, a, b string }{
		{"ersst-temporal", "arrays108/fixtures/ersst-sst-dev-4-180.bin", "arrays108/fixtures/ersst-sst-hold-4-180.bin"},
		{"ncep-temporal", "arrays108/fixtures/ncep-air-dev-2-53.bin", "arrays108/fixtures/ncep-air-hold-2-53.bin"},
		{"rasm-temporal", "arrays108/fixtures/rasm-tair-dev-8-275.bin", "arrays108/fixtures/rasm-tair-hold-8-275.bin"},
		{"actual-go-source", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"},
		{"actual-large-elf", "exe71/410606201f1b97f87b007ecedd0cd6629031b185/zeros3", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			align129Pair(t, align129Read(t, filepath.Join(root, c.a)), align129Read(t, filepath.Join(root, c.b)))
		})
	}
	t.Run("controlled-dense-scientific", func(t *testing.T) {
		a := align129Read(t, filepath.Join(root, "arrays108/fixtures/ersst-sst-dev-4-180.bin"))
		q := bytes.Clone(a)
		other := align129Read(t, filepath.Join(root, "arrays108/fixtures/ersst-sst-hold-4-180.bin"))
		rng := rand.New(rand.NewPCG(129, 9))
		for i := 0; i+4 <= len(q); i += 4 {
			if rng.IntN(10) == 0 {
				copy(q[i:i+4], other[i:i+4])
			}
		}
		align129Pair(t, a, q)
	})
	t.Run("controlled-shifted-scientific", func(t *testing.T) {
		a := align129Read(t, filepath.Join(root, "arrays108/fixtures/rasm-tair-dev-8-275.bin"))
		q := append(bytes.Clone(a[:520]), a...)
		q = q[:len(a)]
		align129Pair(t, a, q)
	})
}

func TestBacklogAlign129Positive(t *testing.T) {
	r := rand.New(rand.NewPCG(129, 29))
	a := make([]byte, 12<<20)
	for i := 0; i < len(a); i += 4 {
		binary.LittleEndian.PutUint32(a[i:], r.Uint32())
	}
	for _, pct := range []int{10, 25} {
		q := bytes.Clone(a)
		rng := rand.New(rand.NewPCG(129, uint64(pct)))
		for i := 0; i < len(q); i += 4 {
			if rng.IntN(100) < pct {
				binary.LittleEndian.PutUint32(q[i:], rng.Uint32())
			}
		}
		t.Run([]string{"dense-independent-10", "dense-independent-25"}[pct/25], func(t *testing.T) { align129Pair(t, a, q) })
	}
}
