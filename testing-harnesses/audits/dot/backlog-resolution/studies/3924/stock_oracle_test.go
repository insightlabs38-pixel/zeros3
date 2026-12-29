package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"
)

func TestBacklogSelectiveIdentityAliasHistory3911(t *testing.T) {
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
	type state struct {
		aliases []string
		deps    []uint64
	}
	resolve := func(names *ftNames, id uint64) (state, error) {
		var out state
		for _, n := range names.at[id] {
			name, e := names.path(n.dir, n.name)
			if e != nil {
				return out, e
			}
			out.aliases = append(out.aliases, name)
			dir := n.dir
			for steps := 0; dir != ftRootIno; steps++ {
				if steps > 65536 {
					return out, fmt.Errorf("cycle")
				}
				out.deps = append(out.deps, dir)
				up := names.at[dir]
				if len(up) != 1 {
					return out, fmt.Errorf("bad ancestor")
				}
				dir = up[0].dir
			}
		}
		slices.Sort(out.aliases)
		slices.Sort(out.deps)
		out.deps = slices.Compact(out.deps)
		return out, nil
	}
	var retained *ftNames
	states := map[uint64]state{}
	postings := map[uint64]map[uint64]bool{}
	var previous *FileTreeRoot
	fullRows, initialRows, rawKeys, exactEntries, refresh, postingHits, totalEvents := 0, 0, 0, 0, 0, 0, 0
	for g, r := range roots {
		cur, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		must(e)
		stock, e := ftNamesOf(&cur.st.view, chosen)
		must(e)
		itr := cur.st.view.iter("")
		for itr.next() {
			fullRows++
			if g == 0 {
				initialRows++
			}
		}
		must(itr.err())
		candidates := map[uint64]bool{}
		if previous == nil {
			retained, e = ftNamesOf(&cur.st.view, chosen)
			must(e)
			for id := range chosen {
				candidates[id] = true
			}
		} else {
			old, e := s.FileTreeOpenReader(previous.Tree, previous.Gen)
			must(e)
			keys, e := s.ftDiffKeys(previous, r)
			must(e)
			rawKeys += len(keys)
			for _, k := range keys {
				if k[8] != ftKindEntry {
					continue
				}
				a, ao, e := old.st.view.get(k)
				must(e)
				b, bo, e := cur.st.view.get(k)
				must(e)
				if ao == bo && bytes.Equal(a, b) {
					continue
				}
				exactEntries++
				edge := ftName{ftKeyIno(k), k[9:]}
				if ao {
					typ, id, e := ftDecodeEntry(a)
					must(e)
					if typ == ftDir || chosen[id] {
						oldNames := retained.at[id]
						at := slices.Index(oldNames, edge)
						if at < 0 {
							t.Fatal("missing old edge")
						}
						retained.at[id] = slices.Delete(oldNames, at, at+1)
						if len(retained.at[id]) == 0 {
							delete(retained.at, id)
						}
					}
					if typ == ftDir {
						for affected := range postings[id] {
							candidates[affected] = true
							postingHits++
						}
					}
					if chosen[id] {
						candidates[id] = true
					}
				}
				if bo {
					typ, id, e := ftDecodeEntry(b)
					must(e)
					if typ == ftDir || chosen[id] {
						retained.at[id] = append(retained.at[id], edge)
					}
					if typ == ftDir {
						for affected := range postings[id] {
							candidates[affected] = true
							postingHits++
						}
					}
					if chosen[id] {
						candidates[id] = true
					}
				}
			}
			must(old.Close())
		}
		for id := range candidates {
			old := states[id]
			next, e := resolve(retained, id)
			must(e)
			refresh++
			if g == 0 || !slices.Equal(old.aliases, next.aliases) {
				totalEvents++
			}
			for _, dir := range old.deps {
				delete(postings[dir], id)
				if len(postings[dir]) == 0 {
					delete(postings, dir)
				}
			}
			for _, dir := range next.deps {
				if postings[dir] == nil {
					postings[dir] = map[uint64]bool{}
				}
				postings[dir][id] = true
			}
			states[id] = next
		}
		actual := map[uint64][]string{}
		must(cur.Walk("/", func(x FileTreeInfo) error {
			if chosen[x.Ino] && x.Type == 0 {
				actual[x.Ino] = append(actual[x.Ino], x.Path)
			}
			return nil
		}))
		for id := range chosen {
			expected, e := resolve(stock, id)
			must(e)
			walk := actual[id]
			slices.Sort(walk)
			if !slices.Equal(walk, expected.aliases) || !reflect.DeepEqual(expected, states[id]) {
				t.Fatal("selected inode alias state", g, id, walk, expected, states[id])
			}
		}
		if g == 6 && !slices.Equal(states[gzip.Ino].aliases, []string{"history-asyncio/gzip-alias"}) {
			t.Fatal("retained identity alias")
		}
		if (g == 7 || g == 8 || g == 10) && len(states[gzip.Ino].aliases) != 0 {
			t.Fatal("same-path recreation must not revive identity")
		}
		if g == 11 && !slices.Equal(states[gzip.Ino].aliases, []string{"gzip.py"}) {
			t.Fatal("revert identity")
		}
		must(cur.Close())
		previous = r
	}
	if refresh >= len(chosen)*len(roots)/2 || rawKeys >= fullRows || postingHits < 1 || exactEntries < 1 {
		t.Fatal("reference geometry", refresh, rawKeys, fullRows, postingHits, exactEntries)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual targets=%d roots=%d all map rows=%d initial rows=%d raw diff keys=%d exact entry changes=%d full selected checks=%d refresh=%d posting hits=%d events=%d", len(chosen), len(roots), fullRows, initialRows, rawKeys, exactEntries, len(chosen)*len(roots), refresh, postingHits, totalEvents)
}
