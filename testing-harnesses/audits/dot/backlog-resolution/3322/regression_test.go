package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

type fvTopHit3322 struct {
	Row      int     `json:"row"`
	Distance float64 `json:"distance"`
}
type fvQueryReader3322 struct {
	r    io.ReaderAt
	read int64
}

func (r *fvQueryReader3322) ReadAt(b []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(b, o)
	r.read += int64(n)
	return n, e
}
func fvQueryValue3322(mode string, b []byte) float64 {
	switch mode {
	case "u8":
		return float64(binary.LittleEndian.Uint32(b))
	case "f32":
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(b)))
	case "f16":
		return arrayFloat16Value(binary.LittleEndian.Uint16(b))
	}
	panic("unknown actual fixture mode")
}
func fvTopScan3322(mode string, source io.ReaderAt, size int64, queries [][]float64, early bool) ([][]fvTopHit3322, int64, int64, error) {
	r := &fvQueryReader3322{r: source}
	f, e := repPQOpen(r, size, repPQLimits{})
	if e != nil {
		return nil, r.read, 0, e
	}
	if len(f.Columns) != 1 || f.NumRows != 512 || f.Columns[0].MaxRep != 1 || f.Columns[0].MaxDef != 2 {
		return nil, r.read, 0, fmt.Errorf("actual vector geometry")
	}
	k := 10
	hits := make([][]fvTopHit3322, len(queries))
	var evaluations int64
	base := 0
	for _, rg := range f.RowGroups {
		row := base - 1
		active := false
		count := 0
		acc := make([]float64, len(queries))
		abandon := make([]bool, len(queries))
		finish := func() error {
			if !active {
				return nil
			}
			if count != 784 {
				return fmt.Errorf("actual vector dimension")
			}
			for j := range hits {
				if abandon[j] {
					continue
				}
				q := fvTopHit3322{row, acc[j]}
				hits[j] = append(hits[j], q)
				slices.SortFunc(hits[j], func(a, b fvTopHit3322) int {
					if a.Distance < b.Distance {
						return -1
					}
					if a.Distance > b.Distance {
						return 1
					}
					return a.Row - b.Row
				})
				if len(hits[j]) > k {
					hits[j] = hits[j][:k]
				}
			}
			active = false
			return nil
		}
		e = pqSemanticColumn(r, f, &rg.Chunks[0], rg.NumRows, repPQLimits{}, func(rep, def int, b []byte) error {
			if rep == 0 {
				if e := finish(); e != nil {
					return e
				}
				row++
				active = def == 2
				count = 0
				clear(acc)
				clear(abandon)
				if def == 0 {
					return nil
				}
			}
			if !active || def != 2 || count >= 784 {
				return fmt.Errorf("actual vector shape")
			}
			v := fvQueryValue3322(mode, b)
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("actual nonfinite")
			}
			for j, q := range queries {
				if abandon[j] {
					continue
				}
				d := v - q[count]
				acc[j] += d * d
				evaluations++
				if early && len(hits[j]) == k && acc[j] > hits[j][k-1].Distance {
					abandon[j] = true
				}
			}
			count++
			return nil
		})
		if e != nil {
			return nil, r.read, evaluations, e
		}
		if e = finish(); e != nil {
			return nil, r.read, evaluations, e
		}
		base += int(rg.NumRows)
	}
	return hits, r.read, evaluations, nil
}
func TestBacklogParquetFiniteVectorBatchSearch3322(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var corpus struct {
		Receipts []struct {
			Mode, File, SHA string
			Bytes           int64
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3319/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &corpus))
	var expected []struct {
		Mode      string
		Dim, Rows int
		Queries   []struct {
			Query string
			Top   []fvTopHit3322
		}
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3322/out/oracle.json")
	must(e)
	must(json.Unmarshal(raw, &expected))
	if len(expected) != 3 {
		t.Fatal("oracle")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	files := map[string]struct {
		name string
		size int64
	}{}
	for _, x := range corpus.Receipts {
		if x.Mode != "u8" && x.Mode != "f32" && x.Mode != "f16" {
			continue
		}
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-fv-fashion3319", x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("actual corpus pin")
		}
		f, e := w.OpenFile("/"+x.File, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("write")
		}
		must(f.Close())
		files[x.Mode] = struct {
			name string
			size int64
		}{x.File, int64(len(b))}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer rd.Close()
	for _, x := range expected {
		file := files[x.Mode]
		r, e := rd.Open("/" + file.name)
		must(e)
		width := 4
		if x.Mode == "f16" {
			width = 2
		}
		var queries [][]float64
		var want [][]fvTopHit3322
		for _, q := range x.Queries {
			b, e := hex.DecodeString(q.Query)
			must(e)
			if len(b) != 784*width {
				t.Fatal("actual independent query length")
			}
			v := make([]float64, 784)
			for i := range v {
				v[i] = fvQueryValue3322(x.Mode, b[i*width:(i+1)*width])
			}
			queries = append(queries, v)
			want = append(want, q.Top)
		}
		var sep [][]fvTopHit3322
		var sepBytes, sepEval int64
		a := time.Now()
		for _, q := range queries {
			h, b, n, e := fvTopScan3322(x.Mode, r, file.size, [][]float64{q}, false)
			must(e)
			sep = append(sep, h[0])
			sepBytes += b
			sepEval += n
		}
		sepWall := time.Since(a)
		a = time.Now()
		bat, batchBytes, batchEval, e := fvTopScan3322(x.Mode, r, file.size, queries, false)
		must(e)
		batchWall := time.Since(a)
		a = time.Now()
		early, earlyBytes, earlyEval, e := fvTopScan3322(x.Mode, r, file.size, queries, true)
		must(e)
		earlyWall := time.Since(a)
		if !reflect.DeepEqual(sep, bat) || !reflect.DeepEqual(bat, early) || batchBytes*int64(len(queries)) != sepBytes || earlyBytes != batchBytes || batchEval != sepEval || earlyEval >= batchEval {
			t.Fatal("actual exact stream comparison", x.Mode, sepBytes, batchBytes, earlyBytes, sepEval, batchEval, earlyEval)
		}
		for i, h := range bat {
			for j, v := range h {
				q := want[i][j]
				if v.Row != q.Row || math.Abs(v.Distance-q.Distance) > 1e-12*math.Max(1, math.Abs(q.Distance)) {
					t.Fatal("independent oracle rank/distance", x.Mode, i, j, v, q)
				}
			}
		}
		t.Logf("actual %s 8 heldout queries: separate/batch/early logical=%d/%d/%d component eval=%d/%d/%d wall=%v/%v/%v all80 ranks exact", x.Mode, sepBytes, batchBytes, earlyBytes, sepEval, batchEval, earlyEval, sepWall, batchWall, earlyWall)
	}
	must(rd.Check())
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
