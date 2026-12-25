package main

// DF159: packs whose protection sets cost more apart are joined as they are (maintJoin, feature packjoin1), and the domains
// of a set may be declared to fail in groups.

import (
	"bytes"
	"context"
	"fmt"
	"hash/crc32"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// df159Families are n collections that have nothing in common, each large enough for a pack of its own.
func df159Families(n int) map[string][]byte {
	objs := map[string][]byte{}
	for f := range n {
		for k, b := range df137Schemas(uint64(1590+f), 48) {
			objs[fmt.Sprintf("f%d/%s", f, k)] = b
		}
	}
	return objs
}

type df159Lab struct {
	*df141Lab
	s    *Store
	want map[string][]byte
	move func(time.Duration)
}

// newDF159Lab is a store of four families, a pack each, with local sets of 128 KiB columns, so that its packs are small ones.
func newDF159Lab(t *testing.T, protect bool) *df159Lab {
	t.Helper()
	useProductionLayout(t)
	move := df155Clock(t)
	dir, s, want := df155Store(t)
	df155Put(t, s, want, df159Families(4))
	for df155Pass(t, s).PacksWritten > 0 {
	}
	l := &df159Lab{&df141Lab{df120Lab: &df120Lab{dir: dir}}, s, want, move}
	if n := len(l.live()); n < 4 {
		t.Fatalf("%d packs, want one for each family", n)
	}
	if protect {
		l.protect(t)
	}
	return l
}

func (l *df159Lab) protect(t *testing.T) {
	t.Helper()
	mustOK(t, protectInit(l.dir, protInitOptions{M: -1}))
	path := filepath.Join(l.dir, protConfigName)
	b := bytes.Replace(df141Read(t, path), []byte(fmt.Sprint(`"column_bytes": `, protDefaultColumn)), []byte(`"column_bytes": 131072`), 1)
	mustOK(t, os.WriteFile(path, b, 0o644))
}

func (l *df159Lab) live() (ps []packInfo) {
	st := l.s.packSnap()
	for i, p := range st.packs {
		if !p.open && !st.isGone(uint32(i)) {
			ps = append(ps, p)
		}
	}
	return
}

// join runs passes until one joins packs.
func (l *df159Lab) join(t *testing.T) MaintReport {
	t.Helper()
	for range 40 {
		if rep := df155Pass(t, l.s); rep.Joined > 0 {
			return rep
		}
		l.move(24 * time.Hour)
	}
	t.Fatal("nothing was joined")
	return MaintReport{}
}

func df159Parts(es []packEntry) int {
	var l refLayout
	for i := range es {
		if l.add(&es[i]) != nil {
			return -1
		}
	}
	return l.parts + 1
}

// TestDF159Join: packs with sets pay for being joined and are not joined before; every stored record moves unchanged; reads, a reopen, the deep
// verify, a set repair and the death of one family work on the joined pack; the store settles.
func TestDF159Join(t *testing.T) {
	l := newDF159Lab(t, true)
	stored := map[[32]byte][]byte{}
	for _, p := range l.live() {
		_, es, err := loadPackFile(p.path)
		mustOK(t, err)
		b := df141Read(t, p.path)
		for _, e := range es {
			stored[e.sha] = b[e.off : e.off+uint64(e.stored)]
		}
	}
	rep := df155Pass(t, l.s)
	if rep.Joined != 0 || rep.PacksWritten != 0 || rep.RentDue == nil || rep.Protect == nil || rep.Protect.Uncovered != 0 {
		t.Fatalf("fresh packs: %+v", rep)
	}
	mustOK(t, l.s.Close())
	before := l.status(t)
	l.s = b4OpenMaint(t, l.dir)
	if slices.Contains(l.s.formatSnapshot().Features, packJoinFeature) {
		t.Fatal("the feature is recorded before it is needed")
	}
	if rep = l.join(t); rep.Joined < 4 || rep.PacksWritten != 1 || !slices.Contains(l.s.formatSnapshot().Features, packJoinFeature) {
		t.Fatalf("join: %+v", rep)
	}
	ps := l.live()
	if len(ps) != 1 {
		t.Fatalf("%d packs are left", len(ps))
	}
	_, es, err := loadPackFile(ps[0].path)
	mustOK(t, err)
	b := df141Read(t, ps[0].path)
	for _, e := range es {
		if !bytes.Equal(stored[e.sha], b[e.off:e.off+uint64(e.stored)]) {
			t.Fatalf("record %x was stored anew", e.sha[:6])
		}
	}
	if len(es) != len(stored) || df159Parts(es) < 4 {
		t.Fatalf("%d records of %d in %d parts", len(es), len(stored), df159Parts(es))
	}
	b4Check(t, l.s, l.want)
	for range 3 {
		l.move(400 * 24 * time.Hour)
		if rep = df155Pass(t, l.s); !rep.foundNothing() {
			t.Fatalf("does not settle: %+v", rep)
		}
	}
	mustOK(t, l.s.Close())
	b4Verify(t, l.dir, l.want)
	after := l.status(t)
	if after.Covered != 1 || after.K != before.K || after.M != before.M || after.Class != before.Class || after.SetAllocated*3 > before.SetAllocated*2 {
		t.Fatalf("sets: %+v before, %+v after", before, after)
	}

	// A run as long as the sets promise to repair, over the reference of a later part.
	at := 0
	for i, e := range es {
		if i > 0 && isRefRecord(e.codec) && !isRefRecord(es[i-1].codec) {
			at = int(e.off)
		}
	}
	df141Overwrite(t, ps[0].path, int64(at), make([]byte, 2*131072-protDefaultSlice))
	if c := l.check(t); len(c.DamagedPacks) != 1 {
		t.Fatalf("check: %+v", c)
	}
	if r, ok := l.repair(t); !ok || r.RepairedPacks != 1 || !bytes.Equal(df141Read(t, ps[0].path), b) {
		t.Fatalf("repair: %+v", r)
	}

	l.s = b4OpenMaint(t, l.dir)
	for _, k := range slices.Sorted(maps.Keys(l.want)) {
		if strings.HasPrefix(k, "f1/") {
			mustOK(t, l.s.DeleteObject("b", k))
			delete(l.want, k)
		}
	}
	b4Prune(t, l.s)
	size := df155Size(l.s)
	for range 60 {
		df155Pass(t, l.s)
		l.move(24 * time.Hour)
	}
	if got := df155Size(l.s); got*20 > size*17 {
		t.Fatalf("a quarter of the content died: %d of %d bytes are left", got, size)
	}
	mustOK(t, l.s.Close())
	b4Verify(t, l.dir, l.want)
}

// TestDF159NoSetsNoJoin: a store without sets, or with a copy in one domain, where a joint pack saves next to nothing, keeps its packs.
func TestDF159NoSetsNoJoin(t *testing.T) {
	l := newDF159Lab(t, false)
	quiet := func() {
		n := len(l.live())
		for range 20 {
			if rep := df155Pass(t, l.s); rep.Joined+rep.PacksWritten != 0 {
				t.Fatalf("joined: %+v", rep)
			}
			l.move(10 * 24 * time.Hour)
		}
		if len(l.live()) != n {
			t.Fatal("the packs changed")
		}
	}
	quiet()
	mustOK(t, protectInit(l.dir, protInitOptions{M: -1, Domains: []string{filepath.Join(t.TempDir(), "d")}, SharedDevice: true}))
	quiet()
	mustOK(t, l.s.Close())
}

// TestDF159JoinDamage: a record of a source that does not decode is not copied; its pack stays where it is, the others are joined, and nothing that
// was readable is lost.
func TestDF159JoinDamage(t *testing.T) {
	l := newDF159Lab(t, true)
	df155Pass(t, l.s)
	victim := l.live()[1]
	_, es, err := loadPackFile(victim.path)
	mustOK(t, err)
	e := es[slices.IndexFunc(es, func(e packEntry) bool { return e.codec == packCodecRel2 })]
	good := df141Read(t, victim.path)
	df141Overwrite(t, victim.path, int64(e.off)+int64(e.stored)/2, []byte{^good[int(e.off)+int(e.stored)/2]})
	l.s.purgeReadCaches()
	joined := false
	for range 40 {
		rep, err := l.s.maintainOnline(context.Background(), df155Opts())
		if err != nil {
			t.Fatal(err)
		}
		joined = joined || rep.Joined > 0 && rep.PacksWritten > 0
		l.move(24 * time.Hour)
	}
	if !joined || !protExists(victim.path) {
		t.Fatalf("joined %v, damaged pack kept %v", joined, protExists(victim.path))
	}
	mustOK(t, l.s.Close())
	if r, ok := l.repair(t); !ok || r.RepairedPacks != 1 || !bytes.Equal(df141Read(t, victim.path), good) {
		t.Fatalf("repair: %+v", r)
	}
	b4Verify(t, l.dir, l.want)
}

// TestDF159JoinCuts: a copy of the store taken at any cut of a join opens, holds everything, and finishes the work.
func TestDF159JoinCuts(t *testing.T) {
	l := newDF159Lab(t, true)
	df155Pass(t, l.s)
	base := t.TempDir()
	points := []string{hookPackValidated, hookPackBeforePublish, hookPackAfterRename, hookMaintCarried, hookMaintDrained, hookMaintRetired, "protect-before-publish", "protect-synced"}
	taken := map[string]bool{}
	testHook = func(p string) {
		if slices.Contains(points, p) && !taken[p] {
			taken[p] = true
			if out, err := exec.Command("cp", "-a", l.dir, filepath.Join(base, p)).CombinedOutput(); err != nil {
				t.Errorf("%v: %s", err, out)
			}
		}
	}
	defer func() { testHook = nil }()
	for range 40 {
		clear(taken)
		mustOK(t, os.RemoveAll(base))
		mustOK(t, os.MkdirAll(base, 0o755))
		if df155Pass(t, l.s).Joined > 0 {
			break
		}
		l.move(24 * time.Hour)
	}
	testHook = nil
	mustOK(t, l.s.Close())
	for _, p := range points {
		if !taken[p] {
			t.Fatalf("%s was not passed", p)
		}
		dir := filepath.Join(base, p)
		b4Verify(t, dir, l.want)
		s := b4OpenMaint(t, dir)
		for range 40 {
			df155Pass(t, s)
			l.move(24 * time.Hour)
		}
		mustOK(t, s.Close())
		b4Verify(t, dir, l.want)
		if st, err := protectStatus(dir); err != nil || st.Covered != 1 || st.Packs != 1 || st.AbsentPackSets != 0 {
			t.Fatalf("%s: %+v %v", p, st, err)
		}
	}
}

// TestDF159JoinedLayout: which sequences of records a joined pack may hold.
func TestDF159JoinedLayout(t *testing.T) {
	const P, C, R, S, W = packCodecRefPage2, packCodecRefCtx, packCodecRel2, packCodecStatic, packCodecRaw
	for _, c := range []struct {
		codecs []byte
		parts  int // 0: refused
	}{
		{[]byte{P, C, R, S}, 1}, {[]byte{S, W}, 1},
		{[]byte{P, C, R, P, R}, 2}, {[]byte{W, S, P, P, C, R, W, P, C, R}, 3},
		{[]byte{P, C, S, P, R}, 0}, {[]byte{P, R, P, S}, 0}, {[]byte{P, R, P}, 0}, {[]byte{P, R, C, R}, 0},
		{[]byte{P, C, P, R}, 0}, {[]byte{S, C, R}, 0}, {[]byte{W, R}, 0}, {[]byte{P, R, W, P, packCodecRel}, 0},
		{[]byte{packCodecRefPage, packCodecRel, packCodecRefPage, packCodecRel}, 0}, // DF132's form was never joined
	} {
		var l refLayout
		var err error
		for _, x := range c.codecs {
			if err = l.add(&packEntry{codec: x, logical: refPage2Size}); err != nil {
				break
			}
		}
		if err == nil {
			err = l.finish()
		}
		if (err == nil) != (c.parts > 0) || err == nil && l.parts+1 != c.parts {
			t.Errorf("%v: %v, %d parts", c.codecs, err, l.parts+1)
		}
	}
}

// TestDF159Groups: domains declared to fail together get at most as many columns of a set as it can lose; sets written before the declaration are
// moved; a whole group and every pack file may go.
func TestDF159Groups(t *testing.T) {
	l := newDF141Lab(t, 6, 2, 2)
	declared := func(groups string, k, m int) protInitOptions {
		var doms []string
		for i, d := range l.doms {
			doms = append(doms, groups[i:i+1]+"="+d)
		}
		return protInitOptions{K: k, M: m, Domains: doms, SharedDevice: true}
	}
	if err := protectInit(l.dir, declared("AAAAAB", 2, 2)); err == nil || !strings.Contains(err.Error(), "group") {
		t.Fatalf("three columns in one group of a set that loses two: %v", err)
	}
	if err := protectInit(l.dir, declared("AAABBB", 4, 2)); err == nil {
		t.Fatal("4+2 columns over two groups survive neither")
	}
	if st := l.status(t); !strings.Contains(st.Class, "no groups are declared") || st.Crowded != 0 {
		t.Fatalf("undeclared: %+v", st)
	}
	l.init(t, declared("AAABBB", 2, 2))
	st := l.status(t)
	if st.Crowded == 0 || !strings.Contains(st.Class, "any 1 of the 2 declared groups") {
		t.Fatalf("declared: %+v", st)
	}
	// What a crash between a copy and the removal of the original leaves: a column in two domains.
	for _, q := range l.packs(t) {
		f := l.setFiles(t, q)[0]
		for i := range l.doms {
			to := strings.Replace(f, fmt.Sprintf("/d%s/", filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(f))))[1:]), fmt.Sprintf("/d%d/", i), 1)
			if len(l.setFiles(t, filepath.Join("x", filepath.Base(q)))) == 4 && !df159InDomain(l.setFiles(t, q), fmt.Sprintf("/d%d/", i)) {
				mustOK(t, os.WriteFile(to, df141Read(t, f), 0o644))
			}
		}
	}
	rep := l.sync(t)
	if rep.Encoded.Packs != 0 || rep.MovedBytes == 0 || rep.Uncovered+rep.Degraded+len(rep.Bad) != 0 {
		t.Fatalf("moving columns of %d sets: %+v", st.Crowded, rep)
	}
	if st = l.status(t); st.Crowded != 0 || st.Covered != st.Packs {
		t.Fatalf("after the move: %+v", st)
	}
	for _, p := range l.packs(t) {
		if n := len(l.setFiles(t, p)); n != 4 {
			t.Fatalf("%d files of a set of four columns", n)
		}
	}
	if rep = l.sync(t); rep.Encoded.Packs != 0 || rep.MovedBytes != 0 {
		t.Fatalf("does not settle: %+v", rep)
	}
	for _, gone := range []int{0, 3} {
		for _, p := range l.packs(t) {
			mustOK(t, os.Remove(p))
		}
		for _, d := range l.doms[gone : gone+3] {
			mustOK(t, os.Rename(d, d+".away"))
		}
		if r, ok := l.repair(t); !ok || len(r.RebuiltPacks) == 0 || len(r.Unrecoverable) != 0 {
			t.Fatalf("without group %d: %+v", gone/3, r)
		}
		l.exact(t)
		for _, d := range l.doms[gone : gone+3] {
			mustOK(t, os.Rename(d+".away", d))
		}
	}
}

