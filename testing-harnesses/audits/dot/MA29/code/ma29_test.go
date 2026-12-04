package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
	"testing"
)

type ma29Src map[[32]byte][]byte

func (s ma29Src) put(b []byte) [32]byte { id := sha256.Sum256(b); s[id] = b; return id }
func (s ma29Src) Size(id [32]byte) (int64, error) {
	b, ok := s[id]
	if !ok {
		return 0, io.EOF
	}
	return int64(len(b)), nil
}
func (s ma29Src) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	b := s[id]
	if off >= int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func ma29Index(count, width int) (ma29Src, repIndex) {
	s := make(ma29Src)
	b := make([]byte, count*(width+32))
	for i := 0; i < count; i++ {
		j := i * (width + 32)
		binary.BigEndian.PutUint32(b[j+width-4:j+width], uint32(i))
		id := sha256.Sum256(b[j : j+width])
		copy(b[j+width:], id[:])
	}
	return s, repIndex{KeyWidth: width, Count: int64(count), Ref: s.put(b), Owns: true}
}
func TestMA29IndexAndRecipe(t *testing.T) {
	for _, g := range [][2]int{{1, 4}, {24, 16}, {3, 64}, {2049, 8}, {33000, 32}} {
		s, x := ma29Index(g[0], g[1])
		seen := 0
		err := repScanIndex(s, x, func(k []byte, id [32]byte) error {
			if int(binary.BigEndian.Uint32(k[len(k)-4:])) != seen || id != sha256.Sum256(k) {
				return fmt.Errorf("row %d not exact", seen)
			}
			seen++
			// The scanner's historical callback buffer ownership permits mutation after its checks.
			clear(k)
			for j := range k {
				k[j] = 255
			}
			return nil
		})
		if err != nil || seen != g[0] {
			t.Fatal(g, seen, err)
		}
	}
	for _, n := range []int{1, 31, 127, 128, 255, 4096} {
		r := &repObject{Kind: repKindConcat, Size: int64(n), Members: []repMember{{Role: repStored, SHA: sha256.Sum256(make([]byte, n)), Size: int64(n)}}}
		b, e := r.marshal()
		if e != nil {
			t.Fatal(e)
		}
		p, e := unmarshalRep(b, repLimits{})
		if e != nil {
			t.Fatal(e)
		}
		c, e := p.marshal()
		if e != nil || !bytes.Equal(c, b) {
			t.Fatal(n, e)
		}
	}
}

