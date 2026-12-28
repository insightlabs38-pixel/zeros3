package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeArrowIPCCompose3224(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	type frame struct {
		Start, End int64
		Type       string
		ID         int64
		Delta      bool
	}
	type source struct {
		File, SHA   string
		Bytes, Rows int64
		SchemaEnd   int64 `json:"schema_end"`
		Messages    []frame
	}
	type spec struct {
		Sources     []source
		MergedSHA   string `json:"merged_sha"`
		MergedBytes int64  `json:"merged_bytes"`
		MergedRows  int64  `json:"merged_rows"`
		NoEOS       *struct {
			File, SHA   string
			Bytes, Rows int64
		} `json:"no_eos"`
	}
	var sets []spec
	for _, n := range []string{"3210", "3211"} {
		p, e := os.ReadFile("/tmp/zs-resume/studies/" + n + "/out/result.json")
		must(e)
		var x spec
		must(json.Unmarshal(p, &x))
		sets = append(sets, x)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	add := func(dir string, q source) {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", dir, q.File))
		must(e)
		if sha(b) != q.SHA || int64(len(b)) != q.Bytes {
			t.Fatal("actual IPC input")
		}
		h, e := w.OpenFile("/"+q.File, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		_, e = h.WriteAt(b, 0)
		must(e)
		must(h.Close())
	}
	for i, x := range sets {
		base := []string{"zs-ipc3210", "zs-ipc3211"}[i]
		for _, q := range x.Sources {
			add(base, q)
		}
		if x.NoEOS != nil {
			q := x.NoEOS
			add(base, source{File: q.File, SHA: q.SHA, Bytes: q.Bytes, Rows: q.Rows})
		}
	}
	root, e = w.Commit()
	must(e)
	must(w.Close())
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	defer r.Close()
	lim := ipcLimits3212{meta: 64 << 20, bytes: 64 << 20, rows: 1000000, dict: 1000000, messages: 100000, fields: 10000}
	ctx := context.Background()
	for si, x := range sets {
		variants := 1
		if x.NoEOS != nil {
			variants = 2
		}
		for v := 0; v < variants; v++ {
			sources := make([]ComposeSource, 0, len(x.Sources))
			ranges := make([]ComposeRange, 0, len(x.Sources)+2)
			var schema []byte
			var total, rows, metadata, dicts, deltas int64
			for i, q := range x.Sources {
				if v == 1 && i == 0 {
					q.File = x.NoEOS.File
					q.SHA = x.NoEOS.SHA
					q.Bytes = x.NoEOS.Bytes
				}
				f, e := r.Open("/" + q.File)
				must(e)
				p, e := ipcPlanSource3212(f, f.Info.Size, lim)
				must(e)
				if p.schemaEnd != q.SchemaEnd || p.rows != q.Rows || p.messages != len(q.Messages) || p.bodyEnd-p.schemaEnd < 0 {
					t.Fatal("actual IPC metadata geometry", q.File, p)
				}
				nd, delta := 0, 0
				for _, m := range q.Messages {
					if m.Type == "dictionary" {
						nd++
						if m.Delta {
							delta++
						}
					}
				}
				if p.dicts != nd || p.deltas != delta {
					t.Fatal("actual dictionary metadata", q.File)
				}
				if i == 0 {
					schema = bytes.Clone(p.schema)
					n := p.schemaEnd
					k := i
					ranges = append(ranges, ComposeRange{Source: &k, Length: &n})
					total += n
				} else if !bytes.Equal(schema, p.schema) {
					t.Fatal("actual exact schema identity")
				}
				sources = append(sources, ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment()), Path: "/" + q.File})
				n := p.bodyEnd - p.schemaEnd
				k := i
				if n > 0 {
					ranges = append(ranges, ComposeRange{Source: &k, Offset: p.schemaEnd, Length: &n})
				}
				total += n
				rows += p.rows
				metadata += p.meta
				dicts += int64(p.dicts)
				deltas += int64(p.deltas)
			}
			ranges = append(ranges, ComposeRange{Data: []byte{255, 255, 255, 255, 0, 0, 0, 0}})
			total += 8
			if total != x.MergedBytes || rows != x.MergedRows {
				t.Fatal("actual planned output geometry", si, v, total, rows)
			}
			res, e := s.Compose(ctx, ComposeRequest{Version: 3, Sources: sources, Ranges: ranges, Size: &total, Into: &ComposeInto{Tree: "new", Path: "/merged.arrows", Create: true}})
			must(e)
			if res.ComposeIntoResult == nil || res.Size != total || res.Reused < 0 || res.Copied < 0 {
				t.Fatal("actual native compose receipt", res)
			}
			tr, e := s.FileTreeOpenReader(res.Tree, res.Generation)
			must(e)
			f, e := tr.Open("/merged.arrows")
			must(e)
			b := make([]byte, total)
			must(repPQreadFull(f, b, 0))
			must(tr.Close())
			if sha(b) != x.MergedSHA {
				t.Fatal("actual native output differs from independent PyArrow")
			}
			t.Logf("actual IPC compose set=%d eof_variant=%d rows=%d bytes=%d metadata=%d dictionaries=%d deltas=%d native reused=%d copied=%d", si, v, rows, total, metadata, dicts, deltas, res.Reused, res.Copied)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	b, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-ipc3210/airport-zstd.arrows")
	must(e)
	if _, e = ipcPlanSource3212(bytes.NewReader(b[:len(b)-9]), int64(len(b)-9), lim); e == nil {
		t.Fatal("incomplete file accepted")
	}
	low := lim
	low.meta = 4
	if _, e = ipcPlanSource3212(bytes.NewReader(b), int64(len(b)), low); e == nil {
		t.Fatal("metadata budget")
	}
}
