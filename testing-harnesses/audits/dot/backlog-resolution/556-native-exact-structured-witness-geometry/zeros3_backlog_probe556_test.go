package main

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type probe556Pos struct {
	idx  int64
	dst  int
	kind int
}
type probe556Meter struct{ calls, bytes int64 }

func probe556Read(r io.ReaderAt, off int64, b []byte, m *probe556Meter) error {
	m.calls++
	m.bytes += int64(len(b))
	n, e := r.ReadAt(b, off)
	if n != len(b) {
		return fmt.Errorf("short actual read: %d/%d %v", n, len(b), e)
	}
	if e != nil && e != io.EOF {
		return e
	}
	return nil
}
func probe556Gather(r io.ReaderAt, t ncNumcoreTensor, ps []probe556Pos, block int64, m *probe556Meter) ([][]byte, error) {
	w := int64(t.DT.Width())
	out := [][]byte{make([]byte, 48*48*w), make([]byte, 512*w)}
	scratch := make([]byte, block)
	for i := 0; i < len(ps); {
		off := ps[i].idx * w / block * block
		end := min(off+block, t.Len)
		b := scratch[:end-off]
		if e := probe556Read(r, t.Off+off, b, m); e != nil {
			return nil, e
		}
		for i < len(ps) && ps[i].idx*w < end {
			q := ps[i]
			copy(out[q.kind][int64(q.dst)*w:], b[q.idx*w-off:q.idx*w-off+w])
			i++
		}
	}
	return out, nil
}
func TestBacklogProbe556(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_556_ROOT")
	type obj struct {
		raw []byte
		lay *ncNumcoreLayout
		man manifestV1
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	var files []obj
	for _, f := range []string{"base-subset.safetensors", "instruct-subset.safetensors", "different-layout.safetensors"} {
		raw, e := os.ReadFile(filepath.Join(root, f))
		if e != nil {
			t.Fatal(e)
		}
		lay, e := authZN7Layout(bytes.NewReader(raw), int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", f, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		ent, e := s.lookupObject("b", f)
		if e != nil {
			t.Fatal(e)
		}
		man, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		files = append(files, obj{raw, lay, man})
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	for j := 1; j < len(files); j++ {
		b, tg := files[0], files[j]
		type pair struct {
			base, target ncNumcoreTensor
			positions    []probe556Pos
			rank, scale  bool
		}
		var pairs []pair
		by := map[string]ncNumcoreTensor{}
		for _, x := range b.lay.T {
			by[x.Name] = x
		}
		for _, x := range tg.lay.T {
			y, ok := by[x.Name]
			if !ok || !x.DT.IsFloat() || x.DT != y.DT || x.Len != y.Len || x.Cols != y.Cols || x.Cols <= 1 {
				continue
			}
			n := x.Len / int64(x.DT.Width())
			cols := x.Cols
			if n%cols != 0 || n/cols < 2 {
				continue
			}
			rows := n / cols
			p := pair{base: y, target: x, rank: rows >= 48 && cols >= 48, scale: n >= 512}
			if p.rank {
				for i := 0; i < 48; i++ {
					for k := 0; k < 48; k++ {
						p.positions = append(p.positions, probe556Pos{int64(i)*(rows-1)/47*cols + int64(k)*(cols-1)/47, i*48 + k, 0})
					}
				}
			}
			if p.scale {
				for i := 0; i < 512; i++ {
					p.positions = append(p.positions, probe556Pos{int64(i) * (n - 1) / 511, i, 1})
				}
			}
			slices.SortFunc(p.positions, func(a, b probe556Pos) int { return cmp.Compare(a.idx, b.idx) })
			pairs = append(pairs, p)
		}
		if len(pairs) == 0 {
			t.Fatal("no actual matched tensors")
		}
		type decision struct{ rank, scale bool }
		var want []decision
		for _, p := range pairs {
			y, x := p.base, p.target
			bb, tb := b.raw[y.Off:y.Off+y.Len], tg.raw[x.Off:x.Off+x.Len]
			n := int(x.Len) / x.DT.Width()
			want = append(want, decision{ncNumcore_probeLowRank(x.DT, ncNumcoreBase{DT: y.DT, Data: bb}, tb, n/int(x.Cols), int(x.Cols)), ncNumcore_probeScale(x.DT, ncNumcoreBase{DT: y.DT, Data: bb}, tb, n)})
		}
		for rep := 0; rep < 3; rep++ {
			for arm := 0; arm < 4; arm++ {
				block := []int64{0, 512, 4096, 65536}[(arm+rep)%4]
				br, tr := s.newAuthObjAt(b.man), s.newAuthObjAt(tg.man)
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				at := time.Now()
				var m probe556Meter
				var readTime time.Duration
				var yesRank, yesScale int
				for i, p := range pairs {
					x, y := p.target, p.base
					n := int(x.Len) / x.DT.Width()
					tt := time.Now()
					var low, aff bool
					if block == 0 {
						bb, tb := make([]byte, y.Len), make([]byte, x.Len)
						if e = probe556Read(br, y.Off, bb, &m); e != nil {
							t.Fatal(e)
						}
						if e = probe556Read(tr, x.Off, tb, &m); e != nil {
							t.Fatal(e)
						}
						readTime += time.Since(tt)
						low = ncNumcore_probeLowRank(x.DT, ncNumcoreBase{DT: y.DT, Data: bb}, tb, n/int(x.Cols), int(x.Cols))
						aff = ncNumcore_probeScale(x.DT, ncNumcoreBase{DT: y.DT, Data: bb}, tb, n)
					} else {
						bb, e := probe556Gather(br, y, p.positions, block, &m)
						if e != nil {
							t.Fatal(e)
						}
						tb, e := probe556Gather(tr, x, p.positions, block, &m)
						if e != nil {
							t.Fatal(e)
						}
						readTime += time.Since(tt)
						if p.rank {
							low = ncNumcore_probeLowRank(x.DT, ncNumcoreBase{DT: y.DT, Data: bb[0]}, tb[0], 48, 48)
						}
						if p.scale {
							aff = ncNumcore_probeScale(x.DT, ncNumcoreBase{DT: y.DT, Data: bb[1]}, tb[1], 512)
						}
					}
					if (decision{low, aff}) != want[i] {
						t.Fatal("exact native probe decision", j, x.Name, block)
					}
					if low {
						yesRank++
					}
					if aff {
						yesScale++
					}
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&after)
				br.close()
				tr.close()
				t.Logf("actual_model_pair=%d rep=%d block=%d matched=%d rank_yes=%d scale_yes=%d read_calls=%d logical_bytes=%d allocated=%d read_wall=%s total_wall=%s", j, rep, block, len(pairs), yesRank, yesScale, m.calls, m.bytes, after.TotalAlloc-before.TotalAlloc, readTime, elapsed)
			}
		}
	}
	for i, name := range []string{"base-subset.safetensors", "instruct-subset.safetensors", "different-layout.safetensors"} {
		ent, m, e := s.headServed("b", name)
		if e != nil || ent.size != int64(len(files[i].raw)) {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || !bytes.Equal(got, files[i].raw) {
			t.Fatal("actual original", name, e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
