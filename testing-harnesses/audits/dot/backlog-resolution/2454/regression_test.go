package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeCausalRevert2454(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if file := os.Getenv("ZS_CAUSAL_TRACE_2454"); file != "" {
		runTree([]string{"causal-revert", "-store", os.Getenv("ZS_CAUSAL_STORE_2454"), os.Getenv("ZS_CAUSAL_TREE_2454"), file})
		os.Exit(0)
	}

	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	for _, n := range []int{64, 256} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			defer func() { s.Close() }()
			initial := map[string][]byte{}
			r, e := s.FileTreeCreate()
			must(e)
			apply := func(r *FileTreeRoot, ops []FileTreeOp) (*FileTreeRoot, error) {
				x, e := s.FileTreeApply(r.Tree, FileTreeApplyOptions{Expect: r.Gen, Commitment: r.commit}, func(fn func(int, *FileTreeOp) error) error {
					for i := range ops {
						if e := fn(i+1, &ops[i]); e != nil {
							return e
						}
					}
					return nil
				})
				return x.Root, e
			}
			var ops []FileTreeOp
			for g := range 4 {
				p := fmt.Sprintf("/input-%d", g)
				b := slices.Clone(raw[g*16384 : (g+1)*16384])
				initial[p] = b
				ops = append(ops, FileTreeOp{Op: "put", Path: p, Data: b, Mode: "0640", Mtime: "@1700000000"})
			}
			r, e = apply(r, ops)
			must(e)
			roots := []*FileTreeRoot{r}
			type step struct {
				path    string
				reads   []string
				context []int
				deps    []int
				out     [32]byte
			}
			steps := []step{}
			last := map[string]int{}
			current := maps.Clone(initial)
			read := func(rd *FileTreeReader, p string) ([]byte, FileTreeInfo, error) {
				f, e := rd.Open(p)
				if e != nil {
					return nil, FileTreeInfo{}, e
				}
				b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
				return b, f.Info, e
			}
			data := func(i int, reads [][]byte, ctx [][32]byte) []byte {
				at := (i*19739 + 1905) % (len(raw) - 16384)
				b := slices.Clone(raw[at : at+16384])
				h := sha256.New()
				for _, x := range reads {
					sum := sha256.Sum256(x)
					h.Write(sum[:])
				}
				for _, x := range ctx {
					h.Write(x[:])
				}
				copy(b, h.Sum(nil))
				return b
			}
			for i := range n {
				g, phase := i%4, i/4
				x := step{path: fmt.Sprintf("/out-%d-%d", g, phase)}
				in := fmt.Sprintf("/input-%d", g)
				if phase%4 == 0 {
					x.path = in
				} else {
					x.reads = append(x.reads, in)
				}
				if phase%4 >= 2 {
					x.reads = append(x.reads, fmt.Sprintf("/out-%d-%d", g, phase-1))
				}
				// Only one explicit cross-group context dependency, carried as a
				// recorded output digest, not reconstructed from a file path.
				if i == 37 {
					x.context = []int{32}
				}
				deps := map[int]bool{}
				for _, p := range append(slices.Clone(x.reads), x.path) {
					if j, ok := last[p]; ok {
						deps[j] = true
					}
				}
				for _, j := range x.context {
					deps[j] = true
				}
				x.deps = slices.Sorted(maps.Keys(deps))
				rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
				must(e)
				var reads [][]byte
				for _, p := range x.reads {
					b, _, e := read(rd, p)
					must(e)
					if !bytes.Equal(b, current[p]) {
						t.Fatal("actual declared read mismatch")
					}
					reads = append(reads, b)
				}
				must(rd.Close())
				var ctx [][32]byte
				for _, j := range x.context {
					ctx = append(ctx, steps[j].out)
				}
				b := data(i, reads, ctx)
				x.out = sha256.Sum256(b)
				r, e = apply(r, []FileTreeOp{{Op: "put", Path: x.path, Data: b, Mode: "0640", Mtime: fmt.Sprintf("@%d", 1700000000+i+1)}})
				must(e)
				roots = append(roots, r)
				steps = append(steps, x)
				last[x.path] = i
				current[x.path] = b
			}
			selected := make([]bool, n)
			first := map[string]int{}
			removed := 0
			for i, x := range steps {
				if x.path == "/input-0" {
					selected[i] = true
				}
				for _, j := range x.deps {
					if selected[j] {
						selected[i] = true
					}
				}
				if selected[i] {
					removed++
					if _, ok := first[x.path]; !ok {
						first[x.path] = i
					}
				}
			}
			trace := FileTreeCausalTrace{Version: 1, Tree: roots[0].Tree, Base: TransactionFrom{ID: roots[0].Tree, Generation: roots[0].Gen, Commitment: fmt.Sprintf("%x", roots[0].commit)}, Targets: []string{"/input-0"}}
			for i, x := range steps {
				step := FileTreeCausalStep{Generation: roots[i+1].Gen, Commitment: fmt.Sprintf("%x", roots[i+1].commit), Reads: x.reads, Writes: []string{x.path}}
				for _, j := range x.context {
					step.Depends = append(step.Depends, roots[j+1].Gen)
				}
				trace.Steps = append(trace.Steps, step)
			}
			bad := trace
			bad.Steps = slices.Clone(trace.Steps)
			bad.Steps[0].Writes = nil
			if _, e = s.FileTreeCausalRevert(bad, true); e == nil {
				t.Fatal("undeclared native write accepted")
			}
			bad = trace
			bad.Base.Commitment = fmt.Sprintf("%064x", 0)
			if _, e = s.FileTreeCausalRevert(bad, true); e == nil {
				t.Fatal("wrong base commitment accepted")
			}
			dry, e := s.FileTreeCausalRevert(trace, false)
			must(e)
			if !dry.DryRun || dry.Applied || len(dry.Selected) != removed || dry.Retained != n-removed || len(dry.Operations) == 0 {
				t.Fatal("native plan disagrees with independent closure", dry)
			}
			for i, step := range steps {
				if slices.Contains(dry.Selected, roots[i+1].Gen) != selected[i] {
					t.Fatal("native selection", step)
				}
			}
			if n == 64 {
				path := filepath.Join(t.TempDir(), "trace.json")
				b, e := json.Marshal(trace)
				must(e)
				must(os.WriteFile(path, b, 0600))
				must(s.Close())
				exe, e := os.Executable()
				must(e)
				cmd := exec.Command(exe, "-test.run", "^TestBacklogNativeCausalRevert2454$")
				cmd.Env = append(os.Environ(), "ZS_CAUSAL_TRACE_2454="+path, "ZS_CAUSAL_STORE_2454="+dir, "ZS_CAUSAL_TREE_2454="+trace.Tree)
				b, e = cmd.Output()
				must(e)
				var cli FileTreeCausalReport
				must(json.Unmarshal(b, &cli))
				if !cli.DryRun || cli.Applied || !slices.Equal(cli.Selected, dry.Selected) {
					t.Fatal("actual CLI plan", cli)
				}
				s, e = OpenStore(dir)
				must(e)
			}
			if removed == 0 || removed == n {
				t.Fatal("meaningful mixed selection", removed)
			}
			// Independent clean replay of retained declared dependencies only.
			want := maps.Clone(initial)
			results := map[int][32]byte{}
			for i, x := range steps {
				if selected[i] {
					continue
				}
				if at, ok := first[x.path]; ok && at < i {
					t.Fatal("retained later write to rollback group")
				}
				var reads [][]byte
				for _, p := range x.reads {
					b, ok := want[p]
					if !ok {
						t.Fatal("retained dependency absent")
					}
					reads = append(reads, b)
				}
				var ctx [][32]byte
				for _, j := range x.context {
					v, ok := results[j]
					if !ok {
						t.Fatal("retained context dependency absent")
					}
					ctx = append(ctx, v)
				}
				b := data(i, reads, ctx)
				if sha256.Sum256(b) != x.out {
					t.Fatal("retained replay divergence", i)
				}
				want[x.path] = b
				results[i] = x.out
			}
			if !bytes.Equal(want["/input-0"], initial["/input-0"]) {
				t.Fatal("requested reference state")
			}
			// Store exact source generation and root commitment, not an unbound path.
			ops = nil
			expectedInfo := map[string]FileTreeInfo{}
			for _, p := range slices.Sorted(maps.Keys(first)) {
				before := roots[first[p]]
				rd, e := s.FileTreeOpenReader(before.Tree, before.Gen)
				must(e)
				b, info, e := read(rd, p)
				must(rd.Close())
				if errors.Is(e, fs.ErrNotExist) {
					if _, ok := want[p]; ok {
						t.Fatal("retained replay expects missing path")
					}
					ops = append(ops, FileTreeOp{Op: "remove", Path: p})
					continue
				}
				must(e)
				if !bytes.Equal(b, want[p]) {
					t.Fatal("predecessor differs from independent replay", p)
				}
				expectedInfo[p] = info
				ops = append(ops, FileTreeOp{Op: "compose", Path: p, From: &ComposeSource{Tree: before.Tree, Generation: before.Gen, Commitment: fmt.Sprintf("%x", before.commit), Path: p}, SHA256: fmt.Sprintf("%x", sha256.Sum256(b))})
			}
			head := r
			rd, e := s.FileTreeOpenReader(head.Tree, head.Gen)
			must(e)
			for p, b := range want {
				if _, affected := first[p]; !affected {
					got, info, e := read(rd, p)
					must(e)
					if !bytes.Equal(got, b) {
						t.Fatal("retained current differs")
					}
					expectedInfo[p] = info
				}
			}
			must(rd.Close())
			check := func(rt *FileTreeRoot) {
				rd, e := s.FileTreeOpenReader(rt.Tree, rt.Gen)
				must(e)
				defer rd.Close()
				for p := range current {
					got, info, e := read(rd, p)
					b, ok := want[p]
					if !ok {
						if !errors.Is(e, fs.ErrNotExist) {
							t.Fatal("withdrawn path visible", p, e)
						}
						continue
					}
					must(e)
					v := expectedInfo[p]
					if !bytes.Equal(got, b) || info.Mode != v.Mode || info.UID != v.UID || info.GID != v.GID || !info.Mtime.Equal(v.Mtime) || info.Type != v.Type || info.Nlink != v.Nlink {
						t.Fatal("actual exact retained/restored file", p, info, v)
					}
				}
				if rt.Counts.Files != int64(len(want)) {
					t.Fatal("actual file inventory", rt.Counts.Files, len(want))
				}
			}
			s.sealSegments()
			beforeBytes := s.allocatedBytes()
			// Preview a mixed historical/current composition on a private native fork.
			preview, e := s.FileTreeFork(head.Tree, head.Gen)
			must(e)
			start := time.Now()
			preview, e = apply(preview, ops)
			must(e)
			check(preview)
			previewTime := time.Since(start)
			s.sealSegments()
			previewBytes := s.allocatedBytes()
			// The original head was not changed by preview; stale bound apply refuses.
			stale := *head
			stale.Gen--
			if _, e = apply(&stale, ops); e == nil {
				t.Fatal("stale plan publication")
			}
			r, e = s.FileTreeRootAt(head.Tree, 0)
			must(e)
			if r.commit != head.commit {
				t.Fatal("preview/stale attempt changed live head")
			}
			start = time.Now()
			report, e := s.FileTreeCausalRevert(trace, true)
			must(e)
			if !report.Applied || report.Root == nil || !slices.Equal(report.Selected, dry.Selected) {
				t.Fatal("native applied plan differs", report)
			}
			r = report.Root
			check(r)
			if _, e = s.FileTreeCausalRevert(trace, true); e == nil {
				t.Fatal("stale trace re-publication")
			}
			elapsed := time.Since(start)
			if r.Gen != head.Gen+1 {
				t.Fatal("not one native publication")
			}
			s.sealSegments()
			after := s.allocatedBytes()
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
			check(r)
			// Explicit unsupported alias scope is refused rather than
			// applying the flat-file proof to an incomplete namespace.
			fork, e := s.FileTreeFork(r.Tree, r.Gen)
			must(e)
			aliased, e := apply(fork, []FileTreeOp{{Op: "link", Path: "/input-0", To: "/alias"}})
			must(e)
			q := FileTreeCausalTrace{Version: 1, Tree: fork.Tree, Base: TransactionFrom{ID: fork.Tree, Generation: fork.Gen, Commitment: fmt.Sprintf("%x", fork.commit)}, Steps: []FileTreeCausalStep{{Generation: aliased.Gen, Commitment: fmt.Sprintf("%x", aliased.commit), Writes: []string{"/alias"}}}, Targets: []string{"/alias"}}
			if _, e = s.FileTreeCausalRevert(q, true); e == nil {
				t.Fatal("aliased workspace accepted under flat proof")
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual_calls=%d selected=%d retained=%d baseline_suffix_removed=%d selected_paths=%d surviving_files=%d preview_wall=%s publish_wall=%s allocated_preview_delta=%d allocated_publish_delta=%d", n, removed, n-removed, n, len(first), len(want), previewTime, elapsed, previewBytes-beforeBytes, after-previewBytes)
		})
	}
}
