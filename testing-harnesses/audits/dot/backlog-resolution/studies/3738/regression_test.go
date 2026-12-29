package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

type sparseInterior3656 struct {
	lo, hi  uint64
	pattern [4]byte
}

func coalesceAndroidFill3656(spans []androidSparseSpan) []androidSparseSpan {
	out := make([]androidSparseSpan, 0, len(spans))
	for _, x := range spans {
		if n := len(out); n > 0 && x.kind == 0xcac2 && out[n-1].kind == x.kind && out[n-1].end == x.start && out[n-1].fill == x.fill {
			out[n-1].end = x.end
		} else {
			out = append(out, x)
		}
	}
	return out
}
func stageSparseInteriors3656(w *VolumeWriter, spans []androidSparseSpan) (st VolumeCommitStats, mapped int64, calls int, err error) {
	geo := w.view.geo
	bs := geo.block()
	var interior []sparseInterior3656
	for _, x := range spans {
		if x.kind != 0xcac2 || x.fill == ([4]byte{}) {
			continue
		}
		lo, hi := (x.start+bs-1)/bs, x.end/bs
		if lo < hi {
			interior = append(interior, sparseInterior3656{uint64(lo), uint64(hi), x.fill})
			mapped += (hi - lo) * bs
		}
	}
	if len(interior) == 0 {
		return
	}
	k := w.s.newVolSink(256<<10, &st)
	defer k.abort()
	patterns := map[[4]byte][32]byte{}
	chunkLen := max(int64(64<<10), bs)
	for _, x := range interior {
		if _, ok := patterns[x.pattern]; !ok {
			body := bytes.Repeat(x.pattern[:], int(chunkLen/4))
			sum := sha256.Sum256(body)
			if err = k.put(sum, body, false); err != nil {
				return
			}
			patterns[x.pattern] = sum
		}
	}
	per := uint64(chunkLen / bs)
	type key struct {
		level   int
		pattern [4]byte
	}
	full := map[key]volChild{}
	var build func(int, uint64) (volChild, error)
	build = func(level int, base uint64) (volChild, error) {
		calls++
		span := geo.span(level)
		end := base + span
		first := sort.Search(len(interior), func(i int) bool { return interior[i].hi > base })
		if first == len(interior) || interior[first].lo >= end {
			return volChild{}, nil
		}
		f := interior[first]
		covered := f.lo <= base && f.hi >= end
		fk := key{level, f.pattern}
		if covered {
			if v, ok := full[fk]; ok {
				return v, nil
			}
		}
		node := &volNode{geo: geo, level: level, leaf: level == 0}
		var n uint64
		if node.leaf {
			for _, x := range interior[first:] {
				if x.lo >= end {
					break
				}
				lo, hi := max(base, x.lo), min(end, x.hi)
				for pos := lo; pos < hi; {
					take := min(per, hi-pos)
					node.rows = volAppendRow(node.rows, volRow{start: pos - base, n: take, sum: patterns[x.pattern], clen: uint32(chunkLen), kind: volData, log: geo.blockLog})
					n += take
					pos += take
				}
			}
		} else {
			cs := geo.span(level - 1)
			for slot := 0; slot < geo.fan(); slot++ {
				x, e := build(level-1, base+uint64(slot)*cs)
				if e != nil {
					return volChild{}, e
				}
				if x.ref.n > 0 {
					node.kids = append(node.kids, volKid{slot: slot, volChild: x})
					n += x.data
				}
			}
		}
		if n == 0 {
			return volChild{}, nil
		}
		body := node.encode()
		ref := volRef{sum: sha256.Sum256(body), n: uint32(len(body)), level: uint8(level)}
		if _, e := parseVolNode(body, geo, level); e != nil {
			return volChild{}, e
		}
		if e := k.put(ref.sum, body, true); e != nil {
			return volChild{}, e
		}
		result := volChild{ref: ref, data: n}
		if covered {
			if n != span {
				return volChild{}, errRepMismatch
			}
			full[fk] = result
		}
		return result, nil
	}
	level := 0
	for geo.span(level) < geo.blocks(w.size) {
		level++
	}
	root, e := build(level, 0)
	if e != nil {
		err = e
		return
	}
	if root.data*uint64(bs) != uint64(mapped) {
		err = errRepMismatch
		return
	}
	if err = k.flush(); err != nil {
		return
	}
	w.s.vols.mu.Lock()
	w.view.tree = root
	w.capRefs = []volRef{root.ref}
	w.folded = true
	w.s.vols.mu.Unlock()
	return
}
func TestBacklogNativeGiantRepeatArchive3738(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3654/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Path   string
		WireSHA      string `json:"wire_sha"`
		ExpectedSHA  string `json:"expected_full_sha"`
		ExternalFull bool   `json:"external_full"`
		Logical      int64
	}
	if e = json.Unmarshal(b, &rows); e != nil || len(rows) != 2 {
		t.Fatal(e)
	}
	for _, p := range rows {
		if p.ExternalFull {
			continue
		}
		for _, bs := range []int{4096, 65536} {
			t.Run(fmt.Sprintf("%s-%d", p.Name, bs), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				wire, e := os.ReadFile(p.Path)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(wire)) != p.WireSHA {
					t.Fatal("actual source sparse wire")
				}
				input := func(s *Store) *VolumeRoot {
					w, e := s.volumeCreateWriter(int64(len(wire)), VolumeGeometry{})
					must(e)
					defer w.Close()
					_, e = w.WriteAt(wire, 0)
					must(e)
					r, e := w.Commit()
					must(e)
					return r
				}
				sourceDir := t.TempDir()
				s, e := OpenStore(sourceDir)
				must(e)
				defer s.Close()
				src := input(s)
				r, e := s.VolumeOpenReader(src.Volume, src.Gen)
				must(e)
				defer r.Close()
				v, e := OpenAndroidSparse(r, r.Size(), 0, int64(len(wire)))
				must(e)
				oracle, e := OpenAndroidSparse(bytes.NewReader(wire), int64(len(wire)), 0, int64(len(wire)))
				must(e)

				if v.logical != p.Logical {
					t.Fatal("actual sparse geometry")
				}
				spans := coalesceAndroidFill3656(v.spans)
				w, e := s.volumeCreateWriter(v.logical, VolumeGeometry{Block: bs})
				must(e)
				defer w.Close()
				var a, z runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				start := time.Now()
				var staging VolumeCommitStats
				var mapped, delegated int64
				var calls int
				func() { defer s.beginOp()(); staging, mapped, calls, e = stageSparseInteriors3656(w, spans); must(e) }()
				x := s.rootSources()
				defer x.held.close()
				in, e := x.open(ComposeSource{Volume: src.Volume, Generation: src.Gen})
				must(e)
				for _, span := range spans {
					switch span.kind {
					case 0xcac1:
						must(w.compose(x, span.start, in, v.offset+span.physical, span.end-span.start))
					case 0xcac2:
						if span.fill == ([4]byte{}) {
							continue
						}
						lo, hi := (span.start+int64(bs)-1)/int64(bs)*int64(bs), span.end/int64(bs)*int64(bs)
						var parts [][2]int64
						if lo >= hi {
							parts = append(parts, [2]int64{span.start, span.end})
						} else {
							parts = append(parts, [2]int64{span.start, lo}, [2]int64{hi, span.end})
						}
						for _, part := range parts {
							if part[0] >= part[1] {
								continue
							}
							buf := bytes.Repeat(span.fill[:], int((part[1]-part[0])/4))
							n, e := w.WriteAt(buf, part[0])
							must(e)
							if n != len(buf) {
								t.Fatal("boundary write")
							}
							delegated += int64(n)
						}
					}
				}
				verify := func(read func([]byte, int64) (int, error)) {
					for _, sp := range spans {
						for _, at := range []int64{max(0, sp.start-9), sp.start, min(sp.end-1, sp.start+int64(bs)), max(sp.start, sp.end-9)} {
							if at >= v.logical {
								continue
							}
							n := min(int64(8193), v.logical-at)
							got, want := make([]byte, n), make([]byte, n)
							g, e := read(got, at)
							if e != nil && e != io.EOF {
								t.Fatal(e)
							}
							h, e := oracle.ReadAt(want, at)
							if e != nil && e != io.EOF {
								t.Fatal(e)
							}
							if g != len(got) || h != len(want) || !bytes.Equal(got, want) {
								t.Fatal("mixed graft boundary exact", at)
							}
						}
					}
				}
				verify(w.ReadAt)
				if !p.ExternalFull {
					runtime.ReadMemStats(&z)
					t.Logf("actual virtual4TiB uncommitted selected exact source spans=%d coalesced=%d native blocks=%d mapped=%d delegated=%d unique data=%d map=%d calls=%d named=%d copied=%d wall=%s allocated=%d", len(v.spans), len(spans), bs, mapped, delegated, staging.BlockBytes, staging.NodeBytes, calls, x.named, x.copied, time.Since(start), z.TotalAlloc-a.TotalAlloc)
					out, e := w.Commit()
					must(e)
					must(w.Close())
					must(r.Close())
					x.held.close()
					must(s.VolumeDelete(src.Volume))
					must(s.Close())
					s, e = OpenStore(sourceDir)
					must(e)
					defer s.Close()
					rd, e := s.VolumeOpenReader(out.Volume, out.Gen)
					must(e)
					verify(rd.ReadAt)
					must(rd.Close())
					vr, e := s.Verify(true)
					must(e)
					if !vr.OK() {
						t.Fatal("giant native deep physical graph after source retirement", vr)
					}
					// Verify compact eligibility against this actual committed
					// root before invoking archive creation. Never run dense fallback on a giant root.
					actual, e := s.VolumeOpenReader(out.Volume, out.Gen)
					must(e)
					periods, e := archiveVolumePeriods(actual)
					must(e)
					if !archiveVolumeRepeatEligible(periods) {
						t.Fatal("actual giant committed root is not eligible")
					}
					must(actual.Close())
					var archive bytes.Buffer
					st, e := writeArchive(s, nil, []archiveRoot{{Kind: "volume", ID: out.Volume, Generation: out.Gen}}, &archive, archiveOptions{codec: archGzip, workers: 1})
					must(e)
					if archive.Len() > 8<<20 || st.Records > 1024 || len(st.Roots) != 1 || st.Roots[0].PortableMap != archiveVolumeRepeatMap {
						t.Fatal("giant archive expanded or wrong feature", st)
					}
					dir := t.TempDir()
					path := filepath.Join(dir, "giant.zsa")
					must(os.WriteFile(path, archive.Bytes(), 0600))
					vfy, e := verifyArchives([]string{path})
					must(e)
					if len(vfy) != 1 || vfy[0].Status != "verified" {
						t.Fatal("giant native archive verification")
					}
					from, e := openBundles([]string{path}, false)
					must(e)
					ar, e := from.VolumeOpenReader(out.Volume, out.Gen)
					must(e)
					verify(ar.ReadAt)
					must(ar.Close())
					closeBundles(from)
					// Independently run the shipped portable range reader against the actual archive,
					// only selected source-wire oracle slices, never a giant full extraction.
					var probes []struct {
						At  int64
						N   int
						SHA string
					}
					for _, sp := range spans {
						for _, at := range []int64{max(0, sp.start-9), sp.start, min(sp.end-1, sp.start+int64(bs)), max(sp.start, sp.end-9)} {
							if at >= v.logical {
								continue
							}
							n := min(int64(8193), v.logical-at)
							buf := make([]byte, n)
							got, e := oracle.ReadAt(buf, at)
							if e != nil && e != io.EOF {
								t.Fatal(e)
							}
							if got != len(buf) {
								t.Fatal("oracle")
							}
							probes = append(probes, struct {
								At  int64
								N   int
								SHA string
							}{at, int(n), fmt.Sprintf("%x", sha256.Sum256(buf))})
						}
					}
					expect, e := json.Marshal(probes)
					must(e)
					manifest := filepath.Join(dir, "probes.json")
					must(os.WriteFile(manifest, expect, 0600))
					reader := filepath.Join(dir, "reader.py")
					must(os.WriteFile(reader, []byte(archiveReader), 0600))
					check := exec.Command("python3", "/tmp/zs-resume/studies/3738/portable.py", reader, path, manifest)
					result, e := check.CombinedOutput()
					if e != nil {
						t.Fatalf("actual portable bounded archive read %v %s", e, result)
					}
					t.Logf("actual committed and source-retired giant archive logical=%d physical=%d records=%d compact rows=%d portable=%s", p.Logical, archive.Len(), st.Records, len(periods), result)

					return
				}
				out, e := w.Commit()
				must(e)
				must(w.Close())
				runtime.ReadMemStats(&z)
				t.Logf("actual mixed native graft blocks=%d mapped=%d delegated=%d unique data=%d map=%d calls=%d named=%d copied=%d wall=%s allocated=%d", bs, mapped, delegated, staging.BlockBytes, staging.NodeBytes, calls, x.named, x.copied, time.Since(start), z.TotalAlloc-a.TotalAlloc)
				must(r.Close())
				x.held.close()
				must(s.VolumeDelete(src.Volume))
				rr, e := s.VolumeOpenReader(out.Volume, out.Gen)
				must(e)
				defer rr.Close()
				h := sha256.New()
				_, e = io.Copy(h, io.NewSectionReader(rr, 0, p.Logical))
				must(e)
				if fmt.Sprintf("%x", h.Sum(nil)) != p.ExpectedSHA {
					t.Fatal("native graft actual full external source retired")
				}
				must(rr.Close())
				check, e := s.Verify(true)
				must(e)
				if !check.OK() {
					t.Fatal("native graft deep after retirement")
				}
				stock, e := OpenStore(t.TempDir())
				must(e)
				defer stock.Close()
				si := input(stock)
				runtime.GC()
				runtime.ReadMemStats(&a)
				start = time.Now()
				base, e := stock.VolumeImportAndroidSparse(context.Background(), si.Volume, si.Gen, 0, int64(len(wire)), VolumeGeometry{Block: bs}, p.ExpectedSHA)
				must(e)
				runtime.ReadMemStats(&z)
				t.Logf("actual incumbent normal direct import blocks=%d full SHA=%s named=%d copied=%d wall=%s allocated=%d (incumbent includes full SHA; graft separate full proof)", bs, base.SHA256, base.NamedBytes, base.CopiedBytes, time.Since(start), z.TotalAlloc-a.TotalAlloc)
				if base.SHA256 != p.ExpectedSHA {
					t.Fatal("stock expected SHA")
				}
			})
		}
	}
}
