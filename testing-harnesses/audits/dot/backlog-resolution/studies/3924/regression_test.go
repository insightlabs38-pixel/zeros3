package main

import (
	"context"
	"errors"
	"os"
	"reflect"
	"slices"
	"testing"
)

func TestBacklogNativeAliasHistory3924(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir("/workspace/scratch/59970b1bf780/zs-workset3718/source", "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	base := root
	roots := []*FileTreeRoot{root}
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	var targets []uint64
	must(rd.Walk("/", func(x FileTreeInfo) error {
		if x.Type == 0 {
			targets = append(targets, x.Ino)
		}
		return nil
	}))
	slices.Sort(targets)
	targets = slices.Compact(targets)
	if len(targets) < 1000 {
		t.Fatal("real corpus", len(targets))
	}
	chosen := map[uint64]bool{}
	for i, id := range targets {
		if i%11 == 0 {
			chosen[id] = true
		}
	}
	gzip, e := rd.Stat("/gzip.py")
	must(e)
	chosen[gzip.Ino] = true
	must(rd.Close())
	write := func(w *FileTree, p string, i int, create bool) {
		flags := os.O_WRONLY
		if create {
			flags |= os.O_CREATE | os.O_TRUNC
		}
		f, e := w.OpenFile(p, flags, 0600)
		must(e)
		n, e := f.WriteAt(source[i*4096:(i+1)*4096], 0)
		must(e)
		if n != 4096 {
			t.Fatal("short write")
		}
		must(f.Close())
	}
	for g := 1; g <= 16; g++ {
		if g == 11 {
			req, e := revertRequest(TransactionRoot{Tree: root.Tree, Expect: root.Gen}, base.Gen)
			must(e)
			_, e = s.Transact(context.Background(), req)
			must(e)
			root, e = s.FileTreeRootAt(root.Tree, 0)
			must(e)
			roots = append(roots, root)
			continue
		}
		w, e = s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		switch g {
		case 2:
			must(w.Rename("/asyncio", "/history-asyncio"))
		case 3:
			must(w.Link("/gzip.py", "/history-alias"))
		case 4:
			write(w, "/history-alias", g, false)
		case 5:
			must(w.Remove("/gzip.py"))
		case 6:
			must(w.Rename("/history-alias", "/history-asyncio/gzip-alias"))
		case 7:
			must(w.Remove("/history-asyncio/gzip-alias"))
		case 8:
			write(w, "/gzip.py", g, true)
		case 9:
			must(w.Rename("/history-asyncio", "/history-asyncio2"))
		case 10:
			must(w.Rename("/history-asyncio2", "/asyncio"))
		case 12:
			must(w.Link("/gzip.py", "/history-alias"))
		case 13:
			must(w.Remove("/history-alias"))
		case 14:
			must(w.Rename("/asyncio", "/history-asyncio"))
		case 15:
			must(w.Rename("/history-asyncio", "/asyncio"))
		default:
			write(w, "/gzip.py", g, false)
		}
		root, e = w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, root)
	}

	var ids []uint64
	for id := range chosen {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var gens []uint64
	var expected []FileTreeAliasHistoryEvent
	old := map[uint64][]string{}
	var bytesTotal int64
	for g, r := range roots {
		gens = append(gens, r.Gen)
		rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		must(e)
		current := map[uint64][]string{}
		must(rd.Walk("/", func(x FileTreeInfo) error {
			if x.Type == 0 && chosen[x.Ino] {
				current[x.Ino] = append(current[x.Ino], x.Path)
			}
			return nil
		}))
		for _, id := range ids {
			v := current[id]
			slices.Sort(v)
			if g == 0 || !slices.Equal(v, old[id]) {
				expected = append(expected, FileTreeAliasHistoryEvent{r.Gen, r.commit, id, v})
				for _, x := range v {
					bytesTotal += int64(len(x))
				}
			}
			old[id] = v
		}
		must(rd.Close())
	}
	var got []FileTreeAliasHistoryEvent
	collect := func(v FileTreeAliasHistoryEvent) error {
		q := v
		q.Aliases = slices.Clone(v.Aliases)
		got = append(got, q)
		if len(v.Aliases) > 0 {
			v.Aliases[0] = "callback mutation"
		}
		return nil
	}
	stats, e := s.FileTreeAliasHistory(base.Tree, gens, base.commit, ids, int64(len(expected)), bytesTotal, collect)
	must(e)
	if !reflect.DeepEqual(got, expected) {
		t.Fatal("exact stock aliases", len(got), len(expected))
	}
	if stats.Events != int64(len(expected)) || stats.AliasBytes != bytesTotal || stats.Refreshed >= int64(len(ids)*len(gens)/2) || stats.PostingVisits < 1 || stats.FullScans < 1 {
		t.Fatal("actual geometry", stats)
	}
	discard := func(v FileTreeAliasHistoryEvent) error { return nil }
	if _, e = s.FileTreeAliasHistory(base.Tree, gens, root.commit, ids, 100000, 1<<30, discard); e == nil {
		t.Fatal("wrong origin")
	}
	if _, e = s.FileTreeAliasHistory(base.Tree, []uint64{gens[0], gens[2]}, base.commit, ids, 100000, 1<<30, discard); e == nil {
		t.Fatal("parent gap")
	}
	if _, e = s.FileTreeAliasHistory(base.Tree, gens, base.commit, []uint64{ids[0], ids[0]}, 100000, 1<<30, discard); e == nil {
		t.Fatal("duplicate inode")
	}
	if _, e = s.FileTreeAliasHistory(base.Tree, gens, base.commit, []uint64{1 << 45}, 100000, 1<<30, discard); e == nil {
		t.Fatal("absent origin inode")
	}
	if _, e = s.FileTreeAliasHistory(base.Tree, gens, base.commit, ids, int64(len(expected))-1, bytesTotal, discard); e == nil {
		t.Fatal("event budget")
	}
	if _, e = s.FileTreeAliasHistory(base.Tree, gens, base.commit, ids, int64(len(expected)), bytesTotal-1, discard); e == nil {
		t.Fatal("byte budget")
	}
	stop := errors.New("deliberate callback stop")
	called := 0
	partial, e := s.FileTreeAliasHistory(base.Tree, gens, base.commit, ids, 100000, 1<<30, func(v FileTreeAliasHistoryEvent) error {
		called++
		if called == 3 {
			return stop
		}
		return nil
	})
	if !errors.Is(e, stop) || partial.Events != 2 {
		t.Fatal("callback prefix", partial, e)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual aliases targets=%d roots=%d full checks=%d refresh=%d events=%d aliasBytes=%d postings=%d fullScans=%d exact", len(ids), len(gens), len(ids)*len(gens), stats.Refreshed, stats.Events, stats.AliasBytes, stats.PostingVisits, stats.FullScans)
}
