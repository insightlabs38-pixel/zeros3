package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// df192Text is n bytes that compress like source text and share no window with those of another seed.
func df192Text(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 192))
	words := make([][]byte, 4000)
	for i := range words {
		words[i] = make([]byte, 3+r.IntN(8))
		for j := range words[i] {
			words[i][j] = byte('a' + r.IntN(26))
		}
	}
	var b []byte
	for len(b) < n {
		b = append(append(b, words[r.IntN(len(words))]...), " \n;"[r.IntN(3)])
	}
	return b[:n]
}

// df192Edit is another version of b: an edit about every 3000 bytes, so that no chunk is equal.
func df192Edit(b []byte, seed uint64) []byte {
	r := rand.New(rand.NewPCG(seed, 1))
	var out []byte
	for len(b) > 3000 {
		n := 1500 + r.IntN(1500)
		out = append(append(out, b[:n]...), fmt.Sprintf("edit %d", r.IntN(1e6))...)
		b = b[n:]
	}
	return append(out, b...)
}

// over reports whether k is stored as a delta on one of the named contents. (Where every manifest is retired, a content's own body is a delta too.)
func (l *df171Lab) over(k string, bases ...string) bool {
	l.t.Helper()
	sha := func(k string) [32]byte {
		_, m := repManifestOf(l.t, l.s, "b", k)
		x, err := decodeHexSHA256(m.ObjectSHA256)
		mustOK(l.t, err)
		return x
	}
	r, err := l.s.authLoad(sha(k))
	mustOK(l.t, err)
	return r != nil && r.Form == authFormDelta && slices.ContainsFunc(bases, func(b string) bool {
		return slices.ContainsFunc(r.Bases, func(x xdBaseRef) bool { return x.SHA == sha(b) })
	})
}

// arrive puts one content, runs what is due and returns how many contents of other families its first slice modeled.
func (l *df171Lab) arrive(k string, v []byte) (nominated int) {
	l.t.Helper()
	l.put(k, v)
	l.c.add(2 * l.q.settle)
	n := l.q.st.Slices
	if !l.r.optimizeDue(l.t.Context()) || l.q.st.Slices == n || l.q.st.Last.Error != "" || l.q.st.Last.Whole {
		l.t.Fatalf("no family slice for %s: %+v", k, l.q.st.Last)
	}
	nominated = l.q.st.Last.Nominated
	if w := l.settle(); w != 0 {
		l.t.Fatalf("%d slices over the whole store", w)
	}
	return nominated
}

// TestDF192OtherFamilies: a release whose directory says nothing of its relatives is stored over them when it arrives, without a slice over the
// whole store, across a restart and with other file names; without nominations it stays whole. The relatives may then go. Contents that
// resemble nothing, and names that already lead to the relatives, add nothing to a slice.
func TestDF192OtherFamilies(t *testing.T) {
	for _, off := range []bool{false, true} {
		pol := defaultServeOptimizePolicy()
		pol.noKin = off
		l := newDF171(t, pol)
		v := df192Text(1, 400<<10)
		l.put("app/amber/main.js", v)
		l.put("media/clip", df192Text(2, 300<<10))
		l.put("lib/1.0/core.js", df192Text(3, 300<<10))
		l.put("vendor/old/core.js", df192Edit(df192Edit(df192Text(3, 300<<10), 5), 6)) // further from lib/1.1 than its sibling is
		l.settle()
		v2 := df192Edit(v, 7)
		n := l.arrive("app/birch/main.js", v2)
		joined := l.over("app/birch/main.js", "app/amber/main.js") || l.over("app/amber/main.js", "app/birch/main.js")
		if joined == off || (n == 1) == off {
			t.Fatalf("control %v: %d nominated, one over the other: %v", off, n, joined)
		}
		if off {
			l.check()
			continue
		}
		l.reopen(true)
		if n := l.arrive("team-x/build/main-c0ffee.js", df192Edit(v2, 8)); n == 0 {
			t.Fatal("not found after a restart under another file name")
		}
		if n := l.arrive("media/other", df192Text(9, 300<<10)); n != 0 {
			t.Fatalf("%d nominated for a content like no other", n)
		}
		if n := l.arrive("lib/1.1/core.js", df192Edit(df192Text(3, 300<<10), 3)); n != 0 {
			t.Fatalf("%d nominated though a sibling has it", n)
		}
		l.check()
		l.del("app/amber/main.js")
		l.del("app/birch/main.js")
		l.settle()
		l.check()
	}
}

// TestDF192Newest: a nominated content keeps the place its key's history gives it. The newest version stays whole and an older one may be a delta, though the
// slice models only one of the two.
func TestDF192Newest(t *testing.T) {
	l := newDF171(t, defaultServeOptimizePolicy())
	l.r.keepLast = -1 // versions are kept
	v := df192Text(1, 400<<10)
	l.put("doc/a/x", df192Text(5, 400<<10))
	l.put("doc/a/x", v) // the newest version; the older one resembles nothing
	l.settle()
	for i, d := range []string{"birch", "cedar", "delta"} {
		l.arrive("doc/"+d+"/x", df192Edit(v, uint64(20+i)))
		if l.over("doc/a/x", "doc/"+d+"/x") {
			t.Fatalf("the newest version became a delta on %s", d)
		}
	}
	l.check()
}

