package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeParquetFairRepack3926(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type page struct {
		Offset, Length int64
		SHA            string
	}
	type file struct {
		Group                    int
		Dictionary               bool
		Mode, Version, File, SHA string
		Bytes                    int64
		Pages                    []page
	}
	var receipt struct{ Files []file }
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3912/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &receipt))
	if len(receipt.Files) != 48 {
		t.Fatal("actual files")
	}
	base := os.Getenv("ZS3926_INPUT")
	if base == "" {
		t.Fatal("exact producer")
	}
	for start := 0; start < len(receipt.Files); start += 4 {
		files := receipt.Files[start : start+4]
		for _, explicit := range []bool{false, true} {
			t.Run(fmt.Sprintf("g%d-d%t-%s-page-%t", files[0].Group, files[0].Dictionary, files[0].Mode, explicit), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				path := t.TempDir()
				s, e := OpenStore(path)
				must(e)
				w, e := s.fileTreeNew()
				must(e)
				for _, p := range files {
					if p.Group != files[0].Group || p.Dictionary != files[0].Dictionary || p.Mode != files[0].Mode {
						t.Fatal("layout group")
					}
					input := filepath.Join(base, p.File)
					body, e := os.ReadFile(input)
					must(e)
					if int64(len(body)) != p.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != p.SHA {
						t.Fatal("source identity")
					}
					op := FileTreeOp{Op: "put", Path: "/" + p.Version + ".parquet"}
					if !explicit {
						op.File = input
					} else {
						b := s.newCASBatch()
						add := func(data []byte) {
							for len(data) > 0 {
								n := min(len(data), cdcMaxChunkSize)
								sum, e := b.Add(data[:n])
								must(e)
								op.Chunks = append(op.Chunks, FileTreePiece{SHA256: fmt.Sprintf("%x", sum), Length: int64(n)})
								data = data[n:]
							}
						}
						pages := slices.Clone(p.Pages)
						slices.SortFunc(pages, func(a, b page) int {
							if a.Offset < b.Offset {
								return -1
							}
							if a.Offset > b.Offset {
								return 1
							}
							return 0
						})
						var off int64
						for _, v := range pages {
							if v.Offset < off || v.Length <= 0 || v.Offset+v.Length > p.Bytes {
								t.Fatal("page geometry")
							}
							add(body[off:v.Offset])
							data := body[v.Offset : v.Offset+v.Length]
							if fmt.Sprintf("%x", sha256.Sum256(data)) != v.SHA {
								t.Fatal("page identity")
							}
							add(data)
							off = v.Offset + v.Length
						}
						add(body[off:])
						must(b.Flush())
						b.Abort()
					}
					must(w.Apply(&op))
				}
				root, e := w.Commit()
				must(e)
				must(w.Close())
				r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
				must(e)
				lengths := map[[32]byte]int64{}
				var logical, inline, extents int64
				for _, p := range files {
					f, e := r.Open("/" + p.Version + ".parquet")
					must(e)
					h := sha256.New()
					n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
					must(e)
					if n != p.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != p.SHA {
						t.Fatal("exact native file")
					}
					logical += n
					ex, e := r.st.view.extents(f.Info.Ino, 0, f.Info.Size)
					must(e)
					var covered int64
					for _, x := range ex {
						extents++
						covered += x.n
						if x.flags == ftInline {
							inline += x.n
						}
						x.chunks(func(h [32]byte, n int64) {
							if old, ok := lengths[h]; ok && old != n {
								t.Fatal("geometry")
							}
							lengths[h] = n
						})
					}
					if covered != p.Bytes {
						t.Fatal("unexpected sparse range")
					}
				}
				must(r.Close())
				s.sealSegments()
				before, e := s.Usage(UsageOptions{})
				must(e)
				if !before.Complete || before.Changed != 0 {
					t.Fatal("pre usage")
				}
				var beforePacked, beforeLoose int
				for h := range lengths {
					if _, ok := s.packLookup(h); ok {
						beforePacked++
					} else {
						beforeLoose++
					}
				}
				rr, e := s.reachabilityScan(false, nil)
				must(e)
				if !rr.OK() {
					t.Fatal(rr.Issues)
				}
				opt := defaultCompactOptions()
				opt.PackSmall = true
				opt.Compress = false
				opt.MinBytes = 0
				opt.TargetBytes = 4 << 20
				_, e = s.compactLive(rr.liveSet(), opt)
				must(e)
				s.sealSegments()
				rawUsage, e := s.Usage(UsageOptions{})
				must(e)
				if !rawUsage.Complete || rawUsage.Changed != 0 {
					t.Fatal("raw pack usage")
				}
				rr, e = s.reachabilityScan(false, nil)
				must(e)
				if !rr.OK() {
					t.Fatal(rr.Issues)
				}
				repacked, e := s.repack(&rr, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
				must(e)
				if repacked.PacksSelected == 0 {
					t.Fatal("no ordinary recompression selected")
				}
				t.Logf("actual fair rawAllocated=%d selected=%d rewritten=%d carriedRead=%d carriedWritten=%d", rawUsage.Allocated, repacked.PacksSelected, repacked.PacksRewritten, repacked.BytesRead, repacked.BytesWritten)
				var afterPacked, afterLoose int
				for h := range lengths {
					if _, ok := s.packLookup(h); ok {
						afterPacked++
					} else {
						afterLoose++
					}
				}

				var named, stored int64
				for h, n := range lengths {
					loc, ok := s.packLookup(h)
					var data []byte
					if ok {
						data, e = s.readPacked(h, loc)
						stored += int64(loc.stored)
					} else {
						data, e = s.readLoose(h)
						stored += int64(len(data))
					}
					must(e)
					if int64(len(data)) != n || sha256.Sum256(data) != h {
						t.Fatal("physical payload")
					}
					named += n
				}
				u, e := s.Usage(UsageOptions{})
				must(e)
				if !u.Complete || u.Changed != 0 {
					t.Fatal("usage incomplete")
				}
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
				must(s.Close())
				s, e = OpenStore(path)
				must(e)
				defer s.Close()
				r, e = s.FileTreeOpenReader(root.Tree, root.Gen)
				must(e)
				defer r.Close()
				for _, p := range files {
					f, e := r.Open("/" + p.Version + ".parquet")
					must(e)
					h := sha256.New()
					n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
					must(e)
					if n != p.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != p.SHA {
						t.Fatal("reopen byte exact")
					}
				}
				t.Logf("actual compaction beforeAllocated=%d beforePacked=%d beforeLoose=%d afterPacked=%d afterLoose=%d", before.Allocated, beforePacked, beforeLoose, afterPacked, afterLoose)
				t.Logf("actual native group=%d dict=%t mode=%s explicit=%t logical=%d namedChunks=%d namedRaw=%d packedStored=%d inline=%d extents=%d allocated=%d recordsLocal=%d coding=%d", files[0].Group, files[0].Dictionary, files[0].Mode, explicit, logical, len(lengths), named, stored, inline, extents, u.Allocated, u.Records.Local, u.Records.Coding)
			})
		}
	}
}
