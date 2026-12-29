package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestBacklogNativeProofCollect3906(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type span struct {
		Offset, Length int64
		SHA            string
	}
	var files []struct {
		File         string
		Size         int64
		SourceSHA    string `json:"source_sha"`
		FooterRanges []span `json:"footer_ranges"`
		Queries      []struct{ Ranges []span }
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3887/out/result.json")
	must(e)
	must(json.Unmarshal(b, &files))
	var pins []struct{ Name, Path, SHA string }
	b, e = os.ReadFile("/tmp/zs-resume/studies/3837/out/producer.json")
	must(e)
	must(json.Unmarshal(b, &pins))
	if len(files) != 5 || len(pins) != 5 {
		t.Fatal("actual five sources")
	}
	dir := t.TempDir()
	for i, f := range files {
		p := pins[i]
		if p.Name != f.File || p.SHA != f.SourceSHA {
			t.Fatal("source binding")
		}
		b, e := os.ReadFile(p.Path)
		must(e)
		if int64(len(b)) != f.Size || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SourceSHA {
			t.Fatal("source SHA")
		}
		must(os.WriteFile(filepath.Join(dir, f.File), b, 0600))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	hole, e := w.OpenFile("/sparse", os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	must(hole.Truncate(32 << 20))
	must(hole.Close())
	root, e := w.Commit()
	must(e)
	must(w.Close())
	must(os.RemoveAll(dir))
	type arm struct {
		name   string
		q      []FileTreeProofRange
		want   []string
		output int64
		wire   []byte
	}
	var arms []arm
	for _, f := range files {
		groups := [][]span{f.FooterRanges, nil}
		for _, q := range f.Queries {
			groups[1] = append(groups[1], q.Ranges...)
		}
		for j, rs := range groups {
			a := arm{name: fmt.Sprintf("%s-%d", f.File, j)}
			for _, r := range rs {
				a.q = append(a.q, FileTreeProofRange{"/" + f.File, r.Offset, r.Length})
				a.want = append(a.want, r.SHA)
				a.output += r.Length
			}
			arms = append(arms, a)
		}
	}
	arms = append(arms, arm{name: "sparse-hole", q: []FileTreeProofRange{{"/sparse", 0, 32 << 20}}, want: []string{fmt.Sprintf("%x", sha256.Sum256(make([]byte, 32<<20)))}, output: 32 << 20})
	// Explicit previous producer path: same exact root, budgets, canonical wire,
	// full selected output materialized and discarded after source pieces verified.
	baseline := func(a *arm) ([]byte, error) {
		prefix, e := ftProofRequest(a.q, 64<<20, a.output)
		if e != nil {
			return nil, e
		}
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		if e != nil {
			return nil, e
		}
		defer rd.Close()
		defer s.beginRead()()
		p := &ftRangeProof{root: rd.root, pieces: map[[32]byte][]byte{}, nodes: map[[32]byte]*ftNode{}, load: s.casRead, used: int64(len(prefix) + 8 + len(rd.root.raw)), limit: 64 << 20}
		for _, q := range a.q {
			if _, _, e = p.read(q.Path, q.Off, q.Len); e != nil {
				return nil, e
			}
		}
		return p.wire(prefix)
	}
	candidate := func(a *arm) ([]byte, error) { return s.FileTreeRangeProof(root.Tree, root.Gen, a.q, 64<<20, a.output) }
	measure := func(fn func(*arm) ([]byte, error), a *arm) ([]byte, uint64) {
		runtime.GC()
		var m, n runtime.MemStats
		runtime.ReadMemStats(&m)
		wire, e := fn(a)
		must(e)
		runtime.ReadMemStats(&n)
		runtime.KeepAlive(wire)
		return wire, n.TotalAlloc - m.TotalAlloc
	}
	var oldTotal, newTotal uint64
	for i := range arms {
		a := &arms[i]
		x, e := baseline(a)
		must(e)
		y, e := candidate(a)
		must(e)
		if !bytes.Equal(x, y) {
			t.Fatal("warm canonical source proof")
		}
		a.wire = y
		var old, new []uint64
		for j := 0; j < 3; j++ {
			var x, y []byte
			var m, n uint64
			if (i+j)%2 == 0 {
				x, m = measure(baseline, a)
				y, n = measure(candidate, a)
			} else {
				y, n = measure(candidate, a)
				x, m = measure(baseline, a)
			}
			if !bytes.Equal(x, y) || !bytes.Equal(y, a.wire) {
				t.Fatal("exact producer wire")
			}
			old = append(old, m)
			new = append(new, n)
		}
		slices.Sort(old)
		slices.Sort(new)
		t.Logf("actual %s requested=%d wire=%d baselineAlloc=%d collectAlloc=%d", a.name, a.output, len(a.wire), old[1], new[1])
		if a.name == "sparse-hole" {
			if old[1] < new[1]+16<<20 {
				t.Fatal("sparse producer discarded allocation remains", old, new)
			}
		} else {
			oldTotal += old[1]
			newTotal += new[1]
		}
	}
	if newTotal >= oldTotal {
		t.Fatal("actual source panel no allocation improvement", oldTotal, newTotal)
	}
	must(s.FileTreeDelete(root.Tree))
	for _, a := range arms {
		v, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, a.q, a.wire, int64(len(a.wire)), a.output)
		must(e)
		for i, x := range v {
			if !x.Found || fmt.Sprintf("%x", sha256.Sum256(x.Data)) != a.want[i] {
				t.Fatal("source-retired exact materialized receiver", a.name, i)
			}
		}
	}
	t.Logf("actual Parquet aggregate median allocations baseline=%d collect=%d; sparse hole separate", oldTotal, newTotal)
}
