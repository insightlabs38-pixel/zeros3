package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

type dir1661 struct {
	first, last string
	at, size    int64
	sum         [32]byte
}

func first1661(b []byte) (d dir1661, err error) {
	d.sum = sha256.Sum256(b)
	if len(b) < 5 || string(b[:4]) != protTableMagic {
		return d, fmt.Errorf("prefix")
	}
	b = b[5:]
	take := func() (uint64, error) {
		v, k := binary.Uvarint(b)
		if k <= 0 {
			return 0, fmt.Errorf("varint")
		}
		b = b[k:]
		return v, nil
	}
	shared, e := take()
	if e != nil || shared != 0 {
		return d, fmt.Errorf("first prefix")
	}
	n, e := take()
	if e != nil || n > uint64(len(b)) {
		return d, fmt.Errorf("first path")
	}
	d.first = string(b[:n])
	b = b[n:]
	a, e := take()
	if e != nil {
		return d, e
	}
	d.at = int64(a)
	_, e = take()
	if e != nil {
		return d, e
	}
	z, e := take()
	if e != nil {
		return d, e
	}
	d.size = int64(z)
	return
}
func partial1661(b []byte, d dir1661) ([]protMetaEnt, error) {
	if sha256.Sum256(b) != d.sum {
		return nil, fmt.Errorf("piece identity")
	}
	// A reference-only carry for an unrelated first continued entry. Never
	// returns a target from a synthetic preceding row; backtrack for that path.
	var prefix []protMetaEnt
	if d.at > 0 {
		prefix = []protMetaEnt{{path: d.first, kind: protEntFile, size: d.size, rows: []protMetaRow{{n: d.at}}}}
	}
	return decodeProtTable(b, prefix)
}

