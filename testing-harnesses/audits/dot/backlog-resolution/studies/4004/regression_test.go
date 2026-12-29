package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestBacklogNativeORCDeclaredCuts4004(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type layout struct {
		File, SHA, Codec             string
		Bytes, Target, Rows, Stripes int
		StripeCuts                   []int
		StreamSpans, ProjectionSpans [][2]int
	}
	var r struct{ Producer []layout }
	b, e := os.ReadFile("/tmp/zs-resume/studies/4003/out/result.json")
	must(e)
	must(json.Unmarshal(b, &r))
	if len(r.Producer) != 12 {
		t.Fatal("producer count")
	}
	for _, codec := range []string{"uncompressed", "zstd"} {
		for _, target := range []int{262144, 1048576} {
			var files []layout
			for _, f := range r.Producer {
				if f.Codec == codec && f.Target == target {
					files = append(files, f)
				}
			}
			if len(files) != 3 {
				t.Fatal("history")
			}
			for _, mode := range []string{"ordinary", "stripe-large16K", "all-streams"} {
				t.Run(fmt.Sprintf("%s-%d-%s", codec, target, mode), func(t *testing.T) {
					path := t.TempDir()
					s, e := OpenStore(path)
					must(e)
					defer s.Close()
					w, e := s.fileTreeNew()
					must(e)
					for _, f := range files {
						raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS4004_INPUT"), f.File))
						must(e)
						if len(raw) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != f.SHA {
							t.Fatal("producer SHA")
						}
						op := FileTreeOp{Op: "put", Path: "/" + f.File}
						if mode == "ordinary" {
							op.Data = raw
						} else {
							cuts := []int{0, len(raw)}
							cuts = append(cuts, f.StripeCuts...)
							for _, span := range f.StreamSpans {
								if mode == "all-streams" || span[1] >= 16<<10 {
									cuts = append(cuts, span[0], span[0]+span[1])
								}
							}
							sort.Ints(cuts)
							var off int
							b := s.newCASBatch()
							for _, end := range cuts {
								if end < off || end > len(raw) {
									t.Fatal("cut geometry")
								}
								for off < end {
									n := findCDCBoundary(raw[off:end])
									if n <= 0 || n > end-off || n > cdcMaxChunkSize {
										t.Fatal("boundary")
									}
									sum, e := b.Add(raw[off : off+n])
									must(e)
									op.Chunks = append(op.Chunks, FileTreePiece{SHA256: fmt.Sprintf("%x", sum), Length: int64(n)})
									off += n
								}
							}
							if off != len(raw) {
								t.Fatal("coverage")
							}
							must(b.Flush())
							b.Abort()
						}
						must(w.Apply(&op))
					}
					root, e := w.Commit()
					must(e)
					must(w.Close())
					readback := func(s *Store, measure bool) (map[[32]byte]int64, int64, int64) {
						rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
						must(e)
						defer rd.Close()
						lengths := map[[32]byte]int64{}
						var refs, project int64
						for _, v := range files {
							f, e := rd.Open("/" + v.File)
							must(e)
							h := sha256.New()
							n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
							must(e)
							if n != int64(v.Bytes) || fmt.Sprintf("%x", h.Sum(nil)) != v.SHA {
								t.Fatal("native full bytes")
							}
							raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS4004_INPUT"), v.File))
							must(e)
							for _, p := range v.ProjectionSpans {
								got := make([]byte, p[1])
								n, e := f.ReadAt(got, int64(p[0]))
								if n != len(got) || e != nil && e != io.EOF || !bytes.Equal(got, raw[p[0]:p[0]+p[1]]) {
									t.Fatal("native selected bytes")
								}
								project += int64(n)
							}
							if measure {
								ex, e := rd.st.view.extents(f.Info.Ino, 0, f.Info.Size)
								must(e)
								var cover int64
								for _, x := range ex {
									cover += x.n
									x.chunks(func(h [32]byte, n int64) {
										refs++
										if old, ok := lengths[h]; ok && old != n {
											t.Fatal("length")
										}
										lengths[h] = n
									})
								}
								if cover != int64(v.Bytes) {
									t.Fatal("extent coverage")
								}
							}
						}
						return lengths, refs, project
					}
					lengths, refs, project := readback(s, true)
					s.sealSegments()
					before, e := s.Usage(UsageOptions{})
					must(e)
					check, e := s.reachabilityScan(false, nil)
					must(e)
					if !check.OK() {
						t.Fatal(check.Issues)
					}
					opt := defaultCompactOptions()
					opt.PackSmall = true
					opt.Compress = false
					opt.MinBytes = 0
					opt.TargetBytes = 4 << 20
					_, e = s.compactLive(check.liveSet(), opt)
					must(e)
					s.sealSegments()
					rawUsage, e := s.Usage(UsageOptions{})
					must(e)
					check, e = s.reachabilityScan(false, nil)
					must(e)
					if !check.OK() {
						t.Fatal(check.Issues)
					}
					_, e = s.repack(&check, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
					must(e)
					var named, stored int64
					for h, n := range lengths {
						var p []byte
						if loc, ok := s.packLookup(h); ok {
							p, e = s.readPacked(h, loc)
							stored += int64(loc.stored)
						} else {
							p, e = s.readLoose(h)
							stored += int64(len(p))
						}
						must(e)
						if int64(len(p)) != n || sha256.Sum256(p) != h {
							t.Fatal("stored proof")
						}
						named += n
					}
					u, e := s.Usage(UsageOptions{})
					must(e)
					if !before.Complete || !rawUsage.Complete || !u.Complete || u.Changed != 0 {
						t.Fatal("usage")
					}
					deep, e := s.Verify(true)
					must(e)
					if !deep.OK() {
						t.Fatal(deep.Issues)
					}
					must(s.Close())
					s, e = OpenStore(path)
					must(e)
					defer s.Close()
					_, _, p := readback(s, false)
					if p != project {
						t.Fatal("reopen projection")
					}
					t.Logf("actual %s %d %s named=%d refs=%d unique=%d storedPayload=%d allocatedInitial=%d allocatedRaw=%d allocatedCompressed=%d selectedExact=%d records=%d", codec, target, mode, named, refs, len(lengths), stored, before.Allocated, rawUsage.Allocated, u.Allocated, project, u.Records.Local)
				})
			}
		}
	}
}
