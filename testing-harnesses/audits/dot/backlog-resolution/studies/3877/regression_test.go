package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestBacklogNativeMergeResolutionHistory3877(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	body, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if len(body) < 1<<20 {
		t.Fatal("actual source")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	const N = 48
	const B = 4096
	content := func(arm, i int) []byte { at := (arm*N + i) * B; return body[at : at+B] }
	name := func(i int) string { return fmt.Sprintf("/p-%03d", i) }
	write := func(w *FileTree, arm, i int) {
		f, e := w.OpenFile(name(i), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(content(arm, i), 0)
		must(e)
		if n != B {
			t.Fatal("source write")
		}
		must(f.Close())
	}
	for i := 0; i < N; i++ {
		write(w, 0, i)
	}
	base, e := w.Commit()
	must(e)
	must(w.Close())
	fork := func(arm, lo, hi int) *FileTreeRoot {
		x, e := s.FileTreeFork(base.Tree, base.Gen)
		must(e)
		w, e := s.FileTreeOpen(x.Tree, x.Gen)
		must(e)
		for i := lo; i < hi; i++ {
			write(w, arm, i)
		}
		r, e := w.Commit()
		must(e)
		must(w.Close())
		return r
	}
	left := fork(1, 0, 24)
	right := fork(2, 16, 40)
	from := func(r *FileTreeRoot) TransactionFrom {
		return TransactionFrom{ID: r.Tree, Generation: r.Gen, Commitment: hex.EncodeToString(r.commit[:])}
	}
	baseFrom := from(base)
	req := TreeMergeRequest{From: from(right), Expect: left.Gen, Commitment: hex.EncodeToString(left.commit[:]), Base: &baseFrom, Plan: true}
	plan, e := s.FileTreeMerge(left.Tree, req)
	must(e)
	if plan.Status != "conflicts" || len(plan.Conflicts) < 8 {
		t.Fatal("actual merge conflict control", plan.Status, len(plan.Conflicts))
	}
	unchanged, e := s.FileTreeRootAt(left.Tree, 0)
	must(e)
	if unchanged.commit != left.commit {
		t.Fatal("plan published")
	}
	// Resolve exactly one overlapping content conflict as theirs; choose ours
	// for the remaining explicit conflicts. Path comes from the native plan.
	wantPath := ""
	for _, c := range plan.Conflicts {
		if strings.TrimPrefix(c.Path, "/") == "p-016" {
			wantPath = c.Path
			break
		}
	}
	if wantPath == "" {
		t.Fatal("planned overlap path not found", plan.Conflicts)
	}
	req.Plan = false
	req.Prefer = "ours"
	req.Resolve = map[string]string{wantPath: "theirs"}
	m, e := s.FileTreeMerge(left.Tree, req)
	must(e)
	if m.Status != "merged" || m.root == nil || m.root.Parent != left.commit || m.root.Origin != right.commit {
		t.Fatal("native merge ancestry", m.Status)
	}
	history := [][][32]byte{}
	for g, r0 := range []*FileTreeRoot{base, left, right, m.root} {
		r, e := s.FileTreeOpenReader(r0.Tree, r0.Gen)
		must(e)
		row := make([][32]byte, N)
		for i := 0; i < N; i++ {
			f, e := r.Open(name(i))
			must(e)
			b, e := io.ReadAll(io.NewSectionReader(f, 0, B))
			must(e)
			expected := 0
			if g == 1 && i < 24 {
				expected = 1
			}
			if g == 2 && i >= 16 && i < 40 {
				expected = 2
			}
			if g == 3 {
				switch {
				case i == 16:
					expected = 2
				case i < 24:
					expected = 1
				case i < 40:
					expected = 2
				}
			}
			if len(b) != B || !bytes.Equal(b, content(expected, i)) {
				t.Fatal("actual merged source bytes", g, i, expected)
			}
			row[i] = sha256.Sum256(b)
		}
		must(r.Close())
		history = append(history, row)
	}
	// An advisory event-index union with two parents is not sufficient. Latest
	// topological event may choose a different actual file from resolved merge.
	// Store only the needed explicit merged resolution witness, exact selected
	// ancestor event ordinal when equal to an actual ancestor, else new digest.
	bad, overrides, reference, newDigest := 0, 0, 0, 0
	for i := 0; i < N; i++ {
		mask := uint8(1)
		if history[1][i] != history[0][i] {
			mask |= 2
		}
		if history[2][i] != history[0][i] {
			mask |= 4
		}
		naive := 0
		if mask&4 != 0 {
			naive = 2
		} else if mask&2 != 0 {
			naive = 1
		}
		got := history[naive][i]
		if got != history[3][i] {
			bad++
			overrides++
			use := -1
			for g := 2; g >= 0; g-- {
				if history[g][i] == history[3][i] {
					use = g
					break
				}
			}
			if use >= 0 {
				got = history[use][i]
				reference++
			} else {
				got = history[3][i]
				newDigest++
			}
		}
		if got != history[3][i] {
			t.Fatal("exact resolved event", i)
		}
	}
	if bad != 7 || overrides != 7 || reference != 7 || newDigest != 0 {
		t.Fatal("nonvacuous merge witness", bad, overrides, reference, newDigest)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Logf("actual files=%d roots=4 plannedConflicts=%d resolved=%d naiveTopologicalErrors=%d explicitResolutionEvents=%d ancestorDigestReferences=%d newDigest=%d", N, len(plan.Conflicts), m.Resolved, bad, overrides, reference, newDigest)
}
