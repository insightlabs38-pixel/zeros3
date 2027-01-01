package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type niExpected5267 struct {
	Label        string
	Shape        []int64
	Dtype        string
	Version      int
	Offset       int64
	Slope, Inter float64
	QCode        int32       `json:"qform_code"`
	SCode        int32       `json:"sform_code"`
	QForm        [][]float64 `json:"qform"`
	SForm        [][]float64 `json:"sform"`
	Extensions   []struct {
		Code int32
		Size int64
	}
	Raw     string `json:"raw_sha"`
	Scaled  string `json:"scaled_sha"`
	Queries []struct {
		Lo, Hi []int64
		Raw    string `json:"raw_sha"`
		Scaled string `json:"scaled_sha"`
	}
}

func TestNiftiNative5267(t *testing.T) {
	base := os.Getenv("ZS_ROOT_NIFTI5267")
	b, e := os.ReadFile(filepath.Join(base, "studies/5265/out/producer.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []niExpected5267
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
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
	if _, e = w.SyncDir(os.Getenv("ZS_NIFTI5267"), "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	root, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	var first []byte
	for _, x := range rows {
		raw, p, e := rd.NiftiRead(x.Label, NiftiReadOptions{})
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.Raw || p.RawSHA256 != x.Raw || p.ResultSHA256 != x.Raw || p.TreeGeneration != root.Gen || p.TreeCommitment != fmt.Sprintf("%x", root.commit) {
			t.Fatal("whole", x.Label, p, e)
		}
		m := p.Info
		if fmt.Sprint(m.Shape) != fmt.Sprint(x.Shape) || m.Version != x.Version || m.Offset != x.Offset || m.Slope != x.Slope || m.Inter != x.Inter || m.QFormCode != x.QCode || m.SFormCode != x.SCode || len(m.Extensions) != len(x.Extensions) {
			t.Fatal("metadata", x.Label, m)
		}
		for i, v := range m.Extensions {
			if v.Code != x.Extensions[i].Code || v.Size != x.Extensions[i].Size {
				t.Fatal("extension", x.Label, v)
			}
		}
		for _, pair := range []struct {
			a [16]float64
			b [][]float64
		}{{m.QForm, x.QForm}, {m.SForm, x.SForm}} {
			if pair.b == nil {
				continue
			}
			for i := range 4 {
				for j := range 4 {
					v := pair.b[i][j]
					if math.Abs(pair.a[i*4+j]-v) > 1e-4+1e-6*math.Abs(v) {
						t.Fatal("affine", x.Label, i, j, pair.a[i*4+j], v)
					}
				}
			}
		}
		scaled, q, e := rd.NiftiRead(x.Label, NiftiReadOptions{ScaledFloat64: true})
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(scaled)) != x.Scaled || q.RawSHA256 != x.Raw || q.ResultSHA256 != x.Scaled {
			t.Fatal("scaled whole", x.Label, q, e)
		}
		if first == nil {
			first = append([]byte(nil), raw...)
			for _, o := range []NiftiReadOptions{{MaxInputBytes: p.LogicalInputBytes - 1}, {MaxResultBytes: p.ResultBytes - 1}, {MaxMetadataBytes: p.MetadataBytes - 1}, {MaxRanges: p.RangeReads - 1}, {From: []int64{-1}, To: []int64{0}}} {
				if x, _, e := rd.NiftiRead(rows[0].Label, o); e == nil || x != nil {
					t.Fatal("one-under or bounds", o)
				}
			}
			if got, _, e := rd.NiftiRead(x.Label, NiftiReadOptions{MaxInputBytes: p.LogicalInputBytes, MaxResultBytes: p.ResultBytes, MaxMetadataBytes: p.MetadataBytes, MaxRanges: p.RangeReads}); e != nil || !bytes.Equal(got, raw) {
				t.Fatal("exact budgets", e)
			}
		}
		if p.GzipDecodedBytes > 1 {
			if _, _, e := rd.NiftiRead(x.Label, NiftiReadOptions{MaxDecodedBytes: p.GzipDecodedBytes - 1}); e == nil {
				t.Fatal("one-under gzip decode")
			}
		}
		if _, _, e := rd.NiftiRead(x.Label, NiftiReadOptions{ScaledFloat64: true, MaxResultBytes: q.ResultBytes - 1}); e == nil {
			t.Fatal("one-under scaled output")
		}
		for _, sel := range x.Queries {
			a, p, e := rd.NiftiRead(x.Label, NiftiReadOptions{From: sel.Lo, To: sel.Hi})
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(a)) != sel.Raw || p.RawSHA256 != sel.Raw {
				t.Fatal("selected raw", x.Label, sel, p, e)
			}
			a, p, e = rd.NiftiRead(x.Label, NiftiReadOptions{From: sel.Lo, To: sel.Hi, ScaledFloat64: true})
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(a)) != sel.Scaled || p.RawSHA256 != sel.Raw {
				t.Fatal("selected scale", x.Label, sel, p, e)
			}
			n++
		}
		empty := make([]int64, len(x.Shape))
		if b, _, e := rd.NiftiRead(x.Label, NiftiReadOptions{From: empty, To: empty}); e != nil || len(b) != 0 {
			t.Fatal("empty", e)
		}
		t.Logf("%s full=%d queries=%d raw+scaled input=%d decoded=%d", x.Label, len(raw), len(x.Queries), p.LogicalInputBytes, p.GzipDecodedBytes)
	}
	if n != 416 || len(rows) != 13 {
		t.Fatal(n, len(rows))
	}
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Remove(rows[0].Label); e != nil {
		t.Fatal(e)
	}
	head, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if b, _, e := rd.NiftiRead(rows[0].Label, NiftiReadOptions{}); e != nil || !bytes.Equal(b, first) {
		t.Fatal("old pin", e)
	}
	nr, e := s.FileTreeOpenReader(head.Tree, head.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = nr.NiftiRead(rows[0].Label, NiftiReadOptions{}); e == nil {
		t.Fatal("new source absent")
	}
	nr.Close()
	rd.Close()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(os.Args[0], "-test.run", "^TestNiftiCLIHelper5267$", "--", "nifti-read", "--store", dir, "--gen", fmt.Sprint(root.Gen), root.Tree, rows[0].Label)
	cmd.Env = append(os.Environ(), "ZS_NIFTI5267_CLI=1")
	b, e = cmd.Output()
	if e != nil || !bytes.Equal(b, first) {
		t.Fatal("CLI", e, len(b))
	}
}
func TestNiftiCLIHelper5267(t *testing.T) {
	if os.Getenv("ZS_NIFTI5267_CLI") == "" {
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
