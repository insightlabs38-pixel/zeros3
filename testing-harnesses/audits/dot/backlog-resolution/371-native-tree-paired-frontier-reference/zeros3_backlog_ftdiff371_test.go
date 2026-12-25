package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"
)

type ft371Front struct {
	key  string
	ref  volRef
	node *ftNode
}
type ft371Stats struct {
	loaded, common, beforeOnly, afterOnly int
	oldData, newData                      int
}

func ft371Needs(s *Store, r, base *FileTreeRoot, verifyCommon bool) ([]bundleChunkDesc, ft371Stats, error) {
	var st ft371Stats
	have := map[[32]byte]bool{}
	var out []bundleChunkDesc
	var newData []bundleChunkDesc
	read := func(ref volRef) (*ftNode, error) { st.loaded++; return s.ftNode(ref) }
	seenProof := map[[32]byte]bool{}
	var proof func(volRef) error
	proof = func(ref volRef) error {
		if !verifyCommon || ref.level == 0 || ref.level == volRunLevel || seenProof[ref.sum] {
			return nil
		}
		n, e := read(ref)
		if e != nil {
			return e
		}
		seenProof[ref.sum] = true
		for _, child := range n.kids {
			if e = proof(child); e != nil {
				return e
			}
		}
		return nil
	}

	collect := func(ref volRef, n *ftNode, old bool) error {
		if old {
			st.beforeOnly++
		} else {
			st.afterOnly++
			out = append(out, bundleChunkDesc{ref.sum, ref.n})
		}
		if ref.level != 0 && ref.level != volRunLevel {
			return nil
		}
		for i, v := range n.vals {
			k := n.keys[i]
			if len(v) == 0 || k[8] != ftKindExtent || v[0] == ftInline {
				continue
			}
			e, err := ftDecodeExtent(k, v)
			if err != nil {
				return err
			}
			if old {
				have[e.sum] = true
				st.oldData++
			} else {
				newData = append(newData, bundleChunkDesc{e.sum, uint32(e.clen)})
				st.newData++
			}
		}
		return nil
	}
	// Each stack is a sorted DFS frontier (lowest first-key at the end).
	// Equal first-key and digest/level allow a full verified-identical subtree
	// to be skipped. Different parent partitioning is handled by expanding the
	// earlier frontier or the higher level at equal keys.
	var a, b []ft371Front
	seed := func(ref volRef) ([]ft371Front, error) {
		if ref.n == 0 {
			return nil, nil
		}
		n, e := read(ref)
		if e != nil {
			return nil, e
		}
		return []ft371Front{{n.keys[0], ref, n}}, nil
	}
	var e error
	if r.tree == base.tree {
		if r.tree.n != 0 {
			st.common++
			if e = proof(r.tree); e != nil {
				return nil, st, e
			}
		}
	} else {
		a, e = seed(base.tree)
		if e != nil {
			return nil, st, e
		}
		b, e = seed(r.tree)
		if e != nil {
			return nil, st, e
		}
	}
	take := func(q *[]ft371Front, old bool) error {
		v := (*q)[len(*q)-1]
		*q = (*q)[:len(*q)-1]
		n := v.node
		if n == nil {
			var e error
			n, e = read(v.ref)
			if e != nil {
				return e
			}
		}
		if e := collect(v.ref, n, old); e != nil {
			return e
		}
		if v.ref.level > 0 {
			for i := len(n.kids) - 1; i >= 0; i-- {
				*q = append(*q, ft371Front{n.keys[i], n.kids[i], nil})
			}
		}
		return nil
	}
	for len(a)+len(b) > 0 {
		if len(a) == 0 {
			if e = take(&b, false); e != nil {
				return nil, st, e
			}
			continue
		}
		if len(b) == 0 {
			if e = take(&a, true); e != nil {
				return nil, st, e
			}
			continue
		}
		x, y := a[len(a)-1], b[len(b)-1]
		if x.key == y.key && x.ref == y.ref {
			if e = proof(x.ref); e != nil {
				return nil, st, e
			}
			a = a[:len(a)-1]
			b = b[:len(b)-1]
			st.common++
			continue
		}
		switch {
		case x.key < y.key || x.key == y.key && x.ref.level > y.ref.level:
			e = take(&a, true)
		case y.key < x.key || x.key == y.key && y.ref.level > x.ref.level:
			e = take(&b, false)
		default:
			if e = take(&a, true); e == nil {
				e = take(&b, false)
			}
		}
		if e != nil {
			return nil, st, e
		}
	}
	oldRuns, newRuns := map[[32]byte]volRef{}, map[[32]byte]volRef{}
	for _, q := range base.runs {
		oldRuns[q.sum] = q
	}
	for _, q := range r.runs {
		newRuns[q.sum] = q
	}
	for sum, q := range oldRuns {
		if _, ok := newRuns[sum]; ok {
			st.common++
			continue
		}
		n, e := read(q)
		if e != nil {
			return nil, st, e
		}
		if e = collect(q, n, true); e != nil {
			return nil, st, e
		}
	}
	for sum, q := range newRuns {
		if _, ok := oldRuns[sum]; ok {
			continue
		}
		n, e := read(q)
		if e != nil {
			return nil, st, e
		}
		if e = collect(q, n, false); e != nil {
			return nil, st, e
		}
	}
	for _, q := range newData {
		if !have[q.sha] {
			out = append(out, q)
		}
	}
	out, e = planBundleChunks(out)
	return out, st, e
}
func ft371Reset(s *Store) {
	s.vols.cache.mu.Lock()
	s.vols.cache.cur = nil
	s.vols.cache.old = nil
	s.vols.cache.bytes = 0
	s.vols.cache.mu.Unlock()
}
func ft371Measure(fn func() error) (time.Duration, uint64, error) {
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	now := time.Now()
	e := fn()
	d := time.Since(now)
	runtime.ReadMemStats(&b)
	return d, b.TotalAlloc - a.TotalAlloc, e
}
func TestBacklogFileTreeDiff371(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	source, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	elf, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	a, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(a.Tree, a.Gen)
	if e != nil {
		t.Fatal(e)
	}
	path := func(i int) string { return fmt.Sprintf("file-%06d", i) }
	put := func(w *FileTree, i int, data []byte, flag int) {
		f, e := w.OpenFile(path(i), flag, 0644)
		if e != nil {
			t.Fatal(e)
		}
		n, e := f.WriteAt(data, 0)
		if e != nil || n != len(data) {
			t.Fatal(n, e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	count := 4096
	if v := os.Getenv("ZEROS3_FT371_SCALE"); v != "" {
		var err error
		count, err = strconv.Atoi(v)
		if err != nil || count < 4096 {
			t.Fatal("scale", v)
		}
	}
	for i := range count {
		off := (i * 7919) % (len(source) - 16384)
		n := 1024
		if i%8 == 0 {
			n = 16384
		}
		put(w, i, source[off:off+n], os.O_CREATE|os.O_RDWR)
	}
	a, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	// Ordinary overlay and forced-fold control use exactly the same native writer.
	put(w, 1991, elf[1<<20:1<<20+1024], os.O_RDWR)
	b, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	oldLimit := ftOverlayBytes
	ftOverlayBytes = 1
	defer func() { ftOverlayBytes = oldLimit }()
	put(w, 1337, elf[2<<20:2<<20+16384], os.O_RDWR)
	c, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	for i := range 64 {
		if e = w.Rename(path(i*61), fmt.Sprintf("moved-%03d", i)); e != nil {
			t.Fatal(e)
		}
	}
	d, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	f, e := s.FileTreeFork(a.Tree, a.Gen)
	if e != nil {
		t.Fatal(e)
	}
	fw, e := s.FileTreeOpen(f.Tree, f.Gen)
	if e != nil {
		t.Fatal(e)
	}
	put(fw, 777, elf[3<<20:3<<20+1024], os.O_RDWR)
	for i := count; i < count+512; i++ {
		off := (i * 7919) % (len(source) - 2048)
		put(fw, i, source[off:off+2048], os.O_CREATE|os.O_RDWR)
	}
	f, e = fw.Commit()
	if e != nil {
		t.Fatal(e)
	}
	fw.Close()
	// Full independent native proof is required before this reference prunes.
	roots := []*FileTreeRoot{a, b, c, d, f}
	for _, r := range roots {
		rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if e = rd.Check(); e != nil {
			t.Fatal(e)
		}
		if _, e = rd.Digest(); e != nil {
			t.Fatal(e)
		}
		rd.Close()
	}
	vv, e := s.Verify(true)
	if e != nil || !vv.OK() {
		t.Fatal(e, vv.Issues)
	}
	for i, x := range roots {
		for j, y := range roots {
			var gold, got []bundleChunkDesc
			var st ft371Stats
			ft371Reset(s)
			oldWall, oldAlloc, e := ft371Measure(func() error { var e error; gold, e = s.ftNeeds(y, x); return e })
			if e != nil {
				t.Fatal(e)
			}
			ft371Reset(s)
			newWall, newAlloc, e := ft371Measure(func() error { var e error; got, st, e = ft371Needs(s, y, x, false); return e })
			if e != nil {
				t.Fatal(e)
			}
			if !slices.Equal(gold, got) {
				t.Fatalf("native descriptor mismatch %d→%d stock=%d candidate=%d", i, j, len(gold), len(got))
			}
			var checked []bundleChunkDesc
			var cst ft371Stats
			ft371Reset(s)
			checkedWall, checkedAlloc, e := ft371Measure(func() error { var e error; checked, cst, e = ft371Needs(s, y, x, true); return e })
			if e != nil || !slices.Equal(gold, checked) {
				t.Fatal("checked shared internal reference mismatch", i, j, e)
			}
			t.Logf("checked pair=%d→%d stock_wall=%s checked_wall=%s stock_alloc=%d checked_alloc=%d checked_node_reads=%d", i, j, oldWall, checkedWall, oldAlloc, checkedAlloc, cst.loaded)

			// Identical native bundle descriptor bytes (digest and lengths), not just count.
			var gbuf, nbuf bytes.Buffer
			for _, z := range gold {
				fmt.Fprintf(&gbuf, "%x:%d\n", z.sha, z.length)
			}
			for _, z := range got {
				fmt.Fprintf(&nbuf, "%x:%d\n", z.sha, z.length)
			}
			if !bytes.Equal(gbuf.Bytes(), nbuf.Bytes()) {
				t.Fatal("descriptor bytes")
			}
			t.Logf("pair=%d→%d levels=%d/%d overlays=%d/%d descriptors=%d pruned_common=%d candidate_node_reads=%d old_only=%d new_only=%d stock_wall=%s candidate_wall=%s stock_alloc=%d candidate_alloc=%d", i, j, x.tree.level, y.tree.level, len(x.runs), len(y.runs), len(got), st.common, st.loaded, st.beforeOnly, st.afterOnly, oldWall, newWall, oldAlloc, newAlloc)
		}
	}
}
