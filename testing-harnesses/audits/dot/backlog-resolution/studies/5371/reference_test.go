package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func rankWidth5371(n, k int) int {
	if k < 0 || k > n {
		return -1
	}
	var z big.Int
	z.Binomial(int64(n), int64(k))
	z.Sub(&z, big.NewInt(1))
	return (z.BitLen() + 7) / 8
}
func rankPut5371(b []byte, l []uint32, n int) []byte {
	w := rankWidth5371(n, len(l))
	if w < 0 {
		panic("test rank degree")
	}
	var z, x big.Int
	for i, v := range l {
		if int(v) >= n || i > 0 && v <= l[i-1] {
			panic("test rank order")
		}
		x.Binomial(int64(v), int64(i+1))
		z.Add(&z, &x)
	}
	at := len(b)
	b = append(b, make([]byte, w)...)
	z.FillBytes(b[at:])
	return b
}
func rankRead5371(b []byte, n, k int) ([]uint32, []byte, error) {
	w := rankWidth5371(n, k)
	if w < 0 || w > len(b) {
		return nil, nil, fmt.Errorf("rank extent")
	}
	var r, max, x big.Int
	r.SetBytes(b[:w])
	max.Binomial(int64(n), int64(k))
	if r.Cmp(&max) >= 0 {
		return nil, nil, fmt.Errorf("rank range")
	}
	out := make([]uint32, k)
	hi := n
	for i := k; i > 0; i-- {
		l, h := i-1, hi-1
		for l < h {
			mid := l + (h-l+1)/2
			x.Binomial(int64(mid), int64(i))
			if x.Cmp(&r) <= 0 {
				l = mid
			} else {
				h = mid - 1
			}
		}
		out[i-1] = uint32(l)
		x.Binomial(int64(l), int64(i))
		r.Sub(&r, &x)
		hi = l
	}
	if r.Sign() != 0 {
		return nil, nil, fmt.Errorf("rank residue")
	}
	return out, b[w:], nil
}
func rankPage5371(l *annLinks, n int) []byte {
	var b []byte
	for i, k := range l.kind {
		deg := len(l.links[i])
		if k == annTwin {
			deg = 0
		}
		b = binary.AppendUvarint(b, uint64(4*deg)+uint64(k))
		switch k {
		case annTwin:
			b = binary.AppendUvarint(b, uint64(l.links[i][0]))
		case annLinked, annTwinned:
			b = rankPut5371(b, l.links[i], n)
			if k == annTwinned {
				q := l.twins[i]
				b = binary.AppendUvarint(b, uint64(len(q)))
				b = rankPut5371(b, q, n)
			}
		}
	}
	return b
}
func rankPageRead5371(b []byte, n, count, most int) (*annLinks, error) {
	l := &annLinks{kind: make([]byte, count), links: make([][]uint32, count), twins: map[int][]uint32{}}
	read := func() (uint64, error) {
		u, k := binary.Uvarint(b)
		if k <= 0 {
			return 0, fmt.Errorf("varint")
		}
		b = b[k:]
		return u, nil
	}
	for i := range count {
		h, e := read()
		if e != nil || h > uint64(4*most+3) {
			return nil, fmt.Errorf("head")
		}
		k, deg := byte(h&3), int(h>>2)
		l.kind[i] = k
		if (k == annTwin || k == annFree) && deg != 0 {
			return nil, fmt.Errorf("form")
		}
		switch k {
		case annTwin:
			q, e := read()
			if e != nil || q >= uint64(n) {
				return nil, fmt.Errorf("twin")
			}
			l.links[i] = []uint32{uint32(q)}
		case annLinked, annTwinned:
			l.links[i], b, e = rankRead5371(b, n, deg)
			if e != nil {
				return nil, e
			}
			if k == annTwinned {
				q, e := read()
				if e != nil || q == 0 || q > uint64(n) {
					return nil, fmt.Errorf("twins")
				}
				l.twins[i], b, e = rankRead5371(b, n, int(q))
				if e != nil {
					return nil, e
				}
			}
		}
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("trailing")
	}
	return l, nil
}

type nativePage5371 struct {
	Cohort, First, Count, Vertices, Most int
	Root, SHA256                         string
	Raw                                  []byte
}

