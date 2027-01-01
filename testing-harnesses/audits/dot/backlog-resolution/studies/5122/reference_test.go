package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// Test-only exact shared frontier with ordered leaf streaming. The incumbent
// parent keys are the first keys in child subtrees; keep only refs/first keys
// while finding shared nodes, then compare two borrowed leaves at a time.
type diffLeaf5122 struct {
	ref volRef
	lo  string
}
type diffCursor5122 struct {
	refs      []diffLeaf5122
	at, row   int
	node      *ftNode
	st        *RecordsDiffResult
	second    bool
	s         *Store
	raw, peak int64
	prior     string
}

func (c *diffCursor5122) fill() error {
	if c.node != nil && c.row < len(c.node.keys) {
		return nil
	}
	c.node = nil
	c.raw = 0
	c.row = 0
	if c.at >= len(c.refs) {
		return nil
	}
	x := c.refs[c.at]
	c.at++
	n, e := c.s.mapNode(recMap, x.ref)
	if e != nil {
		return e
	}
	if len(n.keys) == 0 || x.lo != "" && n.keys[0] != x.lo || c.prior != "" && n.keys[0] <= c.prior {
		return fmt.Errorf("inconsistent leaf bounds")
	}
	c.node = n
	c.prior = n.keys[len(n.keys)-1]
	c.raw = int64(x.ref.n)
	c.peak = max(c.peak, c.raw)
	c.st.NodesRead++
	if c.second && c.st.second != nil {
		c.st.second(x.ref)
	}
	return nil
}
func streamDiff5122(s *Store, a, b volRef, st *RecordsDiffResult, fn func(string, []byte, []byte) error) (peak int64, err error) {
	if a == b {
		return 0, nil
	}
	sa, sb := map[[32]byte]diffLeaf5122{}, map[[32]byte]diffLeaf5122{}
	if a.n > 0 {
		sa[a.sum] = diffLeaf5122{ref: a}
	}
	if b.n > 0 {
		sb[b.sum] = diffLeaf5122{ref: b}
	}
	var leaves [2][]diffLeaf5122
	expand := func(in map[[32]byte]diffLeaf5122, level int, second bool) (map[[32]byte]diffLeaf5122, error) {
		out := map[[32]byte]diffLeaf5122{}
		for sum, x := range in {
			if int(x.ref.level) != level {
				out[sum] = x
				continue
			}
			if level == 0 {
				i := 0
				if second {
					i = 1
				}
				leaves[i] = append(leaves[i], x)
				continue
			}
			n, e := s.mapNode(recMap, x.ref)
			if e != nil {
				return nil, e
			}
			st.NodesRead++
			if second && st.second != nil {
				st.second(x.ref)
			}
			for i, k := range n.kids {
				out[k.sum] = diffLeaf5122{k, n.keys[i]}
			}
		}
		return out, nil
	}
	for level := max(int(a.level), int(b.level)); len(sa) > 0 || len(sb) > 0; level-- {
		for sum, x := range sa {
			if y, ok := sb[sum]; ok && x.ref.level == y.ref.level {
				delete(sa, sum)
				delete(sb, sum)
				st.Shared++
			}
		}
		if level < 0 {
			return 0, fmt.Errorf("unresolved frontier")
		}
		if sa, err = expand(sa, level, false); err != nil {
			return 0, err
		}
		if sb, err = expand(sb, level, true); err != nil {
			return 0, err
		}
	}
	for i := range leaves {
		slices.SortFunc(leaves[i], func(x, y diffLeaf5122) int { return strings.Compare(x.lo, y.lo) })
	}
	x, y := diffCursor5122{refs: leaves[0], s: s, st: st}, diffCursor5122{refs: leaves[1], s: s, st: st, second: true}
	for {
		if e := x.fill(); e != nil {
			return peak, e
		}
		if e := y.fill(); e != nil {
			return peak, e
		}
		peak = max(peak, x.raw+y.raw)
		if x.node == nil && y.node == nil {
			return peak, nil
		}
		if y.node == nil || x.node != nil && x.node.keys[x.row] < y.node.keys[y.row] {
			if e := fn(x.node.keys[x.row], x.node.vals[x.row], nil); e != nil {
				return peak, e
			}
			x.row++
			continue
		}
		if x.node == nil || y.node.keys[y.row] < x.node.keys[x.row] {
			if e := fn(y.node.keys[y.row], nil, y.node.vals[y.row]); e != nil {
				return peak, e
			}
			y.row++
			continue
		}
		if !bytes.Equal(x.node.vals[x.row], y.node.vals[y.row]) {
			if e := fn(x.node.keys[x.row], x.node.vals[x.row], y.node.vals[y.row]); e != nil {
				return peak, e
			}
		}
		x.row++
		y.row++
	}
}

type diffReceipt5122 struct {
	sum           [32]byte
	n             int
	reads, shared int
	refs          map[volRef]bool
	peak, alloc   int64
	ms            float64
}

