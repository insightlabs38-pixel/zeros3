package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"
)

type lr32Event struct {
	key [32]byte
	n   int64
}
type lr32Index interface {
	count() int
	lookup([32]byte) (int64, bool)
	inspect(int) lr32Event
	payload() int64
}
type lr32Hash struct{ *digestTable }

func (x lr32Hash) count() int { return x.len() }
func (x lr32Hash) lookup(k [32]byte) (int64, bool) {
	i := x.find(k)
	if i < 0 {
		return 0, false
	}
	return x.lens[i], true
}
func (x lr32Hash) inspect(i int) lr32Event { return lr32Event{x.keys[i], x.lens[i]} }
func (x lr32Hash) payload() int64          { return int64(32*cap(x.keys) + 8*cap(x.lens) + 4*cap(x.slots)) }

type lr32Packed struct {
	prefixWidth, shift uint8
	starts             []uint32
	suffix             []byte
	smallLen           []uint32
	wideLen            []int64
	smallOrder         []uint32
	wideOrder          []uint64
}

func lr32Prefix(k [32]byte, w uint8) int {
	if w == 1 {
		return int(k[0])
	}
	return int(binary.BigEndian.Uint16(k[:]))
}
func (x *lr32Packed) count() int {
	if x.wideOrder != nil {
		return len(x.wideOrder)
	}
	return len(x.smallOrder)
}
func (x *lr32Packed) length(i int) int64 {
	if x.wideLen != nil {
		return x.wideLen[i]
	}
	return int64(x.smallLen[i])
}
func (x *lr32Packed) tail(i int) []byte { w := 32 - int(x.prefixWidth); return x.suffix[i*w : (i+1)*w] }
func (x *lr32Packed) lookup(k [32]byte) (int64, bool) {
	b := lr32Prefix(k, x.prefixWidth)
	lo, hi := int(x.starts[b]), int(x.starts[b+1])
	if lo == hi {
		return 0, false
	}
	base, end := lo, hi
	// Full equality is checked after the prefix has already been matched.
	i := sort.Search(end-base, func(j int) bool { return bytes.Compare(x.tail(base+j), k[x.prefixWidth:]) >= 0 }) + base
	if i == end || !bytes.Equal(x.tail(i), k[x.prefixWidth:]) {
		return 0, false
	}
	return x.length(i), true
}
func (x *lr32Packed) inspect(i int) lr32Event {
	var word uint64
	if x.wideOrder != nil {
		word = x.wideOrder[i]
	} else {
		word = uint64(x.smallOrder[i])
	}
	b := int(word >> x.shift)
	at := int(x.starts[b]) + int(word&((1<<x.shift)-1))
	var k [32]byte
	if x.prefixWidth == 1 {
		k[0] = byte(b)
	} else {
		binary.BigEndian.PutUint16(k[:], uint16(b))
	}
	copy(k[x.prefixWidth:], x.tail(at))
	return lr32Event{k, x.length(at)}
}
func (x *lr32Packed) payload() int64 {
	return int64(4*cap(x.starts) + cap(x.suffix) + 4*cap(x.smallLen) + 8*cap(x.wideLen) + 4*cap(x.smallOrder) + 8*cap(x.wideOrder))
}
func lr32Pack(ev []lr32Event, w uint8) *lr32Packed {
	if uint64(len(ev)) > math.MaxUint32 {
		panic("prototype input exceeds ordinal width")
	}
	count := make([]uint32, 1<<(w*8))
	narrow := true
	for _, v := range ev {
		count[lr32Prefix(v.key, w)]++
		narrow = narrow && v.n >= 0 && v.n <= math.MaxUint32
	}
	r := &lr32Packed{prefixWidth: w, shift: 32 - w*8, starts: make([]uint32, len(count)+1)}
	var big uint32
	for i, c := range count {
		r.starts[i+1] = r.starts[i] + c
		big = max(big, c)
		count[i] = r.starts[i]
	}
	if uint64(big) > 1<<r.shift {
		r.shift = 32
	}
	perm := make([]uint32, len(ev))
	for j, v := range ev {
		b := lr32Prefix(v.key, w)
		perm[count[b]] = uint32(j)
		count[b]++
	}
	// Sorted spans retain raw source ordinals. Within equal keys we explicitly
	// take the earliest ordinal for diagnostic order and latest for the length.
	ends := slices.Clone(r.starts)
	var unique int
	for b := range count {
		a := perm[ends[b]:ends[b+1]]
		slices.SortFunc(a, func(i, j uint32) int { return bytes.Compare(ev[i].key[w:], ev[j].key[w:]) })
		for i, ix := range a {
			if i == 0 || ev[a[i-1]].key != ev[ix].key {
				unique++
			}
		}
	}
	r.suffix = make([]byte, 0, (32-int(w))*unique)
	if narrow {
		r.smallLen = make([]uint32, 0, unique)
	} else {
		r.wideLen = make([]int64, 0, unique)
	}
	if r.shift == 32 {
		r.wideOrder = make([]uint64, 0, unique)
	} else {
		r.smallOrder = make([]uint32, 0, unique)
	}
	// Zero is reserved for an absent original ordinal. All packed words fit in
	// uint64, including the maximum narrow word plus this temporary sentinel.
	firstPos := make([]uint64, len(ev))
	var at uint32
	for b := range count {
		r.starts[b] = at
		a := perm[ends[b]:ends[b+1]]
		for j := 0; j < len(a); {
			first, last := a[j], a[j]
			k := ev[a[j]].key
			i := j + 1
			for i < len(a) && ev[a[i]].key == k {
				first = min(first, a[i])
				last = max(last, a[i])
				i++
			}
			r.suffix = append(r.suffix, k[w:]...)
			n := ev[last].n
			if narrow {
				r.smallLen = append(r.smallLen, uint32(n))
			} else {
				r.wideLen = append(r.wideLen, n)
			}
			word := (uint64(b) << r.shift) | uint64(at-r.starts[b])
			firstPos[first] = word + 1
			at++
			j = i
		}
	}
	r.starts[len(count)] = at
	for _, word := range firstPos {
		if word == 0 {
			continue
		}
		if r.shift == 32 {
			r.wideOrder = append(r.wideOrder, word-1)
		} else {
			r.smallOrder = append(r.smallOrder, uint32(word-1))
		}
	}
	return r
}

