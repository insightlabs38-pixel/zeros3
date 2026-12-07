package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestMA590NativePageProjection(t *testing.T) {
	har, gi, paths := os.Getenv("MA492_DATA"), os.Getenv("MA522_DATA"), os.Getenv("MA550_DATA")
	if har == "" || gi == "" || paths == "" {
		t.Fatal("pinned real data required")
	}
	for _, f := range []string{
		filepath.Join(gi, "gisette-dict-1024-snappy-v2.parquet"),
		filepath.Join(gi, "gisette-dict-256-snappy-v1.parquet"),
		filepath.Join(paths, "go-src-paths-duckdb.parquet"),
		filepath.Join(har, "har-16-zstd.parquet"),
		filepath.Join(har, "har-561-uncompressed.parquet"),
		filepath.Join(har, "har-128-zstd.parquet"),
	} {
		t.Run(filepath.Base(f), func(t *testing.T) {
			data, e := os.ReadFile(f)
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("native", data)
			root, _, e := l.s.repConstructAt(l.man("native"), nil, nil, 0, true)
			mustOK(t, e)
			serialized, e := seekRead(t, l.s, root, 0, int64(len(data)))
			mustOK(t, e)
			if !bytes.Equal(serialized, data) {
				t.Fatal("exact original root did not replay")
			}
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindParquet || c.Rep.Size != root.ObjSize {
				t.Fatal("wrong recipe type")
			}
			proj, e := repSCparquetReadRecipe(c)
			mustOK(t, e)
			wire, original, e := repSCparquetParse(c)
			mustOK(t, e)
			wantRaw, _ := original.Marshal()
			if !bytes.Equal(wire, wantRaw) {
				t.Fatal("generic byte representation changed")
			}
			if proj.Size != original.Size || proj.Ver != original.Ver || len(proj.Cols) != len(original.Cols) || proj.digestCount() != original.digestCount() || !reflect.DeepEqual(proj.Segs, original.Segs) {
				t.Fatal("native projected shape differs")
			}
			for j := 0; j < proj.digestCount(); j++ {
				if proj.digestAt(j) != original.digestAt(j) {
					t.Fatal("exact member digest list differs")
				}
			}
			for j, base := range original.Cols {
				got := proj.Cols[j]
				got.Vm, got.Lm, base.Vm, base.Lm = nil, nil, nil, nil
				if !reflect.DeepEqual(got, base) {
					t.Fatal("validated stream refs differ")
				}
			}
			for i, seg := range proj.Segs {
				if seg.Page == nil {
					continue
				}
				raw, e := repPQParsePageHeader(seg.Hdr, repStructuredParquetLimits())
				mustOK(t, e)
				if raw.HdrLen != len(seg.Hdr) || seg.Page.Type != raw.Type || seg.Page.Comp != raw.Comp || seg.Page.NumValues != raw.NumValues || seg.Page.Enc != raw.Enc {
					t.Fatalf("validated read projection differs at segment %d", i)
				}
			}
			for i := range 16 {
				n := int64([]int{1, 64, 4096, 16384}[i%4])
				off := int64((i * 104729) % (len(data) - int(n) + 1))
				got, _, e := repSCReadParquetRange(c, off, n)
				mustOK(t, e)
				if !bytes.Equal(got, data[off:off+n]) {
					t.Fatal("original native partial bytes differ")
				}
			}
			proj, original = nil, nil

			// Both were already allocated by open; a cached parsed object can prolong
			// their lifetime. Price their capacities in addition to parser-only heap.
			borrowed := int64(cap(c.Rep.Recipe)) + int64(cap(c.Rep.Members))*int64(unsafe.Sizeof(repMember{}))
			t.Logf("LR286 file=%s input=%x root=%x wireB=%d members=%d borrowedB=%d", filepath.Base(f), sha256.Sum256(data), root.Rep, len(c.Rep.Recipe), len(c.Rep.Members), borrowed)
			for _, n := range []int{0, 4, 12} {
				for cycle := 0; cycle < 4; cycle++ {
					pointers := make([]*repPQRecipe, n)
					runtime.GC()
					var a, b, after runtime.MemStats
					runtime.ReadMemStats(&a)
					p, w := ma483CPU(t), time.Now()
					for i := range pointers {
						pointers[i], e = repSCparquetReadRecipe(c)
						mustOK(t, e)
						if pointers[i].Size != root.ObjSize || pointers[i].borrowedMembers == nil {
							t.Fatal("different root or alternate split; not measured")
						}
					}
					cpu, wall := ma483CPU(t)-p, time.Since(w)
					runtime.ReadMemStats(&b)
					runtime.GC()
					runtime.ReadMemStats(&after)
					var segs, cols, rawGeometric int
					if n > 0 {
						r := pointers[0]
						segs, cols = len(r.Segs), len(r.Cols)
						for _, s := range r.Segs {
							rawGeometric += int(unsafe.Sizeof(s))
							if s.Page != nil {
								rawGeometric += int(unsafe.Sizeof(*s.Page))
							}
							if x := s.Lay.extra; x != nil {
								rawGeometric += int(unsafe.Sizeof(*x)) + cap(x.Delta) + 8*(cap(x.LvlHdrs)+cap(x.ValHdrs)) + 4*(cap(x.LvlPad)+cap(x.ValPad))
							}
						}
						for _, c := range r.Cols {
							rawGeometric += int(unsafe.Sizeof(c)) + (cap(c.Vm)+cap(c.Lm))*int(unsafe.Sizeof(repPQnodeMember{})) + (cap(c.V.nodes)+cap(c.L.nodes))*int(unsafe.Sizeof(repPQnodeRef{}))
						}
					}
					t.Logf("LR286 file=%s n=%d cycle=%d cpuNS=%d wallNS=%d allocatedB=%d retainedDeltaB=%d modeledShapeB=%d borrowedB=%d segments=%d columns=%d", filepath.Base(f), n, cycle, cpu.Nanoseconds(), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, int64(after.HeapAlloc)-int64(a.HeapAlloc), rawGeometric, borrowed, segs, cols)
					runtime.KeepAlive(pointers)
					runtime.KeepAlive(c)
				}
			}
		})
	}
}
