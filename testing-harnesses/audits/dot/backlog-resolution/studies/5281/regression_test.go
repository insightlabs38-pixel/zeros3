package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNiftiCompoundNative5281(t *testing.T) {
	base := os.Getenv("ZS_ROOT5281")
	read := func(p string, v any) {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(base, p))
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, v); e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		Label                 string
		Shape                 []int64
		Version, Code, Bitpix int
		Endianness            string
		Slope, Inter          float64
		Raw                   string `json:"raw_sha"`
		Queries               []struct {
			Lo, Hi []int64
			Raw    string `json:"raw_sha"`
		}
	}
	read("studies/5276/out/producer.json", &rows)
	var expected []struct {
		Label, Whole string
		Queries      []struct {
			Lo, Hi []int64
			SHA    string
		}
	}
	read("studies/5278/out/expected.json", &expected)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	root, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.SyncDir(os.Getenv("ZS_COMPOUND5281"), "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	root, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	n, scaled := 0, 0
	var first []byte
	var firstLabel string
	for _, x := range rows {
		b, p, e := r.NiftiRead(x.Label, NiftiReadOptions{})
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != x.Raw || p.Info.DataType != x.Code || p.Info.BitPix != x.Bitpix || p.Info.Version != x.Version || p.Info.BigEndian != (x.Endianness == ">") || p.Info.Slope != x.Slope || p.Info.Inter != x.Inter {
			t.Fatal("raw compound", x.Label, p, e)
		}
		if _, _, e = r.NiftiRead(x.Label, NiftiReadOptions{ScaledFloat64: true}); e == nil {
			t.Fatal("must refuse compound scalar scaling")
		}
		if x.Code == 128 || x.Code == 2304 {
			if _, _, e = r.NiftiRead(x.Label, NiftiReadOptions{ScaledComplex128: true}); e == nil {
				t.Fatal("must refuse color scaling")
			}
		}
		for _, q := range x.Queries {
			b, p, e := r.NiftiRead(x.Label, NiftiReadOptions{From: q.Lo, To: q.Hi})
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != q.Raw || p.RawSHA256 != q.Raw {
				t.Fatal("compound selected", x.Label, q, p, e)
			}
			n++
		}
		t.Logf("%s raw 64 selected exact", x.Label)
	}
	for _, x := range expected {
		b, p, e := r.NiftiRead(x.Label, NiftiReadOptions{ScaledComplex128: true})
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != x.Whole {
			t.Fatal("whole complex scale", x.Label, p, e)
		}
		if first == nil {
			first = append([]byte(nil), b...)
			firstLabel = x.Label
		}
		if _, _, e = r.NiftiRead(x.Label, NiftiReadOptions{ScaledComplex128: true, MaxResultBytes: p.ResultBytes - 1}); e == nil {
			t.Fatal("one-under complex scale")
		}
		if _, _, e = r.NiftiRead(x.Label, NiftiReadOptions{ScaledComplex128: true, ScaledFloat64: true}); e == nil {
			t.Fatal("two scale modes")
		}
		for _, q := range x.Queries {
			b, p, e := r.NiftiRead(x.Label, NiftiReadOptions{From: q.Lo, To: q.Hi, ScaledComplex128: true})
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
				t.Fatal("selected complex scale", x.Label, p, e)
			}
			scaled++
		}
	}
	if len(rows) != 6 || n != 384 || scaled != 256 {
		t.Fatal(n, scaled)
	}
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Remove(firstLabel); e != nil {
		t.Fatal(e)
	}
	head, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if b, _, e := r.NiftiRead(firstLabel, NiftiReadOptions{ScaledComplex128: true}); e != nil || !bytes.Equal(b, first) {
		t.Fatal("old complex pin", e)
	}
	nr, e := s.FileTreeOpenReader(head.Tree, head.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = nr.NiftiRead(firstLabel, NiftiReadOptions{}); e == nil {
		t.Fatal("new root missing")
	}
	nr.Close()
	r.Close()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(os.Args[0], "-test.run", "^TestNiftiCompoundCLIHelper5281$", "--", "nifti-read", "--store", dir, "--gen", fmt.Sprint(root.Gen), "--scaled-c128", root.Tree, firstLabel)
	cmd.Env = append(os.Environ(), "ZS_COMPOUND5281_CLI=1")
	b, e := cmd.Output()
	if e != nil || !bytes.Equal(b, first) {
		t.Fatal("compound CLI", e, len(b))
	}
}
func TestNiftiCompoundCLIHelper5281(t *testing.T) {
	if os.Getenv("ZS_COMPOUND5281_CLI") == "" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runTree(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(2)
}
