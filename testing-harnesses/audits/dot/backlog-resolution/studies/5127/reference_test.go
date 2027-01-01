package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type oldRow5127 struct {
	ref   volRef
	idx   int
	value []byte
}

func oldLeaves5127(s *Store, root volRef) (map[string]oldRow5127, int64, error) {
	out := map[string]oldRow5127{}
	var raw int64
	var walk func(volRef) error
	walk = func(r volRef) error {
		if r.n == 0 {
			return nil
		}
		n, e := s.mapNode(recMap, r)
		if e != nil {
			return e
		}
		raw += int64(r.n)
		if r.level != 0 {
			for _, k := range n.kids {
				if e = walk(k); e != nil {
					return e
				}
			}
			return nil
		}
		for i, k := range n.keys {
			out[k] = oldRow5127{r, i, n.vals[i]}
		}
		return nil
	}
	e := walk(root)
	return out, raw, e
}

// Read only the prior leaf range capable of contributing equal target
// rows. The canonical map's parent lower bounds locate a verified leaf ref;
// preserve the actual old leaf ordinal so recipe bytes stay identical.
func localLeafMap5127(s *Store, base volRef, target *ftNode, inner, leaf map[volRef]int) (map[string]oldRow5127, error) {
	out := map[string]oldRow5127{}
	if len(target.keys) == 0 || base.n == 0 {
		return out, nil
	}
	low, high := target.keys[0], target.keys[len(target.keys)-1]
	c := ftCursor{s: s, kind: recMap, root: base, level: 1}
	c.seek(low)
	for c.valid() {
		ref := base
		if base.level > 0 {
			for j := 0; j < len(c.stack); j++ {
				if ref.level > 0 {
					inner[ref]++
				}
				f := c.stack[j]
				if j+1 < len(c.stack) {
					ref = f.n.kids[f.i]
				}
			}
		}
		// seek/next may already have visited this internal path even if
		// its first leaf starts after the target's last key.
		if c.key() > high {
			break
		}
		ref = c.kid()
		n, e := s.mapNode(recMap, ref)
		if e != nil {
			return nil, e
		}
		leaf[ref]++
		for i, k := range n.keys {
			if k >= low && k <= high {
				out[k] = oldRow5127{ref, i, n.vals[i]}
			}
		}
		c.next()
	}
	return out, c.err
}