// TestDF192File: the sketch file is disposable. Lost, foreign, torn or flipped, it costs candidates and no slice fails; the next writes go on from what is whole, and a
// slice over the whole store restores it and drops what is gone.
func TestDF192File(t *testing.T) {
	l := newDF171(t, defaultServeOptimizePolicy())
	path := filepath.Join(l.dir, rgPlanCacheDir, kinFile)
	count := func() (n int, whole bool) {
		b, err := os.ReadFile(path)
		mustOK(t, err)
		whole = kinEach(b, func(kinSketch, []byte) { n++ })
		return
	}
	for i := range 4 {
		l.put(fmt.Sprintf("p/%c/f", 'a'+i), df192Text(uint64(i), 100<<10))
	}
	l.settle()
	if n, ok := count(); n != 4 || !ok {
		t.Fatal(n, ok)
	}
	l.arrive("p/e/f", df192Text(4, 100<<10))
	if n, ok := count(); n != 5 || !ok {
		t.Fatal("an arrival left no sketch", n, ok)
	}
	good, err := os.ReadFile(path)
	mustOK(t, err)
	flipped := slices.Clone(good)
	flipped[60] ^= 1
	for i, bad := range [][]byte{nil, []byte("ZKN0 of another build"), good[:len(good)-5], append(slices.Clone(good[:60]), good[61:]...), append(slices.Clone(good), 0xff, 0xff, 0xff, 0x7f, 0), flipped} {
		if mustOK(t, os.WriteFile(path, bad, 0o644)); bad == nil {
			mustOK(t, os.Remove(path))
		}
		l.arrive(fmt.Sprintf("p/%c/f", 'g'+i), df192Text(uint64(40+i), 100<<10))
		if n, ok := count(); n < 1 || !ok {
			t.Fatalf("case %d: %d sketches, whole %v", i, n, ok)
		}
		if b, err := os.ReadFile(path); err != nil || bytes.Contains(b, flipped[40:80]) {
			t.Fatal("kept a sketch that is not what was written", err)
		}
	}
	l.del("p/a/f")
	l.settle()
	l.q.sweepDue()
	l.settle()
	if n, ok := count(); n != len(l.want) || !ok {
		t.Fatalf("%d sketches of %d contents, whole %v", n, len(l.want), ok)
	}
	defer func(n int64) { kinBytes = n }(kinBytes)
	kinBytes = 4 << 10
	for i := range 6 {
		l.arrive(fmt.Sprintf("q/%c/f", 'a'+i), df192Text(uint64(60+i), 100<<10))
		if fi, err := os.Stat(path); err != nil || fi.Size() > kinBytes {
			t.Fatal("over its bound", fi.Size(), err)
		}
	}
	l.check()
}

// TestDF192Sketch: sketches survive their encoding, and the join counts what a comparison of the full fingerprints at the coarser level counts.
func TestDF192Sketch(t *testing.T) {
	p := rsDefaultParams()
	base := df192Text(1, 600<<10)
	in := [][]byte{base, df192Edit(base, 2), base[100<<10 : 260<<10], df192Text(8, 200<<10), bytes.Repeat([]byte("abcdefgh"), 20<<10), df192Edit(base[:300<<10], 3)}
	var ks []kinSketch
	var file []byte
	sets := make([]map[uint64]uint8, len(in))
	for i, b := range in {
		fs, lvl := p.features(b)
		k := newKinSketch([32]byte{byte(i)}, fs, lvl)
		if len(k.fps) > kinFeats || k.lvl < lvl {
			t.Fatal(len(k.fps), k.lvl)
		}
		ks, file, sets[i] = append(ks, k), k.append(file), map[uint64]uint8{}
		for _, f := range fs {
			sets[i][f.h] = f.lvl
		}
	}
	j, i := newKinJoin(ks), 0
	if !kinEach(kinFrame([]byte(kinMagic), file), func(k kinSketch, raw []byte) {
		if k.sha != ks[i].sha || k.lvl != ks[i].lvl || !slices.Equal(k.fps, ks[i].fps) || !bytes.Equal(raw, ks[i].append(nil)) {
			t.Fatal("changed by its encoding", i)
		}
		got := map[int32]int64{}
		j.cover(k, func(a int32, cov int64) { got[a] = cov })
		for a := range ks {
			lvl, n := max(k.lvl, ks[a].lvl), int64(0)
			for h, l := range sets[i] {
				if _, ok := sets[a][h]; ok && l >= lvl {
					n++
				}
			}
			if n < kinShared {
				n = 0
			}
			if got[int32(a)] != n<<lvl {
				t.Fatalf("%d and %d share %d bytes, the join says %d", i, a, n<<lvl, got[int32(a)])
			}
		}
		if i == 2 && got[0] < 80<<10 {
			t.Fatal("a part of a content does not find it", got[0])
		}
		i++
	}) || i != len(ks) {
		t.Fatal("not whole", i)
	}
}

func FuzzDF192File(f *testing.F) {
	k := kinSketch{lvl: 9, fps: []uint64{1<<20 | 9, 77<<30 | 11}}
	f.Add(kinFrame([]byte(kinMagic), k.append(nil)))
	f.Add([]byte(kinMagic))
	f.Fuzz(func(t *testing.T, b []byte) {
		var again []byte
		ok := kinEach(b, func(k kinSketch, raw []byte) {
			if again = k.append(again); !bytes.HasSuffix(again, raw) {
				t.Fatal("not what it read")
			}
		})
		if ok && !kinEach(kinFrame([]byte(kinMagic), again), func(kinSketch, []byte) {}) {
			t.Fatal("not whole")
		}
	})
}
