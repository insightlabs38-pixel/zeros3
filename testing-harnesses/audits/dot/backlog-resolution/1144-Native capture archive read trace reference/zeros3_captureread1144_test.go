package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestBacklogCaptureRead1144(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1144_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "e6cee5d7efb0844c3174cc7dcbaa978ab127849cb68101b01a07b5363cfb3117" {
		t.Fatal("identity", e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v, e := s.VolumeImport(bytes.NewReader(raw[2<<20:10<<20]), 8<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	host := t.TempDir()
	for _, m := range []struct{ name, sha string }{{"base-qkv.safetensors", "db11b2e63335e52fee44adc7058b459926296664c92a967f429db6c61aa8fed3"}, {"instruct-qkv.safetensors", "19618577644f98fdfab8d6c2f14605f129a370927c3b1312e6f97933f1c61678"}} {
		b, e := os.ReadFile(filepath.Join(root, "ckshard700-native", m.name))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != m.sha {
			t.Fatal("real tensor", e)
		}
		sub := filepath.Join(host, strings.TrimSuffix(m.name, "-qkv.safetensors"))
		if e = os.MkdirAll(sub, 0700); e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(sub, m.name), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	tr, e := s.CheckpointSave(host, "", 0, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("capturebucket"); e != nil {
		t.Fatal(e)
	}
	for i := range 12 {
		data := raw[(12<<20)+i*(128<<10) : (12<<20)+(i+1)*(128<<10)]
		end := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data))})
		if e != nil {
			t.Fatal(e)
		}
		_, e = s.commitIngested("capturebucket", fmt.Sprintf("docs/doc%02d", i), ing, "application/octet-stream", nil, putCondition{})
		end()
		if e != nil {
			t.Fatal(e)
		}
	}
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), Operation: newUUIDv7(), New: true, Name: "local-capture-read-reference", Members: []CaptureMember{{Name: "disk", Kind: "volume", ID: v.Volume}, {Name: "tensor", Kind: "tree", ID: tr.Root.Tree}, {Name: "objects", Kind: "snapshot", Bucket: "capturebucket"}}}
	c, e := s.CaptureTake(req, nil)
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.Verify(true)
	if e != nil || !p.OK() {
		t.Fatal("deep origin", e)
	}
	if _, e = s.CaptureVerify(c.Series, c.Generation); e != nil {
		t.Fatal(e)
	}
	var roots []archiveRoot
	for i := range c.Members {
		roots = append(roots, c.Members[i].root())
	}
	roots = append(roots, archiveRoot{Kind: "tree", ID: c.Series, Generation: c.Generation})
	af := filepath.Join(t.TempDir(), "capture.tar")
	f, e := os.Create(af)
	if e != nil {
		t.Fatal(e)
	}
	st, e := writeArchive(s, nil, roots, f, archiveOptions{codec: archGzip, workers: 2})
	ce := f.Close()
	if e != nil || ce != nil {
		t.Fatal(e, ce)
	}
	if _, e = verifyArchives([]string{af}); e != nil {
		t.Fatal("archive exact deep", e)
	}
	filehash := func(dir string) map[string][32]byte {
		h := map[string][32]byte{}
		e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.Type().IsRegular() {
				return nil
			}
			r, e := filepath.Rel(dir, p)
			if e != nil {
				return e
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if filepath.ToSlash(r) == "objects/.zeros3/catalog.json" {
				// Native catalog generation intentionally stamps Exported=time.Now().
				// Compare every other typed field, including rows and object identity.
				var cat snapViewCatalog
				if e = json.Unmarshal(b, &cat); e != nil || cat.Exported.IsZero() {
					return fmt.Errorf("catalog parse: %v", e)
				}
				var fields map[string]json.RawMessage
				if e = json.Unmarshal(b, &fields); e != nil {
					return e
				}
				delete(fields, "exported") // retain even unknown catalog fields
				b, e = json.Marshal(fields)
				if e != nil {
					return e
				}
			}
			h[r] = sha256.Sum256(b)
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		return h
	}
	type event struct {
		sum         [32]byte
		bytes       int
		ok          bool
		block       int
		stored, raw int64
	}
	for _, q := range []struct {
		name  string
		parts []CapturePart
	}{{"all", nil}, {"one-tensor", []CapturePart{{Member: "tensor", Path: "base"}}}, {"objects-prefix", []CapturePart{{Member: "objects", Path: "docs"}}}, {"volume", []CapturePart{{Member: "disk"}}}} {
		t.Run(q.name, func(t *testing.T) {
			local := filepath.Join(t.TempDir(), "local")
			if _, e = s.CaptureRestore(c.Series, c.Generation, local, q.parts, false); e != nil {
				t.Fatal(e)
			}
			var mu sync.Mutex
			var rows []event
			captureTrace1144 = func(sum [32]byte, block int, stored, raw int64) func(int, error) {
				mu.Lock()
				i := len(rows)
				rows = append(rows, event{sum: sum, block: block, stored: stored, raw: raw})
				mu.Unlock()
				return func(n int, e error) { mu.Lock(); rows[i].bytes = n; rows[i].ok = e == nil; mu.Unlock() }
			}
			ar, e := openBundles([]string{af}, false)
			if e != nil {
				captureTrace1144 = nil
				t.Fatal(e)
			}
			out := filepath.Join(t.TempDir(), "archive")
			res, e := ar.CaptureRestore(c.Series, c.Generation, out, q.parts, false)
			ce := closeBundles(ar)
			captureTrace1144 = nil
			if e != nil || ce != nil {
				t.Fatal(e, ce)
			}
			if !reflect.DeepEqual(filehash(local), filehash(out)) {
				t.Fatal("native local/archive complete result bytes differ")
			}
			uniq := map[[32]byte]int{}
			total := 0
			for i, x := range rows {
				if !x.ok {
					t.Fatal("trace unexpected", i)
				}
				uniq[x.sum] = x.bytes
				total += x.bytes
				t.Logf("capture1144 trace=%s order=%d sum=%x bytes=%d block=%d stored=%d raw=%d", q.name, i, x.sum, x.bytes, x.block, x.stored, x.raw)
			}
			unique := 0
			for _, n := range uniq {
				unique += n
			}
			t.Logf("capture1144 trace=%s calls=%d unique=%d total_bytes=%d unique_bytes=%d archive=%d restored=%d", q.name, len(rows), len(uniq), total, unique, st.ArchiveBytes, res.Written)
		})
	}
}
