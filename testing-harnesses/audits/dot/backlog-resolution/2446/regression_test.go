package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogRegenerableWorkspace2446(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	toolroot := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go"
	compiler := filepath.Join(toolroot, "pkg/tool/linux_amd64/compile")
	compilerBytes, e := os.ReadFile(compiler)
	must(e)
	toolSHA := sha256.Sum256(compilerBytes)
	src, e := os.ReadFile(filepath.Join(toolroot, "src/internal/byteorder/byteorder.go"))
	must(e)
	work := t.TempDir()
	compile := func(b []byte) []byte {
		must(os.WriteFile(filepath.Join(work, "source.go"), b, 0600))
		cmd := exec.Command(compiler, "-p", "byteorder", "-trimpath", work+"=>/source", "-o", "artifact.a", "source.go")
		cmd.Dir = work
		out, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal(e, string(out))
		}
		p, e := os.ReadFile(filepath.Join(work, "artifact.a"))
		must(e)
		return p
	}
	pack := func(b []byte) []byte {
		var buf bytes.Buffer
		w, e := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		must(e)
		_, e = w.Write(b)
		must(e)
		must(w.Close())
		return buf.Bytes()
	}
	type revision struct {
		source, artifact, compressed []byte
		pin                          bool
	}
	revs := make([]revision, 24)
	for i := range revs {
		x := &revs[i]
		x.source = append(slices.Clone(src), []byte(fmt.Sprintf("\nconst DotWorkspaceStudyMarker = %d\n", i))...)
		actual := compile(x.source)
		x.artifact = actual
		x.compressed = pack(actual)
		if i == 0 && !bytes.Equal(actual, compile(x.source)) {
			t.Fatal("compiler reproducibility control")
		}
		if i == 8 {
			x.artifact = append(slices.Clone(actual), []byte("\nexplicit user edit (not compiler output)\n")...)
		}
		x.pin = i >= 8 // conservative producer-origin retention mark
	}
	type arm struct {
		path                    string
		store                   *Store
		tree, side              *FileTreeRoot
		gens                    []*FileTreeRoot
		wall                    time.Duration
		allocBefore, allocAfter int64
		liveRecords             int
	}
	makeArm := func(label string, selective bool) *arm {
		a := &arm{path: filepath.Join(work, label)}
		s, e := OpenStore(a.path)
		must(e)
		a.store = s
		a.tree, e = s.FileTreeCreate()
		must(e)
		if selective {
			a.side, e = s.FileTreeCreate()
			must(e)
		}
		apply := func(r *FileTreeRoot, ops []FileTreeOp) *FileTreeRoot {
			x, e := s.FileTreeApply(r.Tree, FileTreeApplyOptions{Expect: r.Gen, Commitment: r.commit}, func(fn func(int, *FileTreeOp) error) error {
				for i := range ops {
					if e := fn(i+1, &ops[i]); e != nil {
						return e
					}
				}
				return nil
			})
			must(e)
			return x.Root
		}
		start := time.Now()
		for i, x := range revs {
			ops := []FileTreeOp{{Op: "put", Path: "/source.go", Data: x.source}}
			if !selective || x.pin {
				ops = append(ops, FileTreeOp{Op: "put", Path: "/artifact.a", Data: x.artifact})
			}
			if !selective {
				ops = append(ops, FileTreeOp{Op: "put", Path: "/artifact.gz", Data: x.compressed})
			}
			if selective {
				// Receipt explicitly names the omitted paths, tool and source/output
				// digests. This is a distinct recoverable workspace, not an exact
				// snapshot claim; no stale fallback to earlier output paths.
				receipt := fmt.Sprintf("source=%x tool=%x artifact=%x compressed=%x retained-artifact=%t\n", sha256.Sum256(x.source), toolSHA, sha256.Sum256(x.artifact), sha256.Sum256(x.compressed), x.pin)
				ops = append(ops, FileTreeOp{Op: "put", Path: "/regeneration.receipt", Data: []byte(receipt)})
			}
			a.tree = apply(a.tree, ops)
			a.gens = append(a.gens, a.tree)
			if selective {
				sideOps := []FileTreeOp{{Op: "put", Path: "/artifact.gz", Data: x.compressed}}
				if !x.pin {
					sideOps = append(sideOps, FileTreeOp{Op: "put", Path: "/artifact.a", Data: x.artifact})
				}
				if i == 8 {
					sideOps = append(sideOps, FileTreeOp{Op: "remove", Path: "/artifact.a"})
				}
				a.side = apply(a.side, sideOps)
				_, e = s.FileTreeRetain(a.side.Tree, 1)
				must(e)
			}
		}
		a.wall = time.Since(start)
		s.sealSegments()
		a.allocBefore = s.allocatedBytes()
		must(s.Close())
		_, e = gcCollect(a.path, true)
		must(e)
		s, e = OpenStore(a.path)
		must(e)
		a.store = s
		r, e := s.reachabilityScan(false, nil)
		must(e)
		if !r.OK() {
			t.Fatal(r.Issues)
		}
		a.liveRecords = r.tbl.len()
		a.allocAfter = s.allocatedBytes()
		return a
	}
	full := makeArm("exact-all", false)
	defer full.store.Close()
	partial := makeArm("recoverable", true)
	defer partial.store.Close()
	read := func(rd *FileTreeReader, p string) ([]byte, error) {
		f, e := rd.Open(p)
		if e != nil {
			return nil, e
		}
		return io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
	}
	var regenerated int
	for i, x := range revs {
		f, e := full.store.FileTreeOpenReader(full.tree.Tree, full.gens[i].Gen)
		must(e)
		p, e := partial.store.FileTreeOpenReader(partial.tree.Tree, partial.gens[i].Gen)
		must(e)
		for path, want := range map[string][]byte{"/source.go": x.source, "/artifact.a": x.artifact, "/artifact.gz": x.compressed} {
			b, e := read(f, path)
			must(e)
			if !bytes.Equal(b, want) {
				t.Fatal("full exact checkpoint", i, path)
			}
			b, e = read(p, path)
			retained := path == "/source.go" || path == "/artifact.a" && x.pin
			if retained {
				must(e)
				if !bytes.Equal(b, want) {
					t.Fatal("essential exact checkpoint", i, path)
				}
			} else if !errors.Is(e, fs.ErrNotExist) {
				t.Fatal("omitted artifact visible", i, path, e)
			}
		}
		receipt, e := read(p, "/regeneration.receipt")
		must(e)
		if !bytes.Contains(receipt, []byte(fmt.Sprintf("tool=%x", toolSHA))) {
			t.Fatal("receipt tool")
		}
		if i == 0 || i == 7 || i == 8 || i == 17 || i == 23 {
			b, e := read(p, "/source.go")
			must(e)
			artifact := compile(b)
			// Pinned user edits are retained and not silently regenerated.
			if !x.pin {
				if !bytes.Equal(artifact, x.artifact) {
					t.Fatal("exact artifact regeneration", i)
				}
				regenerated++
			}
			if !bytes.Equal(pack(artifact), x.compressed) {
				t.Fatal("exact compressed regeneration", i)
			}
			regenerated++
		}
		must(f.Close())
		must(p.Close())
	}
	// Current unversioned sidecar belongs only to the current source cut; an
	// old generation never reads it. A rollback-created view has neither
	// omitted stale versions nor future sidecar results.
	branch, e := partial.store.FileTreeFork(partial.tree.Tree, partial.gens[7].Gen)
	must(e)
	r, e := partial.store.FileTreeOpenReader(branch.Tree, branch.Gen)
	must(e)
	for _, p := range []string{"/artifact.a", "/artifact.gz"} {
		if _, e = read(r, p); !errors.Is(e, fs.ErrNotExist) {
			t.Fatal("stale output in rollback fork", p)
		}
	}
	must(r.Close())
	for _, a := range []*arm{full, partial} {
		v, e := a.store.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	var sourceBytes, artifactBytes int64
	for _, x := range revs {
		sourceBytes += int64(len(x.source))
		artifactBytes += int64(len(x.artifact) + len(x.compressed))
	}
	t.Logf("real_compiler_sha=%x source_sha=%x checkpoints=%d source_logical=%d artifacts_logical=%d regenerated_exact=%d exact_all_wall=%s selective_wall=%s exact_all_alloc_before_gc=%d after=%d live_records=%d selective_alloc_before_gc=%d after=%d live_records=%d", toolSHA, sha256.Sum256(src), len(revs), sourceBytes, artifactBytes, regenerated, full.wall, partial.wall, full.allocBefore, full.allocAfter, full.liveRecords, partial.allocBefore, partial.allocAfter, partial.liveRecords)
}
