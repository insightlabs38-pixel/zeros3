package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeGoInventory5180(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type arm struct {
		name, path string
		s          *Store
		r          *RecordsRoot
		files      int
		size       int64
		inventory  *RecordsKnownInventory
		wire       []byte
	}
	a := []arm{{name: "go1270", path: filepath.Join(os.Getenv("ZS_GO_ROOT"), "src")}, {name: "go1275", path: filepath.Join(os.Getenv("ZS_GO1275_ROOT"), "src")}}
	dest := os.Getenv("ZS_OUT5180")
	if dest == "" {
		t.Fatal("out required")
	}
	must(os.MkdirAll(dest, 0700))
	for i := range a {
		x := &a[i]
		var e error
		x.s, e = OpenStore(t.TempDir())
		must(e)
		defer x.s.Close()
		x.r, e = x.s.RecordsCreate(x.name)
		must(e)
		var ops []RecordOp
		var pending int64
		flush := func() {
			if len(ops) == 0 {
				return
			}
			r, e := x.s.RecordsCommit(x.r.ID, &RecordBatch{Expect: x.r.Gen, Ops: ops})
			must(e)
			x.r = r.Root
			ops = nil
			pending = 0
		}
		must(filepath.WalkDir(x.path, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() || !d.Type().IsRegular() {
				return nil
			}
			rel, e := filepath.Rel(x.path, p)
			if e != nil {
				return e
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if len(ops) >= 256 || pending+int64(len(b)) > 16<<20 {
				flush()
			}
			x.files++
			x.size += int64(len(b))
			ops = append(ops, RecordOp{Op: "put", Key: filepath.ToSlash(rel), Value: b})
			pending += int64(len(b))
			return nil
		}))
		flush()
		if x.r.Records != int64(x.files) {
			t.Fatal("file count")
		}
		_, e = x.s.RecordsRetain(x.r.ID, 1)
		must(e)
		x.inventory, e = x.s.RecordsInventory(x.r.ID, x.r.Gen)
		must(e)
		var b bytes.Buffer
		must(writeRecordsKnownInventory(&b, x.inventory))
		x.wire = b.Bytes()
		must(os.WriteFile(filepath.Join(dest, x.name+".inventory"), x.wire, 0600))
		t.Logf("name=%s files=%d source_bytes=%d chunks=%d receipt=%d root=%s generation=%d commitment=%s receipt_sha=%x", x.name, x.files, x.size, x.inventory.Count, len(x.wire), x.r.ID, x.r.Gen, x.inventory.Commitment, sha256.Sum256(x.wire))
	}
	// Source new and receiver old have physically separate stores.
	src, dst := &a[1], &a[0]
	full, e := src.s.RecordsExport(io.Discard, src.r.ID, 0, src.r.Gen)
	must(e)
	known, e := readRecordsKnownInventory(bytes.NewReader(dst.wire))
	must(e)
	file, e := os.Create(filepath.Join(t.TempDir(), "selected-export"))
	must(e)
	filtered, e := src.s.RecordsExportKnown(file, src.r.ID, 0, src.r.Gen, known)
	must(e)
	if _, e = file.Seek(0, io.SeekStart); e != nil {
		t.Fatal(e)
	}
	_, e = dst.s.RecordsImport(file, false)
	must(e)
	must(file.Close())
	rr, e := dst.s.RecordsOpen(src.r.ID, src.r.Gen)
	must(e)
	defer rr.Close()
	if rr.root.commit != src.r.commit || !bytes.Equal(rr.root.raw, src.r.raw) {
		t.Fatal("imported root identity")
	}
	var checked int
	must(filepath.WalkDir(src.path, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		k, e := filepath.Rel(src.path, p)
		if e != nil {
			return e
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		got, ok, e := rr.Get(filepath.ToSlash(k))
		if e != nil {
			return e
		}
		if !ok || !bytes.Equal(got, b) {
			t.Fatal("source payload differs", k)
		}
		checked++
		return nil
	}))
	if checked != src.files {
		t.Fatal("read count")
	}
	type receipt struct {
		File       string `json:"file"`
		SHA        string `json:"sha256"`
		ID         string `json:"id"`
		Generation uint64 `json:"generation"`
		Commitment string `json:"commitment"`
		Count      int    `json:"count"`
	}
	out := []receipt{}
	for _, x := range a {
		sum := sha256.Sum256(x.wire)
		out = append(out, receipt{x.name + ".inventory", hex.EncodeToString(sum[:]), x.r.ID, x.r.Gen, x.inventory.Commitment, x.inventory.Count})
	}
	b, e := json.Marshal(out)
	must(e)
	must(os.WriteFile(filepath.Join(dest, "receipt.json"), b, 0600))
	t.Logf("native_full=%d filtered=%d known_chunks=%d known_bytes=%d actual_receipt_bytes=%d net=%d exact_files=%d", full.Bytes, filtered.Bytes, filtered.KnownChunks, filtered.KnownBytes, len(dst.wire), full.Bytes-filtered.Bytes-int64(len(dst.wire)), checked)
}
