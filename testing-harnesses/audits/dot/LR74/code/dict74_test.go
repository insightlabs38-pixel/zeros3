package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand"
	"os"
	"sort"
	"testing"
	"time"
)

type dictSketch74 struct {
	bytes []byte
	table [4096]uint32
	keys  [4096]uint64
}

func hashDict74(x uint64) uint64 { return bits.RotateLeft64((x^(x>>31))*0x9e3779b185ebca87, 23) }
func newDictSketch74(b []byte) *dictSketch74 {
	s := &dictSketch74{bytes: b}
	for i := 0; i+8 <= len(b); i++ {
		x := binary.LittleEndian.Uint64(b[i:])
		h := hashDict74(x)
		if h&15 != 0 {
			continue
		}
		k := int(h>>40) & (len(s.table) - 1)
		s.table[k] = uint32(i + 1)
		s.keys[k] = x
	}
	return s
}
func (s *dictSketch74) match(b []byte, pct int) bool {
	hits := 0
	for i := 0; i+8 <= len(b); i++ {
		x := binary.LittleEndian.Uint64(b[i:])
		h := hashDict74(x)
		if h&15 != 0 {
			continue
		}
		k := int(h>>40) & (len(s.table) - 1)
		if s.table[k] == 0 || s.keys[k] != x {
			continue
		}
		j := int(s.table[k] - 1)
		k0 := 8
		limit := min(len(s.bytes)-j, len(b)-i)
		for k0+8 <= limit && binary.LittleEndian.Uint64(b[i+k0:]) == binary.LittleEndian.Uint64(s.bytes[j+k0:]) {
			k0 += 8
		}
		for k0 < limit && b[i+k0] == s.bytes[j+k0] {
			k0++
		}
		if k0 < 24 {
			continue
		}
		hits += k0
		if hits*100 >= pct*len(b) {
			return true
		}
		i += k0 - 1
	}
	return false
}
func verifyDictPack74(t *testing.T, es []example74, d *packDict) (int64, int, int, int) {
	t.Helper()
	f, e := os.CreateTemp(t.TempDir(), "lr74-context-*.pack")
	if e != nil {
		t.Fatal(e)
	}
	p := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), off: packHeaderSize}
	var h [packHeaderSize]byte
	putPackHeader(h[:])
	p.w.Write(h[:])
	dictB := 0
	if d != nil {
		p.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
		cp := append([]byte(nativeDictCopyMagic), d.stream...)
		dictB = len(d.stream) + len(cp) + 2*packRecordBytes
	}
	seen := map[[32]byte]example74{}
	for _, x := range es {
		if _, ok := seen[x.key]; ok {
			continue
		}
		seen[x.key] = x
		p.addEncoded(x.key, len(x.raw.b), x.enc, x.k)
	}
	if d != nil {
		cp := append([]byte(nativeDictCopyMagic), d.stream...)
		p.addEncoded(d.copySHA, len(d.data)+len(nativeDictCopyMagic), cp, packCodecNativeDict)
	}
	path, g, e := p.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	r := bytes.NewReader(b)
	rows, _, e := readPackLayout(r, int64(len(b)))
	if e != nil || len(rows) != len(g) {
		t.Fatal("context pack table", e)
	}
	df := fileDictFunc(r, rows)
	var pct, ops []int
	for _, q := range rows {
		mem := b[q.off : q.off+uint64(q.stored)]
		raw, e := decodePackPayloadD(q.codec, mem, q.logical, q.sha, nil, df, true)
		if e != nil {
			t.Fatal("context record restore", e)
		}
		if q.codec == packCodecNativeDict {
			continue
		}
		u := seen[q.sha]
		if !bytes.Equal(raw, u.raw.b) {
			t.Fatal("context pack output")
		}
		for j := range 3 {
			pos := j * max(0, len(raw)-4096) / 2
			a, n := sampleDictRec74(t, q.codec, mem, raw, pos, df, d)
			pct = append(pct, a)
			ops = append(ops, n)
		}
	}
	sort.Ints(pct)
	sort.Ints(ops)
	i := (95*len(pct)+99)/100 - 1
	return int64(len(b)), dictB, pct[i], ops[i]
}
func sampleDictRec74(t testing.TB, k byte, b, raw []byte, pos int, df packDictFunc, d *packDict) (int, int) {
	t.Helper()
	if !isBlockedCodec(k) {
		return sampleRec74(t, k, b, raw, pos)
	}
	z, e := parsePackBlocksCodec(k, b, len(b), uint32(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	if z.dict == ([32]byte{}) {
		return sampleRec74(t, k, b, raw, pos)
	}
	v, e := df(z.dict)
	if e != nil {
		t.Fatal(e)
	}
	total, reads := packRecordHeaderSize+packBlockHeader+len(z.lens)*packBlockEntry, 1
	if d == nil {
		t.Fatal("unknown context charge")
	}
	total += len(d.stream) + packRecordHeaderSize
	reads++
	end := min(pos+4096, len(raw))
	var got []byte
	for i := pos >> z.log; i < len(z.lens); i++ {
		lo, hi := z.blockSpan(i, uint32(len(raw)))
		if lo >= end {
			break
		}
		x := int(z.lens[i] &^ packBlockRaw)
		total += x
		reads++
		q := make([]byte, hi-lo)
		if e := z.decodeBlock(i, b[z.offs[i]:z.offs[i]+x], v, q, true, make([]byte, len(v.data)+hi-lo)); e != nil {
			t.Fatal(e)
		}
		got = append(got, q[max(pos, lo)-lo:min(end, hi)-lo]...)
	}
	if !bytes.Equal(got, raw[pos:end]) {
		t.Fatal("context point")
	}
	return total, reads
}
func TestLR74NativeDictionary(t *testing.T) {
	r := rand.New(rand.NewSource(202674))
	x := make([]byte, 18<<10)
	r.Read(x)
	ctx := newNativeDict(bytes.Repeat(x, 3), nil)
	if ctx == nil {
		t.Fatal("template should pay for its own compressed bytes")
	}
	m := newDictSketch74(ctx.data)
	var corpus []cell74
	for _, n := range []int{65536, 131072} {
		for _, frac := range []int{0, 8, 14, 20, 27} {
			b := make([]byte, n)
			r.Read(b)
			for start := 0; start < n; start += 65536 {
				w := min(65536, n-start) * frac / 100
				if w > 0 {
					copy(b[start+643:start+643+w], x[73:73+w])
				}
			}
			corpus = append(corpus, cell74{"context-" + fmt.Sprint(frac), fmt.Sprintf("%d/%d", n, frac), b})
		}
	}
	fmt.Println("DICT74\tpolicy\tpack_B\tdict_with_copies_and_index_B\tcold_point95_B\tcold_point95_ops\tactive\toffered\tenc_ns")
	for _, opt := range []struct {
		name string
		keep func([]byte) bool
		d    *packDict
	}{
		{"no-context-stock", lzrcWorthTrying, nil},
		{"charged-context-stock", lzrcWorthTrying, ctx},
		{"charged-context-always", func([]byte) bool { return true }, ctx},
		{"charged-context-local", coverGate74(8, 15), ctx},
		{"charged-context-cross", func(b []byte) bool { return lzrcWorthTrying(b) || m.match(b, 8) }, ctx},
	} {
		c := newPackCompressor()
		c.native = true
		c.blk = opt.d
		c.blockLog = nativeBlockLog
		off, yes := 0, 0
		c.lr74Rule = func(b []byte) bool {
			off++
			q := opt.keep(b)
			if q {
				yes++
			}
			return q
		}
		var ss []example74
		var dur int64
		for _, x := range corpus {
			s := time.Now()
			b, k := c.encode(x.b)
			dur += time.Since(s).Nanoseconds()
			ss = append(ss, example74{raw: x, key: sha256.Sum256(x.b), k: k, enc: bytes.Clone(b)})
		}
		w, d, cold, reads := verifyDictPack74(t, ss, opt.d)
		fmt.Printf("DICT74\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", opt.name, w, d, cold, reads, yes, off, dur)
	}
}
