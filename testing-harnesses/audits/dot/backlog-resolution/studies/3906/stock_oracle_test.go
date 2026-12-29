package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeStreamingProofBatches3897(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var files []struct {
		Name, Path, SHA string
		Size            int64
		Queries         []struct {
			Group, Cols int
			Ranges      []struct {
				Offset, Length int64
				SHA            string
			}
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3837/out/producer.json")
	must(e)
	must(json.Unmarshal(raw, &files))
	if len(files) != 5 {
		t.Fatal("actual Arrow count")
	}
	dir := t.TempDir()
	for _, x := range files {
		b, e := os.ReadFile(x.Path)
		must(e)
		if int64(len(b)) != x.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("source identity")
		}
		must(os.WriteFile(filepath.Join(dir, x.Name), b, 0600))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	must(os.RemoveAll(dir))
	var groups [][]FileTreeProofRange
	var hashes [][]string
	var totalOut int64
	for _, x := range files {
		for _, g := range x.Queries {
			if g.Cols > 8 {
				continue
			}
			var q []FileTreeProofRange
			var h []string
			for _, r := range g.Ranges {
				q = append(q, FileTreeProofRange{"/" + x.Name, r.Offset, r.Length})
				h = append(h, r.SHA)
				totalOut += r.Length
			}
			groups = append(groups, q)
			hashes = append(hashes, h)
		}
	}
	if len(groups) != 50 {
		t.Fatal("actual 50 groups")
	}
	flatten := func(a, b int) (q []FileTreeProofRange, h []string) {
		for i := a; i < b; i++ {
			q = append(q, groups[i]...)
			h = append(h, hashes[i]...)
		}
		return
	}
	const capWire = 408643
	var frames []struct {
		a, b int
		wire []byte
	}
	var outputTotal, peak int64
	completed, e := s.FileTreeRangeProofBatches(root.Tree, root.Gen, groups, capWire, totalOut, func(a, b int, wire []byte) error {
		if a < 0 || b <= a || b > len(groups) || int64(len(wire)) > capWire {
			t.Fatal("batch scope")
		}
		q, want := flatten(a, b)
		actual, e := s.FileTreeRangeProof(root.Tree, root.Gen, q, capWire, totalOut)
		must(e)
		if !bytes.Equal(wire, actual) {
			t.Fatal("canonical same as ordinary proof")
		}
		// A callback runs without the store read lock; the root is still held.
		if e = s.FileTreeDelete(root.Tree); e == nil {
			t.Fatal("source retired during batch callback")
		}
		if b < len(groups) {
			next, _ := flatten(a, b+1)
			if _, e = s.FileTreeRangeProof(root.Tree, root.Gen, next, capWire, totalOut); e == nil {
				t.Fatal("nonmaximal contiguous batch")
			}
		}
		got, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, q, wire, capWire, totalOut)
		must(e)
		for i, v := range got {
			if !v.Found || fmt.Sprintf("%x", sha256.Sum256(v.Data)) != want[i] {
				t.Fatal("external selected SHA")
			}
		}
		frames = append(frames, struct {
			a, b int
			wire []byte
		}{a, b, bytes.Clone(wire)})
		outputTotal += int64(len(wire))
		peak = max(peak, int64(len(wire)))
		return nil
	})
	must(e)
	if completed != len(groups) || len(frames) < 2 {
		t.Fatal("count", completed, len(frames))
	}
	stop := errors.New("consumer stopped")
	completed, e = s.FileTreeRangeProofBatches(root.Tree, root.Gen, groups, capWire, totalOut, func(a, b int, wire []byte) error { return stop })
	if !errors.Is(e, stop) || completed != 0 {
		t.Fatal("callback error not preserved", completed, e)
	}
	// A later impossible output request cannot invalidate already completed callbacks.
	bad := append([][]FileTreeProofRange(nil), groups...)
	bad = append(bad, []FileTreeProofRange{{"/" + files[0].Name, 0, totalOut + 1}})
	calls := 0
	completed, e = s.FileTreeRangeProofBatches(root.Tree, root.Gen, bad, capWire, totalOut, func(a, b int, wire []byte) error { calls++; return nil })
	if e == nil || completed == 0 || completed >= len(bad) || calls == 0 {
		t.Fatal("late partial delivery", completed, calls, e)
	}
	emptyCalls := 0
	completed, e = s.FileTreeRangeProofBatches(root.Tree, root.Gen, [][]FileTreeProofRange{nil, nil}, 1<<20, 0, func(a, b int, wire []byte) error {
		emptyCalls++
		if a != 0 || b != 2 {
			t.Fatal("empty group membership")
		}
		_, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, nil, wire, 1<<20, 0)
		return e
	})
	must(e)
	if completed != 2 || emptyCalls != 1 {
		t.Fatal("empty groups")
	}
	must(s.FileTreeDelete(root.Tree))
	for _, f := range frames {
		q, want := flatten(f.a, f.b)
		got, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, q, f.wire, capWire, totalOut)
		must(e)
		for i, v := range got {
			if fmt.Sprintf("%x", sha256.Sum256(v.Data)) != want[i] {
				t.Fatal("offline source retirement")
			}
		}
	}
	t.Logf("actual streaming source-order groups=%d envelopes=%d total=%d peak=%d maxWire=%d selected=%d exact ordinary frames and partial output", len(groups), len(frames), outputTotal, peak, capWire, totalOut)
}
