package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"sort"
	"testing"
	"time"
	"unsafe"
)

type pqPage3825 struct {
	off, end             int64
	header, rg, col, typ int
}
type pqChunk3825 struct {
	rg, col    int
	start, end int64
}

func TestBacklogNativeParquetPhysicalStream3825(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3731/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct{ Name, Path, SHA string }
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, x := range rows {
		t.Run(x.Name, func(t *testing.T) {
			raw, e := os.ReadFile(x.Path)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.SHA {
				t.Fatal("actual source")
			}
			f, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredParquetLimits())
			if e != nil {
				t.Fatal(e)
			}
			var chunks int
			for _, g := range f.RowGroups {
				chunks += len(g.Chunks)
			}
			walk := func(mode int, emit func(pqPage3825) error) (int, error) {
				r := bytes.NewReader(raw)
				parse := func(ri, ci int) error {
					c := &f.RowGroups[ri].Chunks[ci]
					return f.Pages(r, c, func(p *repPQPage, hdr []byte) error {
						if len(hdr) != p.HdrLen || !bytes.Equal(hdr, raw[p.Off:p.PayloadOff()]) {
							return fmt.Errorf("raw header")
						}
						return emit(pqPage3825{p.Off, p.End(), p.HdrLen, ri, ci, int(p.Type)})
					})
				}
				if mode == 0 {
					for ri, g := range f.RowGroups {
						for ci := range g.Chunks {
							if e := parse(ri, ci); e != nil {
								return 0, e
							}
						}
					}
					return 0, nil
				}
				monotonic := true
				end := int64(0)
				for _, g := range f.RowGroups {
					for _, c := range g.Chunks {
						if c.Start < end {
							monotonic = false
						}
						if c.End < c.Start || c.End > f.FooterOff {
							return 0, fmt.Errorf("chunk extent")
						}
						end = c.End
					}
				}
				if monotonic && mode == 1 {
					for ri, g := range f.RowGroups {
						for ci := range g.Chunks {
							if e := parse(ri, ci); e != nil {
								return 0, e
							}
						}
					}
					return 0, nil
				}
				// Reversed enumeration is a control for physically unordered footer
				// entries; the actual source and logical RG/column identity stay intact.
				refs := make([]pqChunk3825, 0, chunks)
				if mode == 2 {
					for ri := len(f.RowGroups) - 1; ri >= 0; ri-- {
						for ci := len(f.RowGroups[ri].Chunks) - 1; ci >= 0; ci-- {
							c := f.RowGroups[ri].Chunks[ci]
							refs = append(refs, pqChunk3825{ri, ci, c.Start, c.End})
						}
					}
				} else {
					for ri, g := range f.RowGroups {
						for ci, c := range g.Chunks {
							refs = append(refs, pqChunk3825{ri, ci, c.Start, c.End})
						}
					}
				}
				sort.Slice(refs, func(i, j int) bool { return refs[i].start < refs[j].start })
				end = 0
				for _, c := range refs {
					if c.start < end || c.end < c.start || c.end > f.FooterOff {
						return 0, fmt.Errorf("physical chunk overlap")
					}
					end = c.end
					if e := parse(c.rg, c.col); e != nil {
						return 0, e
					}
				}
				return cap(refs), nil
			}
			type measure struct {
				digest, physical                         [32]byte
				pages, metadata, segments, maxStructural int
				alloc                                    uint64
				wall                                     time.Duration
			}
			run := func(mode int) measure {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var z measure
				directory := sha256.New()
				physical := sha256.New()
				at := int64(0)
				var wire []byte
				var first, last int64
				count := 0
				flush := func() {
					if count == 0 {
						return
					}
					h := sha256.Sum256(wire)
					var head [24]byte
					binary.LittleEndian.PutUint64(head[:8], uint64(first))
					binary.LittleEndian.PutUint64(head[8:16], uint64(last))
					binary.LittleEndian.PutUint64(head[16:24], uint64(count))
					directory.Write(head[:])
					directory.Write(h[:])
					directory.Write(wire)
					z.metadata += len(wire) + 64
					z.segments++
					z.maxStructural = max(z.maxStructural, cap(wire))
					wire = wire[:0]
					count = 0
				}
				emit := func(p pqPage3825) error {
					if p.off < at || p.end <= p.off || p.end > f.FooterOff {
						return fmt.Errorf("page order")
					}
					if count == 0 {
						first = p.off
						last = first
					}
					for _, v := range []uint64{uint64(p.off - last), uint64(p.end - p.off), uint64(p.header), uint64(p.rg), uint64(p.col), uint64(p.typ)} {
						wire = binary.AppendUvarint(wire, v)
					}
					physical.Write(raw[at:p.off])
					physical.Write(raw[p.off:p.end])
					last = p.end
					at = p.end
					count++
					z.pages++
					if count == 256 {
						flush()
					}
					return nil
				}
				if mode == 0 {
					var pages []pqPage3825
					_, e := walk(0, func(p pqPage3825) error { pages = append(pages, p); return nil })
					if e != nil {
						t.Fatal(e)
					}
					sort.Slice(pages, func(i, j int) bool { return pages[i].off < pages[j].off })
					for _, p := range pages {
						if e = emit(p); e != nil {
							t.Fatal(e)
						}
					}
					flush()
					z.maxStructural += cap(pages) * int(unsafe.Sizeof(pqPage3825{}))
				} else {
					refs, e := walk(mode, emit)
					if e != nil {
						t.Fatal(e)
					}
					flush()
					z.maxStructural += refs * int(unsafe.Sizeof(pqChunk3825{}))
				}
				physical.Write(raw[at:])
				copy(z.digest[:], directory.Sum(nil))
				copy(z.physical[:], physical.Sum(nil))
				z.wall = time.Since(start)
				runtime.ReadMemStats(&b)
				z.alloc = b.TotalAlloc - a.TotalAlloc
				return z
			}
			old := run(0)
			direct := run(1)
			fallback := run(2)
			for _, z := range []measure{direct, fallback} {
				if z.digest != old.digest || z.physical != old.physical || z.pages != old.pages || z.metadata != old.metadata || z.segments != old.segments || fmt.Sprintf("%x", z.physical) != x.SHA {
					t.Fatal("physical page directory identity")
				}
			}
			if x.Name == "cols256-rg8-mixed.parquet" && old.pages != 98304 {
				t.Fatal("over cap source")
			}
			t.Logf("actual chunks=%d pages=%d metadata=%d stock/direct/fallback structural=%d/%d/%d alloc=%d/%d/%d wall=%v/%v/%v", chunks, old.pages, old.metadata, old.maxStructural, direct.maxStructural, fallback.maxStructural, old.alloc, direct.alloc, fallback.alloc, old.wall, direct.wall, fallback.wall)
		})
	}
}
