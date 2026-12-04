package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"runtime"
	"slices"
	"testing"
)

type lr19Shape struct {
	name    string
	n, refs int
	seed    int64
}

var lr19Shapes = []lr19Shape{
	{"empty", 0, 2, 19}, {"narrow", 12, 5, 29}, {"medium", 512, 12, 41},
	{"wide", 5000, 2, 59}, {"mixed-holdout", 18000, 0, 83}, {"longrefs-holdout", 244, 90, 113},
}
var lr19Methods = []string{"map", "arena", "wire", "prefix", "eytz", "hashdir"}

func lr19Fixture(g lr19Shape) (*repRoot, [][32]byte, []byte) {
	r := &repRoot{ManifestUUID: "50a00000-0000-4320-af00-000000000019", ObjSHA: sha256.Sum256([]byte("original" + g.name)), Rep: sha256.Sum256([]byte("recipe" + g.name)), ObjSize: 1 << 29, Descs: make(map[[32]byte]*repDesc)}
	rng := rand.New(rand.NewSource(g.seed))
	ids := make([][32]byte, g.n)
	for i := 0; i < g.n; i++ {
		var k [32]byte
		_, _ = rng.Read(k[:])
		k = sha256.Sum256(k[:])
		ids[i] = k
		n := g.refs
		if n == 0 {
			n = 2 + rng.Intn(11)
		}
		d := &repDesc{Refs: make([]repChunkRef, n)}
		for j := 0; j < n; j++ {
			length := uint32(256 + rng.Intn(65536))
			if j == 0 {
				length = repDirectMax
			}
			sum := sha256.Sum256(binary.AppendUvarint(k[:], uint64(j)))
			d.Refs[j] = repChunkRef{SHA: sum, Len: length}
			d.Size += int64(length)
		}
		r.Descs[k] = d
	}
	b, e := r.marshal()
	if e != nil {
		panic(e)
	}
	return r, ids, b
}
func TestLR19ExactLayouts(t *testing.T) {
	for _, g := range lr19Shapes {
		stock, ids, wire := lr19Fixture(g)
		for m := lr19Arena; m <= lr19HashDirectory; m++ {
			got, e := lr19Parse(bytes.Clone(wire), m)
			if e != nil {
				t.Fatal(g.name, m, e)
			}
			if got.head.ManifestUUID != stock.ManifestUUID || got.head.Rep != stock.Rep || got.head.ObjSHA != stock.ObjSHA || got.head.ObjSize != stock.ObjSize {
				t.Fatal("root identity", g.name, m)
			}
			plain := got.head
			plain.Descs = make(map[[32]byte]*repDesc, len(ids))
			for i, id := range ids {
				d, e := got.view.find(id)
				old := stock.Descs[id]
				if !got.view.exists(id) || d == nil || e != nil || !slices.Equal(old.Refs, d.Refs) || !slices.Equal(old.offsets(), d.offsets()) || d.Size != old.Size {
					t.Fatal(g.name, m, i, e)
				}
				plain.Descs[id] = d
				if i%7 == 0 {
					missing := sha256.Sum256(id[:])
					if x, e := got.view.find(missing); got.view.exists(missing) || e != nil || x != nil {
						t.Fatal("unexpected key", m, i, e)
					}
				}
			}
			b, e := plain.marshal()
			if e != nil || !bytes.Equal(wire, b) {
				t.Fatal("not canonical", g.name, m, e)
			}
		}
		t.Logf("LR19ROOT %s %d %x", g.name, len(wire), sha256.Sum256(wire))
	}
}

type lr19Any struct {
	r *repRoot
	v *lr19Root
}

func lr19Open(w []byte, m int) (lr19Any, error) {
	if m == 0 {
		x, e := unmarshalRepRoot(w)
		return lr19Any{r: x}, e
	}
	x, e := lr19Parse(w, lr19Mode(m-1))
	return lr19Any{v: x}, e
}
func (a lr19Any) descriptor(id [32]byte) (*repDesc, error) {
	if a.r != nil {
		return a.r.Descs[id], nil
	}
	return a.v.view.find(id)
}
func (a lr19Any) has(id [32]byte) bool {
	if a.r != nil {
		return a.r.Descs[id] != nil
	}
	return a.v.view.exists(id)
}

