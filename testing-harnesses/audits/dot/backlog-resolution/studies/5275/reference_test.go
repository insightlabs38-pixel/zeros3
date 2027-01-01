package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

type ftGatherReq5275 struct {
	off int64
	b   []byte
}
type ftGatherStats5275 struct{ windows, parts, refs, bytes int64 }

func ftGatherWindow5275(f *FileTreeFileReader, req []ftGatherReq5275, st *ftGatherStats5275) error {
	if len(req) == 0 {
		return nil
	}
	done := f.r.st.s.beginRead()
	defer done()
	ext, e := f.r.st.view.extents(f.Info.Ino, req[0].off, req[len(req)-1].off+int64(len(req[len(req)-1].b)))
	if e != nil {
		return e
	}
	for i := 1; i < len(ext); i++ {
		if ext[i].start() < ext[i-1].end {
			return fmt.Errorf("gather overlapping extents")
		}
	}
	st.windows++
	var want []ftPart
	sm := &servedManifest{}
	var base, clen int64
	var last [32]byte
	j := 0
	for _, p := range req {
		clear(p.b)
		end := p.off + int64(len(p.b))
		for j < len(ext) && ext[j].end <= p.off {
			j++
		}
		for k := j; k < len(ext) && ext[k].start() < end; k++ {
			x := &ext[k]
			lo, hi := max(p.off, x.start()), min(end, x.end)
			if lo >= hi {
				continue
			}
			dst := p.b[lo-p.off : hi-p.off]
			in := lo - x.start()
			st.parts++
			if x.flags == ftInline {
				copy(dst, x.data[in:in+int64(len(dst))])
				continue
			}
			in += x.off
			if x.flags == ftWoven {
				if e = f.r.st.s.ftReadWoven(dst, in, x.weave); e != nil {
					return e
				}
				continue
			}
			if n := len(want); len(sm.ends) == 0 || x.sum != last || base+in < want[n-1].at+int64(len(want[n-1].dst)) {
				if base > math.MaxInt64-clen || base+clen > math.MaxInt64-x.clen {
					return fmt.Errorf("gather range plan overflow")
				}
				base += clen
				last, clen = x.sum, x.clen
				sm.sums, sm.ends = append(sm.sums, x.sum[:]...), append(sm.ends, base+clen)
				st.refs++
				st.bytes += clen
			}
			want = append(want, ftPart{base + in, dst})
		}
	}
	if len(want) == 0 {
		return nil
	}
	return f.r.st.s.ftReadPieces(want, sm, base+clen)
}
func ftGather5275(f *FileTreeFileReader, req []ftGatherReq5275) (ftGatherStats5275, error) {
	var st ftGatherStats5275
	var end int64
	// All caller ranges must be sorted/nonoverlapping and in the captured file before data writes.
	for i, p := range req {
		if p.off < 0 || p.off > f.Info.Size || int64(len(p.b)) > f.Info.Size-p.off || i > 0 && p.off < end {
			return st, fmt.Errorf("gather request bounds/order")
		}
		end = p.off + int64(len(p.b))
	}
	if f.feed != nil {
		for _, p := range req {
			if len(p.b) == 0 {
				continue
			}
			if n, e := f.ReadAt(p.b, p.off); e != nil || n != len(p.b) {
				return st, fmt.Errorf("ordinary gather read: %v", e)
			}
		}
		return st, nil
	}
	var group []ftGatherReq5275
	win := int64(-1)
	flush := func() error { e := ftGatherWindow5275(f, group, &st); group = group[:0]; return e }
	for _, p := range req {
		for len(p.b) > 0 {
			w := p.off / ftReadWindow
			if w != win || len(group) >= 4096 {
				if e := flush(); e != nil {
					return st, e
				}
				win = w
			}
			n := min(int64(len(p.b)), ftReadWindow-p.off%ftReadWindow)
			group = append(group, ftGatherReq5275{p.off, p.b[:n]})
			p.off += n
			p.b = p.b[n:]
		}
	}
	e := flush()
	return st, e
}