func ma29Graph(depth, fan, payload int) (*repEnv, [32]byte, []byte, []byte) {
	s := make(ma29Src)
	a := bytes.Repeat([]byte{31, 'm', 'a', '2', '9', 205, 'a', 'b'}, (payload+7)/8)[:payload]
	leaf := s.put(a)
	r := &repObject{Kind: repKindConcat, Size: int64(len(a)), Members: []repMember{{Role: repStored, SHA: leaf, Size: int64(len(a))}}}
	b, e := r.marshal()
	if e != nil {
		panic(e)
	}
	id := s.put(b)
	for i := 1; i < depth; i++ {
		p := append([]byte{'Z', byte(i)}, a...)
		p = append(p, 0, 0, 0)
		m := repMember{Role: repDerived, Child: id, Size: int64(len(p)), SHA: sha256.Sum256(p), Frame: repFrame{Prefix: []byte{'Z', byte(i)}, Zeros: 3}}
		a = bytes.Repeat(p, fan)
		r = &repObject{Kind: repKindConcat, Size: int64(len(a))}
		for j := 0; j < fan; j++ {
			r.Members = append(r.Members, m)
		}
		b, e = r.marshal()
		if e != nil {
			panic(e)
		}
		id = s.put(b)
	}
	return &repEnv{Src: s, Cache: newRepReadCache(4 << 20)}, id, a, b
}
func TestMA29Graph(t *testing.T) {
	for _, g := range [][3]int{{1, 1, 17}, {2, 4, 114}, {3, 8, 2048}} {
		env, id, a, _ := ma29Graph(g[0], g[1], g[2])
		for try := 0; try < 2; try++ {
			var w bytes.Buffer
			n, h, e := env.reconstruct(id, &w)
			if e != nil || n != int64(len(a)) || h != sha256.Sum256(a) || !bytes.Equal(a, w.Bytes()) {
				t.Fatal(g, n, e)
			}
		}
	}
}
func ma29Owners(sections, owners int) *repCatalog {
	c := newRepCatalog(nil)
	for i := 0; i < sections; i++ {
		ref := sha256.Sum256(binary.AppendUvarint([]byte("section"), uint64(i)))
		c.idx["ma29\x00name"] = append(c.idx["ma29\x00name"], repCatEntry{sec: ref, target: sha256.Sum256(ref[:])})
		set := &repCatSec{reps: map[[32]byte]int{}}
		for j := owners - 1; j >= 0; j-- {
			set.reps[sha256.Sum256(binary.AppendUvarint(ref[:], uint64(j)))] = 1
		}
		c.secs[ref] = set
	}
	return c
}
func TestMA29Owners(t *testing.T) {
	for _, g := range [][2]int{{1, 1}, {4, 4}, {16, 64}} {
		c := ma29Owners(g[0], g[1])
		got := c.owners("ma29", []byte("name"))
		if len(got) != g[0] || c.owners("ma29", []byte("other")) != nil {
			t.Fatal(g, len(got))
		}
		for i, o := range got {
			if o.Section != c.idx["ma29\x00name"][i].sec || o.Target != sha256.Sum256(o.Section[:]) || len(o.Reps) != g[1] || !slices.IsSortedFunc(o.Reps, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) }) {
				t.Fatal(i, g)
			}
			for j := 0; j < g[1]; j++ {
				if !slices.Contains(o.Reps, sha256.Sum256(binary.AppendUvarint(o.Section[:], uint64(j)))) {
					t.Fatal(i, j)
				}
			}
		}
	}
}

func TestMA29RootFIFO(t *testing.T) {
	c := newRepReadCache(4096)
	ids := []string{"newer", "older", "unit-c", "unit-d", "unit-e"}
	makeRoot := func(i int, rev int64) {
		c.putRoot(&repRoot{ManifestUUID: ids[i]}, 80, repFileSignature{size: 80, mtime: rev})
	}
	makeRoot(0, 1)
	makeRoot(1, 1)
	makeRoot(0, 2)
	for i := 2; i < len(ids); i++ {
		makeRoot(i, 1)
	}
	if c.getRoot("older", repFileSignature{size: 80, mtime: 1}) != nil || c.getRoot("newer", repFileSignature{size: 80, mtime: 2}) == nil {
		t.Fatal("FIFO did not evict oldest live incarnation")
	}
	for i := int64(0); i < 65536; i++ {
		makeRoot(0, i+3)
		if i%7 == 0 {
			c.dropRoot("newer")
		}
	}
	if len(c.order) > 280 || cap(c.order) > 600 || c.cost != 4*992 {
		t.Fatalf("after lifecycle churn: length %d cap %d cost %d", len(c.order), cap(c.order), c.cost)
	}
	c.purge()
	makeRoot(0, 1)
	if len(c.order) != 1 || c.getRoot("newer", repFileSignature{size: 80, mtime: 1}) == nil {
		t.Fatal("purge then insert")
	}
}

var ma29RecipeSink *repObject
var ma29OwnersSink []repOwner

