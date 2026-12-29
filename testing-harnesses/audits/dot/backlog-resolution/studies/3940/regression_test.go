package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeHistoricalProofCache3940(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type span struct {
		Offset, Length int64
		SHA            string
	}
	var p struct {
		Files []struct {
			File, SHA string
			Size      int64
		}
		Results []struct {
			File   string
			Ranges []span
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3932/out/result.json")
	must(e)
	must(json.Unmarshal(b, &p))
	if len(p.Files) != 4 || len(p.Results) != 28 {
		t.Fatal("actual files/query scopes")
	}
	fixtures, out := os.Getenv("ZS3940_INPUT"), os.Getenv("ZS3940_OUTPUT")
	if fixtures == "" || out == "" {
		t.Fatal("fixture directory")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	type frame struct {
		root      *FileTreeRoot
		raw       []byte
		prefixLen int
		q         []FileTreeProofRange
		selected  int64
		spans     []span
		index     int
	}
	var frames []frame
	var root *FileTreeRoot
	for g, pin := range p.Files {
		if g > 0 {
			w, e = s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
		}
		path := filepath.Join(fixtures, pin.File)
		raw, e := os.ReadFile(path)
		must(e)
		if int64(len(raw)) != pin.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != pin.SHA {
			t.Fatal("source identity")
		}
		f, e := w.OpenFile("/history.db", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(raw, 0)
		must(e)
		if n != len(raw) {
			t.Fatal("short write")
		}
		must(f.Close())
		private := filepath.Join(t.TempDir(), pin.File)
		must(os.WriteFile(private, raw, 0600))
		must(os.Remove(private))
		root, e = w.Commit()
		must(e)
		must(w.Close())
		for i, c := range p.Results {
			if c.File != pin.File {
				continue
			}
			f := frame{root: root, spans: c.Ranges, index: i}
			for _, r := range c.Ranges {
				f.q = append(f.q, FileTreeProofRange{"/history.db", r.Offset, r.Length})
				f.selected += r.Length
			}
			prefix, e := ftProofRequest(f.q, 32<<20, f.selected)
			must(e)
			f.prefixLen = len(prefix)
			f.raw, e = s.FileTreeRangeProof(root.Tree, root.Gen, f.q, 32<<20, f.selected)
			must(e)
			frames = append(frames, f)
		}
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.FileTreeDelete(root.Tree))
	if len(frames) != 28 {
		t.Fatal("query frames")
	}
	for _, limit := range []int64{1 << 20, 4 << 20, 16 << 20} {
		for _, carry := range []bool{false, true} {
			var sender, receiver *FileTreeProofCache
			var previous *FileTreeRoot
			var total, selected, peak, baseline int64
			for _, f := range frames {
				if previous == nil || previous.Gen != f.root.Gen {
					if previous == nil || !carry {
						sender, e = NewFileTreeProofCache(f.root.Tree, f.root.Gen, f.root.commit, limit)
						must(e)
						receiver, e = NewFileTreeProofCache(f.root.Tree, f.root.Gen, f.root.commit, limit)
						must(e)
					} else {
						original := receiver
						before := original.RetainedBytes()
						sender, e = sender.ForGeneration(f.root.Gen, f.root.commit)
						must(e)
						receiver, e = receiver.ForGeneration(f.root.Gen, f.root.commit)
						must(e)
						if original.gen != previous.Gen || original.commit != previous.commit || original.RetainedBytes() != before || receiver.RetainedBytes() != before {
							t.Fatal("retarget mutated original")
						}
						if _, _, e = EncodeFileTreeProofDelta(original, f.q, f.raw, 32<<20, 32<<20, f.selected); e == nil {
							t.Fatal("old root accepts new proof")
						}
						if _, e = original.ForGeneration(original.gen, f.root.commit); e == nil {
							t.Fatal("changed commitment at same generation")
						}
					}
				}
				delta, sc, e := EncodeFileTreeProofDelta(sender, f.q, f.raw, 32<<20, 32<<20, f.selected)
				must(e)
				wire, e := EncodeRangeProofTransport(delta, 32<<20, int64(len(delta)))
				must(e)
				body, e := DecodeRangeProofTransport(wire, int64(len(wire)), int64(len(delta)))
				must(e)
				got, rc, e := VerifyFileTreeProofDelta(receiver, f.q, body, 32<<20, 32<<20, f.selected)
				must(e)
				if previous != nil && previous.Gen != f.root.Gen {
					wrong, e := NewFileTreeProofCache(previous.Tree, previous.Gen, previous.commit, limit)
					must(e)
					if _, _, e = VerifyFileTreeProofDelta(wrong, f.q, body, 32<<20, 32<<20, f.selected); e == nil {
						t.Fatal("old verifier accepted new proof")
					}
				}

				if len(got) != len(f.spans) {
					t.Fatal("scope")
				}
				for j, v := range got {
					r := f.spans[j]
					if !v.Found || int64(len(v.Data)) != r.Length || fmt.Sprintf("%x", sha256.Sum256(v.Data)) != r.SHA {
						t.Fatal("verified source ranges")
					}
					if limit == 4<<20 && carry {
						must(os.WriteFile(filepath.Join(out, fmt.Sprintf("%d-%d.bin", f.index, j)), v.Data, 0600))
					}
				}
				sender, receiver = sc, rc
				peak = max(peak, sender.RetainedBytes())
				if sender.RetainedBytes() != receiver.RetainedBytes() || peak > limit {
					t.Fatal("cache bound")
				}
				full, e := EncodeRangeProofTransport(f.raw, 32<<20, int64(len(f.raw)))
				must(e)
				baseline += int64(len(full))
				total += int64(len(wire))
				selected += f.selected
				previous = f.root
			}
			t.Logf("actual historical sqlite cap=%d explicit carry=%t scopes=%d selected=%d standalone=%d cachedWrapped=%d peak=%d", limit, carry, len(frames), selected, baseline, total, peak)
		}
	}
}