func df159InDomain(files []string, dir string) bool {
	return slices.ContainsFunc(files, func(f string) bool { return strings.Contains(f, dir) })
}

// TestDF159Tolerates checks the promise against every choice of lost groups.
func TestDF159Tolerates(t *testing.T) {
	for _, groups := range []string{"ABCDEF", "AABBCC", "AAABBC", "AAAABC", "AABBBB", "ABBCCC"} {
		for m := 1; m <= protMaxParity; m++ {
			for k := 1; k+m <= len(groups); k++ {
				c := &protectConfig{K: k, M: m}
				for i, g := range groups {
					c.Domains = append(c.Domains, protDomainConf{ID: fmt.Sprint(i), Group: string(g)})
				}
				// The best any placement survives, by trying them all.
				best := 0
				names := slices.Compact([]byte(groups))
				for set := range 1 << len(groups) {
					loads := map[string]int{}
					n := 0
					for i := range groups {
						if set>>i&1 != 0 {
							loads[groups[i:i+1]]++
							n++
						}
					}
					if n != k+m {
						continue
					}
					worst := len(names)
					for lost := range 1 << len(names) {
						sum, cnt := 0, 0
						for i, g := range names {
							if lost>>i&1 != 0 {
								sum, cnt = sum+loads[string(g)], cnt+1
							}
						}
						if sum > m {
							worst = min(worst, cnt-1)
						}
					}
					best = max(best, worst)
				}
				if got := c.tolerates(protGeom{k: k, m: m}); got != best {
					t.Errorf("%s %d+%d: %d groups, best possible %d", groups, k, m, got, best)
				}
			}
		}
	}
}

