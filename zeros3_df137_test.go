package main

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// df137Schemas is n versions-of-each-other documents: every one takes most of a long list of shared phrases in the same
// order and puts values of its own between them, so the phrase sequences repeat as well as the phrases.
func df137Schemas(seed uint64, n int) map[string][]byte {
	r := rand.New(rand.NewPCG(seed, 137))
	phrases := make([][]byte, 400)
	for i := range phrases {
		phrases[i] = b5Text(seed*7919+uint64(i), 60+r.IntN(90))
	}
	objs := map[string][]byte{}
	for i := range n {
		var b []byte
		for _, p := range phrases {
			if r.IntN(12) > 0 {
				b = append(b, p...)
			}
			b = fmt.Appendf(b, "%x", r.Uint32())
		}
		objs[fmt.Sprintf("schemas/%03d.yaml", i)] = b
	}
	return objs
}

func df137Codecs(es []packEntry) map[byte]int {
	m := map[byte]int{}
	for _, e := range es {
		m[e.codec]++
	}
	return m
}

func df137Stage(t *testing.T, s *Store, recs [][]byte) (string, []packEntry, int64) {
	t.Helper()
	batch, read := df35Batch(recs)
	p, es, err := s.stagePack(tierHot, batch, read, func(_ compactCandidate, err error) error { return err }, newPackCompressor())
	mustOK(t, err)
	fi, err := os.Stat(p)
	mustOK(t, err)
	return p, es, fi.Size()
}

// TestDF137BaselineStore: a store the DF132-DF135 engine wrote (codecs 8 and 9, feature packref1 only) reads, verifies and
// is rewritten into the new form; its old fence stays.
func TestDF137BaselineStore(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir, objs := t.TempDir(), df132Collection(137, 16)
	if out, err := exec.Command("tar", "-C", dir, "-xzf", "testdata/df137/packref1-store.tar.gz").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	p, es := df132Pack(t, dir)
	if c := df137Codecs(es); p == "" || c[packCodecRefPage] == 0 || c[packCodecRel] == 0 {
		t.Fatalf("fixture codecs %v", c)
	}
	df132Check(t, dir, objs)
	s, err := OpenStore(dir)
	mustOK(t, err)
	if f := s.formatSnapshot().Features; slices.Contains(f, packRef2Feature) || !slices.Contains(f, packRefFeature) {
		t.Fatalf("reading changed the features: %v", f)
	}
	mustOK(t, s.Close())
	df132Repack(t, dir, "")
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	_, es = df132Pack(t, dir)
	if c := df137Codecs(es); c[packCodecRefPage2] == 0 || c[packCodecRel2] == 0 || c[packCodecRefPage]+c[packCodecRel] != 0 {
		t.Fatalf("rewritten codecs %v", c)
	}
	df132Check(t, dir, objs)
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	if f := s.formatSnapshot().Features; !slices.Contains(f, packRef2Feature) || !slices.Contains(f, packRefFeature) {
		t.Fatalf("features after the rewrite: %v", f)
	}
}

// TestDF137SharedSequences: records that take the same phrases in the same order get a context, which more than repays
// itself; without the second level the same pack is larger.
func TestDF137SharedSequences(t *testing.T) {
	l := newAuthLab(t)
	recs := df132Values(df137Schemas(1, 120))
	p, es, _ := df137Stage(t, l.s, recs)
	c := df137Codecs(es)
	if c[packCodecRefCtx] != 1 || c[packCodecRel2] != len(recs) {
		t.Fatalf("codecs %v", c)
	}
	f, err := os.Open(p)
	mustOK(t, err)
	defer f.Close()
	dict := fileDictFunc(f, es)
	v, err := dict(packRefKey)
	mustOK(t, err)
	var ref []byte
	var got refGot
	need := make([]int, len(v.ref.pages))
	for i := range need {
		need[i] = i
	}
	mustOK(t, v.ref.load(&got, need))
	for _, i := range need {
		ref = append(ref, got[i]...)
	}
	enc := newPackRefEnc(ref)
	var w relCoder
	with, without := 0, 0
	for _, e := range es {
		if isRefRecord(e.codec) {
			with += b2i(e.codec == packCodecRefCtx) * int(e.stored)
			continue
		}
		with += int(e.stored)
		b := make([]byte, e.stored)
		_, err := f.ReadAt(b, int64(e.off))
		mustOK(t, err)
		d, err := decodePackPayloadD(e.codec, b, e.logical, e.sha, nil, dict, true)
		mustOK(t, err)
		without += len(w.encode(enc, d, true, len(d)))
	}
	if with*5 > without*4 {
		t.Fatalf("%d bytes with the context, %d without", with, without)
	}
}

