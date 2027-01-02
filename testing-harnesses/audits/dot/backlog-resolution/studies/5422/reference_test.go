package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type key5422 struct {
	present bool
	s       string
}
type agg5422 struct{ rows, n, sum int64 }
type grouping5422 struct {
	m                            map[key5422]*agg5422
	dict                         *RelDict
	codes                        []*agg5422
	lookups, hashBytes, dictRows int64
	elapsed                      time.Duration
}

func (g *grouping5422) get(k key5422) *agg5422 {
	g.lookups++
	g.hashBytes += int64(len(k.s))
	a := g.m[k]
	if a == nil {
		a = &agg5422{}
		g.m[k] = a
	}
	return a
}
func (g *grouping5422) batch(b *RelBatch, idx, val int, fast bool) {
	c, v := &b.Cols[idx], &b.Cols[val]
	if fast && g.dict != c.Dict {
		g.dict = c.Dict
		g.codes = g.codes[:0]
		if g.dict != nil {
			g.codes = slices.Grow(g.codes, len(g.dict.B))[:len(g.dict.B)]
			clear(g.codes)
		}
	}
	add := func(r int32) {
		var a *agg5422
		if !c.At(r) {
			a = g.get(key5422{})
		} else if fast && c.Dict != nil {
			k := c.Codes[r]
			g.dictRows++
			a = g.codes[k]
			if a == nil {
				a = g.get(key5422{true, string(c.Dict.B[k])})
				g.codes[k] = a
			}
		} else {
			a = g.get(key5422{true, string(c.Bytes(r))})
		}
		a.rows++
		if v.At(r) {
			a.n++
			a.sum += v.I[r]
		}
	}
	if b.Sel == nil {
		for i := 0; i < b.N; i++ {
			add(int32(i))
		}
	} else {
		for _, r := range b.Sel {
			add(r)
		}
	}
}
func (g *grouping5422) digest() (string, int64) {
	keys := make([]key5422, 0, len(g.m))
	for k := range g.m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b key5422) int {
		if a.present != b.present {
			if a.present {
				return 1
			}
			return -1
		}
		if a.s < b.s {
			return -1
		}
		if a.s > b.s {
			return 1
		}
		return 0
	})
	h := sha256.New()
	var rows int64
	for _, k := range keys {
		a := g.m[k]
		if k.present {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
		h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(k.s))))
		h.Write([]byte(k.s))
		for _, v := range []int64{a.rows, a.n, a.sum} {
			h.Write(binary.LittleEndian.AppendUint64(nil, uint64(v)))
		}
		rows += a.rows
	}
	return hex.EncodeToString(h.Sum(nil)), rows
}
func TestActualDictionaryGroup5422(t *testing.T) {
	root := os.Getenv("ZS_ROOT5422")
	raw, e := os.ReadFile(filepath.Join(root, "studies/5422/out/manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var profiles []struct {
		Name   string
		Bytes  int
		SHA256 string
		Tests  []struct {
			Field     string
			Threshold *int64
			Groups    int
			Rows      int64
			SHA256    string
		}
	}
	if e = json.Unmarshal(raw, &profiles); e != nil {
		t.Fatal(e)
	}
	for _, p := range profiles {
		b, e := os.ReadFile("/tmp/zs-dict5422/" + p.Name)
		if e != nil || len(b) != p.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != p.SHA256 {
			t.Fatal("producer", p.Name, e)
		}
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.SyncDir("/tmp/zs-dict5422", "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	r, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	ctx := context.Background()
	for _, p := range profiles {
		for _, q := range p.Tests {
			for _, batch := range []int{128, 1024} {
				rel, e := s.RelationOpen(RelFrom{Kind: "tree", ID: r.Tree, Generation: r.Gen, Path: p.Name})
				if e != nil {
					t.Fatal(e)
				}
				opt := RelScanOptions{Columns: []string{q.Field, "v"}, Batch: batch, Workers: 1, Facts: "none"}
				if q.Threshold != nil {
					x := RelOf("ge", RelName("v"), RelLit(fmt.Sprint(*q.Threshold)))
					opt.Where = &x
				}
				scan, e := rel.Scan(opt)
				if e != nil {
					t.Fatal(e)
				}
				fi, vi := -1, -1
				for i, f := range scan.Fields() {
					if f.Name == q.Field {
						fi = i
					}
					if f.Name == "v" {
						vi = i
					}
				}
				if fi < 0 || vi < 0 {
					t.Fatal("scan columns")
				}
				a, b := grouping5422{m: map[key5422]*agg5422{}}, grouping5422{m: map[key5422]*agg5422{}}
				n := 0
				for {
					v, e := scan.Next(ctx)
					if e != nil {
						t.Fatal(e)
					}
					if v == nil {
						break
					}
					af := func() { st := time.Now(); a.batch(v, fi, vi, false); a.elapsed += time.Since(st) }
					bf := func() { st := time.Now(); b.batch(v, fi, vi, true); b.elapsed += time.Since(st) }
					if n%2 == 0 {
						af()
						bf()
					} else {
						bf()
						af()
					}
					n++
				}
				scan.Close()
				rel.Close()
				da, na := a.digest()
				db, nb := b.digest()
				if da != q.SHA256 || db != q.SHA256 || na != q.Rows || nb != q.Rows || len(a.m) != q.Groups || len(b.m) != q.Groups {
					t.Fatal("actual group exact", p.Name, q.Field, batch, q.Threshold, da, db, q.SHA256, na, nb, q.Rows)
				}
				t.Logf("file%s field%s filtered%t batch%d batches%d rows%d groups%d dictRows%d lookup%d/%d hashBytes%d/%d groupNs%d/%d", p.Name, q.Field, q.Threshold != nil, batch, n, na, len(a.m), b.dictRows, a.lookups, b.lookups, a.hashBytes, b.hashBytes, a.elapsed.Nanoseconds(), b.elapsed.Nanoseconds())
			}
		}
	}
}