// FuzzDF159Parts: whatever sequence of records a pack's index lists, the layout check decides whether it is one, and where it is, a published pack,
// a file being verified and a plain scan give every relative record the same reference: the last pages before it, all of them.
func FuzzDF159Parts(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 0, 2}, byte(0))
	f.Add([]byte{4, 3, 0, 0, 0, 1, 2, 4, 0, 1, 2, 2}, byte(1))
	f.Add([]byte{0, 1, 0, 2}, byte(0))
	f.Add([]byte{5, 6, 5, 6}, byte(2))
	f.Add([]byte{0, 2, 0, 8, 2}, byte(9))
	dir := f.TempDir()
	codecs := []byte{packCodecRefPage2, packCodecRefCtx, packCodecRel2, packCodecStatic, packCodecRaw, packCodecRefPage, packCodecRel, packCodecPreset, packCodecRefUnits}
	f.Fuzz(func(t *testing.T, seq []byte, short byte) {
		if len(seq) == 0 || len(seq) > 600 {
			return
		}
		out := make([]byte, packHeaderSize)
		putPackHeaderV(out, true)
		var es []packEntry
		for i, x := range seq {
			e := packEntry{codec: codecs[int(x)%len(codecs)], v2: true, stored: 2, logical: refPage2Size, off: uint64(len(out)) + packRecordHeaderSizeV2}
			switch e.codec {
			case packCodecRaw:
				e.logical = 2
			case packCodecRefPage:
				e.logical = refPageSize
			case packCodecRefCtx:
				e.logical = 100
			case packCodecPreset:
				e.logical = 100
			}
			if int(short) == i {
				e.logical = 77
			}
			if e.codec == packCodecRaw {
				e.logical = e.stored
			}
			e.sha[0], e.sha[8], e.sha[9] = byte(i), byte(i>>8), 1
			var h [packRecordHeaderSize]byte
			putPackRecordHeader(h[:], e)
			out = append(append(out, h[:e.recHdr()]...), 0, 0)
			es = append(es, e)
		}
		index := len(out)
		for _, e := range es {
			var row [packIndexEntrySize]byte
			putPackIndexEntry(row[:], e)
			out = append(out, row[:]...)
		}
		foot := make([]byte, packFooterSize)
		putPackFooterV(foot, uint64(len(es)), uint64(index), [32]byte{1}, crc32.Checksum(out[index:], packCRC), true)
		out = append(out, foot...)
		var want refLayout
		var refused error
		for i := range es {
			if refused = want.add(&es[i]); refused != nil {
				break
			}
		}
		if refused == nil {
			refused = want.finish()
		}
		got, _, err := readPackLayout(bytes.NewReader(out), int64(len(out)))
		if refused != nil && err == nil {
			t.Fatalf("%v accepted: %v", seq, refused)
		}
		if err != nil {
			return
		}
		path := filepath.Join(dir, "p.pack")
		mustOK(t, os.WriteFile(path, out, 0o644))
		n := 0
		for _, e := range got {
			n += b2i(isPackDict(e.codec))
		}
		pub, err := openPackRefs(path, n)
		mustOK(t, err)
		ver := fileRefs(bytes.NewReader(out), got)
		var last []uint64
		for i, e := range got {
			if isRefRecord(e.codec) && e.codec != packCodecRefCtx {
				if i > 0 && !isRefRecord(got[i-1].codec) {
					last = nil
				}
				last = append(last, e.off)
			}
			if !isRelRecord(e.codec) {
				continue
			}
			for _, r := range []*packRefs{pub.at(e.off), ver.at(e.off)} {
				if !slices.EqualFunc(r.pages, last, func(p packEntry, off uint64) bool { return p.off == off }) {
					t.Fatalf("%v: record %d has %d pages, want %d", seq, i, len(r.pages), len(last))
				}
			}
		}
	})
}