func lr32Build(events []lr32Event, mode string) lr32Index {
	switch mode {
	case "prefix8":
		return lr32Pack(events, 1)
	case "prefix16":
		return lr32Pack(events, 2)
	}
	hint := max(1, len(events)/8)
	if mode == "hash-events" {
		hint = len(events)
	}
	h := lr32Hash{newDigestTable(hint)}
	for _, v := range events {
		h.put(v.key, v.n)
	}
	return h
}

func lr32Fixture(n int, shape string, seed int64) []lr32Event {
	r := rand.New(rand.NewSource(seed))
	q := make([]lr32Event, n)
	pool := n
	if shape == "quarter" {
		pool = n / 4
	}
	if shape == "repeat" {
		pool = n / 16
	}
	for i := range q {
		v := uint64(i)
		if pool < n && i >= pool {
			v = uint64(r.Intn(pool))
		}
		var d [16]byte
		binary.LittleEndian.PutUint64(d[:], v)
		binary.LittleEndian.PutUint64(d[8:], uint64(seed))
		k := sha256.Sum256(d[:])
		if shape == "skew16" {
			k[0], k[1] = 42, 5
		}
		q[i] = lr32Event{k, int64(32768 + i%65537)}
	}
	r.Shuffle(n, func(i, j int) { q[i], q[j] = q[j], q[i] })
	return q
}
func lr32CDC(tb testing.TB) []lr32Event {
	tb.Helper()
	var out []lr32Event
	for _, n := range []string{"lua.tar", "nginx.tar", "zstd-src-fragment.tar"} {
		f, e := os.Open(filepath.Join(os.Getenv("LR32_FIXTURES"), n))
		if e != nil {
			tb.Fatal(e)
		}
		c := newCDCChunker(f)
		for {
			p, e := c.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				tb.Fatal(e)
			}
			out = append(out, lr32Event{sha256.Sum256(p), int64(len(p))})
		}
		c.release()
		f.Close()
	}
	return out
}

var lr32Modes = []string{"hash-hint", "hash-events", "prefix8", "prefix16"}

type lr32Shape struct {
	name   string
	stream []lr32Event
}

