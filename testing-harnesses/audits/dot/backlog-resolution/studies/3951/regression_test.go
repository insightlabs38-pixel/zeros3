package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func smallGearCut3951(d []byte, target, minimum int) int {
	d = d[:min(len(d), cdcMaxChunkSize)]
	var h uint64
	for i, b := range d {
		h = h<<1 + gearTable[b]
		n := i + 1
		if n < minimum {
			continue
		}
		mask := uint64((1 << 15) - 1)
		if n >= target {
			mask = (1 << 14) - 1
		}
		if h&mask == 0 {
			return n
		}
	}
	return len(d)
}
func smallAECut3951(d []byte, h int) int {
	d = d[:min(len(d), cdcMaxChunkSize)]
	var high byte
	at := 0
	for i, b := range d {
		if b > high {
			high = b
			at = i
		}
		if i == at+h {
			return i + 1
		}
	}
	return len(d)
}
func TestBacklogNativeSmallChunkPhysical3951(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type file struct {
		File, SHA, Version, Mode, Method string
		Size, Bytes                      int64
		Dictionary                       bool
	}
	type panel struct {
		Name  string
		Files []file
	}
	var panels []panel
	for _, study := range []string{"3932", "3946"} {
		var receipt struct{ Files []file }
		raw, e := os.ReadFile("/tmp/zs-resume/studies/" + study + "/out/result.json")
		must(e)
		must(json.Unmarshal(raw, &receipt))
		x := panel{Name: study}
		for _, f := range receipt.Files {
			if study == "3932" {
				f.Bytes = f.Size
				f.Version = f.Mode
			} else if f.Method != "key" || !f.Dictionary || f.Mode != "cdc2" {
				continue
			}
			x.Files = append(x.Files, f)
		}
		if len(x.Files) != 4 {
			t.Fatal("actual independent files", study)
		}
		panels = append(panels, x)
	}
	base := os.Getenv("ZS3951_INPUT")
	if base == "" {
		t.Fatal("actual producer")
	}
	for _, p := range panels {
		files := p.Files
		corpusName := p.Name
		for _, mode := range []string{"ordinary", "stock-explicit", "gear32k", "gear-matched38k", "ae32k"} {
			t.Run(p.Name+"-"+mode, func(t *testing.T) {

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

					input := filepath.Join(base, corpusName, p.File)
					body, e := os.ReadFile(input)
					must(e)
					if int64(len(body)) != p.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != p.SHA {
						t.Fatal("source identity")
					}
					op := FileTreeOp{Op: "put", Path: "/" + p.Version + ".parquet"}
					if mode == "ordinary" {
						op.File = input
					} else {
						b := s.newCASBatch()
						for len(body) > 0 {
							n := 0
							switch mode {
							case "stock-explicit":
								n = findCDCBoundary(body)
							case "gear32k":
								n = smallGearCut3951(body, 32768, 8192)
							case "gear-matched38k":
								n = smallGearCut3951(body, 47104, 11776)
							case "ae32k":
								n = smallAECut3951(body, 32512)
							}
							if n <= 0 || n > len(body) || n > cdcMaxChunkSize {
								t.Fatal("chunk cut")
							}
							sum, e := b.Add(body[:n])
							must(e)
							op.Chunks = append(op.Chunks, FileTreePiece{SHA256: fmt.Sprintf("%x", sum), Length: int64(n)})
							body = body[n:]
						}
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
				t.Logf("actual native corpus=%s mode=%s logical=%d namedChunks=%d namedRaw=%d packedStored=%d inline=%d extents=%d allocated=%d recordsLocal=%d coding=%d", corpusName, mode, logical, len(lengths), named, stored, inline, extents, u.Allocated, u.Records.Local, u.Records.Coding)
			})
		}
	}
}