func hashDiff5122(h hash.Hash, k string, x, y []byte) {
	for _, b := range [][]byte{[]byte(k), x, y} {
		h.Write(binary.AppendUvarint(nil, uint64(len(b))*2+uint64(b2i(b != nil))))
		h.Write(b)
	}
}
func fullDiff5122(s *Store, a, b volRef, fn func(string, []byte, []byte) error) error {
	av, bv := ftView{s: s, kind: recMap, tree: a}, ftView{s: s, kind: recMap, tree: b}
	x, y := av.iter(""), bv.iter("")
	xok, yok := x.next(), y.next()
	for xok || yok {
		switch {
		case !yok || xok && x.key < y.key:
			if e := fn(x.key, x.val, nil); e != nil {
				return e
			}
			xok = x.next()
		case !xok || y.key < x.key:
			if e := fn(y.key, nil, y.val); e != nil {
				return e
			}
			yok = y.next()
		default:
			if !bytes.Equal(x.val, y.val) {
				if e := fn(x.key, x.val, y.val); e != nil {
					return e
				}
			}
			xok, yok = x.next(), y.next()
		}
	}
	if e := x.err(); e != nil {
		return e
	}
	return y.err()
}
func TestNativeStreamingRecordDiff5122(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1, 2}, Fields: []TypedField{{ID: 1, Name: "family", Type: TypedType{Kind: TypedUint32}, Since: 1}, {ID: 2, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 3, Name: "payload", Type: TypedType{Kind: TypedText}, Since: 1}}}
	head, e := s.TypedCreate(schema, "diff reference")
	must(e)
	var counts [2]int
	var samples [2][][]byte
	key := func(f, i int) []TypedValue { return []TypedValue{TypedUint(uint64(f)), TypedUint(uint64(i))} }
	for fam, path := range []string{"fixtures/sqlite5003/base.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz"} {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5122"), path))
		must(e)
		z, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(z)
		sc.Buffer(make([]byte, 64<<10), 4<<20)
		b := TypedBatch{Expect: head.Gen}
		flush := func() {
			if len(b.Ops) == 0 {
				return
			}
			r, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = r.Root
			b = TypedBatch{Expect: head.Gen}
		}
		for sc.Scan() {
			v := bytes.Clone(sc.Bytes())
			samples[fam] = append(samples[fam], v)
			b.Ops = append(b.Ops, TypedOp{Op: "put", Key: key(fam, counts[fam]), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(v)}}})
			counts[fam]++
			if len(b.Ops) == 2048 {
				flush()
			}
		}
		must(sc.Err())
		must(z.Close())
		must(f.Close())
		flush()
	}
	if counts != [2]int{16000, 21559} {
		t.Fatal(counts)
	}
	small, e := s.TypedCreate(schema, "small reference")
	must(e)
	sb := TypedBatch{Expect: small.Gen}
	for i := 0; i < 20; i++ {
		sb.Ops = append(sb.Ops, TypedOp{Op: "put", Key: key(0, i), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(samples[0][i])}}})
	}
	sr, e := s.TypedCommit(small.ID, &sb)
	must(e)
	small = sr.Root
	pairs := [][2]volRef{{head.tree, head.tree}, {volRef{}, head.tree}, {head.tree, volRef{}}, {small.tree, head.tree}, {head.tree, small.tree}}
	for phase := 0; phase < 4; phase++ {
		base := head
		b := TypedBatch{Expect: base.Gen}
		rng := rand.New(rand.NewSource(int64(5122 + phase)))
		n := 20
		if phase == 2 {
			n = 2048
		}
		seen := map[int]bool{}
		for len(seen) < n {
			i := rng.Intn(counts[0])
			if phase == 2 {
				i = len(seen)
			}
			if seen[i] {
				continue
			}
			seen[i] = true
			v := append(bytes.Clone(samples[0][i]), byte('A'+phase))
			b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(0, i), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(v)}}})
		}
		if phase == 1 {
			b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: key(1, 5)}, TypedOp{Op: "insert", Key: key(1, counts[1]), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(samples[1][0])}}})
		}
		if phase == 3 {
			b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(1, 0), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(bytes.Join(samples[1][:128], []byte("\n")))}}})
		}
		r, e := s.TypedCommit(head.ID, &b)
		must(e)
		head = r.Root
		pairs = append(pairs, [2]volRef{base.tree, head.tree}, [2]volRef{head.tree, base.tree})
	}
	rec := func(pair [2]volRef, arm int) (r diffReceipt5122) {
		h := sha256.New()
		r.refs = map[volRef]bool{}
		st := RecordsDiffResult{second: func(v volRef) { r.refs[v] = true }}
		fn := func(k string, x, y []byte) error { hashDiff5122(h, k, x, y); r.n++; return nil }
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := time.Now()
		switch arm {
		case 0:
			must(fullDiff5122(s, pair[0], pair[1], fn))
		case 1:
			must(s.recDiffTrees(pair[0], pair[1], &st, fn))
		case 2:
			r.peak, e = streamDiff5122(s, pair[0], pair[1], &st, fn)
			must(e)
		}
		r.ms = float64(time.Since(start).Microseconds()) / 1000
		runtime.ReadMemStats(&b)
		r.alloc = int64(b.TotalAlloc - a.TotalAlloc)
		r.reads, r.shared = st.NodesRead, st.Shared
		copy(r.sum[:], h.Sum(nil))
		return r
	}
	for i, p := range pairs {
		oracle := rec(p, 0)
		for rep := 0; rep < 3; rep++ {
			var old, new diffReceipt5122
			if rep%2 == 0 {
				old = rec(p, 1)
				new = rec(p, 2)
			} else {
				new = rec(p, 2)
				old = rec(p, 1)
			}
			if old.sum != oracle.sum || new.sum != oracle.sum || old.n != oracle.n || new.n != oracle.n || old.reads != new.reads || old.shared != new.shared || len(old.refs) != len(new.refs) {
				t.Fatal("different exact diff", i, old, new, oracle)
			}
			for k := range old.refs {
				if !new.refs[k] {
					t.Fatal("missing second node", i, k)
				}
			}
			t.Logf("case=%d repeat=%d rows=%d depth=%d/%d reads=%d shared=%d old_alloc=%d new_alloc=%d old_ms=%.3f new_ms=%.3f borrowed_leaf_pair_raw_peak=%d exact=true", i, rep, new.n, p[0].level, p[1].level, new.reads, new.shared, old.alloc, new.alloc, old.ms, new.ms, new.peak)
		}
	}
}