// TestDF137NearCopies: flavours of one source that share only short stretches, none of them a segment of DF132's scale,
// still get a reference that saves a third.
func TestDF137NearCopies(t *testing.T) {
	l := newAuthLab(t)
	src := bytes.Fields(b5Text(3, 90<<10))
	r := rand.New(rand.NewPCG(3, 137))
	var recs [][]byte
	for v := range 8 {
		var b []byte
		for i, f := range src {
			if b = append(b, f...); i%9 == v%9 || r.IntN(40) == 0 {
				b = fmt.Appendf(b, "$%d_%x", v, r.Uint32()&0xffff)
			}
			b = append(b, ' ')
		}
		recs = append(recs, b[:min(len(b), 60<<10)])
	}
	cs := refScales[0]
	cs.init(1 << 20)
	for i, b := range recs {
		cs.count(cs.cuts(nil, b), i)
	}
	with, es, n := df137Stage(t, l.s, recs)
	defer func(v bool) { packRefOn = v }(packRefOn)
	packRefOn = false
	_, _, plain := df137Stage(t, l.s, recs)
	if c := df137Codecs(es); c[packCodecRel2] < len(recs)-1 || n*3 > plain*2 {
		t.Fatalf("codecs %v, %d bytes against %d (coarse repeats: %d)", c, n, plain, cs.rep)
	}
	_, err := l.s.publishPack(tierHot, with, es)
	mustOK(t, err)
	for _, d := range recs {
		got, err := l.s.casRead(sha256Of(d))
		if err != nil || !bytes.Equal(got, d) {
			t.Fatal(err)
		}
	}
}

// TestDF137Placement: what a reference holds and how a record is coded follow the batch alone: the sample that must show
// repeats, the memory for records and the number of workers change nothing or only the choice, never the bytes read back.
func TestDF137Placement(t *testing.T) {
	l := newAuthLab(t)
	recs := append(df132Values(df137Schemas(4, 150)), df132Values(df132Collection(4, 40))...)
	defer func(n int64) { refReadAheadBytes = n }(refReadAheadBytes)
	var first []byte
	for i, held := range []int64{32 << 20, 1 << 20, 1 << 20} { // under 1 MiB the reference is built from records read again
		refReadAheadBytes = held
		t.Setenv("ZEROS3_MAINT_WORKERS", []string{"4", "4", "1"}[i])
		p, es, _ := df137Stage(t, l.s, recs)
		b, err := os.ReadFile(p)
		mustOK(t, err)
		if c := df137Codecs(es); c[packCodecRel2] == 0 {
			t.Fatalf("held %d: codecs %v", held, c)
		}
		if i == 1 {
			first = b
		} else if i == 2 && !bytes.Equal(first, b) {
			t.Fatal("the worker count changed the pack")
		}
		info, err := l.s.publishPack(tierHot, p, es) // publication decodes every record from the file
		mustOK(t, err)
		if _, _, err := verifyPackFile(info.path); err != nil {
			t.Fatal(err)
		}
	}
	stop := errors.New("stop")
	batch, read := df35Batch(recs)
	n := 0
	if _, err := choosePackReference(batch, read, newPackCompressor(), func(int64) error {
		if n++; n > 3 {
			return stop
		}
		return nil
	}); !errors.Is(err, stop) {
		t.Fatalf("a cancelled pass went on: %v", err)
	}
}

// TestDF137ContextDamage: a damaged context makes the records coded with it unreadable, never wrong; verification names it and
// republishing the chunks by their digests repairs every object. A peer that lacks packref2 refuses the store.
func TestDF137ContextDamage(t *testing.T) {
	g1CDCSpecific(t, "corruption")
	objs := df137Schemas(6, 90)
	dir := df132Store(t, objs)
	path, es := df132Pack(t, dir)
	i := slices.IndexFunc(es, func(e packEntry) bool { return e.codec == packCodecRefCtx })
	if i < 0 {
		t.Fatalf("no context: %v", df137Codecs(es))
	}
	kept := map[[32]byte][]byte{}
	s, err := OpenStore(dir)
	mustOK(t, err)
	for _, e := range es {
		if !isRefRecord(e.codec) {
			d, err := s.casRead(e.sha)
			mustOK(t, err)
			kept[e.sha] = bytes.Clone(d)
		}
	}
	mustOK(t, s.Close())
	b5Flip(t, path, int64(es[i].off)+int64(es[i].stored)/2)
	df132Reset()
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	bad := 0
	for k, d := range objs {
		if _, got, err := s.GetObject("b", k); err != nil {
			bad++
		} else if !bytes.Equal(got, d) {
			t.Fatalf("%s: wrong bytes", k)
		}
	}
	if bad == 0 {
		t.Fatal("no record used the context")
	}
	if vr, err := s.Verify(true); err == nil && vr.OK() {
		t.Fatal("verify -deep passed")
	}
	for sum, d := range kept {
		if df132Read(s, sum) != nil {
			mustOK(t, s.casRepairPublish(sum, d))
		}
	}
	b5CheckAll(t, s, objs)
}

