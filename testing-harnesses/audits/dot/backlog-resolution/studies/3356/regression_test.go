package main

import (
	"bufio"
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
)

func TestBacklogVerifiedSparseQuery3356(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	type fixture struct {
		Corpus              string
		ArchiveSHA          string `json:"archive_sha"`
		SourceSHA           string `json:"source_sha"`
		Rows, Dims, Nonzero uint64
		NormRows            uint64 `json:"norm_rows"`
		Heldout             []int
	}
	var mm []fixture
	b, e := os.ReadFile("/tmp/zs-resume/studies/3350/out/source.json")
	must(e)
	must(json.Unmarshal(b, &mm))
	var oracle []struct {
		Corpus      string
		QueryOracle [][][]uint64 `json:"query_oracle"`
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3346/out/oracle.json")
	must(e)
	must(json.Unmarshal(b, &oracle))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	tw, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	l := SparseCountLimits{MaxRows: 1 << 60, MaxDimensions: 1 << 50, MaxNonzero: 4 << 20, MaxGroups: 50000, MaxNormRows: 10000, MaxRawFrameBytes: 16 << 20, MaxFrameBytes: 16 << 20, MaxDirectoryBytes: 8 << 20, MaxEncodedBytes: 128 << 20}
	type item struct {
		name     string
		pin      [32]byte
		wire     int64
		qs       []SparseCountQuery
		want     [][][]uint64
		rare     SparseCountQuery
		rareWant []SparseCountHit
		rows     uint64
	}
	var items []item
	for _, m := range mm {
		f, e := os.Open(filepath.Join("/workspace/scratch/59970b1bf780/zs-sparse3345", m.Corpus+".gz"))
		must(e)
		h := sha256.New()
		_, e = io.Copy(h, f)
		must(e)
		if fmt.Sprintf("%x", h.Sum(nil)) != m.ArchiveSHA {
			t.Fatal("actual source pin")
		}
		_, e = f.Seek(0, 0)
		must(e)
		gz, e := gzip.NewReader(f)
		must(e)
		r := bufio.NewReader(gz)
		var D, W, N uint64
		_, e = fmt.Fscan(r, &D, &W, &N)
		must(e)
		held := map[int]int{}
		for i, d := range m.Heldout {
			held[d] = i
		}
		mapping := make([]int64, D)
		var nrows int64
		for i := range mapping {
			mapping[i] = -1
			if _, ok := held[i]; !ok {
				mapping[i] = nrows
				nrows++
			}
		}
		if uint64(nrows) != m.Rows || W != m.Dims {
			t.Fatal("actual shape")
		}
		cols := map[uint64][]SparseCountValue{}
		source := make([][]SparseCountTerm, m.Rows)
		qs := make([]SparseCountQuery, len(m.Heldout))
		for i := uint64(0); i < N; i++ {
			var d, w, c uint64
			_, e = fmt.Fscan(r, &d, &w, &c)
			must(e)
			id := mapping[d-1]
			if id < 0 {
				at := held[int(d-1)]
				qs[at].Terms = append(qs[at].Terms, SparseCountTerm{w - 1, c})
				continue
			}
			cols[w-1] = append(cols[w-1], SparseCountValue{uint64(id), c})
			source[id] = append(source[id], SparseCountTerm{w - 1, c})
		}
		must(gz.Close())
		must(f.Close())
		ids := make([]uint64, 0, len(cols))
		for id := range cols {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		var pin [32]byte
		b, e := hex.DecodeString(m.SourceSHA)
		must(e)
		copy(pin[:], b)
		var want [][][]uint64
		for _, o := range oracle {
			if o.Corpus == m.Corpus {
				want = o.QueryOracle
			}
		}
		if len(want) != 32 {
			t.Fatal("actual oracle")
		}
		var rare uint64
		found := false
		for _, c := range ids {
			if len(cols[c]) <= 10 {
				rare = c
				found = true
				break
			}
		}
		if !found {
			t.Fatal("actual rare source column")
		}
		rq := SparseCountQuery{Terms: []SparseCountTerm{{rare, 1}}}
		type hit struct {
			row uint64
			d   uint64
		}
		rank := make([]hit, len(source))
		for i, row := range source {
			var d uint64
			seen := false
			for _, v := range row {
				if v.Column == rare {
					x := v.Value - 1
					d += x * x
					seen = true
				} else {
					d += v.Value * v.Value
				}
			}
			if !seen {
				d++
			}
			rank[i] = hit{uint64(i), d}
		}
		slices.SortFunc(rank, func(a, b hit) int {
			if a.d < b.d {
				return -1
			}
			if a.d > b.d {
				return 1
			}
			return int(a.row - b.row)
		})
		rareWant := make([]SparseCountHit, 10)
		for i, x := range rank[:10] {
			rareWant[i] = SparseCountHit{x.row, fmt.Sprint(x.d)}
		}
		for _, span := range []uint64{8, 128} {
			at := 0
			next := func() (SparseCountColumn, error) {
				if at == len(ids) {
					return SparseCountColumn{}, io.EOF
				}
				id := ids[at]
				at++
				return SparseCountColumn{id, cols[id]}, nil
			}
			stage, e := os.CreateTemp(t.TempDir(), "count")
			must(e)
			rec, e := BuildSparseCountArchive(ctx, stage, SparseCountSpec{Rows: m.Rows, Dimensions: m.Dims, GroupSpan: span}, l, next)
			must(e)
			must(stage.Close())
			wire, e := os.ReadFile(stage.Name())
			must(e)
			if rec.SourceSHA256 != m.SourceSHA || rec.EncodedBytes != int64(len(wire)) {
				t.Fatal("actual archive source")
			}
			name := fmt.Sprintf("%s-%d", m.Corpus, span)
			o, e := tw.OpenFile("/"+name, os.O_CREATE|os.O_WRONLY, 0600)
			must(e)
			n, e := o.WriteAt(wire, 0)
			must(e)
			if n != len(wire) {
				t.Fatal("native write")
			}
			must(o.Close())
			items = append(items, item{name, pin, int64(len(wire)), qs, want, rq, rareWant, m.Rows})
		}
	}
	// Huge sparse logical shape, exact 129-bit norm and zero-row ties.
	hugeRows, hugeDims := uint64(1)<<50, uint64(1)<<40
	maxv := ^uint64(0)
	cols := []SparseCountColumn{{1, []SparseCountValue{{10, maxv}, {hugeRows - 1, maxv - 1}}}, {hugeDims - 1, []SparseCountValue{{10, maxv}, {hugeRows - 1, maxv}}}}
	at := 0
	stage, e := os.CreateTemp(t.TempDir(), "huge")
	must(e)
	rec, e := BuildSparseCountArchive(ctx, stage, SparseCountSpec{Rows: hugeRows, Dimensions: hugeDims, GroupSpan: 128}, l, func() (SparseCountColumn, error) {
		if at == len(cols) {
			return SparseCountColumn{}, io.EOF
		}
		v := cols[at]
		at++
		return v, nil
	})
	must(e)
	must(stage.Close())
	wire, e := os.ReadFile(stage.Name())
	must(e)
	o, e := tw.OpenFile("/huge", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	_, e = o.WriteAt(wire, 0)
	must(e)
	must(o.Close())
	var hugePin [32]byte
	b, e = hex.DecodeString(rec.SourceSHA256)
	must(e)
	copy(hugePin[:], b)
	hugeWire := int64(len(wire))
	root, e = tw.Commit()
	must(e)
	must(tw.Close())
	for _, it := range items {
		src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit[:]), Path: "/" + it.name}
		v, e := s.OpenVerifiedSparseCountSource(ctx, src, it.pin, l, it.wire, 10000)
		must(e)
		if v.verifyBytes != it.wire {
			t.Fatal("initial verification bytes", v.verifyBytes, it.wire)
		}
		opt := SparseCountSearchLimits{MaxQueries: 32, MaxK: 20, MaxQueryTerms: 1 << 20, MaxTouchedStates: 1 << 20, MaxReadBytes: it.wire * 2}
		one, e := v.Search(ctx, it.qs[:1], 10, opt)
		must(e)
		eight, e := v.Search(ctx, it.qs[:8], 10, opt)
		must(e)
		full, e := v.Search(ctx, it.qs, 10, opt)
		must(e)
		for _, r := range []SparseCountSearchReceipt{one, eight, full} {
			if r.VerificationReadBytes != it.wire || r.Source.Generation != root.Gen || r.RawSHA256 != fmt.Sprintf("%x", it.pin[:]) {
				t.Fatal("actual retained source receipt")
			}
			for i, h := range r.Results {
				if len(h) != 10 {
					t.Fatal("rank count")
				}
				for j, z := range h {
					w := it.want[i][j]
					if z.Row != w[1] || z.SquaredDistance != fmt.Sprint(w[0]) {
						t.Fatal("actual independent score", it.name, i, j, z, w)
					}
				}
			}
		}
		var sep int64
		for i, q := range it.qs[:8] {
			r, e := v.Search(ctx, []SparseCountQuery{q}, 10, opt)
			must(e)
			if !reflect.DeepEqual(r.Results[0], eight.Results[i]) {
				t.Fatal("batch exact score mismatch")
			}
			sep += r.ReadBytes
		}
		if eight.ReadBytes > sep {
			t.Fatal("batch read sharing")
		}
		rare, e := v.Search(ctx, []SparseCountQuery{it.rare}, 10, opt)
		must(e)
		if !reflect.DeepEqual(rare.Results[0], it.rareWant) {
			t.Fatal("rare exact score", it.name, rare.Results[0], it.rareWant)
		}
		noRank, e := s.OpenVerifiedSparseCountSource(ctx, src, it.pin, l, it.wire, 0)
		must(e)
		again, e := noRank.Search(ctx, []SparseCountQuery{it.rare}, 10, opt)
		must(e)
		noRank.Close()
		if !reflect.DeepEqual(again.Results, rare.Results) || again.FullNormScans != 1 || rare.NormExamined >= again.NormExamined {
			t.Fatal("adaptive norm rank", rare.NormExamined, again.NormExamined)
		}
		t.Logf("actual %s verified=%d single/eight/32=%d/%d/%d separate8=%d touched=%d full-scans=%d rare norm=%d/%d", it.name, it.wire, one.ReadBytes, eight.ReadBytes, full.ReadBytes, sep, full.TouchedStates, full.FullNormScans, rare.NormExamined, again.NormExamined)
		low := opt
		low.MaxTouchedStates = 1
		if _, e = v.Search(ctx, it.qs[:1], 10, low); e == nil {
			t.Fatal("touched budget")
		}
		bad := it.pin
		bad[0] ^= 1
		if x, e := s.OpenVerifiedSparseCountSource(ctx, src, bad, l, it.wire, 0); e == nil {
			x.Close()
			t.Fatal("wrong source accepted")
		}
		v.Close()
		v.Close()
		if _, e = v.Search(ctx, it.qs[:1], 10, opt); e == nil {
			t.Fatal("closed query")
		}
	}
	src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit[:]), Path: "/huge"}
	v, e := s.OpenVerifiedSparseCountSource(ctx, src, hugePin, l, hugeWire, 2)
	must(e)
	defer v.Close()
	opt := SparseCountSearchLimits{MaxQueries: 2, MaxK: 10, MaxQueryTerms: 8, MaxTouchedStates: 2, MaxReadBytes: hugeWire}
	q := SparseCountQuery{Terms: []SparseCountTerm{{1, maxv}, {hugeDims - 1, maxv}}}
	r, e := v.Search(ctx, []SparseCountQuery{q}, 5, opt)
	must(e)
	max := new(big.Int).SetUint64(maxv)
	max.Mul(max, max)
	max.Lsh(max, 1)
	want := []SparseCountHit{{10, "0"}, {hugeRows - 1, "1"}, {0, max.String()}, {1, max.String()}, {2, max.String()}}
	if !reflect.DeepEqual(r.Results[0], want) || r.ZeroRowCandidates != 5 {
		t.Fatal("huge exact sparse distance", r.Results, want)
	}
	e0, e := v.Search(ctx, []SparseCountQuery{{}}, 4, opt)
	must(e)
	if e0.ReadBytes != 0 {
		t.Fatal("zero query should need no postings")
	}
	for i, h := range e0.Results[0] {
		if h.Row != uint64(i) || h.SquaredDistance != "0" {
			t.Fatal("zero query tie")
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
