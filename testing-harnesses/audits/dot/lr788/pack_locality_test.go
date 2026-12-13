package main

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

type lr788Span struct {
	desc   bundleChunkDesc
	loc    packLoc
	lo, hi int64
}
type lr788Range struct {
	pack   int32
	lo, hi int64
	rows   []lr788Span
}

func lr788Load(t *testing.T, archive string, maxFiles int) (*Store, []bundleChunkDesc) {
	t.Helper()
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err = s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	for n := 0; n < maxFiles; {
		h, err := tr.Next()
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag != tar.TypeReg || h.Size < 1 || h.Size > 96<<10 {
			continue
		}
		raw, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.PutObject("b", h.Name, raw, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		n++
	}
	rows, err := s.captureSnapshotEntries("b", "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.planBundleSnapshotFrame(snapshotDescriptorV1{Entries: rows}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return s, p.plan
}

func lr788Groups(input []lr788Span, window int, maxGap int64) []lr788Range {
	var out []lr788Range
	for lo := 0; lo < len(input); lo += window {
		sub := slices.Clone(input[lo:min(lo+window, len(input))])
		slices.SortFunc(sub, func(a, b lr788Span) int {
			if p := cmp.Compare(a.loc.pack, b.loc.pack); p != 0 {
				return p
			}
			return cmp.Compare(a.lo, b.lo)
		})
		fresh := len(out)
		for _, x := range sub {
			if x.loc.pack < 0 {
				continue
			}
			if i := len(out) - 1; i >= fresh && out[i].pack == x.loc.pack && x.lo-out[i].hi <= maxGap && x.hi-out[i].lo <= 1<<20 {
				out[i].hi = max(out[i].hi, x.hi)
				out[i].rows = append(out[i].rows, x)
			} else {
				out = append(out, lr788Range{pack: x.loc.pack, lo: x.lo, hi: x.hi, rows: []lr788Span{x}})
			}
		}
	}
	return out
}

func TestLR788ExactLocalPackRanges(t *testing.T) {
	for _, cohort := range []struct {
		name, file string
		n          int
	}{{"curl", os.Getenv("LR788_CURL"), 900}, {"cmake", os.Getenv("LR788_CMAKE"), 3000}} {
		t.Run(cohort.name, func(t *testing.T) {
			s, plan := lr788Load(t, cohort.file, cohort.n)
			snap := s.packSnap()
			packFiles := map[int32]*os.File{}
			defer func() {
				for _, f := range packFiles {
					f.Close()
				}
			}()
			spans := make([]lr788Span, len(plan))
			var stockBytes int64
			var packed int
			for i, d := range plan {
				l, ok := s.packLookup(d.sha)
				if !ok {
					spans[i].loc.pack = -1
					continue
				}
				h := snap.locEntry(d.sha, l).recHdr()
				spans[i] = lr788Span{d, l, int64(l.off) - h, int64(l.off) + int64(l.stored)}
				stockBytes += spans[i].hi - spans[i].lo
				packed++
			}
			if packed < 100 {
				t.Fatal("local coverage too small", packed, len(plan))
			}
			t.Logf("LR788 stock cohort=%s ordered_plan=%d packed=%d stored_bytes=%d", cohort.name, len(plan), packed, stockBytes)
			for _, w := range []int{32, 64, 128, 512, len(plan)} {
				for _, gap := range []int64{0, 4096, 16384} {
					g := lr788Groups(spans, w, gap)
					var total int64
					var scans, peak, firstBefore int
					for i, o := range g {
						total += o.hi - o.lo
						scans += len(o.rows)
						peak = max(peak, len(o.rows))
						if i == 0 {
							firstBefore = len(o.rows)
						}
					}
					if scans != packed {
						t.Fatal("lost packed descriptors", scans, packed)
					}
					t.Logf("LR788 %s window=%d gap=%d read_count=%d bytes=%d max_records_per_read=%d first_group_records=%d", cohort.name, w, gap, len(g), total, peak, firstBefore)
					if !(w == 64 && gap == 0 || w == 128 && gap == 4096) {
						continue
					}
					checks := 0
					handles := &packHandles{scratch: true}
					for _, o := range g {
						f := packFiles[o.pack]
						if f == nil {
							var err error
							f, err = os.Open(snap.packs[o.pack].path)
							if err != nil {
								t.Fatal(err)
							}
							packFiles[o.pack] = f
						}
						buf := make([]byte, o.hi-o.lo)
						if _, err := f.ReadAt(buf, o.lo); err != nil {
							t.Fatal(err)
						}
						for _, x := range o.rows {
							slab := buf[x.lo-o.lo : x.hi-o.lo]
							e := snap.locEntry(x.desc.sha, x.loc)
							if !packRecordHeaderOK(slab, e) {
								t.Fatal("pack header differs")
							}
							decoded, err := decodePackPayloadD(x.loc.codec, slab[e.recHdr():], x.loc.logical, x.desc.sha, nil, snap.dictFor(o.pack), true)
							orig, origErr := s.casReadH(x.desc.sha, nil, handles)
							if err != nil || origErr != nil || !bytes.Equal(decoded, orig) || len(decoded) != int(x.desc.length) {
								t.Fatal(fmt.Sprint(x.desc.sha), err, origErr)
							}
							checks++
						}
					}
					handles.close()
					if checks != packed {
						t.Fatal("not all records independently checked", checks, packed)
					}
					t.Logf("LR788 %s validated=%d window=%d gap=%d byte_exact=true", cohort.name, checks, w, gap)
				}
			}
		})
	}
}
