package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math/rand"
	"sync"
	"testing"
)

// Header inventory demonstration, not an engine serializer. Keep only exact
// whole headers, plus per-occurrence dictionary IDs. Zero hashes never used.
func ma93HeaderTable(seq [][]byte) ([]byte, []byte) {
	ids := map[string]uint64{}
	d := make([]byte, 0)
	refs := binary.AppendUvarint(nil, uint64(len(seq)))
	for _, p := range seq {
		i, ok := ids[string(p)]
		if !ok {
			i = uint64(len(ids))
			ids[string(p)] = i
			d = binary.AppendUvarint(d, uint64(len(p)))
			d = append(d, p...)
		}
		refs = binary.AppendUvarint(refs, i)
	}
	return append(binary.AppendUvarint(nil, uint64(len(ids))), d...), refs
}
func ma93ReadHeaderTable(d, refs []byte, visit func([]byte)) bool {
	count, k := binary.Uvarint(d)
	if k <= 0 || count > uint64(len(d)-k) {
		return false
	}
	d = d[k:]
	t := make([][]byte, int(count))
	for i := range t {
		n, k := binary.Uvarint(d)
		if k <= 0 || n > uint64(len(d)-k) {
			return false
		}
		t[i] = d[k : k+int(n)]
		d = d[k+int(n):]
	}
	if len(d) != 0 {
		return false
	}
	count, k = binary.Uvarint(refs)
	if k <= 0 || count > uint64(len(refs)-k) {
		return false
	}
	refs = refs[k:]
	for i := uint64(0); i < count; i++ {
		n, k := binary.Uvarint(refs)
		if k <= 0 || n >= uint64(len(t)) {
			return false
		}
		visit(t[n])
		refs = refs[k:]
	}
	return len(refs) == 0
}
func TestMA93HeaderTableRoundtrip(t *testing.T) {
	for _, x := range ma93Cases {
		f := ma93Make(t, x)
		var seq [][]byte
		var orig []byte
		for _, s := range f.r.Segs {
			if s.Page != nil {
				seq = append(seq, s.Hdr)
				orig = binary.AppendUvarint(orig, uint64(len(s.Hdr)))
				orig = append(orig, s.Hdr...)
			}
		}
		d, r := ma93HeaderTable(seq)
		got := 0
		if !ma93ReadHeaderTable(d, r, func(p []byte) {
			if got >= len(seq) || !bytes.Equal(p, seq[got]) {
				t.Fatal(x.name, got)
			}
			got++
		}) || got != len(seq) {
			t.Fatal(x.name, got)
		}
		t.Logf("table %s header_bytes=%d after=%d deflate_plain=%d deflate_split=%d count=%d original_head=%d", x.name, len(orig), len(d)+len(r), ma93flate(orig), ma93flate(d)+ma93flate(r), got, len(f.c.Rep.Recipe))
	}
}
func TestMA93ParallelRead(t *testing.T) {
	f := ma93Make(t, ma93Cases[1])
	hash := sha256.Sum256(f.c.Rep.Recipe)
	var wg sync.WaitGroup
	for worker := range 6 {
		wg.Go(func() {
			c := *f.c
			env := *c.env
			src := &ma93Source{data: c.env.Src.(*ma93Source).data}
			env.Src = src
			c.env = &env
			r := rand.New(rand.NewSource(int64(worker) + 93))
			for range 12 {
				i := r.Intn(len(f.src))
				n := min(4096, len(f.src)-i)
				var b bytes.Buffer
				if _, e := repSCParquetRangeTo(&c, &b, int64(i), int64(n)); e != nil || !bytes.Equal(b.Bytes(), f.src[i:i+n]) {
					t.Errorf("parallel %d %v", i, e)
					return
				}
			}
		})
	}
	wg.Wait()
	if sha256.Sum256(f.c.Rep.Recipe) != hash {
		t.Fatal("immutable head changed")
	}
}
func FuzzMA93PlainFrames(f *testing.F) {
	f.Add([]byte("testing only the positive wire form"))
	f.Add([]byte{0, 0, 5, 7, 255, 255, 0})
	f.Fuzz(func(t *testing.T, v []byte) {
		if len(v) > 4096 {
			return
		}
		r := repPQRecipe{Size: int64(len(v))}
		for i := 0; i < len(v); {
			end := min(len(v), i+1+int(v[i])%64)
			r.Segs = append(r.Segs, repPQSeg{Kind: repPQSegFrame, Frame: v[i:end]})
			i = end
		}
		b, sz := r.Marshal()
		q, e := repPQParseRecipe(b, repStructuredParquetLimits())
		if e != nil || len(q.Segs) != len(r.Segs) || sz.Total() != int64(len(b)) || q.Size != r.Size {
			t.Fatalf("canonical safe frames %v", e)
		}
		var out bytes.Buffer
		if e := repPQDecode(&out, b, nil, repStructuredParquetLimits()); e != nil || !bytes.Equal(out.Bytes(), v) {
			t.Fatal(e)
		}
	})
}
