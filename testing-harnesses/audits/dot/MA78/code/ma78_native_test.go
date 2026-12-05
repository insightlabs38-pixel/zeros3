package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"sync/atomic"
	"testing"
	"time"
)

func ma78Put(s *Store, key string, d []byte) error {
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(d), true, ingestOptions{size: int64(len(d)), overlapFlush: true})
	if e != nil {
		return e
	}
	_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
	return e
}
func ma78ST(d []byte, rows, cols int64, name string) ([]byte, int64) {
	type entry struct {
		Shape [2]int64 `json:"shape"`
		Dtype string   `json:"dtype"`
		Off   [2]int64 `json:"data_offsets"`
	}
	h, _ := json.Marshal(map[string]entry{name: {[2]int64{rows, cols}, "BF16", [2]int64{0, int64(len(d))}}})
	for len(h)%8 != 0 {
		h = append(h, ' ')
	}
	a := binary.LittleEndian.AppendUint64(nil, uint64(len(h)))
	a = append(a, h...)
	return append(a, d...), int64(len(a))
}
func ma78Store(t testing.TB, p []byte, extra []byte) (*Store, manifestV1) {
	t.Helper()
	ds := t.TempDir()
	s, e := OpenStore(ds)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if e = ma78Put(s, "data/base.safetensors", p); e != nil {
		t.Fatal(e)
	}
	if t1 := len(extra) > 0; t1 {
		if e = ma78Put(s, "data/derived.safetensors", extra); e != nil {
			t.Fatal(e)
		}
	}
	s.Close()
	if _, e = repackStore(ds, repackOptions{TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(ds)
	if e != nil {
		t.Fatal(e)
	}
	_, m, e := s.HeadObject("b", "data/base.safetensors")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return s, m
}

func TestMA78PackedPermutation(t *testing.T) {
	p, _, rows, cols, name := ma78Actual(t)
	raw, off := ma78ST(p, rows, cols, name)
	for _, heads := range []uint16{1, 4, 16, 0} {
		s, man := ma78Store(t, raw, nil)
		c := &packTrace{}
		s.packTrace = c
		rd := s.newAuthObjAt(man)
		l := &ncNumcoreLayout{Size: int64(len(raw)), T: []ncNumcoreTensor{{DT: ncNumcoreDBF16, Name: name, Cols: cols, Off: off, Len: int64(len(p))}}}
		src := ncNumcoreRawSource{R: rd, L: l}
		ref := ncNumcoreRef{Perm: ncNumcorePermHint{Kind: 1, Heads: heads}}
		got, e := ncNumcore_readRef(context.Background(), src, &ref, 0, int(rows*cols), ncNumcoreDBF16, false)
		if e != nil {
			t.Fatal(e)
		}
		rd.close()
		w := cols * 2
		for i := int64(0); i < rows; i++ {
			sr := ref.Perm.srcRow(i, rows)
			if !bytes.Equal(got.Data[i*w:(i+1)*w], p[sr*w:(sr+1)*w]) {
				t.Fatal("packed row differs", i)
			}
		}
		fmt.Printf("ma78-packed heads=%d tensor=%d readops=%d chunks=%d packbytes=%d sha=%x\n",
			heads, len(p), c.ReadAts.Load(), c.Chunks.Load(), c.StoredBytes.Load(), sha256.Sum256(got.Data))
	}
}

type ma78CountWrapper struct {
	back  io.ReaderAt
	calls atomic.Int64
	bytes atomic.Int64
}

func (r *ma78CountWrapper) ReadAt(p []byte, off int64) (int, error) {
	r.calls.Add(1)
	r.bytes.Add(int64(len(p)))
	return r.back.ReadAt(p, off)
}
func TestMA78WarmDirectBody(t *testing.T) {
	base, target, rows, cols, name := ma78Actual(t)
	a, _ := ma78ST(base, rows, cols, name)
	b, off := ma78ST(target, rows, cols, name)
	s, _ := ma78Store(t, a, b)
	rep, e := s.AuthorityMigrate(AuthPolicy{Apply: true, AllowDelta: true, MaxDepth: 2, MaxBases: 1, MaxReadAmp: -1, Order: "oldest", Workers: 1, MinSaving: 0.01})
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"same-window", "wide"} {
		ctx := s.newAuthCtx()
		ctx.cc = nil
		ab, _, e := ctx.body(sha256.Sum256(b), int64(len(b)), 1)
		if e != nil {
			t.Fatalf("fixture not admitted %v %+v", e, rep.Plans)
		}
		x, ok := ab.(*authZN7Body)
		if !ok {
			t.Fatalf("need native ZN7 body, got %T", ab)
		}
		// Native direct-range bridge serializes these in this object's reader.
		x.directRange = true
		rd := &ma78CountWrapper{back: x.obj.r}
		x.obj.r = rd
		for j := 0; j < 24; j++ {
			i := off + int64(j%8)*256
			if mode == "wide" {
				i = off + int64(j%12)*(int64(len(target))-4096)/11
			}
			p := make([]byte, 1024)
			if n, e := x.ReadAt(p, i); e != nil || n != len(p) || !bytes.Equal(p, b[i:i+int64(len(p))]) {
				t.Fatal(n, e)
			}
		}
		fmt.Printf("ma78-warm mode=%s calls=24 recordRead=%d recordBytes=%d verifiedPieces=%d pieceBytes=%d\n",
			mode, rd.calls.Load(), rd.bytes.Load(), ctx.st.pieceReads.Load(), ctx.st.pieceBytes.Load())
	}
}

func BenchmarkMA78Gather(b *testing.B) {
	p, _, rows, cols, _ := ma78Actual(b)
	for _, mode := range []string{"memory", "modeled-read-cost"} {
		for _, heads := range []uint16{4, 16} {
			l := &ncNumcoreLayout{Size: int64(len(p)), T: []ncNumcoreTensor{{DT: ncNumcoreDBF16, Len: int64(len(p)), Cols: cols}}}
			r := &ma78Read{p: p}
			if mode == "modeled-read-cost" {
				r.delay = 5 * time.Microsecond
			}
			src := ncNumcoreRawSource{R: r, L: l}
			ref := ncNumcoreRef{Perm: ncNumcorePermHint{Kind: 1, Heads: heads}}
			b.Run(fmt.Sprintf("%s/%d", mode, heads), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(p)))
				for b.Loop() {
					if got, e := ncNumcore_readRef(context.Background(), src, &ref, 0, int(rows*cols), ncNumcoreDBF16, false); e != nil || len(got.Data) != len(p) {
						b.Fatal(e)
					}
				}
				b.ReportMetric(float64(r.calls.Load())/float64(b.N), "read/op")
			})
		}
	}
}