// A positive receipt hint is merely an ordinal in the already committed
// native generation table. The piece hash and an actual decoded complete
// row must prove the target. Absence is never inferred from a wrong hint.
func TestBacklogProtectedPositiveTable1677(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	ok(os.Mkdir(root, 0700))
	s, e := OpenStore(root)
	ok(e)
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	// Real native roots, not invented metadata rows: many distinct durable
	// volume descriptors and two nonempty evolving native histories.
	for i := 0; i < 1400; i++ {
		_, e = s.VolumeCreate(64<<10, VolumeGeometry{Block: 4096, Fanout: 16})
		ok(e)
	}
	v, e := s.VolumeCreate(64<<10, VolumeGeometry{Block: 4096, Fanout: 16})
	ok(e)
	w, e := s.VolumeOpenWriter(v.Volume, 0)
	ok(e)
	for i := 0; i < 160; i++ {
		_, e = w.WriteAt(source[i*4096:(i+1)*4096], int64(i%16)*4096)
		ok(e)
		_, e = w.Commit()
		ok(e)
	}
	ok(w.Close())
	tr, e := s.FileTreeCreate()
	ok(e)
	tw, e := s.FileTreeOpen(tr.Tree, 0)
	ok(e)
	for i := 0; i < 160; i++ {
		f, e := tw.OpenFile("body", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0600)
		ok(e)
		_, e = f.WriteAt(source[i*4096:(i+1)*4096], 0)
		ok(e)
		ok(f.Close())
		_, e = tw.Commit()
		ok(e)
	}
	ok(tw.Close())
	s.sealSegments()
	ok(s.Close())
	var domains []string
	for i := 0; i < 3; i++ {
		d := filepath.Join(dir, fmt.Sprintf("domain%d", i))
		ok(os.Mkdir(d, 0700))
		domains = append(domains, d)
	}
	ok(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	ok(e)
	mark := func() (*liveSet, error) {
		rr, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		return rr.liveSet(), nil
	}
	rep, e := s.protectSync(context.Background(), 0, mark, nil)
	ok(e)
	if rep.Meta == nil || !rep.Meta.Published || rep.Uncovered != 0 {
		t.Fatalf("native complete protection %+v", rep)
	}
	g := s.protMeta.gen
	if len(g.Table) < 2 {
		t.Fatal("actual table must have multiple pieces", len(g.Table))
	}
	ok(s.Close())
	ok(os.Rename(root, filepath.Join(dir, "offline")))
	for _, nd := range []int{3, 2} {
		p, _, e := protRestorePlaces(domains[:nd], "")
		ok(e)
		mp, e := protMetaPlaces(p, false)
		ok(e)
		gs, e := scanProtGens(mp)
		ok(e)
		if gs.newest == nil || gs.newest.Sum != g.Sum {
			t.Fatal("cut identity")
		}
		sets, e := scanProtSets(mp)
		ok(e)
		fresh := func() *protPieceReader { return newProtPieceReader(gs.newest, sets, mp) }
		// Issuer scans the real native table once; receipt hints only identify
		// a piece where the target starts, not an independently asserted row.
		pr := fresh()
		full, e := pr.table()
		ok(e)
		hints := map[string]int{}
		var exactStock, exactCandidate []protMetaEnt
		for i, tbl := range g.Table {
			sum, e := decodeHexSHA256(tbl.Sum)
			ok(e)
			b, e := pr.piece(tbl.Pack, sum)
			ok(e)
			exactStock, e = decodeProtTableStock1677(b, exactStock)
			ok(e)
			exactCandidate, e = decodeProtTable(b, exactCandidate)
			ok(e)
			if !reflect.DeepEqual(exactStock, exactCandidate) {
				t.Fatal("full table differential")
			}
			d, e := first1661(b)
			ok(e)
			rows, e := partial1661(b, d)
			ok(e)
			for j, x := range rows {
				if j == 0 && d.at > 0 {
					continue
				}
				if _, yes := hints[x.path]; !yes {
					hints[x.path] = i
				}
			}
		}
		pr.close()
		var targets []protMetaEnt
		for _, x := range full {
			if x.kind == protEntFile && (strings.HasPrefix(x.path, "volumes/") || strings.HasPrefix(x.path, "filetrees/")) {
				targets = append(targets, x)
			}
		}
		if len(targets) < 1600 {
			t.Fatal("actual roots", len(targets))
		}
		var eager, selected int64
		var eagerRows, selectedRows int
		var eagerTime, selTime time.Duration
		metrics := func(pr *protPieceReader) (int64, int) {
			var n int64
			var rows int
			for _, rd := range pr.open {
				n += rd.read
				rows += rd.missed
			}
			return n, rows
		}
		for j := 0; j < 20; j++ {
			target := targets[j*(len(targets)-1)/19]
			hint, yes := hints[target.path]
			if !yes {
				t.Fatal("exact hint missing")
			}
			var raw [2][]byte
			for arm := 0; arm < 2; arm++ {
				pr = fresh()
				start := time.Now()
				var x *protMetaEnt
				if arm == 0 {
					ents, e := pr.table()
					ok(e)
					k, yes := slices.BinarySearchFunc(ents, target.path, func(x protMetaEnt, p string) int { return strings.Compare(x.path, p) })
					if !yes {
						t.Fatal("full missing")
					}
					x = &ents[k]
				} else {
					x, e = pr.positive(target.path, hint)
					ok(e)
				}
				if x == nil || !reflect.DeepEqual(*x, target) {
					t.Fatal("exact native protected row", target.path)
				}
				src := &mendSource{g: gs.newest, r: pr}
				raw[arm], e = src.bytes(x)
				ok(e)
				n, rows := metrics(pr)
				elapsed := time.Since(start)
				if arm == 0 {
					eager += n
					eagerRows += rows
					eagerTime += elapsed
				} else {
					selected += n
					selectedRows += rows
					selTime += elapsed
				}
				pr.close()
			}
			if !bytes.Equal(raw[0], raw[1]) {
				t.Fatal("exact selected actual root bytes")
			}
			pr = fresh()
			wrong, e := pr.positive(target.path, (hint+1)%len(g.Table))
			ok(e)
			if wrong != nil && !reflect.DeepEqual(*wrong, target) {
				t.Fatal("wrong hint returned unrelated row")
			}
			pr.close()
		}
		pr = fresh()
		missing, e := pr.positive("volumes/absent", 0)
		ok(e)
		if missing != nil {
			t.Fatal("positive claim for absent row")
		}
		pr.close()
		t.Logf("table1677 domains=%d roots=%d native_pieces=%d queries=20 eager_helper=%d selected_helper=%d eager_reconstructed=%d selected_reconstructed=%d eager_ms=%.3f selected_ms=%.3f", nd, len(targets), len(g.Table), eager, selected, eagerRows, selectedRows, float64(eagerTime.Microseconds())/1000, float64(selTime.Microseconds())/1000)
		p.close()
	}
}

func TestBacklogProtectedTableDecoder1677(t *testing.T) {
	var ents []protMetaEnt
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 192; i++ {
		path := fmt.Sprintf("reference/%04d", i)
		x := protMetaEnt{path: path, kind: protEntFile, mode: 0600, size: 4096}
		n := 1
		if i == 96 {
			n = 4097
			x.size = int64(n) * 4096
		}
		for j := 0; j < n; j++ {
			o := (i*1139 + j*977) % (len(source) - 4096)
			x.rows = append(x.rows, protMetaRow{n: 4096, pack: 1, sum: sha256.Sum256(source[o : o+4096])})
		}
		ents = append(ents, x)
	}
	var pieces [][]byte
	if e := encodeProtTable(ents, func(b []byte) error { pieces = append(pieces, bytes.Clone(b)); return nil }); e != nil {
		t.Fatal(e)
	}
	var a, b []protMetaEnt
	for _, p := range pieces {
		var e error
		a, e = decodeProtTableStock1677(p, a)
		if e != nil {
			t.Fatal(e)
		}
		b, e = decodeProtTable(p, b)
		if e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(a, b) {
			t.Fatal("continued full table differential")
		}
		// Bounded local parser controls, identical behavior independent of piece
		// mutation, do not assert that these are valid whole generations.
		for j := 0; j < 64; j++ {
			x := bytes.Clone(p)
			if len(x) > 0 {
				x[(j*977)%len(x)] ^= byte(j + 1)
			}
			sa, se := decodeProtTableStock1677(x, nil)
			sb, be := decodeProtTable(x, nil)
			if (se == nil) != (be == nil) || se == nil && !reflect.DeepEqual(sa, sb) {
				t.Fatal("local parser differential", j)
			}
		}
	}
	if !reflect.DeepEqual(a, ents) {
		t.Fatal("native full source exact")
	}
}
