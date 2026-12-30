package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type fastaSource4120 struct {
	name string
	raw  []byte
	sha  [32]byte
}

func TestBacklogNativeFASTAImport4129(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var inputs []fastaSource4120
	expected := map[string]int64{}
	for _, kind := range []string{"unmasked", "masked"} {
		root := os.Getenv("ZS4129_" + map[string]string{"unmasked": "UNMASKED", "masked": "MASKED"}[kind])
		manifest := "/tmp/zs-resume/studies/4088/out/result.json"
		if kind == "masked" {
			manifest = "/tmp/zs-resume/studies/4094/out/result.json"
		}
		type meta struct {
			Path, SHA string
			Bytes     int64
		}
		var x struct{ RawFiles, NormalizedFiles []meta }
		b, e := os.ReadFile(manifest)
		must(e)
		must(json.Unmarshal(b, &x))
		for _, r := range x.RawFiles {
			raw, e := os.ReadFile(filepath.Join(root, r.Path))
			must(e)
			h := sha256.Sum256(raw)
			if fmt.Sprintf("%x", h) != r.SHA || int64(len(raw)) != r.Bytes {
				t.Fatal("source identity")
			}
			inputs = append(inputs, fastaSource4120{kind + "/" + r.Path, raw, h})
		}
		for _, r := range x.NormalizedFiles {
			var p string
			if strings.HasSuffix(r.Path, ".fas") {
				p = "/core-" + r.SHA
			} else if strings.HasSuffix(r.Path, ".case") {
				p = "/case-" + r.SHA
			} else {
				continue
			}
			expected[p] = r.Bytes
		}
	}
	if len(inputs) != 25 {
		t.Fatal("source count", len(inputs))
	}
	mk := func(xs []fastaSource4120) []FASTAFileImportSource {
		r := make([]FASTAFileImportSource, 0, len(xs))
		for _, x := range xs {
			r = append(r, FASTAFileImportSource{x.name, bytes.NewReader(x.raw), int64(len(x.raw)), x.sha})
		}
		return r
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	ctx := context.Background()
	lim := FASTAFileImportLimits{FileBytes: 64 << 20, TotalFileBytes: 128 << 20, RecordBytes: 32 << 20, TotalEncodedBytes: 64 << 20, TotalLayoutBytes: 16 << 20, Files: 64, Records: 1024, Runs: 100000, LineBytes: 1 << 20}
	// Late source verification failure occurs after private first-source staging.
	before, e := s.fileTreeHeads()
	must(e)
	reject := func(c context.Context, label string, in []FASTAFileImportSource, l FASTAFileImportLimits) {
		t.Helper()
		if out, e := s.FileTreeImportExactFASTA(c, in, l); e == nil || out.Root != nil {
			t.Fatal(label, "published", e)
		}
		after, e := s.fileTreeHeads()
		must(e)
		if len(after) != len(before) {
			t.Fatal(label, "new tree head")
		}
	}
	q := mk(inputs[:2])
	q[1].SHA = [32]byte{1}
	reject(ctx, "late source SHA", q, lim)
	q = mk(inputs[:2])
	q[1].Name = q[0].Name
	reject(ctx, "duplicate name", q, lim)
	q = mk(inputs[:2])
	q[1].Name = string([]byte{255})
	reject(ctx, "invalid catalog name", q, lim)
	short := lim
	short.TotalEncodedBytes = 1
	reject(ctx, "encoded cap", mk(inputs[:2]), short)
	short = lim
	short.TotalLayoutBytes = 1
	reject(ctx, "layout cap", mk(inputs[:2]), short)
	short = lim
	short.Records = 1
	reject(ctx, "record cap", mk(inputs[:2]), short)
	short = lim
	short.LineBytes = 1
	reject(ctx, "line cap", mk(inputs[:2]), short)
	short = lim
	short.TotalFileBytes = 1
	reject(ctx, "file cap", mk(inputs[:2]), short)
	c, cancel := context.WithCancel(ctx)
	cancel()
	reject(c, "cancel", mk(inputs[:2]), lim)
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	heads, e := s.fileTreeHeads()
	must(e)
	if len(heads) != len(before) {
		t.Fatal("failed import published on reopen")
	}
	now := time.Now()
	out, e := s.FileTreeImportExactFASTA(ctx, mk(inputs), lim)
	must(e)
	importNS := time.Since(now).Nanoseconds()
	if out.Root == nil || out.Root.Gen != 1 || len(out.Entries) != len(inputs) {
		t.Fatal("successful identity")
	}
	heads, e = s.fileTreeHeads()
	must(e)
	if len(heads) != len(before)+1 {
		t.Fatal("one publication")
	}
	s.sealSegments()
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	rd, e := s.FileTreeOpenReader(out.Root.Tree, out.Root.Gen)
	must(e)
	f, e := rd.Open(out.CatalogPath)
	must(e)
	b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
	must(e)
	if sha256.Sum256(b) != out.CatalogSHA {
		t.Fatal("catalog digest")
	}
	var catalog FASTAFileImportCatalog
	must(json.Unmarshal(b, &catalog))
	if catalog.Version != 1 || !reflect.DeepEqual(catalog.Entries, out.Entries) {
		t.Fatal("durable catalog")
	}
	var found = map[string]int64{}
	must(rd.Walk("/", func(p FileTreeInfo) error {
		// Walk returns paths relative to its root argument.
		path := "/" + strings.TrimPrefix(p.Path, "/")
		if strings.HasPrefix(path, "/core-") || strings.HasPrefix(path, "/case-") {
			found[path] = p.Size
		}
		return nil
	}))
	if !reflect.DeepEqual(expected, found) {
		t.Fatal("independent shared encoded object inventory", len(expected), len(found))
	}
	for path, size := range found {
		f, e := rd.Open(path)
		must(e)
		b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		if int64(len(b)) != size || !strings.HasSuffix(path, fmt.Sprintf("%x", sha256.Sum256(b))) {
			t.Fatal("exact native object")
		}
	}
	must(rd.Check())
	must(rd.Close())
	vlim := FASTAFileViewLimits{FileBytes: 64 << 20, LayoutBytes: 4 << 20, TotalEncodedBytes: 64 << 20, Records: 128, Runs: 100000, TotalExceptions: 1 << 20, Record: FASTARecordViewLimits{32 << 20, 32 << 20, 1 << 20}}
	var total int64
	queries := 0
	start := time.Now()
	for i, x := range inputs {
		r := catalog.Entries[i]
		if r.Name != x.name || r.SourceSize != int64(len(x.raw)) || r.SourceSHA != x.sha {
			t.Fatal("catalog source")
		}
		v, e := s.FileTreeOpenFASTAFile(ctx, out.Root.Tree, out.Root.Gen, r.LayoutPath, out.Root.Commitment(), r.LayoutSHA, r.SourceSHA, r.SourceSize, vlim)
		must(e)
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(v, 0, v.Size()))
		must(e)
		if n != int64(len(x.raw)) || !bytes.Equal(h.Sum(nil), x.sha[:]) {
			t.Fatal("full restored source")
		}
		total += n
		rng := rand.New(rand.NewSource(int64(4120 + i)))
		sz := min(65536, len(x.raw))
		for j := 0; j < 10; j++ {
			off := rng.Intn(len(x.raw) - sz + 1)
			p := make([]byte, sz)
			n, e := v.ReadAt(p, int64(off))
			if n != sz || e != nil || !bytes.Equal(p, x.raw[off:off+sz]) {
				t.Fatal("selected restore")
			}
			queries++
		}
		must(v.Close())
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual %d sources, bytes=%d selected=%d unique independent core/case objects=%d one published generation, late failure and caps no new head across reopen, importNS=%d restoreNS=%d", len(inputs), total, queries, len(found), importNS, time.Since(start).Nanoseconds())
}