var lr19Sink lr19Any
var lr19Num uint64

func BenchmarkLR19Layout(b *testing.B) {
	for _, g := range lr19Shapes {
		_, ids, wire := lr19Fixture(g)
		for m, name := range lr19Methods {
			b.Run(g.name+"/"+name+"/Cold", func(b *testing.B) {
				// Same exclusive wire allocation as the native stat-sized reader.
				b.ReportAllocs()
				b.SetBytes(int64(len(wire)))
				for b.Loop() {
					var e error
					lr19Sink, e = lr19Open(bytes.Clone(wire), m)
					if e != nil {
						b.Fatal(e)
					}
				}
			})
			if len(ids) == 0 {
				continue
			}
			b.Run(g.name+"/"+name+"/Hits", func(b *testing.B) {
				root, e := lr19Open(bytes.Clone(wire), m)
				if e != nil {
					b.Fatal(e)
				}
				reads := lr19Queries(ids, g.seed, false)
				at := 0
				var total int64
				b.ReportAllocs()
				for b.Loop() {
					o, e := root.descriptor(reads[at&4095])
					if e != nil || o == nil {
						b.Fatal("lookup", e)
					}
					n := o.offsets()[1]
					total += n + int64(o.Refs[len(o.Refs)-1].Len)
					at++
				}
				lr19Num = uint64(total)
			})
			b.Run(g.name+"/"+name+"/Mixed", func(b *testing.B) {
				root, e := lr19Open(bytes.Clone(wire), m)
				if e != nil {
					b.Fatal(e)
				}
				reads := lr19Queries(ids, g.seed, true)
				at := 0
				var total int64
				b.ReportAllocs()
				for b.Loop() {
					if root.has(reads[at&4095]) {
						total++
					}
					at++
				}
				lr19Num = uint64(total)
			})
		}
	}
}
func lr19Queries(ids [][32]byte, seed int64, mix bool) [4096][32]byte {
	var q [4096][32]byte
	r := rand.New(rand.NewSource(seed + 91))
	for i := range q {
		q[i] = ids[r.Intn(len(ids))]
		if mix && i&1 != 0 {
			q[i] = sha256.Sum256(q[i][:])
		}
	}
	return q
}

func TestLR19Retained(t *testing.T) {
	for _, g := range lr19Shapes {
		if g.n == 0 {
			continue
		}
		_, ids, w := lr19Fixture(g)
		for m := range lr19Methods {
			// Exclude the one fixture from all estimates, but charge the owned
			// wire for each independently loaded and retained root.
			n := max(9, min(96, (24<<20)/len(w)))
			keep := make([]lr19Any, n)
			var a, b runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			for i := range keep {
				var e error
				keep[i], e = lr19Open(bytes.Clone(w), m)
				if e != nil {
					t.Fatal(e)
				}
			}
			runtime.GC()
			runtime.ReadMemStats(&b)
			if hit, e := keep[n-1].descriptor(ids[0]); e != nil || hit == nil {
				t.Fatal(g.name, m)
			}
			t.Logf("LR19HEAP %s %s %d %d %d %d", g.name, lr19Methods[m], n, (int64(b.HeapAlloc)-int64(a.HeapAlloc))/int64(n), (int64(b.HeapObjects)-int64(a.HeapObjects))/int64(n), len(w))
			runtime.KeepAlive(keep)
		}
	}
}

func TestLR19WidePositiveAndEmpty(t *testing.T) {
	for m := 0; m < len(lr19Methods); m++ {
		for _, g := range []lr19Shape{{"zero", 0, 2, 1}, {"wide", 8192, 4, 141}, {"last", 9, 129, 177}} {
			_, ids, b := lr19Fixture(g)
			x, e := lr19Open(bytes.Clone(b), m)
			if e != nil {
				t.Fatal(e)
			}
			for i, id := range ids {
				if !x.has(id) {
					t.Fatal(m, i)
				}
			}
			if x.has(sha256.Sum256(b)) {
				t.Fatal(fmt.Errorf("unknown ID found %d", m))
			}
		}
	}
}
