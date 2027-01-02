package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

type page5415 struct {
	Family                    string
	Page, Offset, Size, Width int
	SHA256                    string
}
type input5415 struct {
	name string
	b    []byte
}

func inputs5415(t testing.TB) []input5415 {
	t.Helper()
	root := os.Getenv("ZS_ROOT5414")
	var out []input5415
	for _, p := range [][2]string{{"studies/5383/out/manifest.json", "/tmp/zs-frontier5383/pages.bin"}, {"studies/5414/out/manifest.json", "/tmp/zs-nx5414/holdout.bin"}} {
		z, e := os.ReadFile(filepath.Join(root, p[0]))
		if e != nil {
			t.Fatal(e)
		}
		var m struct {
			PayloadSHA string     `json:"payload_sha"`
			Rows       []page5415 `json:"rows"`
		}
		if e = json.Unmarshal(z, &m); e != nil {
			t.Fatal(e)
		}
		all, e := os.ReadFile(p[1])
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(all)
		if hex.EncodeToString(h[:]) != m.PayloadSHA {
			t.Fatal("fixture identity")
		}
		for _, r := range m.Rows {
			b := all[r.Offset : r.Offset+r.Size]
			h := sha256.Sum256(b)
			if hex.EncodeToString(h[:]) != r.SHA256 {
				t.Fatal("page identity")
			}
			out = append(out, input5415{fmt.Sprintf("%s-%d", r.Family, r.Page), b})
		}
	}
	for _, n := range []int{2049, 4097, 8193, 16387, 65535, 65536, 131072} {
		for _, w := range []int{1, 2, 4, 8} {
			b := make([]byte, n)
			r := rand.New(rand.NewSource(int64(n + w)))
			for i := 0; i+w <= n; i += w {
				v := uint64((i/w)%37)*13 + uint64(i/(w*37))*5 + uint64(r.Intn(3))
				for j := 0; j < w; j++ {
					b[i+j] = byte(v >> uint(8*j))
				}
			}
			out = append(out, input5415{fmt.Sprintf("controlled-%d-%d", n, w), b})
		}
	}
	for _, n := range []int{2048, 65536} {
		b := make([]byte, n)
		rand.New(rand.NewSource(int64(n))).Read(b)
		out = append(out, input5415{fmt.Sprintf("random-%d", n), b})
	}
	return out
}
func put5415(h hash.Hash, v uint64) {
	var a [8]byte
	binary.LittleEndian.PutUint64(a[:], v)
	h.Write(a[:])
}
func check5415(t testing.TB, enc *nxEncoder, in input5415, h hash.Hash) {
	before := sha256.Sum256(in.b)
	sh, ok := enc.pick(in.b, len(in.b))
	h.Write([]byte(in.name))
	if ok {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	for _, v := range []uint64{uint64(sh.w), uint64(sh.ph), uint64(sh.mp), uint64(sh.pred), uint64(sh.l), uint64(sh.m), uint64(sh.dec), sh.g, sh.base, math.Float64bits(sh.est)} {
		put5415(h, v)
	}
	if sh.be {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}
	if ok {
		z := enc.encode(nil, in.b, sh)
		o := make([]byte, len(in.b))
		if !nxDecode(o, z) || !bytes.Equal(o, in.b) {
			t.Fatal("exact native decode", in.name)
		}
		put5415(h, uint64(len(z)))
		h.Write(z)
	}
	if sha256.Sum256(in.b) != before {
		t.Fatal("input changed", in.name)
	}
}
func TestNumericWorkspaceExact5415(t *testing.T) {
	ins := inputs5415(t)
	var enc nxEncoder
	h := sha256.New()
	for _, in := range ins {
		check5415(t, &enc, in, h)
	}
	t.Logf("identity pages=%d sha256=%x", len(ins), h.Sum(nil))
	for _, in := range ins {
		a, b := sha256.New(), sha256.New()
		check5415(t, &enc, in, a)
		var cold nxEncoder
		check5415(t, &cold, in, b)
		if !bytes.Equal(a.Sum(nil), b.Sum(nil)) {
			t.Fatal("warm/cold", in.name)
		}
	}
}
func TestNumericWorkspaceConcurrent5415(t *testing.T) {
	ins := inputs5415(t)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := w; i < min(48, len(ins)); i += 4 {
				in := ins[i*(len(ins)-1)/47]
				p := nxPrice(in.b, int64(len(in.b)))
				z, ok := nxRecord(nil, in.b, len(in.b))
				if p < 0 || p > int64(len(in.b)) {
					t.Errorf("price %s", in.name)
				}
				if ok {
					o := make([]byte, len(in.b))
					if !nxDecode(o, z) || !bytes.Equal(o, in.b) {
						t.Errorf("pooled record %s", in.name)
					}
				}
			}
		}(w)
	}
	wg.Wait()
}
func TestNumericWorkspaceCosts5415(t *testing.T) {
	ins := inputs5415(t)
	var enc nxEncoder
	for _, in := range ins {
		enc.pick(in.b, len(in.b))
	}
	for rep := 0; rep < 3; rep++ {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		sum := 0
		for _, in := range ins {
			sh, ok := enc.pick(in.b, len(in.b))
			if ok {
				sum += int(sh.est*1000) + sh.m + sh.l
			}
		}
		elapsed := time.Since(start)
		runtime.ReadMemStats(&b)
		t.Logf("cost rep%d pages%d identity%d alloc%d mallocs%d elapsedNs%d scratchCap%d xCap%d yCap%d", rep, len(ins), sum, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, elapsed.Nanoseconds(), cap(enc.r), cap(enc.x), cap(enc.y))
	}
}
