package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeArrowIPCSemanticSchemas3239(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	var xs []struct {
		Group, First, Second, SHA string
		Bytes, Rows               int64
		SchemaSource              int    `json:"schema_source"`
		SchemaVersion             int    `json:"schema_version"`
		SchemaSHA                 string `json:"schema_sha"`
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3238/out/result.json")
	must(e)
	must(json.Unmarshal(p, &xs))
	type source struct {
		Name, SHA string
		Bytes     int64
	}
	var all []struct {
		Group   string
		Sources []source
	}
	for _, g := range []string{"3236", "3237"} {
		p, e = os.ReadFile("/tmp/zs-resume/studies/" + g + "/out/result.json")
		must(e)
		var q struct {
			Group   string
			Sources []source
		}
		must(json.Unmarshal(p, &q))
		q.Group = g
		all = append(all, q)
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	for _, q := range all {
		dir := map[string]string{"3236": "zs-ipc-schema-mix3236", "3237": "zs-ipc-union3237"}[q.Group]
		for _, f := range q.Sources {
			b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780", dir, f.Name))
			must(e)
			if sha(b) != f.SHA || int64(len(b)) != f.Bytes {
				t.Fatal("actual source")
			}
			h, e := w.OpenFile("/"+f.Name, os.O_CREATE|os.O_WRONLY, 0600)
			must(e)
			_, e = h.WriteAt(b, 0)
			must(e)
			must(h.Close())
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
	count := 0
	for _, x := range xs {
		var plans [2]ipcPlan3212
		var semantic [2][]byte
		var version [2]uint64
		var modern [2]bool
		var sources []ComposeSource
		for i, name := range []string{x.First, x.Second} {
			f, e := r.Open("/" + name)
			must(e)
			p, e := ipcPlanSource3212(f, f.Info.Size, lim)
			must(e)
			plans[i] = p
			left := lim.meta
			m, e := ipcFrameAt3212(f, f.Info.Size, 0, &left)
			must(e)
			semantic[i], e = canonicalSchema(m.fb, m.header, lim.fields, int(lim.meta))
			must(e)
			z, e := m.fb.ptr(0)
			must(e)
			c := schemaCanon{p: m.fb}
			version[i], e = c.num(z, 0, 2, 0)
			must(e)
			modern[i] = binary.LittleEndian.Uint32(p.schema) == 0xffffffff
			sources = append(sources, ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.Commitment()), Path: "/" + name})
		}
		if !bytes.Equal(semantic[0], semantic[1]) {
			t.Fatal("actual semantic schema mismatch", x.First, x.Second)
		}
		preferred := 0
		if version[1] > version[0] || version[1] == version[0] && modern[1] && !modern[0] {
			preferred = 1
		}
		if preferred != x.SchemaSource || int(version[preferred]) != x.SchemaVersion || sha(plans[preferred].schema) != x.SchemaSHA {
			t.Fatal("actual preferred schema", x)
		}
		n := plans[preferred].schemaEnd
		ranges := []ComposeRange{{Source: &preferred, Length: &n}}
		size := n
		for i, p := range plans {
			n := p.bodyEnd - p.schemaEnd
			k := i
			ranges = append(ranges, ComposeRange{Source: &k, Offset: p.schemaEnd, Length: &n})
			size += n
		}
		ranges = append(ranges, ComposeRange{Data: []byte{255, 255, 255, 255, 0, 0, 0, 0}})
		size += 8
		if size != x.Bytes || plans[0].rows+plans[1].rows != x.Rows {
			t.Fatal("actual semantic result geometry")
		}
		res, e := s.Compose(ctx, ComposeRequest{Version: 3, Sources: sources, Ranges: ranges, Size: &size, Into: &ComposeInto{Tree: "new", Path: "/merged.arrows", Create: true}})
		must(e)
		rr, e := s.FileTreeOpenReader(res.Tree, res.Generation)
		must(e)
		f, e := rr.Open("/merged.arrows")
		must(e)
		b := make([]byte, size)
		must(repPQreadFull(f, b, 0))
		must(rr.Close())
		if sha(b) != x.SHA {
			t.Fatal("actual native mixed frame result", x)
		}
		count++
	}
	if count != 41 {
		t.Fatal("actual pair coverage", count)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual semantic-compatible mixed Arrow IPC pairs=%d exact native extent output", count)
}
