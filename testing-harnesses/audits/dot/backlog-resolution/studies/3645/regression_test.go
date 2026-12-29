package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type planeSource3637 struct {
	Name string
	W    int
	Data []byte
}

func actualPlaneSources3637(t testing.TB) []planeSource3637 {
	t.Helper()
	dir := "/workspace/scratch/59970b1bf780/zs-lr51-3635"
	f, e := os.Open(filepath.Join(dir, "manifest.tsv"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, e := r.ReadAll()
	if e != nil {
		t.Fatal(e)
	}
	var p []planeSource3637
	for _, x := range rows[1:] {
		b, e := os.ReadFile(filepath.Join(dir, x[0]+".bin"))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != x[10] {
			t.Fatal("actual BF16", x[0], e)
		}
		p = append(p, planeSource3637{x[0], 2, b})
	}
	f32dir := "/workspace/scratch/59970b1bf780/zs-lr51-3637-f32"
	f32manifest, e := os.Open(filepath.Join(f32dir, "manifest.tsv"))
	if e != nil {
		t.Fatal(e)
	}
	defer f32manifest.Close()
	r = csv.NewReader(f32manifest)
	r.Comma = '\t'
	f32rows, e := r.ReadAll()
	if e != nil || len(f32rows) != 2 {
		t.Fatal(e)
	}
	add := func(path, sha, name string) {
		b, e := os.ReadFile(path)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != sha {
			t.Fatal("pinned F32 model", name, e)
		}
		n := binary.LittleEndian.Uint64(b)
		if n > uint64(len(b)-8) {
			t.Fatal("F32 metadata")
		}
		var h map[string]json.RawMessage
		if e = json.Unmarshal(b[8:8+n], &h); e != nil {
			t.Fatal(e)
		}
		var names []string
		for k := range h {
			if k != "__metadata__" {
				names = append(names, k)
			}
		}
		sort.Strings(names)
		for _, k := range names {
			var x struct {
				DT      string `json:"dtype"`
				Offsets [2]int `json:"data_offsets"`
			}
			if e = json.Unmarshal(h[k], &x); e != nil {
				t.Fatal(e)
			}
			if x.DT != "F32" || x.Offsets[1]-x.Offsets[0] < 4096 {
				continue
			}
			lo, hi := int(n)+8+x.Offsets[0], int(n)+8+x.Offsets[1]
			if lo < 0 || hi > len(b) || lo > hi {
				t.Fatal("actual tensor bounds")
			}
			p = append(p, planeSource3637{name + "/" + k, 4, b[lo:min(hi, lo+(512<<10))]})
		}
	}
	add(filepath.Join(f32dir, "tiny-gpt2.bin"), f32rows[1][10], "public-tiny-gpt2")
	base := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4168/data"
	// Actual previously generated tiny model artifacts, separate from public corpus.
	for _, x := range []struct{ name, sha string }{{"bert", "965f02b6a7e5520fc12f710e4e3b6132f697f1c8f648819553c5ade86752d2de"}, {"llama", "aaa2c22c920d4e9c0943dc1f9d73fd4c687c2aa9c1ebcb878281c234075cec50"}, {"t5", "fbccce92e425b29af5d5fcbcee6b586aff68ff6ac97c52baa76458ae3b3a207b"}} {
		path := filepath.Join(base, x.name+".safetensors")
		if _, e = os.Stat(path); e == nil {
			add(path, x.sha, "local-"+x.name)
		}
	}
	return p
}
func TestBacklogNativePlaneShuffle3637(t *testing.T) {
	p := actualPlaneSources3637(t)
	all := make([]byte, 65536*2)
	for i := 0; i < 65536; i++ {
		binary.LittleEndian.PutUint16(all[2*i:], uint16(i))
	}
	for _, w := range []int{1, 2, 3, 4, 5, 18, 34} {
		for _, n := range []int{1, 2, 3, 4, 7, 31, 257, len(all)} {
			p = append(p, planeSource3637{"synthetic exact bits", w, all[:n]})
		}
	}
	for _, x := range p {
		for _, e := range []int{1, 7, 4096, 32768} {
			data := x.Data
			if e < 8 && len(data) > 4096 {
				data = data[:4096]
			}
			a := stockPlaneChunks3637(data, x.W, e)
			b := repMDPlaneChunks(data, x.W, e)
			if !bytes.Equal(a, b) {
				t.Fatal("plane wire", x.Name, x.W, e)
			}
			// Decoder is exact per bounded chunk; invalid odd source tail retains old
			// behavior in the caller's destination rather than changing semantics.
			for off := 0; off < len(a); off += x.W * e {
				n := min(len(a)-off, x.W*e)
				d0, d1 := bytes.Repeat([]byte{0xa5}, n), bytes.Repeat([]byte{0xa5}, n)
				stockUnplane3637(d0, a[off:off+n], x.W)
				repMDunplane(d1, b[off:off+n], x.W)
				if !bytes.Equal(d0, d1) {
					t.Fatal("unplane exact", x.Name, x.W, e, off)
				}
			}
		}
	}
	actual := actualPlaneSources3637(t)
	for _, w := range []int{2, 4} {
		for _, size := range []int{65536, 262144} {
			var old, next []time.Duration
			for round := 0; round < 5; round++ {
				for _, candidate := range []bool{round%2 != 0, round%2 == 0} {
					start := time.Now()
					enc := stockPlaneChunks3637
					dec := stockUnplane3637
					if candidate {
						enc = repMDPlaneChunks
						dec = repMDunplane
					}
					bytesTotal := 0
					for _, x := range actual {
						if x.W != w {
							continue
						}
						for off := 0; off < len(x.Data); off += size {
							raw := x.Data[off:min(len(x.Data), off+size)]
							coded := enc(raw, w, len(raw)/w)
							out := make([]byte, len(raw))
							dec(out, coded, w)
							if !bytes.Equal(out, raw) {
								t.Fatal("actual payload")
							}
							bytesTotal += len(raw)
						}
					}
					d := time.Since(start)
					if candidate {
						next = append(next, d)
					} else {
						old = append(old, d)
					}
					t.Logf("actual width=%d cap=%d candidate=%v bytes=%d encode+decode=%s", w, size, candidate, bytesTotal, d)
				}
			}
			sort.Slice(old, func(i, j int) bool { return old[i] < old[j] })
			sort.Slice(next, func(i, j int) bool { return next[i] < next[j] })
			t.Logf("actual width=%d cap=%d median original/candidate encode+decode=%s/%s", w, size, old[2], next[2])
		}
	}
}
