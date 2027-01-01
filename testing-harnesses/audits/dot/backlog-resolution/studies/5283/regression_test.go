package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

type gatherRun5283 struct {
	off, x, y, z int64
	data         []byte
}
type gatherCost5283 struct {
	reads, bytes, refs, charge int64
	elapsed                    time.Duration
	alloc                      uint64
}

func gatherAdd5283(a, b gatherCost5283) gatherCost5283 {
	return gatherCost5283{a.reads + b.reads, a.bytes + b.bytes, a.refs + b.refs, a.charge + b.charge, a.elapsed + b.elapsed, a.alloc + b.alloc}
}
func gatherProject5283(t *testing.T, r *FileTreeReader, label string, lo, hi, shape []int64, side int64, gather bool) ([]byte, gatherCost5283) {
	t.Helper()
	out := make([]byte, (hi[0]-lo[0])*(hi[1]-lo[1])*(hi[2]-lo[2]))
	var cost gatherCost5283
	block := []int64{side, side, 3}
	for gx := lo[0] / side; gx <= (hi[0]-1)/side; gx++ {
		for gy := lo[1] / side; gy <= (hi[1]-1)/side; gy++ {
			for gz := lo[2] / 3; gz <= (hi[2]-1)/3; gz++ {
				g := []int64{gx, gy, gz}
				start, a, z, clip := make([]int64, 3), make([]int64, 3), make([]int64, 3), make([]int64, 3)
				for i := range 3 {
					start[i] = g[i] * block[i]
					clip[i] = min(block[i], shape[i]-start[i])
					a[i] = max(lo[i], start[i]) - start[i]
					z[i] = min(hi[i], start[i]+clip[i]) - start[i]
				}
				path := label + "/" + strconv.FormatInt(gx, 10) + "/" + strconv.FormatInt(gy, 10) + "/" + strconv.FormatInt(gz, 10)
				f, e := r.Open(path)
				if os.IsNotExist(e) {
					continue
				}
				if e != nil {
					t.Fatal(e)
				}
				head := make([]byte, 16)
				if n, e := f.ReadAt(head, 0); e != nil || n != 16 {
					t.Fatal("header", e)
				}
				if binary.BigEndian.Uint16(head) != 0 || binary.BigEndian.Uint16(head[2:]) != 3 {
					t.Fatal("header mode")
				}
				dims := []int64{int64(binary.BigEndian.Uint32(head[4:])), int64(binary.BigEndian.Uint32(head[8:])), int64(binary.BigEndian.Uint32(head[12:]))}
				for i := range 3 {
					if dims[i] < clip[i] || dims[i] > block[i] {
						t.Fatal("edge")
					}
				}
				if f.Info.Size != 16+dims[0]*dims[1]*dims[2] {
					t.Fatal("body length")
				}
				var runs []gatherRun5283
				for y := a[1]; y < z[1]; y++ {
					for zz := a[2]; zz < z[2]; zz++ {
						off := 16 + a[0] + dims[0]*(y+dims[1]*zz)
						runs = append(runs, gatherRun5283{off, a[0], y, zz, make([]byte, z[0]-a[0])})
					}
				}
				slices.SortFunc(runs, func(a, b gatherRun5283) int {
					if a.off < b.off {
						return -1
					}
					if a.off > b.off {
						return 1
					}
					return 0
				})
				var total int
				for _, q := range runs {
					total += len(q.data)
				}
				concat := make([]byte, total)
				spans := make([]FileTreeReadSpan, len(runs))
				at := 0
				for i := range runs {
					q := &runs[i]
					n := len(q.data)
					q.data = concat[at : at+n]
					at += n
					spans[i] = FileTreeReadSpan{q.off, int64(n)}
					cost.bytes += int64(n)
				}
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				startTime := time.Now()
				if gather {
					if e := f.ReadRanges(concat, spans); e != nil {
						t.Fatal(e)
					}
					cost.reads++
				} else {
					for _, q := range runs {
						if n, e := f.ReadAt(q.data, q.off); e != nil || n != len(q.data) {
							t.Fatal(e)
						}
						cost.reads++
					}
				}
				cost.elapsed += time.Since(startTime)
				runtime.ReadMemStats(&after)
				cost.alloc += after.TotalAlloc - before.TotalAlloc
				for _, q := range runs {
					for j, v := range q.data {
						x := q.x + int64(j) + start[0] - lo[0]
						y := q.y + start[1] - lo[1]
						zz := q.z + start[2] - lo[2]
						out[(x*(hi[1]-lo[1])+y)*(hi[2]-lo[2])+zz] = v
					}
				}
			}
		}
	}
	return out, cost
}
func TestFileTreeReadRangesNative5283(t *testing.T) {
	base := os.Getenv("ZS_ROOT5283")
	b, e := os.ReadFile(filepath.Join(base, "studies/5261/out/producer.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Label   string
		Shape   []int64
		Queries []struct {
			Lo, Hi []int64
			SHA    string `json:"sha256"`
		}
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
	if _, e = w.SyncDir(os.Getenv("ZS_IMAGES5283"), "images", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	if stat, e := w.SyncDir(os.Getenv("ZS_WIDE5283"), "wide", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil || stat.BytesRead > 1<<20 {
		t.Fatal("wide sparse import", stat, e)
	}
	root, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	n := 0
	for _, v := range rows {
		side := int64(0)
		for _, x := range []int64{64, 128, 256} {
			if len(v.Label) >= len(strconv.FormatInt(x, 10)) && v.Label[len(v.Label)-len(strconv.FormatInt(x, 10)):] == strconv.FormatInt(x, 10) {
				side = x
			}
		}
		if side == 0 {
			t.Fatal("geometry")
		}
		var tot [2]gatherCost5283
		for i, q := range v.Queries {
			for k := 0; k < 2; k++ {
				arm := (k + i) % 2
				b, c := gatherProject5283(t, r, "images/"+v.Label, q.Lo, q.Hi, v.Shape, side, arm == 1)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
					t.Fatal(v.Label, q, arm)
				}
				tot[arm] = gatherAdd5283(tot[arm], c)
				n++
			}
		}
		t.Logf("%s ordinary %+v gathered %+v", v.Label, tot[0], tot[1])
	}
	if n != 1152 {
		t.Fatal(n)
	}
	for _, name := range []string{"wide-dims.nii", "wide-offset.nii"} {
		f, e := r.Open("wide/" + name)
		if e != nil {
			t.Fatal(e)
		}
		spans := []FileTreeReadSpan{}
		for _, off := range []int64{0, 8, 1 << 20, f.Info.Size - 12, f.Info.Size - 1} {
			spans = append(spans, FileTreeReadSpan{off, 1})
		}
		got := make([]byte, len(spans))
		if e = f.ReadRanges(got, spans); e != nil {
			t.Fatal("sparse distant", e)
		}
		for i, q := range spans {
			b := make([]byte, 1)
			if n, e := f.ReadAt(b, q.Offset); e != nil || n != 1 || b[0] != got[i] {
				t.Fatal("wide range", q, e)
			}
		}
		marker := []byte{123, 124}
		for _, bad := range [][]FileTreeReadSpan{{{0, 1}, {f.Info.Size, 1}}, {{0, 1}, {0, 1}}, {{-1, 1}, {0, 1}}, {{0, 1}}} {
			if e = f.ReadRanges(marker, bad); e == nil || !bytes.Equal(marker, []byte{123, 124}) {
				t.Fatal("invalid request must not write", bad, e)
			}
		}
	}
	// Actual small native attributes file exercises small/inline representation and pinned generation.
	label := "images/china-64/attributes.json"
	f, e := r.Open(label)
	if e != nil {
		t.Fatal(e)
	}
	dst := make([]byte, 4)
	if e = f.ReadRanges(dst, []FileTreeReadSpan{{0, 2}, {6, 2}}); e != nil {
		t.Fatal(e)
	}
	oracle := make([]byte, 4)
	if _, e = f.ReadAt(oracle[:2], 0); e != nil {
		t.Fatal(e)
	}
	if _, e = f.ReadAt(oracle[2:], 6); e != nil || !bytes.Equal(dst, oracle) {
		t.Fatal("small source range")
	}
	if e = f.ReadRanges(nil, []FileTreeReadSpan{{0, 0}}); e != nil {
		t.Fatal("empty gather", e)
	}
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Remove(label); e != nil {
		t.Fatal(e)
	}
	head, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	clear(dst)
	if e = f.ReadRanges(dst, []FileTreeReadSpan{{0, 2}, {6, 2}}); e != nil || !bytes.Equal(dst, oracle) {
		t.Fatal("old pinned source", e)
	}
	nr, e := s.FileTreeOpenReader(head.Tree, head.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = nr.Open(label); e == nil {
		t.Fatal("new root still has source")
	}
	nr.Close()
}
