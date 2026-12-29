package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestBacklogNativeORCStripeCompose4010(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type sourceFile struct {
		File, SHA string
		Bytes     int64
	}
	type span struct {
		Source      int
		Off, Length int64
		SHA         string
	}
	var receipt struct {
		Plans []struct {
			Codec                      string
			Sources                    []sourceFile
			Ranges                     []span
			Merged, MergedSHA, TailSHA string
			MergedBytes, BodyEnd       int64
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4010/out/plan.json")
	must(e)
	must(json.Unmarshal(b, &receipt))
	if len(receipt.Plans) != 2 {
		t.Fatal("plans")
	}
	for _, p := range receipt.Plans {
		for _, align := range []bool{false, true} {
			for _, mode := range []string{"ordinary", "compose"} {
				t.Run(fmt.Sprintf("%s-aligned%v-%s", p.Codec, align, mode), func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					must(e)
					defer s.Close()
					w, e := s.fileTreeNew()
					must(e)
					raws := make([][]byte, len(p.Sources))
					for i, x := range p.Sources {
						raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS4010_INPUT"), x.File))
						must(e)
						if int64(len(raw)) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.SHA {
							t.Fatal("source")
						}
						raws[i] = raw
						op := FileTreeOp{Op: "put", Path: "/" + x.File}
						if !align {
							op.Data = raw
						} else {
							cuts := []int64{0, int64(len(raw))}
							for _, r := range p.Ranges {
								if r.Source == i {
									cuts = append(cuts, r.Off, r.Off+r.Length)
								}
							}
							sort.Slice(cuts, func(i, j int) bool { return cuts[i] < cuts[j] })
							var off int64
							b := s.newCASBatch()
							for _, end := range cuts {
								if end < off || end > int64(len(raw)) {
									t.Fatal("source cut")
								}
								for off < end {
									n := findCDCBoundary(raw[off:end])
									if n <= 0 || int64(n) > end-off {
										t.Fatal("boundary")
									}
									h, e := b.Add(raw[off : off+int64(n)])
									must(e)
									op.Chunks = append(op.Chunks, FileTreePiece{SHA256: fmt.Sprintf("%x", h), Length: int64(n)})
									off += int64(n)
								}
							}
							must(b.Flush())
							b.Abort()
						}
						must(w.Apply(&op))
					}
					source, e := w.Commit()
					must(e)
					must(w.Close())
					s.sealSegments()
					before, e := s.Usage(UsageOptions{})
					must(e)
					if !before.Complete || before.Changed != 0 {
						t.Fatal("before usage")
					}
					merged, e := os.ReadFile(filepath.Join(os.Getenv("ZS4010_INPUT"), p.Merged))
					must(e)
					if int64(len(merged)) != p.MergedBytes || fmt.Sprintf("%x", sha256.Sum256(merged)) != p.MergedSHA || fmt.Sprintf("%x", sha256.Sum256(merged[p.BodyEnd:])) != p.TailSHA {
						t.Fatal("assembled control")
					}
					var srcBytes int64
					pos := int64(3)
					for _, r := range p.Ranges {
						b := raws[r.Source][r.Off : r.Off+r.Length]
						if fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA || !bytes.Equal(b, merged[pos:pos+r.Length]) {
							t.Fatal("source stripe proof")
						}
						srcBytes += r.Length
						pos += r.Length
					}
					if pos != p.BodyEnd {
						t.Fatal("body size")
					}
					var tree string
					var gen uint64
					var reused, copied int64
					if mode == "ordinary" {
						dst, e := s.fileTreeNew()
						must(e)
						op := FileTreeOp{Op: "put", Path: "/merged.orc", Data: merged}
						must(dst.Apply(&op))
						root, e := dst.Commit()
						must(e)
						must(dst.Close())
						tree, gen = root.Tree, root.Gen
					} else {
						q := ComposeRequest{Version: 3, Into: &ComposeInto{Tree: "new", Path: "/merged.orc"}, Size: &p.MergedBytes, SHA256: p.MergedSHA}
						for _, x := range p.Sources {
							q.Sources = append(q.Sources, ComposeSource{Tree: source.Tree, Generation: source.Gen, Commitment: fmt.Sprintf("%x", source.Commitment()), Path: "/" + x.File})
						}
						q.Ranges = append(q.Ranges, ComposeRange{Data: merged[:3]})
						for _, r := range p.Ranges {
							i, n := r.Source, r.Length
							q.Ranges = append(q.Ranges, ComposeRange{Source: &i, Offset: r.Off, Length: &n})
						}
						q.Ranges = append(q.Ranges, ComposeRange{Data: merged[p.BodyEnd:]})
						got, e := s.Compose(context.Background(), q)
						must(e)
						if got.ComposeIntoResult == nil || got.Size != p.MergedBytes {
							t.Fatal("compose result", got)
						}
						tree, gen = got.Tree, got.Generation
						reused, copied = got.Reused, got.Copied
						if reused+copied != srcBytes {
							t.Fatal("source accounting", reused, copied, srcBytes)
						}
					}
					s.sealSegments()
					after, e := s.Usage(UsageOptions{})
					must(e)
					if !after.Complete || after.Changed != 0 {
						t.Fatal("after usage")
					}
					verify := func(s *Store) {
						rd, e := s.FileTreeOpenReader(tree, gen)
						must(e)
						defer rd.Close()
						f, e := rd.Open("/merged.orc")
						must(e)
						h := sha256.New()
						n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
						must(e)
						if n != p.MergedBytes || fmt.Sprintf("%x", h.Sum(nil)) != p.MergedSHA {
							t.Fatal("merged native read")
						}
						old, e := s.FileTreeOpenReader(source.Tree, source.Gen)
						must(e)
						defer old.Close()
						for _, x := range p.Sources {
							f, e := old.Open("/" + x.File)
							must(e)
							h := sha256.New()
							n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
							must(e)
							if n != x.Bytes || fmt.Sprintf("%x", h.Sum(nil)) != x.SHA {
								t.Fatal("original immutable")
							}
						}
					}
					verify(s)
					z, e := s.Verify(true)
					must(e)
					if !z.OK() {
						t.Fatal(z.Issues)
					}
					must(s.Close())
					s, e = OpenStore(dir)
					must(e)
					defer s.Close()
					verify(s)
					t.Logf("actual ORC %s aligned=%v mode=%s stripeSource=%d reused=%d copied=%d newLiteral=%d before=%d after=%d growth=%d", p.Codec, align, mode, srcBytes, reused, copied, p.MergedBytes-srcBytes, before.Allocated, after.Allocated, after.Allocated-before.Allocated)
				})
			}
		}
	}
}
