package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

type n5Span5264 struct{ lo, hi int64 }
type n5Run5264 struct {
	n5Span5264
	y, z, x int64
}
type n5Charge5264 struct{ Bytes, Calls, Unique, Repeated int64 }

func n5Merge5264(spans []n5Span5264, gap int64) []n5Span5264 {
	in := slices.Clone(spans)
	slices.SortFunc(in, func(a, b n5Span5264) int {
		if a.lo < b.lo {
			return -1
		}
		if a.lo > b.lo {
			return 1
		}
		return 0
	})
	var out []n5Span5264
	for _, s := range in {
		if len(out) > 0 && s.lo-out[len(out)-1].hi <= gap {
			out[len(out)-1].hi = max(out[len(out)-1].hi, s.hi)
		} else {
			out = append(out, s)
		}
	}
	return out
}
func n5Deps5264(ext []ftExt, spans []n5Span5264) n5Charge5264 {
	var c n5Charge5264
	unique := map[[32]byte]int64{}
	for _, r := range spans {
		c.Bytes += r.hi - r.lo
		c.Calls++
		seen := map[[32]byte]int64{}
		for _, e := range ext {
			if e.start() < r.hi && e.end > r.lo {
				e.chunks(func(sum [32]byte, n int64) { seen[sum] = n; unique[sum] = n })
			}
		}
		for _, n := range seen {
			c.Repeated += n
		}
	}
	for _, n := range unique {
		c.Unique += n
	}
	return c
}
func n5Add5264(a, b n5Charge5264) n5Charge5264 {
	return n5Charge5264{a.Bytes + b.Bytes, a.Calls + b.Calls, a.Unique + b.Unique, a.Repeated + b.Repeated}
}
func n5Alt5264(t *testing.T, v *n5View, lo, hi []int64, mode string) ([]byte, n5Charge5264) {
	t.Helper()
	out := make([]byte, (hi[0]-lo[0])*(hi[1]-lo[1])*(hi[2]-lo[2]))
	var charge n5Charge5264
	for gx := lo[0] / v.info.Chunks[0]; gx <= (hi[0]-1)/v.info.Chunks[0]; gx++ {
		for gy := lo[1] / v.info.Chunks[1]; gy <= (hi[1]-1)/v.info.Chunks[1]; gy++ {
			for gz := lo[2] / v.info.Chunks[2]; gz <= (hi[2]-1)/v.info.Chunks[2]; gz++ {
				g := []int64{gx, gy, gz}
				start, a, z, clip := make([]int64, 3), make([]int64, 3), make([]int64, 3), make([]int64, 3)
				for j := range 3 {
					start[j] = g[j] * v.info.Chunks[j]
					clip[j] = min(v.info.Chunks[j], v.info.Shape[j]-start[j])
					a[j] = max(lo[j], start[j]) - start[j]
					z[j] = min(hi[j], start[j]+clip[j]) - start[j]
				}
				path := v.info.Path + strconv.FormatInt(gx, 10) + "/" + strconv.FormatInt(gy, 10) + "/" + strconv.FormatInt(gz, 10)
				f, e := v.rd.Open(path)
				if os.IsNotExist(e) {
					continue
				}
				if e != nil {
					t.Fatal(e)
				}
				head := make([]byte, 16)
				if n, e := f.ReadAt(head, 0); e != nil || n != len(head) {
					t.Fatal("header", e)
				}
				if binary.BigEndian.Uint16(head) != 0 || binary.BigEndian.Uint16(head[2:]) != 3 {
					t.Fatal("header mode")
				}
				dims := []int64{int64(binary.BigEndian.Uint32(head[4:])), int64(binary.BigEndian.Uint32(head[8:])), int64(binary.BigEndian.Uint32(head[12:]))}
				for j := range 3 {
					if dims[j] < clip[j] || dims[j] > v.info.Chunks[j] {
						t.Fatal("edge")
					}
				}
				if 16+dims[0]*dims[1]*dims[2] != f.Info.Size {
					t.Fatal("length")
				}
				ext, e := f.extents(0, f.Info.Size, func(x ftExt) ftExt { return x })
				if e != nil {
					t.Fatal(e)
				}
				var runs []n5Run5264
				var spans []n5Span5264
				for y := a[1]; y < z[1]; y++ {
					for zz := a[2]; zz < z[2]; zz++ {
						off := 16 + a[0] + dims[0]*(y+dims[1]*zz)
						r := n5Span5264{off, off + z[0] - a[0]}
						runs = append(runs, n5Run5264{r, y, zz, a[0]})
						spans = append(spans, r)
					}
				}
				sorted := n5Merge5264(spans, 0)
				c := []int64{z[0] - a[0], z[1] - a[1], z[2] - a[2]}
				stock := []n5Span5264{{0, f.Info.Size}}
				if v.useRawRange(c, []int64{1, 1, 1}) {
					stock = []n5Span5264{{0, 16}, {sorted[0].lo, sorted[len(sorted)-1].hi}}
				}
				growth := n5Merge5264(spans, 256)
				chosen := growth
				if mode == "extent" {
					var envelope []n5Span5264
					for _, x := range ext {
						var l, h int64
						l = x.end
						for _, s := range sorted {
							if s.lo < x.end && s.hi > x.start() {
								l = min(l, max(s.lo, x.start()))
								h = max(h, min(s.hi, x.end))
							}
						}
						if h > l {
							envelope = append(envelope, n5Span5264{l, h})
						}
					}
					chosen = n5Merge5264(envelope, 0)
				}
				if mode == "stock" {
					charge = n5Add5264(charge, n5Deps5264(ext, stock))
					continue
				}
				reads := append([]n5Span5264{{0, 16}}, chosen...)
				charge = n5Add5264(charge, n5Deps5264(ext, reads))
				for _, r := range chosen {
					b := make([]byte, r.hi-r.lo)
					if n, e := f.ReadAt(b, r.lo); e != nil || n != len(b) {
						t.Fatal("range", e)
					}
					for _, s := range runs {
						l, h := max(s.lo, r.lo), min(s.hi, r.hi)
						if h <= l {
							continue
						}
						for p := l; p < h; p++ {
							x := s.x + p - s.lo + start[0] - lo[0]
							y := s.y + start[1] - lo[1]
							zz := s.z + start[2] - lo[2]
							dst := (x*(hi[1]-lo[1])+y)*(hi[2]-lo[2]) + zz
							out[dst] = b[p-r.lo]
						}
					}
				}
			}
		}
	}
	return out, charge
}
func TestN5ActualNativeExtents5264(t *testing.T) {
	base := os.Getenv("ZS_ROOT5264")
	var rows []struct {
		Label   string
		Queries []struct {
			Lo, Hi []int64
			SHA    string `json:"sha256"`
		}
	}
	b, e := os.ReadFile(filepath.Join(base, "studies/5261/out/producer.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.SyncDir(os.Getenv("ZS_N5_IMAGES5264"), "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	root, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	checks := 0
	for _, v := range rows {
		view, e := s.n5Open(root.Tree, root.Gen, v.Label)
		if e != nil {
			t.Fatal(e)
		}
		tot := map[string]n5Charge5264{}
		for _, q := range v.Queries {
			region := fmt.Sprintf("%d:%d,%d:%d,%d:%d", q.Lo[0], q.Hi[0], q.Lo[1], q.Hi[1], q.Lo[2], q.Hi[2])
			stock, stat, e := s.N5Read(context.Background(), root.Tree, root.Gen, v.Label, region, false)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(stock)) != q.SHA {
				t.Fatal("actual stock", v.Label, q, e)
			}
			_, c := n5Alt5264(t, view, q.Lo, q.Hi, "stock")
			if c.Bytes+view.bytes != stat.SourceBytes {
				t.Fatal("stock exact charge", c.Bytes, view.bytes, stat.SourceBytes)
			}
			tot["stock"] = n5Add5264(tot["stock"], c)
			for _, mode := range []string{"gap", "extent"} {
				b, c := n5Alt5264(t, view, q.Lo, q.Hi, mode)
				if !bytes.Equal(b, stock) {
					t.Fatal("selected native", v.Label, mode, q)
				}
				tot[mode] = n5Add5264(tot[mode], c)
				checks++
			}
		}
		view.rd.Close()
		for _, mode := range []string{"stock", "gap", "extent"} {
			t.Logf("%s %s %+v", v.Label, mode, tot[mode])
		}
	}
	if checks != 1152 {
		t.Fatal(checks)
	}
}