// TestDF137Fence: a pack in the new form is published only behind packref2, which survives an authority revert like every
// pack feature, and a store naming it is refused by an engine that does not know it (the open check for unknown names).
func TestDF137Fence(t *testing.T) {
	g1CDCSpecific(t, "layout")
	dir := df132Store(t, df137Schemas(7, 60))
	b, err := os.ReadFile(filepath.Join(dir, "FORMAT.json"))
	mustOK(t, err)
	if !strings.Contains(string(b), packRef2Feature) || strings.Contains(string(b), packRefFeature+`"`) {
		t.Fatalf("features: %s", b)
	}
	mustOK(t, os.WriteFile(filepath.Join(dir, "FORMAT.json"), bytes.Replace(b, []byte(packRef2Feature), []byte("packref9"), 1), 0o600))
	if s, err := OpenStore(dir); err == nil {
		s.Close()
		t.Fatal("an unknown reference format was opened")
	}
}

// TestDF137AlternatingKinds: chunks that repeat one another between small records that do not (as chunks and manifests lie
// in a pack) are priced by a sample of both.
func TestDF137AlternatingKinds(t *testing.T) {
	var recs [][]byte
	for i, d := range df132Values(df137Schemas(9, 40)) {
		recs = append(recs, d, genRandomBytes(int64(i), 200))
	}
	for shift := range 2 {
		batch, read := df35Batch(recs[shift:])
		if r, err := choosePackReference(batch, read, newPackCompressor(), nil); err != nil || r == nil {
			t.Fatalf("shift %d: no reference (%v)", shift, err)
		}
	}
}

// TestDF137RepeatGroup: gains agree with their definition (what a joint rewrite frees with a pack and without it), a group
// meets its bars, and fixed packs are never let go.
func TestDF137RepeatGroup(t *testing.T) {
	r := rand.New(rand.NewPCG(137, 5))
	joint := func(costs []map[uint64]float64, in []bool) (n float64) { // cost of what the packs of in hold, each segment once
		most := map[uint64]float64{}
		for i, m := range costs {
			for h, c := range m {
				if in[i] {
					most[h] = max(most[h], c)
				}
			}
		}
		for _, c := range most {
			n += c
		}
		return
	}
	took, refused := 0, 0
	for round := range 300 {
		n := 1 + r.IntN(7)
		costs, dead, size, fixed := make([]map[uint64]float64, n), make([]int64, n), make([]int64, n), make([]bool, n)
		for i := range n {
			costs[i] = map[uint64]float64{}
			sum := 0.0
			for range 20 + r.IntN(60) {
				c := float64(1 + r.IntN(50))
				costs[i][uint64(r.IntN(20+round))] = c
			}
			for _, c := range costs[i] {
				sum += c
			}
			dead[i] = int64(r.IntN(400))
			size[i], fixed[i] = dead[i]+int64(sum), r.IntN(5) == 0
		}
		in, gain := repeatGroup(costs, dead, size, fixed, nil)
		var own, freed, read float64
		for i := range n {
			if fixed[i] && !in[i] {
				t.Fatal("a pack that is rewritten anyway was let go")
			}
			if !in[i] {
				refused++
				continue
			}
			alone := 0.0
			for _, c := range costs[i] {
				alone += c
			}
			own += alone
			without := slices.Clone(in)
			without[i] = false
			if want := float64(dead[i]) + alone - (joint(costs, in) - joint(costs, without)); !fixed[i] && (gain[i] < want-1e-6 || gain[i] > want+1e-6) {
				t.Fatalf("round %d pack %d: gain %v, want %v", round, i, gain[i], want)
			}
			if !fixed[i] {
				took++
				freed, read = freed+float64(dead[i]), read+float64(size[i])
				if gain[i] < sketchMinGain*float64(size[i]) {
					t.Fatalf("round %d kept a pack that frees %v of %d", round, gain[i], size[i])
				}
			}
		}
		if read > 0 && freed+own-joint(costs, in) < archiveMinBenefit*read-1e-6 {
			t.Fatalf("round %d: the group frees too little", round)
		}
	}
	if took < 50 || refused < 50 {
		t.Fatalf("%d taken, %d refused", took, refused)
	}
}

