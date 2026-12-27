package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"testing"
)

func TestBacklogCorpusWovenIdentity2091(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	root, e := s.FileTreeCreate()
	must(e)
	tree := root.Tree
	raw := make([]byte, 128<<10)
	rand.New(rand.NewSource(2091)).Read(raw)
	w, e := s.FileTreeOpen(tree, root.Gen)
	must(e)
	must(w.MkdirAll("samples", 0755))
	f, e := w.OpenFile("raw", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	must(e)
	n, e := f.WriteAt(raw, 0)
	must(e)
	if n != len(raw) {
		t.Fatal("short source")
	}
	must(f.Close())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	rd, e := s.FileTreeOpenReader(tree, root.Gen)
	must(e)
	rf, e := rd.Open("raw")
	must(e)
	ext, e := rf.refs(0, int64(len(raw)))
	must(e)
	if len(ext) == 0 || ext[0].flags == ftInline || ext[0].flags == ftWoven || ext[0].n < 8192 {
		t.Fatalf("source geometry %+v", ext)
	}
	source := ext[0]
	const length = 4096
	var roots []*FileTreeRoot
	var cards [][]byte
	var versions []string
	for _, start := range []int64{0, 2, 2} {
		w, e := s.FileTreeOpen(tree, root.Gen)
		must(e)
		f, e := w.OpenFile("samples/record.bin", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
		must(e)
		weave := (&ftWeave{lanes: []ftLane{{run: 2, stride: 4, start: start}}, src: []ftSource{{sum: source.sum, clen: source.clen, off: source.off, n: source.n}}}).seal()
		must(f.mapRange(0, length, []ftExt{{end: length, n: length, flags: ftWoven, weave: weave}}))
		must(f.Close())
		root, e = w.Commit()
		must(e)
		must(w.Close())
		check, e := s.FileTreeOpenReader(tree, root.Gen)
		must(e)
		f2, e := check.Open("samples/record.bin")
		must(e)
		got := make([]byte, length)
		n, e := f2.ReadAt(got, 0)
		must(e)
		if n != length {
			t.Fatal("short mapped")
		}
		want := make([]byte, length)
		for j := 0; j < length/2; j++ {
			copy(want[j*2:], raw[int(start)+j*4:int(start)+j*4+2])
		}
		if !bytes.Equal(want, got) {
			t.Fatal("valid woven layout reconstruction")
		}
		ver, e := cpTreeVersion(check, f2.Info)
		must(e)
		versions = append(versions, ver)
		roots = append(roots, root)
		cards = append(cards, got)
		check.Close()
	}
	rd.Close()
	if bytes.Equal(cards[0], cards[1]) || !bytes.Equal(cards[1], cards[2]) || versions[0] == versions[1] || versions[1] != versions[2] {
		t.Fatal("exact geometry compare")
	}
	corpus := newUUIDv7()
	var results []*CorpusBuilt
	for i, r := range roots {
		q := CorpusBuild{Version: corpusAPI, Tree: corpus, Create: i == 0, Sources: []CorpusSource{{Tree: tree, Gen: r.Gen, Prefix: "samples"}}, Samples: "files"}
		cr, e := s.CorpusBuild(context.Background(), q)
		must(e)
		results = append(results, cr)
		g, e := s.cpOpen(cr.Tree, cr.Generation)
		must(e)
		l, e := g.page(0)
		must(e)
		if len(l) != 1 || l[0].id != cpSampleID([]string{"bin"}, [][]byte{cards[i]}) || l[0].parts[0].item.SHA256 != fmt.Sprintf("%x", sha256.Sum256(cards[i])) {
			t.Fatal("native corpus exact changed layout", i)
		}
		g.close()
		c, e := s.CorpusVerify(context.Background(), cr.Tree, cr.Generation)
		must(e)
		if !c.OK {
			t.Fatal(c.Problems)
		}
		if i == 1 && cr.ItemsIndexed != 1 {
			t.Fatal("changed lane not indexed")
		}
		if i == 2 && cr.ItemsIndexed != 0 {
			t.Fatal("identical geometry was reindexed")
		}
	}
	fresh, e := s.CorpusBuild(context.Background(), CorpusBuild{Version: corpusAPI, Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Tree: tree, Gen: roots[1].Gen, Prefix: "samples"}}, Samples: "files"})
	must(e)
	if results[0].Root == results[1].Root || results[1].Root != fresh.Root || results[2].Root != fresh.Root {
		t.Fatal("independent fresh root parity")
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	c, e := s.CorpusVerify(context.Background(), corpus, results[2].Generation)
	must(e)
	if !c.OK {
		t.Fatal(c.Problems)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual normal woven layout edit via shared source: exact full fresh root and same-layout zero new items; source gens %d %d %d", roots[0].Gen, roots[1].Gen, roots[2].Gen)
}