func BenchmarkMA29(b *testing.B) {
	for _, g := range [][3]int{{1, 1, 17}, {2, 4, 114}, {3, 8, 2048}} {
		env, id, a, wire := ma29Graph(g[0], g[1], g[2])
		b.Run(fmt.Sprintf("Decode/d%d", g[0]), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var err error
				ma29RecipeSink, err = unmarshalRep(wire, repLimits{})
				if err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(fmt.Sprintf("Reconstruct/d%d", g[0]), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(a)))
			for b.Loop() {
				if _, _, e := env.reconstruct(id, io.Discard); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
	for _, n := range []int{1, 24, 2049, 33000} {
		s, x := ma29Index(n, 8)
		fn := func([]byte, [32]byte) error { return nil }
		b.Run(fmt.Sprintf("Index/n%d", n), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(x.bytes())
			for b.Loop() {
				if e := repScanIndex(s, x, fn); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
	for _, g := range [][2]int{{1, 1}, {4, 4}, {16, 64}} {
		c := ma29Owners(g[0], g[1])
		b.Run(fmt.Sprintf("Owners/%dx%d", g[0], g[1]), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma29OwnersSink = c.owners("ma29", []byte("name"))
			}
		})
	}
	for _, n := range []int{1, 64, 4096} {
		b.Run(fmt.Sprintf("CacheHit/n%d", n), func(b *testing.B) {
			c := newRepReadCache(32 << 20)
			ids := make([][32]byte, n)
			for i := range ids {
				ids[i] = sha256.Sum256(binary.AppendUvarint(nil, uint64(i)))
				c.putRep(ids[i], &repObject{}, 80)
			}
			b.ReportAllocs()
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				i := 0
				for pb.Next() {
					if c.getRep(ids[i&(n-1)]) == nil {
						b.Error("hit missed")
					}
					i++
				}
			})
		})
	}
	for _, n := range []int{1, 32, 4096} {
		b.Run(fmt.Sprintf("CacheReplace/n%d", n), func(b *testing.B) {
			c := newRepReadCache(32 << 20)
			roots := make([]*repRoot, n)
			for i := range roots {
				roots[i] = &repRoot{ManifestUUID: fmt.Sprintf("root-%d", i)}
			}
			b.ReportAllocs()
			for i := int64(0); b.Loop(); i++ {
				r := roots[int(i)&(n-1)]
				c.putRoot(r, 80, repFileSignature{size: 80, mtime: i})
				if i%11 == 0 {
					c.dropRoot(r.ManifestUUID)
				}
			}
			b.ReportMetric(float64(cap(c.order)), "queue-slots")
		})
	}
}

func TestMA29MixedStored(t *testing.T) {
	s := make(ma29Src)
	r := &repObject{Kind: repKindConcat}
	var out []byte
	for i, n := range []int{0, 7, 17, 229, 3, 31, 8195, 65537, 1, 1 << 20, 13} {
		p := bytes.Repeat([]byte{byte(i + 59)}, n)
		r.Size += int64(n)
		r.Members = append(r.Members, repMember{Role: repStored, SHA: s.put(p), Size: int64(n)})
		out = append(out, p...)
	}
	wire, e := r.marshal()
	if e != nil {
		t.Fatal(e)
	}
	id := s.put(wire)
	var got bytes.Buffer
	env := &repEnv{Src: s}
	n, sum, e := env.reconstruct(id, &got)
	if e != nil || n != int64(len(out)) || sum != sha256.Sum256(out) || !bytes.Equal(got.Bytes(), out) {
		t.Fatal(n, e)
	}
}

func FuzzMA29HealthyRecipe(f *testing.F) {
	for _, v := range []uint16{0, 1, 31, 127, 128, 129, 255, 256, 4096, 16383, 16384, 65535} {
		f.Add(v)
	}
	f.Fuzz(func(t *testing.T, v uint16) {
		n := int64(v)
		var id [32]byte
		binary.LittleEndian.PutUint16(id[:], v)
		r := &repObject{Kind: repKindConcat, Size: n, Members: []repMember{{Role: repStored, SHA: id, Size: n}}}
		b, e := r.marshal()
		if e != nil {
			t.Fatal(e)
		}
		p, e := unmarshalRep(b, repLimits{})
		if e != nil {
			t.Fatal(e)
		}
		c, e := p.marshal()
		if e != nil || !bytes.Equal(c, b) {
			t.Fatal(v, e)
		}
	})
}