// TestDF137MergesRepeatingPacks: releases sealed into packs of their own are rewritten together once they repeat one
// another; packs that share nothing, a pass without room for two sources and a store that builds no references leave
// them alone; the store then settles, also after a restart, and every version reads back.
func TestDF137MergesRepeatingPacks(t *testing.T) {
	g1CDCSpecific(t, "layout")
	opt := df72TestOpts()
	opt.TargetBytes = defaultPackTargetBytes
	for _, c := range []struct {
		name   string
		same   bool
		change func(o *MaintOptions)
		want   bool
	}{{"repeating", true, func(*MaintOptions) {}, true}, {"unrelated", false, func(*MaintOptions) {}, false},
		{"one source a pass", true, func(o *MaintOptions) { o.MaxSourcePacks = 1 }, false}, {"small packs", true, func(o *MaintOptions) { o.TargetBytes = 256 << 10 }, false},
		{"no references", true, func(*MaintOptions) { packRefOn = false }, false}} {
		t.Run(c.name, func(t *testing.T) {
			defer func(v bool) { packRefOn = v }(packRefOn)
			opt := opt
			c.change(&opt)
			dir := t.TempDir()
			s := b4OpenMaint(t, dir)
			mustOK(t, s.CreateBucket("b"))
			want := map[string][]byte{}
			merged := 0
			settle := func() {
				t.Helper()
				for range 12 {
					rep := df85Pass(t, s, opt)
					if merged += rep.RepeatMerged; rep.foundNothing() {
						return
					}
				}
				t.Fatal("passes did not settle")
			}
			size := func() (n int64) {
				st := s.packSnap()
				for i, p := range st.packs {
					if !p.open && (st.gone == nil || !st.isGone(uint32(i))) {
						n += p.size
					}
				}
				return
			}
			var apart int64
			for rel := range 3 {
				seed := uint64(20)
				if !c.same {
					seed += uint64(rel)
				}
				objs := df137Schemas(seed, 45)
				for i, k := range df132Keys(objs) {
					if i%3 == rel {
						df85Put(t, s, want, fmt.Sprintf("%d/%s", rel, k), objs[k])
					}
				}
				s.sealSegments()
				if rel < 2 { // each release is compressed by itself, before the next arrives
					only := opt
					only.TargetBytes = 1 << 20 // half of it is less than a release
					df85Pass(t, s, only)
				}
				apart = size()
			}
			settle()
			if (merged > 0) != c.want {
				t.Fatalf("%d packs merged for their repeats", merged)
			}
			if c.want && size()*3 > apart*2 {
				t.Fatalf("%d bytes in packs, %d before", size(), apart)
			}
			n := merged
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
			s = b4OpenMaint(t, dir)
			settle()
			if merged != n {
				t.Fatal("a settled store merged again after a restart")
			}
			mustOK(t, s.Close())
			b4Verify(t, dir, want)
		})
	}
}

// TestDF137UncompressedRewrite: a rewrite without compression, encoded by parallel workers, has no coder to reuse payloads for.
func TestDF137UncompressedRewrite(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "4")
	objs := df137Schemas(11, 90)
	dir := df132Store(t, objs)
	s, err := OpenStore(dir)
	mustOK(t, err)
	gone := df132Keys(objs)[7]
	mustOK(t, s.DeleteObject("b", gone))
	delete(objs, gone)
	b4Prune(t, s)
	mustOK(t, s.Close())
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	res, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100})
	mustOK(t, err)
	if res.RawRecords < 2*stageWindowRecords {
		t.Fatalf("%d raw records written: too few for parallel staging", res.RawRecords)
	}
	df132Check(t, dir, objs)
}

// TestDF137TinyRecords: objects of a few bytes that the pack's context covers are never stored in a form as long as they are,
// which publication refuses (a held-out run found a pass that failed on it for good).
func TestDF137TinyRecords(t *testing.T) {
	g1CDCSpecific(t, "layout")
	objs := df137Schemas(12, 60)
	r := rand.New(rand.NewPCG(12, 137))
	src := df132Values(objs)
	for i := range 400 {
		d := src[r.IntN(len(src))]
		at := r.IntN(len(d) - 80)
		objs[fmt.Sprintf("tiny/%03d", i)] = d[at : at+1+i%70]
	}
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	b5PutAll(t, s, objs)
	s.sealSegments()
	opt := df72TestOpts()
	written := 0
	for range 3 {
		written += df85Pass(t, s, opt).PacksWritten
	}
	mustOK(t, s.Close())
	if p, _ := df132Pack(t, dir); p == "" || written == 0 {
		t.Fatal("no pack with a reference")
	}
	b4Verify(t, dir, objs)
}
