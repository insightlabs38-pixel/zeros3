package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeProofCacheOwnership3927(t *testing.T) {
	c := &FileTreeProofCache{limit: 100, items: map[[32]byte]*ftProofCacheEntry{}}
	data := []byte("private body")
	id := sha256.Sum256(data)
	c.put(id, data)
	data[0] = 'x'
	if string(c.get(id)) != "private body" {
		t.Fatal("retained body aliases caller")
	}
	n := c.clone()
	other := bytes.Repeat([]byte{42}, 100)
	n.put(sha256.Sum256(other), other)
	if c.RetainedBytes() != 12 || string(c.get(id)) != "private body" || n.RetainedBytes() != 100 || n.get(id) != nil {
		t.Fatal("old snapshot mutated")
	}
}
func TestBacklogNativeProofCache3927(t *testing.T) {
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
	type pin struct {
		File, SHA string
		Size      int64
	}
	type scope struct {
		File   string
		Ranges []span `json:"source_ranges"`
	}
	var arp []pin
	var arc []scope
	b, e := os.ReadFile("/tmp/zs-resume/studies/3909/out/producer.json")
	must(e)
	must(json.Unmarshal(b, &arp))
	b, e = os.ReadFile("/tmp/zs-resume/studies/3909/out/result.json")
	must(e)
	must(json.Unmarshal(b, &arc))
	var sql struct {
		Files   []pin
		Results []struct {
			File   string
			Ranges []span
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3919/out/result.json")
	must(e)
	must(json.Unmarshal(b, &sql))
	var sqc []scope
	for _, x := range sql.Results {
		sqc = append(sqc, scope{File: x.File, Ranges: x.Ranges})
	}
	for _, a := range []struct {
		name, dir string
		pins      []pin
		cases     []scope
	}{{"parquet", os.Getenv("ZS3927_ARROW"), arp, arc}, {"sqlite", os.Getenv("ZS3927_SQL"), sql.Files, sqc}} {
		t.Run(a.name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			w, e := s.fileTreeNew()
			must(e)
			for _, p := range a.pins {
				sourcePath := filepath.Join(a.dir, p.File)
				raw, e := os.ReadFile(sourcePath)
				must(e)
				path := filepath.Join(t.TempDir(), p.File)
				must(os.WriteFile(path, raw, 0600))
				must(e)
				if int64(len(raw)) != p.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA {
					t.Fatal("source")
				}
				f, e := w.OpenFile("/"+p.File, os.O_CREATE|os.O_WRONLY, 0600)
				must(e)
				n, e := f.WriteAt(raw, 0)
				must(e)
				if n != len(raw) {
					t.Fatal("short write")
				}
				must(f.Close())
				must(os.Remove(path))
			}
			root, e := w.Commit()
			must(e)
			must(w.Close())
			type frame struct {
				raw       []byte
				prefixLen int
				q         []FileTreeProofRange
				selected  int64
				spans     []span
			}
			var frames []frame
			var rawTotal, oldWrapped, logical int64
			for _, c := range a.cases {
				f := frame{spans: c.Ranges}
				for _, r := range c.Ranges {
					f.q = append(f.q, FileTreeProofRange{"/" + c.File, r.Offset, r.Length})
					f.selected += r.Length
				}
				prefix, e := ftProofRequest(f.q, 32<<20, f.selected)
				must(e)
				f.prefixLen = len(prefix)
				f.raw, e = s.FileTreeRangeProof(root.Tree, root.Gen, f.q, 32<<20, f.selected)
				must(e)
				wire, e := EncodeRangeProofTransport(f.raw, 32<<20, int64(len(f.raw)))
				must(e)
				oldWrapped += int64(len(wire))
				rawTotal += int64(len(f.raw))
				logical += f.selected
				frames = append(frames, f)
			}
			z, e := s.Verify(true)
			must(e)
			if !z.OK() {
				t.Fatal(z.Issues)
			}
			must(s.FileTreeDelete(root.Tree))

			for _, cap := range []int64{0, 256 << 10, 1 << 20, 4 << 20, 16 << 20} {
				sender, e := NewFileTreeProofCache(root.Tree, root.Gen, root.commit, cap)
				must(e)
				receiver, e := NewFileTreeProofCache(root.Tree, root.Gen, root.commit, cap)
				must(e)
				var deltaTotal, wrappedTotal, peak int64
				missingChecked := false
				for idx, f := range frames {
					oldS, oldR := sender.RetainedBytes(), receiver.RetainedBytes()
					delta, ns, e := EncodeFileTreeProofDelta(sender, f.q, f.raw, int64(len(f.raw)), 32<<20, f.selected)
					must(e)
					if sender.RetainedBytes() != oldS {
						t.Fatal("sender mutated")
					}
					wire, e := EncodeRangeProofTransport(delta, 32<<20, int64(len(delta)))
					must(e)
					expanded, e := DecodeRangeProofTransport(wire, int64(len(wire)), int64(len(delta)))
					must(e)
					raw, checked, e := ftProofDeltaEnvelope(receiver, f.q, expanded, int64(len(f.raw)), int64(len(delta)), f.selected, false)
					must(e)
					if !bytes.Equal(raw, f.raw) {
						t.Fatal("exact canonical proof bytes")
					}
					got, nr, e := VerifyFileTreeProofDelta(receiver, f.q, expanded, int64(len(f.raw)), int64(len(delta)), f.selected)
					must(e)
					if receiver.RetainedBytes() != oldR || nr.RetainedBytes() != checked.RetainedBytes() {
						t.Fatal("receiver mutated or mismatch")
					}
					if len(delta) < len(f.raw) && !missingChecked {
						empty, e := NewFileTreeProofCache(root.Tree, root.Gen, root.commit, cap)
						must(e)
						if _, next, e := VerifyFileTreeProofDelta(empty, f.q, expanded, int64(len(f.raw)), int64(len(delta)), f.selected); e == nil || next != nil {
							t.Fatal("missing reference")
						}
						missingChecked = true
					}
					if idx == 0 {
						if _, next, e := VerifyFileTreeProofDelta(receiver, f.q, expanded, int64(len(f.raw))-1, int64(len(delta)), f.selected); e == nil || next != nil {
							t.Fatal("expanded cap")
						}
						if _, next, e := VerifyFileTreeProofDelta(receiver, f.q, expanded, int64(len(f.raw)), int64(len(delta))-1, f.selected); e == nil || next != nil {
							t.Fatal("delta cap")
						}
						wrong, e := NewFileTreeProofCache(root.Tree, root.Gen+1, root.commit, cap)
						must(e)
						if _, next, e := VerifyFileTreeProofDelta(wrong, f.q, expanded, int64(len(f.raw)), int64(len(delta)), f.selected); e == nil || next != nil {
							t.Fatal("different root")
						}
						if _, next, e := VerifyFileTreeProofDelta(receiver, f.q, expanded[:len(expanded)-1], int64(len(f.raw)), int64(len(delta)), f.selected); e == nil || next != nil {
							t.Fatal("truncated delta")
						}
					}
					if len(got) != len(f.spans) {
						t.Fatal("scope")
					}
					for j, v := range got {
						r := f.spans[j]
						if !v.Found || int64(len(v.Data)) != r.Length || fmt.Sprintf("%x", sha256.Sum256(v.Data)) != r.SHA {
							t.Fatal("verified selection")
						}
					}
					sender, receiver = ns, nr
					if sender.RetainedBytes() != receiver.RetainedBytes() || sender.RetainedBytes() > cap {
						t.Fatal("cache bound")
					}
					peak = max(peak, sender.RetainedBytes())
					deltaTotal += int64(len(delta))
					wrappedTotal += int64(len(wire))
				}
				t.Logf("actual owned cache corpus=%s cap=%d logical=%d original=%d baselineWrapped=%d delta=%d deltaWrapped=%d peak=%d", a.name, cap, logical, rawTotal, oldWrapped, deltaTotal, wrappedTotal, peak)
			}
		})
	}
}