func TestLR32Exact(t *testing.T) {
	cases := []lr32Shape{
		{"empty", nil}, {"cdc-authentic", lr32CDC(t)}, {"unique", lr32Fixture(1<<17, "unique", 320310)},
		{"repeat", lr32Fixture(1<<18, "repeat", 320311)}, {"quarter", lr32Fixture(1<<17, "quarter", 320312)},
		{"skew16", lr32Fixture(70001, "skew16", 320313)},
	}
	e := lr32Fixture(74, "unique", 320314)
	e[1].n = 1 << 44
	e[2].n = -1
	e = append(e, lr32Event{e[1].key, 1 << 32}, lr32Event{e[2].key, 1<<32 - 1})
	cases = append(cases, lr32Shape{"wide-length", e})
	for _, scene := range cases {
		// Independent reference retains first insertion and last value explicitly.
		order := make([][32]byte, 0)
		memo := map[[32]byte]int64{}
		for _, v := range scene.stream {
			if _, ok := memo[v.key]; !ok {
				order = append(order, v.key)
			}
			memo[v.key] = v.n
		}
		absent := lr32Fixture(217, "unique", 320400)
		for _, mode := range lr32Modes {
			idx := lr32Build(scene.stream, mode)
			if idx.count() != len(order) {
				t.Fatalf("%s/%s: count %d != %d", scene.name, mode, idx.count(), len(order))
			}
			h := sha256.New()
			for i, k := range order {
				got := idx.inspect(i)
				v, ok := idx.lookup(k)
				if !ok || got.key != k || got.n != memo[k] || v != memo[k] {
					t.Fatalf("%s/%s result %d: %v", scene.name, mode, i, ok)
				}
				h.Write(k[:])
				var buf [8]byte
				binary.LittleEndian.PutUint64(buf[:], uint64(v))
				h.Write(buf[:])
			}
			for _, a := range absent {
				v, ok := idx.lookup(a.key)
				want, wantOK := memo[a.key]
				if v != want || ok != wantOK {
					t.Fatal("negative probe", scene.name, mode)
				}
			}
			flags := ""
			if p, ok := idx.(*lr32Packed); ok {
				flags = fmt.Sprintf(" orderWidth=%d lenWidth=%d", p.shift, map[bool]int{true: 8, false: 4}[p.wideLen != nil])
			}
			t.Logf("LR32WIRE shape=%s mode=%s inputs=%d unique=%d payload=%d sha=%x%s", scene.name, mode, len(scene.stream), len(order), idx.payload(), h.Sum(nil), flags)
		}
	}
}

var lr32Sink lr32Index
var lr32Hold int64

func BenchmarkLR32(b *testing.B) {
	for _, s := range []lr32Shape{
		{"small", lr32Fixture(2048, "unique", 320640)},
		{"large", lr32Fixture(1<<18, "unique", 320641)},
		{"repeat", lr32Fixture(1<<18, "repeat", 320642)},
		{"quarter", lr32Fixture(1<<17, "quarter", 320643)},
	} {
		for _, m := range lr32Modes {
			index := lr32Build(s.stream, m)
			b.Run(s.name+"/"+m+"/build", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					lr32Sink = lr32Build(s.stream, m)
				}
			})
			r := rand.New(rand.NewSource(320446))
			q := make([][32]byte, 4096)
			miss := lr32Fixture(2048, "unique", 321446)
			for i := 0; i < 4096; i++ {
				if i%2 == 0 {
					q[i] = s.stream[r.Intn(len(s.stream))].key
				} else {
					q[i] = miss[i/2].key
				}
			}
			b.Run(s.name+"/"+m+"/lookup", func(b *testing.B) {
				total := int64(0)
				i := 0
				b.ReportAllocs()
				for b.Loop() {
					v, _ := index.lookup(q[i&4095])
					total += v
					i++
				}
				lr32Hold = total
			})
			b.Run(s.name+"/"+m+"/ordered", func(b *testing.B) {
				total := int64(0)
				b.ReportAllocs()
				for b.Loop() {
					for i := 0; i < index.count(); i++ {
						v := index.inspect(i)
						total += v.n + int64(v.key[31])
					}
				}
				lr32Hold = total
			})
		}
	}
}