type gatherRun5275 struct {
	off, x, y, z int64
	data         []byte
}
type gatherCost5275 struct {
	reads, bytes, refs, charge int64
	elapsed                    time.Duration
	alloc                      uint64
}

func gatherAdd5275(a, b gatherCost5275) gatherCost5275 {
	return gatherCost5275{a.reads + b.reads, a.bytes + b.bytes, a.refs + b.refs, a.charge + b.charge, a.elapsed + b.elapsed, a.alloc + b.alloc}
}
func gatherProject5275(t *testing.T, r *FileTreeReader, label string, lo, hi, shape []int64, side int64, gather bool) ([]byte, gatherCost5275) {
	t.Helper()
	out := make([]byte, (hi[0]-lo[0])*(hi[1]-lo[1])*(hi[2]-lo[2]))
	var cost gatherCost5275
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
				var runs []gatherRun5275
				for y := a[1]; y < z[1]; y++ {
					for zz := a[2]; zz < z[2]; zz++ {
						off := 16 + a[0] + dims[0]*(y+dims[1]*zz)
						runs = append(runs, gatherRun5275{off, a[0], y, zz, make([]byte, z[0]-a[0])})
					}
				}
				slices.SortFunc(runs, func(a, b gatherRun5275) int {
					if a.off < b.off {
						return -1
					}
					if a.off > b.off {
						return 1
					}
					return 0
				})
				req := make([]ftGatherReq5275, len(runs))
				for i, q := range runs {
					req[i] = ftGatherReq5275{q.off, q.data}
					cost.bytes += int64(len(q.data))
				}
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				startTime := time.Now()
				if gather {
					st, e := ftGather5275(f, req)
					if e != nil {
						t.Fatal(e)
					}
					cost.reads += st.windows
					cost.refs += st.refs
					cost.charge += st.bytes
				} else {
					for _, q := range req {
						if n, e := f.ReadAt(q.b, q.off); e != nil || n != len(q.b) {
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
func TestFileTreeGatherActual5275(t *testing.T) {
	base := os.Getenv("ZS_ROOT5275")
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
	if _, e = w.SyncDir(os.Getenv("ZS_IMAGES5275"), "images", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	if stat, e := w.SyncDir(os.Getenv("ZS_WIDE5275"), "wide", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil || stat.BytesRead > 1<<20 {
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
		var tot [2]gatherCost5275
		for i, q := range v.Queries {
			for k := 0; k < 2; k++ {
				arm := (k + i) % 2
				b, c := gatherProject5275(t, r, "images/"+v.Label, q.Lo, q.Hi, v.Shape, side, arm == 1)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
					t.Fatal(v.Label, q, arm)
				}
				tot[arm] = gatherAdd5275(tot[arm], c)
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
		var req []ftGatherReq5275
		for _, off := range []int64{0, 8, 1 << 20, f.Info.Size - 12, f.Info.Size - 1} {
			req = append(req, ftGatherReq5275{off, make([]byte, 1)})
		}
		st, e := ftGather5275(f, req)
		if e != nil || st.windows > 4 {
			t.Fatal("sparse distant gather", st, e)
		}
		for _, q := range req {
			b := make([]byte, 1)
			if n, e := f.ReadAt(b, q.off); e != nil || n != 1 || !bytes.Equal(b, q.b) {
				t.Fatal("wide range", q, e)
			}
		}
		first := []byte{123}
		if _, e = ftGather5275(f, []ftGatherReq5275{{0, first}, {f.Info.Size, []byte{42}}}); e == nil || first[0] != 123 {
			t.Fatal("invalid ranges must not write before validation")
		}
		if _, e = ftGather5275(f, []ftGatherReq5275{{0, first}, {0, []byte{42}}}); e == nil {
			t.Fatal("overlap")
		}
	}
}
