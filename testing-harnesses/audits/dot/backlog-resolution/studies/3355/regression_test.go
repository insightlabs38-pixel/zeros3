package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestBacklogVerifiedPlaneQuery3340(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	var manifest []struct {
		Name, File, SHA        string
		Rows, Dimension, Bytes int64
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3339/out/source.json")
	must(e)
	must(json.Unmarshal(b, &manifest))
	var har struct {
		Receipts []struct {
			Mode    string
			Exp     int `json:"binary_exponent"`
			Queries []struct {
				Query string
				Top   []struct {
					Row      int64
					Mantissa string
				}
			}
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3332/out/result.json")
	must(e)
	must(json.Unmarshal(b, &har))
	f, e := os.Open("/workspace/scratch/59970b1bf780/zs-fashion3319/t10k-images-idx3-ubyte.gz")
	must(e)
	gz, e := gzip.NewReader(f)
	must(e)
	_, e = io.CopyN(io.Discard, gz, 16+4096*784)
	must(e)
	held := make([]byte, 32*784)
	_, e = io.ReadFull(gz, held)
	must(e)
	must(gz.Close())
	must(f.Close())
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	tree, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	l := VectorPlaneLimits{MaxRows: 8192, MaxElements: 1 << 24, MaxRawBytes: 64 << 20, MaxBlockBytes: 8 << 20, MaxFrameBytes: 8 << 20, MaxDirectoryBytes: 4 << 20, MaxEncodedBytes: 128 << 20}
	type item struct {
		raw     []byte
		sha     [32]byte
		queries []ParquetVectorQuery
		want    [][]struct {
			row   int64
			value *big.Int
		}
		exp  int
		wire int64
	}
	items := map[string]item{}
	for _, m := range manifest {
		raw, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-vector-raw3337", m.File))
		must(e)
		sha := sha256.Sum256(raw)
		if fmt.Sprintf("%x", sha) != m.SHA || len(raw) != int(m.Bytes) {
			t.Fatal("actual source pin", m.Name)
		}
		kind, high, block := "uint8", 4, int64(16)
		var it item
		it.raw, it.sha = raw, sha
		if m.Name == "fashion-u8" {
			for i := 0; i < 8; i++ {
				q := held[i*784 : (i+1)*784]
				it.queries = append(it.queries, ParquetVectorQuery{Elements: q})
				type score struct {
					row int64
					d   uint64
				}
				scores := make([]score, int(m.Rows))
				for j := range scores {
					var v uint64
					for k, x := range q {
						d := int64(x) - int64(raw[j*784+k])
						v += uint64(d * d)
					}
					scores[j] = score{int64(j), v}
				}
				slices.SortFunc(scores, func(a, b score) int {
					if a.d < b.d {
						return -1
					}
					if a.d > b.d {
						return 1
					}
					return int(a.row - b.row)
				})
				hits := make([]struct {
					row   int64
					value *big.Int
				}, 10)
				for j, z := range scores[:10] {
					hits[j] = struct {
						row   int64
						value *big.Int
					}{z.row, new(big.Int).SetUint64(z.d)}
				}
				it.want = append(it.want, hits)
			}
		} else {
			var mode string
			if m.Name == "HAR-f32" {
				kind, mode, high = "float32", "f32", 12
			} else {
				kind, mode, high = "float64", "f64", 16
			}
			block = 64
			for _, x := range har.Receipts {
				if x.Mode != mode {
					continue
				}
				it.exp = x.Exp
				for _, q := range x.Queries {
					b, e := hex.DecodeString(q.Query)
					must(e)
					it.queries = append(it.queries, ParquetVectorQuery{Elements: b})
					hits := make([]struct {
						row   int64
						value *big.Int
					}, len(q.Top))
					for j, h := range q.Top {
						v, ok := new(big.Int).SetString(h.Mantissa, 10)
						if !ok {
							t.Fatal("oracle score")
						}
						hits[j] = struct {
							row   int64
							value *big.Int
						}{h.Row, v}
					}
					it.want = append(it.want, hits)
				}
			}
		}
		if len(it.queries) == 0 {
			t.Fatal("missing source query", m.Name)
		}
		stage, e := os.CreateTemp(t.TempDir(), "vector")
		must(e)
		receipt, e := BuildVectorPlaneArchive(ctx, stage, bytes.NewReader(raw), VectorPlaneSpec{Rows: m.Rows, Dimension: m.Dimension, BlockRows: block, ElementType: kind, HighBits: high}, l)
		must(e)
		must(stage.Close())
		wire, e := os.ReadFile(stage.Name())
		must(e)
		it.wire = int64(len(wire))
		if it.wire != receipt.EncodedBytes {
			t.Fatal("archive size")
		}
		o, e := tree.OpenFile("/"+m.Name, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := o.WriteAt(wire, 0)
		must(e)
		if n != len(wire) {
			t.Fatal("native archive write")
		}
		must(o.Close())
		items[m.Name] = it
	}
	root, e = tree.Commit()
	must(e)
	must(tree.Close())
	for _, m := range manifest {
		it := items[m.Name]
		src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit[:]), Path: "/" + m.Name}
		a, e := s.OpenVerifiedVectorPlaneSource(ctx, src, it.sha, l, it.wire)
		must(e)
		if a.verifyBytes != it.wire {
			t.Fatal("initial verification cost", a.verifyBytes, it.wire)
		}
		opt := VectorPlaneSearchLimits{MaxQueries: 32, MaxK: 20, MaxQueryBytes: 1 << 20, MaxReadBytes: it.wire * 2, MaxHighCacheBytes: 16 << 20, MaxPlanStates: 100000}
		start := time.Now()
		one, e := a.Search(ctx, it.queries[:1], 10, opt)
		must(e)
		oneWall := time.Since(start)
		start = time.Now()
		bat, e := a.Search(ctx, it.queries, 10, opt)
		must(e)
		batchWall := time.Since(start)
		for _, r := range []VectorPlaneSearchReceipt{one, bat} {
			if r.Source.Generation != root.Gen || r.RawSHA256 != m.SHA || r.VerificationReadBytes != it.wire {
				t.Fatal("native verified source receipt")
			}
			for i, h := range r.Results {
				if len(h) != 10 {
					t.Fatal("top count")
				}
				for j, v := range h {
					w := it.want[i][j]
					if v.Row != w.row || v.Distance.DecimalExponent != 0 {
						t.Fatal("independent ranked position", m.Name, i, j, v, w.row)
					}
					x, ok := new(big.Int).SetString(v.Distance.Mantissa, 10)
					if !ok {
						t.Fatal("mantissa")
					}
					y := new(big.Int).Set(w.value)
					ex := min(it.exp, v.Distance.BinaryExponent)
					x.Lsh(x, uint(v.Distance.BinaryExponent-ex))
					y.Lsh(y, uint(it.exp-ex))
					if x.Cmp(y) != 0 {
						t.Fatal("independent exact score", m.Name, i, j, v.Distance, w.value)
					}
				}
			}
		}
		noPlan := opt
		noPlan.MaxPlanStates = 0
		full, e := a.Search(ctx, it.queries[:1], 10, noPlan)
		must(e)
		if !reflect.DeepEqual(full.Results, one.Results) || full.BlocksSkipped != 0 {
			t.Fatal("exact full fallback")
		}
		noCache := opt
		noCache.MaxHighCacheBytes = 0
		slow, e := a.Search(ctx, it.queries[:1], 10, noCache)
		must(e)
		if !reflect.DeepEqual(slow.Results, one.Results) || slow.HighCacheBytes != 0 {
			t.Fatal("bounded cache fallback")
		}
		// Record rather than require a compression advantage on every corpus.
		if one.BlocksRead+one.BlocksSkipped != full.BlocksRead || one.BoundEvaluations == 0 {
			t.Fatal("actual bound plan coverage")
		}
		t.Logf("actual %s verified=%d full/one/batch=%d/%d/%d no-cache=%d selected blocks=%d/%d batch=%d/%d bound=%d exact=%d onewall=%v batchwall=%v", m.Name, it.wire, full.ReadBytes, one.ReadBytes, bat.ReadBytes, slow.ReadBytes, one.BlocksRead, full.BlocksRead, bat.BlocksRead, full.BlocksRead, one.BoundEvaluations, one.ExactEvaluations, oneWall, batchWall)
		low := opt
		low.MaxReadBytes = 1
		if _, e = a.Search(ctx, it.queries[:1], 10, low); e == nil {
			t.Fatal("read budget ignored")
		}
		// Different generation cannot change the already retained source view.
		if m.Name == "fashion-u8" {
			tw, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			f, e := tw.OpenFile("/"+m.Name, os.O_WRONLY, 0600)
			must(e)
			_, e = f.WriteAt([]byte{0, 1, 2}, 0)
			must(e)
			must(f.Close())
			_, e = tw.Commit()
			must(e)
			must(tw.Close())
			again, e := a.Search(ctx, it.queries[:1], 10, opt)
			must(e)
			if !reflect.DeepEqual(again.Results, one.Results) {
				t.Fatal("old root reader changed")
			}
		}
		a.Close()
		a.Close()
		if _, e = a.Search(ctx, it.queries[:1], 10, opt); e == nil {
			t.Fatal("closed source accepted")
		}
		bad := it.sha
		bad[0] ^= 1
		if z, e := s.OpenVerifiedVectorPlaneSource(ctx, src, bad, l, it.wire); e == nil {
			z.Close()
			t.Fatal("untrusted raw digest accepted")
		}
		unpinned := src
		unpinned.Generation = 0
		if z, e := s.OpenVerifiedVectorPlaneSource(ctx, unpinned, it.sha, l, it.wire); e == nil {
			z.Close()
			t.Fatal("unretained source accepted")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

func TestBacklogPagedVerifiedVectorQuery3355(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	raw, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-vector-raw3337/fashion-u8.raw")
	must(e)
	var source []struct{ Name, SHA string }
	b, e := os.ReadFile("/tmp/zs-resume/studies/3339/out/source.json")
	must(e)
	must(json.Unmarshal(b, &source))
	sha := sha256.Sum256(raw)
	if len(raw) != 4096*784 || source[0].Name != "fashion-u8" || fmt.Sprintf("%x", sha) != source[0].SHA {
		t.Fatal("actual source pin")
	}
	f, e := os.Open("/workspace/scratch/59970b1bf780/zs-fashion3319/t10k-images-idx3-ubyte.gz")
	must(e)
	gz, e := gzip.NewReader(f)
	must(e)
	_, e = io.CopyN(io.Discard, gz, 16+4096*784)
	must(e)
	q := make([]byte, 784)
	_, e = io.ReadFull(gz, q)
	must(e)
	must(gz.Close())
	must(f.Close())
	type answer struct {
		row int64
		d   uint64
	}
	oracle := make([]answer, 4096)
	for i := range oracle {
		var d uint64
		for j, x := range q {
			v := int64(x) - int64(raw[i*784+j])
			d += uint64(v * v)
		}
		oracle[i] = answer{int64(i), d}
	}
	slices.SortFunc(oracle, func(a, b answer) int {
		if a.d < b.d {
			return -1
		}
		if a.d > b.d {
			return 1
		}
		return int(a.row - b.row)
	})
	l := VectorPlaneLimits{MaxRows: 8192, MaxElements: 1 << 24, MaxRawBytes: 64 << 20, MaxBlockBytes: 1 << 20, MaxFrameBytes: 1 << 20, MaxDirectoryBytes: 4 << 20, MaxEncodedBytes: 64 << 20}
	spec := VectorPlaneSpec{Rows: 4096, Dimension: 784, BlockRows: 1, ElementType: "uint8", HighBits: 4}
	stage, e := os.CreateTemp(t.TempDir(), "paged")
	must(e)
	receipt, e := BuildVectorPlaneArchive(ctx, stage, bytes.NewReader(raw), spec, l)
	must(e)
	must(stage.Close())
	wire, e := os.ReadFile(stage.Name())
	must(e)
	if int64(len(wire)) != receipt.EncodedBytes || !bytes.Equal(wire[:8], vectorPlaneMagicPaged[:]) {
		t.Fatal("actual paged representation")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	tw, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	o, e := tw.OpenFile("/paged", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	n, e := o.WriteAt(wire, 0)
	must(e)
	if n != len(wire) {
		t.Fatal("native root write")
	}
	must(o.Close())
	root, e = tw.Commit()
	must(e)
	must(tw.Close())
	src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit[:]), Path: "/paged"}
	v, e := s.OpenVerifiedVectorPlaneSource(ctx, src, sha, l, int64(len(wire)))
	must(e)
	defer v.Close()
	if v.verifyBytes != int64(len(wire)) || v.a.blockCount() != 4096 || len(v.a.blocks) != 0 || len(v.a.pages) != 32 {
		t.Fatal("actual verified paged geometry", v.verifyBytes, len(wire))
	}
	qs := []ParquetVectorQuery{{Elements: q}}
	opt := VectorPlaneSearchLimits{MaxQueries: 2, MaxK: 20, MaxQueryBytes: 1 << 20, MaxReadBytes: int64(len(wire)) * 2, MaxPlanStates: 10000, MaxHighCacheBytes: 16 << 20}
	planned, e := v.Search(ctx, qs, 10, opt)
	must(e)
	noPlan := opt
	noPlan.MaxPlanStates = 0
	full, e := v.Search(ctx, qs, 10, noPlan)
	must(e)
	noCache := opt
	noCache.MaxHighCacheBytes = 0
	uncached, e := v.Search(ctx, qs, 10, noCache)
	must(e)
	if !reflect.DeepEqual(planned.Results, full.Results) || !reflect.DeepEqual(planned.Results, uncached.Results) || len(planned.Results[0]) != 10 || full.BlocksRead != 4096 || planned.BlocksRead+planned.BlocksSkipped != 4096 || full.ReadBytes > int64(len(wire)) || planned.ReadBytes >= full.ReadBytes {
		t.Fatal("actual paged query range/selection", planned.ReadBytes, full.ReadBytes, planned.BlocksRead)
	}
	for i, h := range planned.Results[0] {
		x, ok := new(big.Int).SetString(h.Distance.Mantissa, 10)
		if !ok || h.Row != oracle[i].row {
			t.Fatal("actual independent rank")
		}
		if h.Distance.BinaryExponent < 0 {
			t.Fatal("integer exponent")
		}
		x.Lsh(x, uint(h.Distance.BinaryExponent))
		if x.Cmp(new(big.Int).SetUint64(oracle[i].d)) != 0 {
			t.Fatal("actual exact score")
		}
	}
	t.Logf("actual paged source verification=%d full/planned/no-high-cache=%d/%d/%d residual blocks=%d/4096, no-plan exact fallback and no metadata reread per group", v.verifyBytes, full.ReadBytes, planned.ReadBytes, uncached.ReadBytes, planned.BlocksRead)
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