// Exact node recipe, with a local table of independently verified old leaf
// references. Copy only runs of equal key AND encoded value; changed rows
// remain literals. Canonical encoding is still the existing native encoder.
func leafRecipe5127(n *ftNode, ref volRef, old map[string]oldRow5127) ([]byte, map[volRef]bool) {
	var refs []volRef
	idx := map[volRef]int{}
	var commands []byte
	used := map[volRef]bool{}
	uv := func(x int) { commands = binary.AppendUvarint(commands, uint64(x)) }
	for i := 0; i < len(n.keys); {
		o, ok := old[n.keys[i]]
		if ok && bytes.Equal(o.value, n.vals[i]) {
			j := i + 1
			for j < len(n.keys) {
				x, ok := old[n.keys[j]]
				if !ok || x.ref != o.ref || x.idx != o.idx+j-i || !bytes.Equal(x.value, n.vals[j]) {
					break
				}
				j++
			}
			k, ok := idx[o.ref]
			if !ok {
				k = len(refs)
				idx[o.ref] = k
				refs = append(refs, o.ref)
			}
			used[o.ref] = true
			commands = append(commands, 1)
			uv(k)
			uv(o.idx)
			uv(j - i)
			i = j
		} else {
			commands = append(commands, 2)
			uv(len(n.keys[i]))
			commands = append(commands, n.keys[i]...)
			uv(len(n.vals[i]))
			commands = append(commands, n.vals[i]...)
			i++
		}
	}
	p := append([]byte("ZRLR1"), ref.sum[:]...)
	p = binary.AppendUvarint(p, uint64(ref.n))
	p = binary.AppendUvarint(p, uint64(len(n.keys)))
	p = binary.AppendUvarint(p, uint64(len(refs)))
	for _, x := range refs {
		p = append(p, x.sum[:]...)
		p = binary.AppendUvarint(p, uint64(x.n))
	}
	p = append(p, commands...)
	return p, used
}
func replayLeaf5127(s *Store, raw []byte) ([]byte, error) {
	if len(raw) < 37 || string(raw[:5]) != "ZRLR1" {
		return nil, fmt.Errorf("bad recipe")
	}
	var expected [32]byte
	copy(expected[:], raw[5:37])
	r := bytes.NewReader(raw[37:])
	get := func() (int, error) {
		n, e := binary.ReadUvarint(r)
		if e != nil || n > 1<<24 {
			return 0, fmt.Errorf("recipe count")
		}
		return int(n), nil
	}
	size, e := get()
	if e != nil {
		return nil, e
	}
	rows, e := get()
	if e != nil {
		return nil, e
	}
	nr, e := get()
	if e != nil || nr > rows {
		return nil, fmt.Errorf("recipe refs")
	}
	refs := make([]*ftNode, nr)
	for i := range refs {
		var sum [32]byte
		if _, e = io.ReadFull(r, sum[:]); e != nil {
			return nil, e
		}
		n, e := get()
		if e != nil {
			return nil, e
		}
		refs[i], e = s.mapNode(recMap, volRef{sum: sum, n: uint32(n), level: 0})
		if e != nil {
			return nil, e
		}
	}
	out := &ftNode{kind: recMap}
	read := func() ([]byte, error) {
		n, e := get()
		if e != nil || n > r.Len() {
			return nil, fmt.Errorf("recipe literal")
		}
		b := make([]byte, n)
		_, e = io.ReadFull(r, b)
		return b, e
	}
	for len(out.keys) < rows {
		op, e := r.ReadByte()
		if e != nil {
			return nil, e
		}
		switch op {
		case 1:
			i, e := get()
			if e != nil || i >= len(refs) {
				return nil, fmt.Errorf("bad ref")
			}
			start, e := get()
			if e != nil {
				return nil, e
			}
			n, e := get()
			x := refs[i]
			if e != nil || n == 0 || start > len(x.keys) || n > len(x.keys)-start || n > rows-len(out.keys) {
				return nil, fmt.Errorf("bad copy")
			}
			out.keys = append(out.keys, x.keys[start:start+n]...)
			out.vals = append(out.vals, x.vals[start:start+n]...)
		case 2:
			k, e := read()
			if e != nil {
				return nil, e
			}
			v, e := read()
			if e != nil {
				return nil, e
			}
			out.keys = append(out.keys, string(k))
			out.vals = append(out.vals, v)
		default:
			return nil, fmt.Errorf("bad opcode")
		}
	}
	b := out.encode()
	if r.Len() != 0 || len(b) != size || sha256.Sum256(b) != expected {
		return nil, fmt.Errorf("recipe changed exact bytes")
	}
	if _, e = recMap.parse(b, 0); e != nil {
		return nil, e
	}
	return b, nil
}
func TestTypedVirtualLeafRecipe5127(t *testing.T) {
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
	head, e := s.TypedCreate(&TypedSchema{Number: 1, Next: 4, Key: []uint32{1, 2}, Fields: []TypedField{{ID: 1, Name: "family", Type: TypedType{Kind: TypedUint32}, Since: 1}, {ID: 2, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 3, Name: "payload", Type: TypedType{Kind: TypedText}, Since: 1}}}, "actual canonical leaf recipe")
	must(e)
	var counts [2]int
	var samples [2][][]byte
	key := func(f, i int) []TypedValue { return []TypedValue{TypedUint(uint64(f)), TypedUint(uint64(i))} }
	for fam, path := range []string{"fixtures/sqlite5003/base.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz"} {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5127"), path))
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
	for phase := 0; phase < 4; phase++ {
		base := head
		rd, e := s.TypedOpen(base.ID, base.Gen)
		must(e)
		b := TypedBatch{Expect: base.Gen}
		rng := rand.New(rand.NewSource(int64(5127 + phase)))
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
		now, e := s.TypedOpen(head.ID, head.Gen)
		must(e)
		baseStart := time.Now()
		old, baseBytes, e := oldLeaves5127(s, base.tree)
		baseMS := float64(time.Since(baseStart).Microseconds()) / 1000
		must(e)
		var refs []volRef
		var delta ftNode
		delta.kind = recMap
		delta.level = volRunLevel
		st := RecordsDiffResult{second: func(v volRef) { refs = append(refs, v) }}
		must(s.recDiffTrees(base.tree, head.tree, &st, func(k string, a, b []byte) error {
			delta.keys = append(delta.keys, k)
			delta.vals = append(delta.vals, bytes.Clone(b))
			return nil
		}))
		// Runs obey the same native node byte bound; the dense panel is
		// separated into disjoint sorted pieces, not a larger invented node.
		var runs []*ftNode
		runBytes := 0
		for lo := 0; lo < len(delta.keys); {
			hi, size := lo, 0
			for hi < len(delta.keys) && (hi == lo || size+len(delta.keys[hi])+len(delta.vals[hi])+20 <= cdcMaxChunkSize/2) {
				size += len(delta.keys[hi]) + len(delta.vals[hi]) + 20
				hi++
			}
			p := (&ftNode{kind: recMap, level: volRunLevel, keys: delta.keys[lo:hi], vals: delta.vals[lo:hi]}).encode()
			d, e := recMap.parse(p, volRunLevel)
			must(e)
			runs = append(runs, d)
			runBytes += len(p)
			lo = hi
		}
		overlay := ftView{s: s, kind: recMap, tree: base.tree, runs: runs}
		a, z := overlay.iter(""), now.rd.view.iter("")
		rows := 0
		for a.next() {
			if !z.next() || a.key != z.key || !bytes.Equal(a.val, z.val) {
				t.Fatal("overlay row mismatch", phase, a.key)
			}
			rows++
		}
		if z.next() {
			t.Fatal("overlay omitted rows")
		}
		must(a.err())
		must(z.err())
		var leafBytes, innerBytes, recipeBytes, chosenBytes, logicalBaseRead, uniqueBaseRead int64
		var standaloneCompressed, recipeCompressed, selectedCompressed, selectedSourceRead int64
		var selectedRecipes int
		maxRefs := 0
		unique := map[volRef]bool{}
		localInner, localLeaf := map[volRef]int{}, map[volRef]int{}
		var localUS, globalRecipeUS int64
		for _, v := range refs {
			if v.level != 0 {
				innerBytes += int64(v.n)
				continue
			}
			leafBytes += int64(v.n)
			x, e := s.mapNode(recMap, v)
			must(e)
			recipeStart := time.Now()
			recipe, used := leafRecipe5127(x, v, old)
			globalRecipeUS += time.Since(recipeStart).Microseconds()
			start := time.Now()
			direct, e := localLeafMap5127(s, base.tree, x, localInner, localLeaf)
			must(e)
			recipe2, used2 := leafRecipe5127(x, v, direct)
			localUS += time.Since(start).Microseconds()
			if !bytes.Equal(recipe, recipe2) || len(used) != len(used2) {
				t.Fatal("targeted recipe identity", phase, v)
			}
			for a := range used {
				if !used2[a] {
					t.Fatal("targeted source identity", phase)
				}
			}

			restored, e := replayLeaf5127(s, recipe)
			must(e)
			original, e := s.casReadH(v.sum, nil, nil)
			must(e)
			if !bytes.Equal(restored, original) {
				t.Fatal("canonical target node differs")
			}
			recipeBytes += int64(len(recipe))
			// Compare the exact same native standalone archive codec, not raw
			// recipes versus an unknown production physical pack encoding.
			a := encodeArchiveBlock(original, archLZMA)
			b := encodeArchiveBlock(recipe, archLZMA)
			standaloneCompressed += a.stored
			recipeCompressed += b.stored
			selectedCompressed += min(a.stored, b.stored)
			if b.stored < a.stored {
				selectedRecipes++
				decoded, e := decodeArchiveBlock(&b.archiveRow, b.data)
				must(e)
				check, e := replayLeaf5127(s, decoded)
				must(e)
				if !bytes.Equal(check, original) {
					t.Fatal("compressed recipe differs")
				}
				for x := range used {
					selectedSourceRead += int64(x.n)
				}
			}
			chosenBytes += min(int64(len(recipe)), int64(v.n))
			maxRefs = max(maxRefs, len(used))
			for x := range used {
				logicalBaseRead += int64(x.n)
				unique[x] = true
			}
		}
		for x := range unique {
			uniqueBaseRead += int64(x.n)
		}
		t.Logf("phase=%d raw_records=%d changes=%d base_descriptor_scan=%d native_written_nodes=%d leaf_raw=%d inner_raw=%d recipe=%d selected=%d run=%d read_sources=%d unique_sources=%d max_leaf_refs=%d canonical_exact=true", phase, rows, len(delta.keys), baseBytes, r.NodeBytes, leafBytes, innerBytes, recipeBytes, chosenBytes, runBytes, logicalBaseRead, uniqueBaseRead, maxRefs)
		t.Logf("phase=%d standalone_codec=%d recipe_codec=%d selected_codec=%d selected_recipes=%d selected_source_bytes=%d exact=true", phase, standaloneCompressed, recipeCompressed, selectedCompressed, selectedRecipes, selectedSourceRead)
		var li, lu, bi, bu int64
		for ref, n := range localInner {
			bi += int64(ref.n) * int64(n)
			bu += int64(ref.n)
		}
		for ref, n := range localLeaf {
			li += int64(ref.n) * int64(n)
			lu += int64(ref.n)
		}
		t.Logf("phase=%d full_base_descriptor_bytes=%d local_inner_unique=%d local_leaf_unique=%d inner_path_refs=%d leaf_fetch_refs=%d local_full_unique=%d full_reader_ms=%.3f full_recipe_ms=%.3f local_reader_and_recipe_ms=%.3f exact_recipe_bytes=true", phase, baseBytes, bu, lu, bi, li, lu+bu, baseMS, float64(globalRecipeUS)/1000, float64(localUS)/1000)
		must(rd.Close())
		must(now.Close())
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}

func TestTargetedLeafSmallRoot5127(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e := s.RecordsCreate("small ordered base")
	if e != nil {
		t.Fatal(e)
	}
	x, e := s.RecordsCommit(r.ID, &RecordBatch{Ops: []RecordOp{{Op: "put", Key: "b", Value: []byte("b")}, {Op: "put", Key: "d", Value: []byte("d")}}})
	if e != nil {
		t.Fatal(e)
	}
	if x.Root.tree.level != 0 {
		t.Fatal("expected real leaf root")
	}
	for _, ks := range [][]string{{"a"}, {"a", "b"}, {"c", "d", "e"}, {"z"}, {}} {
		out, e := localLeafMap5127(s, x.Root.tree, &ftNode{keys: ks}, map[volRef]int{}, map[volRef]int{})
		if e != nil {
			t.Fatal(e)
		}
		for _, k := range []string{"b", "d"} {
			_, ok := out[k]
			want := len(ks) > 0 && k >= ks[0] && k <= ks[len(ks)-1]
			if ok != want {
				t.Fatal("small target bound", ks, k, ok, want)
			}
		}
	}
}
