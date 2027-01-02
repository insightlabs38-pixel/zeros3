package main

import (
	"bufio"
	"errors"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type triple5596 struct {
	a, b uint64
	typ  uint32
}

func cmp5596(a, b triple5596) int {
	if a.a < b.a {
		return -1
	}
	if a.a > b.a {
		return 1
	}
	if a.typ < b.typ {
		return -1
	}
	if a.typ > b.typ {
		return 1
	}
	if a.b < b.b {
		return -1
	}
	if a.b > b.b {
		return 1
	}
	return 0
}
func load5596(t *testing.T, path string) []triple5596 {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	var out []triple5596
	for s.Scan() {
		v := s.Text()
		if v == "" || v[0] == '#' {
			continue
		}
		a := strings.Fields(v)
		if len(a) != 3 {
			t.Fatal("source")
		}
		u, e := strconv.ParseUint(a[0], 10, 64)
		w, e2 := strconv.ParseUint(a[1], 10, 64)
		l, e3 := strconv.ParseInt(a[2], 10, 32)
		if e != nil || e2 != nil || e3 != nil || l < -1 || l > 2 {
			t.Fatal("source triple")
		}
		out = append(out, triple5596{u, w, uint32(l + 2)})
	}
	if s.Err() != nil {
		t.Fatal(s.Err())
	}
	slices.SortFunc(out, cmp5596)
	if len(slices.Compact(out)) != len(out) {
		t.Fatal("duplicate triple")
	}
	return out
}
func delta5596(ops []byte, start, n int) int64 {
	var count int64
	for n > 0 && start%4 != 0 {
		switch (ops[start/4] >> uint(2*(start%4))) & 3 {
		case adjAdded:
			count++
		case adjGone:
			count--
		}
		start++
		n--
	}
	for n >= 4 {
		b := ops[start/4]
		added := bits.OnesCount8(b & 0x55)
		set := bits.OnesCount8((b >> 1) & 0x55)
		count += int64(2*added + set - 4)
		start += 4
		n -= 4
	}
	for n > 0 {
		switch (ops[start/4] >> uint(2*(start%4))) & 3 {
		case adjAdded:
			count++
		case adjGone:
			count--
		}
		start++
		n--
	}
	return count
}

type metrics5596 struct{ lists, rows, editRows int64 }

func hist5596(x *AdjReader, dir int, grouped bool) ([4]int64, metrics5596, error) {
	var out [4]int64
	var w metrics5596
	defer x.s.beginRead()()
	for _, r := range x.runs {
		c := x.cursor(r, dir)
		for c.seek(adjEnt{}, false); c.ok; {
			v, e := x.Label(c.label)
			if e != nil {
				return out, w, e
			}
			typ, ok := adjOwn(v)
			if !ok || typ < 1 || typ > 4 {
				return out, w, fmt.Errorf("label")
			}
			if grouped {
				n := int(c.left) + 1
				w.lists++
				w.rows += int64(n)
				if c.p.ops == nil {
					out[typ-1] += int64(n)
				} else {
					w.editRows += int64(n)
					out[typ-1] += delta5596(c.p.ops, int(c.row), n)
				}
				c.list(c.li + 1)
			} else {
				w.rows++
				if c.p.ops != nil {
					w.editRows++
				}
				switch c.op() {
				case adjAdded:
					out[typ-1]++
				case adjGone:
					out[typ-1]--
				}
				c.next()
			}
		}
		if c.err != nil {
			return out, w, c.err
		}
	}
	return out, w, nil
}
func TestNativeGraphLabelCensus5596(t *testing.T) {
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZS_CAIDA5555"), "*.txt"))
	if e != nil || len(files) != 14 {
		t.Fatal("14 exact windows", e)
	}
	slices.Sort(files)
	files = files[:6]
	var snapshots [][]triple5596
	vertices := map[uint64]bool{}
	for _, f := range files {
		rows := load5596(t, f)
		snapshots = append(snapshots, rows)
		for _, v := range rows {
			vertices[v.a] = true
			vertices[v.b] = true
		}
	}
	var ids []uint64
	for v := range vertices {
		ids = append(ids, v)
	}
	slices.Sort(ids)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	schema := GraphSchema{}
	for i := 1; i <= 4; i++ {
		schema.Types = append(schema.Types, GraphType{Name: fmt.Sprintf("rel%d", i), Unique: true})
	}
	root, e := s.GraphCreate(&schema, "actual CAIDA label type census")
	if e != nil {
		t.Fatal(e)
	}
	b := &GraphBatch{Expect: root.Gen}
	for _, id := range ids {
		v := id
		b.Ops = append(b.Ops, GraphOp{Op: "insert", Vertex: &GraphElement{ID: &v}})
	}
	res, e := s.GraphCommit(root.ID, b)
	if e != nil {
		t.Fatal(e)
	}
	root = res.Root
	old := map[triple5596]uint64{}
	var next, idxGen uint64
	var indexID string
	wantByGen := map[uint64][4]int64{}
	oldStep, oldFold, oldBytes := adjStepEdges, adjFoldShare, adjStepBytes
	defer func() { adjStepEdges, adjFoldShare, adjStepBytes = oldStep, oldFold, oldBytes }()
	var ready, partial, folded int
	var totalEdits int64
	for i, rows := range snapshots {
		now := map[triple5596]uint64{}
		var want [4]int64
		b = &GraphBatch{Expect: root.Gen}
		for _, v := range rows {
			want[v.typ-1]++
			id, ok := old[v]
			if !ok {
				id = next
				next++
				p := id
				b.Ops = append(b.Ops, GraphOp{Op: "insert", Edge: &GraphElement{ID: &p, Type: fmt.Sprintf("rel%d", v.typ), From: GraphID(v.a), To: GraphID(v.b)}})
			}
			now[v] = id
		}
		for v, id := range old {
			if _, ok := now[v]; !ok {
				p := id
				b.Ops = append(b.Ops, GraphOp{Op: "delete", Edge: &GraphElement{ID: &p}})
			}
		}
		res, e = s.GraphCommit(root.ID, b)
		if e != nil || !res.Committed {
			t.Fatal("real revision", i, e)
		}
		root = res.Root
		wantByGen[root.Gen] = want
		old = now
		verify := func() {
			x, e := s.AdjOpen(indexID, 0)
			if e != nil {
				t.Fatal(e)
			}
			defer x.Close()
			idxGen = x.rd.root.Gen
			if !x.st.Complete {
				partial++
				return
			}
			w, ok := wantByGen[x.st.Gen]
			if !ok {
				t.Fatal("source generation", x.st.Gen)
			}
			ready++
			if x.st.Fold != nil {
				folded++
			}
			for dir := 0; dir < 2; dir++ {
				st := time.Now()
				a, ma, e := hist5596(x, dir, false)
				an := time.Since(st).Nanoseconds()
				if e != nil {
					t.Fatal(e)
				}
				st = time.Now()
				b, mb, e := hist5596(x, dir, true)
				bn := time.Since(st).Nanoseconds()
				if e != nil || a != b || a != w || ma.rows != mb.rows || ma.editRows != mb.editRows {
					t.Fatal("label histogram", a, b, w, ma, mb, e)
				}
				totalEdits += mb.editRows
				t.Logf("revision%d sourceGen%d indexGen%d dir%d fold%t counts%v scalarRows%d groupedLists%d editRows%d scalarNs%d groupedNs%d", i, x.st.Gen, idxGen, dir, x.st.Fold != nil, a, ma.rows, mb.lists, mb.editRows, an, bn)
			}
		}
		if i == 0 {
			v, e := s.AdjCreate(AdjacencyDef{Source: root.ID}, AdjRefreshOptions{})
			if e != nil {
				t.Fatal(e)
			}
			indexID = v.ID
			verify()
			adjStepEdges = 4096
			adjStepBytes = 128 << 10
			adjFoldShare = 64
		} else {
			done := false
			for n := 0; n < 256; n++ {
				_, e = s.AdjRefresh(indexID, AdjRefreshOptions{Gen: root.Gen, Steps: 1})
				if e != nil && !errors.Is(e, errAdjPaused) {
					t.Fatal("refresh", i, e)
				}
				verify()
				if e == nil {
					done = true
					break
				}
			}
			if !done {
				t.Fatal("step progress")
			}
		}
		proof, e := s.AdjVerify(t.Context(), indexID, idxGen)
		if e != nil || proof.Edges != int64(len(rows)) {
			t.Fatal("source proof", i, e)
		}
	}
	if ready == 0 || partial == 0 || folded == 0 || totalEdits == 0 {
		t.Fatal("partial/fold coverage", ready, partial, folded)
	}
	t.Logf("ready%d partial%d foldReady%d editRows%d full native source proofs6 exact typed histogram", ready, partial, folded, totalEdits)
}

func TestPackedOpCensus5596(t *testing.T) {
	for a := 0; a < 81; a++ {
		x := a
		var b byte
		for k := 0; k < 4; k++ {
			b |= byte(x%3) << uint(k*2)
			x /= 3
		}
		z := []byte{b, 0x55, b, 0xaa, b}
		for start := 0; start <= 20; start++ {
			for n := 0; n <= 20-start; n++ {
				var want int64
				for k := start; k < start+n; k++ {
					switch z[k/4] >> uint(2*(k%4)) & 3 {
					case adjAdded:
						want++
					case adjGone:
						want--
					}
				}
				if got := delta5596(z, start, n); got != want {
					t.Fatal(a, start, n, got, want)
				}
			}
		}
	}
}
