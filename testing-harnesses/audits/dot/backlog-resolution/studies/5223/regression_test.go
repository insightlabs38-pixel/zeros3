package main

import (
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func importV3Fixture5208(t *testing.T, s *Store, dir string) (string, *FileTreeRoot) {
	t.Helper()
	r, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	var dirs, files []string
	e = filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() && p != dir {
			dirs = append(dirs, p)
		} else if d.Type().IsRegular() {
			files = append(files, p)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.FileTreeApply(r.Tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
		for i, p := range dirs {
			rel, e := filepath.Rel(dir, p)
			if e != nil {
				return e
			}
			if e = fn(i+1, &FileTreeOp{Op: "mkdir", Path: filepath.ToSlash(rel), All: true}); e != nil {
				return e
			}
		}
		for i, p := range files {
			rel, e := filepath.Rel(dir, p)
			if e != nil {
				return e
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if e = fn(len(dirs)+i+1, &FileTreeOp{Op: "put", Path: filepath.ToSlash(rel), Data: b}); e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	r, e = s.FileTreeRootAt(r.Tree, 0)
	if e != nil {
		t.Fatal(e)
	}
	return r.Tree, r
}
func TestTableV3NativePlan5208(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	exerciseV35208(t, func(t *testing.T, dir string) openedV35208 {
		id, r := importV3Fixture5208(t, s, dir)
		return openedV35208{r.Gen, hex.EncodeToString(r.commit[:]), func(o IcebergV3LocalPlanOptions) (*IcebergV3LocalPlan, error) { return s.TableV3LocalPlan(id, o) }}
	})
}
func TestTableV3CLIHelper5208(t *testing.T) {
	if os.Getenv("ZS_V3CLI5208") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 || i+1 >= len(os.Args) {
		os.Exit(3)
	}
	runTable(os.Args[i+1:])
	os.Exit(0)
}
func TestTableV3CLI5208(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	source := filepath.Join(os.Getenv("ZS_ROOT5208"), "fixtures/iceberg5196/branch_upgrade")
	id, r := importV3Fixture5208(t, s, source)
	commit := hex.EncodeToString(r.commit[:])
	meta := metadata5208(t, source)
	old, e := s.TableV3LocalPlan(id, IcebergV3LocalPlanOptions{Gen: r.Gen, Metadata: meta, RootCommitment: commit, Ref: "left"})
	if e != nil {
		t.Fatal(e)
	}
	// Alter a real native fixture file in a new generation. Pinned old plan remains exact;
	// current file-size mismatch must refuse rather than silently attach stale lineage.
	p := old.Data[0].Path
	_, e = s.FileTreeApply(id, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "put", Path: p, Data: []byte("not original")})
	})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.TableV3LocalPlan(id, IcebergV3LocalPlanOptions{Metadata: meta, Ref: "left"}); e == nil {
		t.Fatal("changed data size accepted")
	}
	again, e := s.TableV3LocalPlan(id, IcebergV3LocalPlanOptions{Gen: r.Gen, Metadata: meta, Ref: "left", RootCommitment: commit})
	if e != nil {
		t.Fatal(e)
	}
	a, _ := json.Marshal(old)
	b, _ := json.Marshal(again)
	if !bytes.Equal(a, b) {
		t.Fatal("pinned old plan changed")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	cli := func(ok bool, args ...string) []byte {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run", "^TestTableV3CLIHelper5208$", "--", "v3-plan"}, args...)...)
		cmd.Env = append(os.Environ(), "ZS_V3CLI5208=1")
		b, e := cmd.CombinedOutput()
		if (e == nil) != ok {
			t.Fatal(args, e, string(b))
		}
		return b
	}
	args := []string{"-store", dir, "-metadata", meta, "-gen", fmtUint5208(r.Gen), "-root-sha", commit, "-ref", "left", id}
	b = cli(true, args...)
	var got IcebergV3LocalPlan
	if e = json.Unmarshal(b, &got); e != nil || got.RootCommitment != commit || got.Snapshot != old.Snapshot || len(got.Data) != 3 {
		t.Fatal("actual CLI", e, got)
	}
	cli(false, "-endpoint", "http://127.0.0.1:1", "-metadata", meta, id)
}
func TestTableV3MetadataControls5208(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	source := filepath.Join(os.Getenv("ZS_ROOT5208"), "fixtures/iceberg5196/branch_upgrade")
	id, r := importV3Fixture5208(t, s, source)
	meta := metadata5208(t, source)
	b, e := os.ReadFile(filepath.Join(source, meta))
	if e != nil {
		t.Fatal(e)
	}
	var z bytes.Buffer
	gw := gzip.NewWriter(&z)
	if _, e = gw.Write(b); e != nil {
		t.Fatal(e)
	}
	if e = gw.Close(); e != nil {
		t.Fatal(e)
	}
	_, e = s.FileTreeApply(id, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "put", Path: "metadata/compressed.json.gz", Data: z.Bytes()})
	})
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.TableV3LocalPlan(id, IcebergV3LocalPlanOptions{Metadata: "metadata/compressed.json.gz", Ref: "right"})
	if e != nil || len(p.Data) != 3 {
		t.Fatal("actual gzip metadata", e)
	}
	if _, e := s.TableV3LocalPlan(id, IcebergV3LocalPlanOptions{Metadata: "metadata/compressed.json.gz", Ref: "right", MaxMetadataBytes: int64(z.Len())}); e == nil {
		t.Fatal("gzip decoded budget")
	}
	// Source-derived metadata changes only table location. Resolver must never
	// follow external metadata or read from a different tree.
	bad := []byte(strings.Replace(string(b), "memory://warehouse/proof/branch_upgrade", "memory://foreign/proof/branch_upgrade", 1))
	if bytes.Equal(b, bad) {
		t.Fatal("fixture location control")
	}
	_, e = s.FileTreeApply(id, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "put", Path: "metadata/foreign.json", Data: bad})
	})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.TableV3LocalPlan(id, IcebergV3LocalPlanOptions{Metadata: "metadata/foreign.json", Ref: "right"}); e == nil {
		t.Fatal("foreign manifest accepted")
	}
	if _, e := s.TableV3LocalPlan(id, IcebergV3LocalPlanOptions{Gen: r.Gen, Metadata: meta, Ref: "right"}); e != nil {
		t.Fatal("original immutable generation", e)
	}
}
func fmtUint5208(x uint64) string { return strconv.FormatUint(x, 10) }
