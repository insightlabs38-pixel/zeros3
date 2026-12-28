package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeArrowIPCFileStream3234(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	type pair struct {
		File, SHA   string
		Bytes, Rows int64
		StreamSHA   string `json:"stream_sha"`
		StreamBytes int64  `json:"stream_bytes"`
		Deltas      int
	}
	type set struct {
		root string
		rows []pair
	}
	var sets []set
	for _, n := range []string{"3217", "3227"} {
		p, e := os.ReadFile("/tmp/zs-resume/studies/" + n + "/out/result.json")
		must(e)
		var x []pair
		must(json.Unmarshal(p, &x))
		sets = append(sets, set{"zs-ipc-file" + n, x})
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3226/out/result.json")
	must(e)
	var small struct {
		Schemas  []pair
		Controls []pair
	}
	must(json.Unmarshal(p, &small))
	sets = append(sets, set{"zs-ipc-schema3222", small.Schemas})
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	add := func(dir string, x pair) {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", dir, x.File))
		must(e)
		if sha(b) != x.SHA {
			t.Fatal("actual IPC file source")
		}
		h, e := w.OpenFile("/"+x.File, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	for _, set := range sets {
		for _, x := range set.rows {
			add(set.root, x)
		}
	}
	for _, x := range small.Controls {
		add("zs-ipc-filecontrols3226", x)
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	lim := ipcLimits3212{meta: 64 << 20, bytes: 64 << 20, rows: 1000000, dict: 1000000, messages: 100000, fields: 10000}
	ctx := context.Background()
	cases := 0
	for _, set := range sets {
		for _, x := range set.rows {
			f, e := r.Open("/" + x.File)
			must(e)
			p, e := ipcFilePlanSource3228(f, f.Info.Size, lim)
			must(e)
			if p.bytes != x.StreamBytes || p.rows != x.Rows || p.deltas != x.Deltas {
				t.Fatal("actual IPC file geometry", x.File, p)
			}
			src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment()), Path: "/" + x.File}
			var ranges []ComposeRange
			zero := 0
			for _, z := range p.spans {
				if len(ranges) > 0 && ranges[len(ranges)-1].Offset+*ranges[len(ranges)-1].Length == z.off {
					*ranges[len(ranges)-1].Length += z.n
					continue
				}
				n := z.n
				ranges = append(ranges, ComposeRange{Source: &zero, Offset: z.off, Length: &n})
			}
			t.Logf("actual %s file blocks=%d coalesced source ranges=%d", x.File, len(p.spans), len(ranges))

			ranges = append(ranges, ComposeRange{Data: []byte{255, 255, 255, 255, 0, 0, 0, 0}})
			result, e := s.Compose(ctx, ComposeRequest{Version: 3, Sources: []ComposeSource{src}, Ranges: ranges, Size: &p.bytes, Into: &ComposeInto{Tree: "new", Path: "/converted.arrows", Create: true}})
			must(e)
			if result.ComposeIntoResult == nil || result.Size != p.bytes {
				t.Fatal("actual conversion")
			}
			rr, e := s.FileTreeOpenReader(result.Tree, result.Generation)
			must(e)
			o, e := rr.Open("/converted.arrows")
			must(e)
			b := make([]byte, p.bytes)
			must(repPQreadFull(o, b, 0))
			must(rr.Close())
			if sha(b) != x.StreamSHA {
				t.Fatal("actual converted stream differs from PyArrow", x.File)
			}
			t.Logf("actual file %s rows=%d stream=%d metadata=%d dicts=%d deltas=%d record batches=%d reused=%d copied=%d", x.File, p.rows, p.bytes, p.meta, p.dicts, p.deltas, p.batches, result.Reused, result.Copied)
			cases++
		}
	}
	for _, x := range small.Controls {
		f, e := r.Open("/" + x.File)
		must(e)
		if _, e = ipcFilePlanSource3228(f, f.Info.Size, lim); e == nil {
			t.Fatal("owned incompatible source accepted", x.File)
		}
	}
	if cases != 10 {
		t.Fatal("actual file coverage", cases)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