func TestNativeOrdinalGraphRank5371(t *testing.T) {
	var pages []nativePage5371
	ctx := context.Background()
	src := os.Getenv("ZS_SIFT5315")
	raw, d := readFvec5315(t, filepath.Join(src, "siftsmall_base.fvecs"))
	if d != 128 || len(raw) != 10000 {
		t.Fatal("actual")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"v","type":"vector(float32,128)"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	for cohort := 0; cohort < 4; cohort++ {
		n := 2048
		if cohort == 0 {
			n = 4096
		}
		if cohort == 3 {
			n = 1024
		}
		root, e := s.TypedCreate(&schema, "graph rank reference")
		if e != nil {
			t.Fatal(e)
		}
		rd, e := s.TypedOpen(root.ID, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		f, _ := rd.Schema().Field("v")
		var ops []TypedOp
		for i := range n {
			idx := i
			if cohort == 1 {
				idx = 2 * i
			}
			if cohort == 2 {
				idx = 2*i + 1
			}
			if cohort == 3 && i%17 == 0 {
				idx = 0
			}
			v, e := VectorValue(f.Type, floats5315(raw[idx], d))
			if e != nil || !bytes.Equal(v.B, raw[idx]) {
				t.Fatal("raw vector", e)
			}
			ops = append(ops, TypedOp{Op: "put", Key: []TypedValue{TypedInt(int64(i))}, Set: []TypedCell{{ID: f.ID, TypedValue: v}}})
		}
		rd.Close()
		b, e := s.TypedCommit(root.ID, &TypedBatch{Expect: root.Gen, Ops: ops})
		if e != nil {
			t.Fatal(e)
		}
		root = b.Root
		ix, e := s.VectorIndexCreate(ctx, root.ID, &VectorIndexBuild{Field: "v", Metric: VectorL2, Kind: "graph", Degree: 16, Effort: 64, Bits: 8, Without: true})
		if e != nil || !ix.Ready {
			t.Fatal("graph", e)
		}
		a, e := s.AnnFor(ix.ID, root)
		if e != nil {
			t.Fatal(e)
		}
		st := a.State()
		if a.Answers(root) != "generation" || st.Vertices != n || (st.Linked == 0 && cohort != 3) {
			t.Fatal("identity", st)
		}
		if st.Linked == 0 {
			t.Logf("controlled duplicate cohort uses valid zero-linked graph: vertices%d built%d, no ordinal page", st.Vertices, st.Built)
			if e = a.Close(); e != nil {
				t.Fatal(e)
			}
			continue
		}
		warm, cold := newPackCompressor(), newPackCompressor()
		cold.native = true
		var counts [4]int
		var stockBytes, mixedBytes, warmA, warmB, coldA, coldB, rows int
		var stockTime, mixedTime time.Duration
		for i := 0; i < (st.Linked+st.PageL-1)/st.PageL; i++ {
			first := i * st.PageL
			count := min(st.PageL, st.Linked-first)
			_, raw, e := a.g.load(annPageKey(a.g.from+annLinkKey, i), &annIO{x: a.x})
			if e != nil {
				t.Fatal(e)
			}
			old, e := annLinksOf(raw, uint32(first), count, st.Linked, a.g.most())
			if e != nil || !bytes.Equal(old.encode(uint32(first)), raw) {
				t.Fatal("original page identity", e)
			}
			pages = append(pages, nativePage5371{cohort, first, count, st.Linked, a.g.most(), fmt.Sprintf("%x", a.Root().Commitment()), fmt.Sprintf("%x", sha256.Sum256(raw)), bytes.Clone(raw)})
			for _, k := range old.kind {
				counts[k]++
			}
			rows += count
			rank := rankPage5371(old, st.Linked)
			for j := 0; j < 3; j++ {
				start := time.Now()
				again, e := annLinksOf(raw, uint32(first), count, st.Linked, a.g.most())
				stockTime += time.Since(start)
				if e != nil || !bytes.Equal(again.encode(uint32(first)), raw) {
					t.Fatal("native repeated", e)
				}
				start = time.Now()
				alt, e := rankPageRead5371(rank, st.Linked, count, a.g.most())
				mixedTime += time.Since(start)
				if e != nil || !bytes.Equal(alt.encode(uint32(first)), raw) {
					t.Fatal("rank native byte identity", e)
				}
			}
			stockBytes += len(raw)
			mixedBytes += len(rank)
			z, _ := warm.encode(raw)
			warmA += len(z)
			z, _ = warm.encode(rank)
			warmB += len(z)
			z, _ = cold.encode(raw)
			coldA += len(z)
			z, _ = cold.encode(rank)
			coldB += len(z)
		}
		if rows != st.Linked {
			t.Fatal("coverage")
		}
		t.Logf("cohort%d nodes%d linked%d forms%v page%d raw%d/%d warm%d/%d cold%d/%d decode%s/%s", cohort, n, rows, counts, st.PageL, stockBytes, mixedBytes, warmA, warmB, coldA, coldB, stockTime, mixedTime)
		if e = a.Close(); e != nil {
			t.Fatal(e)
		}
	}
	synthetic := &annLinks{kind: []byte{annLinked, annTwin, annTwinned, annFree}, links: [][]uint32{{1, 3}, {0}, {0, 3}, nil}, twins: map[int][]uint32{2: {4, 5}}}
	wire := synthetic.encode(0)
	o, e := annLinksOf(wire, 0, 4, 20, 8)
	if e != nil {
		t.Fatal("synthetic forms", e)
	}
	alt, e := rankPageRead5371(rankPage5371(o, 20), 20, 4, 8)
	if e != nil || !bytes.Equal(alt.encode(0), wire) {
		t.Fatal("exact synthetic twin forms", e)
	}
	f, e := os.Create(filepath.Join(os.Getenv("ZS_OUT5371"), "ordinal-pages.json.gz"))
	if e != nil {
		t.Fatal(e)
	}
	z := gzip.NewWriter(f)
	e = json.NewEncoder(z).Encode(pages)
	if e != nil {
		t.Fatal(e)
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	t.Logf("preserved %d verified original ordinal pages", len(pages))

}
