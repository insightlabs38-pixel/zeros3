package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

// df132Collection is n objects that each join some of a family's shared blocks with text of their own: no object holds
// all the blocks, so none is a good base for the others.
func df132Collection(seed uint64, n int) map[string][]byte {
	r := rand.New(rand.NewPCG(seed, 132))
	blocks := make([][]byte, 24)
	for i := range blocks {
		blocks[i] = b5Text(seed*1000+uint64(i), 3000+r.IntN(5000))
	}
	objs := map[string][]byte{}
	for i := range n {
		var b []byte
		for range 3 + r.IntN(5) {
			b = append(b, b5Text(r.Uint64(), 100+r.IntN(900))...)
			b = append(b, blocks[r.IntN(len(blocks))]...)
		}
		objs[fmt.Sprintf("schemas/%03d.yaml", i)] = b
	}
	return objs
}

// noPackRefs keeps the packs of a test's fixture free of references: the test needs chunks that cost their independent
// price (an optimizer finds little left to gain over chunks a reference already shares).
func noPackRefs(t testing.TB) {
	old := packRefOn
	packRefOn = false
	t.Cleanup(func() { packRefOn = old })
}

func df132Values(objs map[string][]byte) (out [][]byte) {
	for i := range len(objs) {
		out = append(out, objs[fmt.Sprintf("schemas/%03d.yaml", i)])
	}
	return
}

func df132Reset() {
	df33ResetDicts()
	refPageCache.mu.Lock()
	clear(refPageCache.m)
	refPageCache.lru.Init()
	refPageCache.n = 0
	refPageCache.mu.Unlock()
}

// df132Pack returns the store's pack with a reference and its entries ("" if there is none).
func df132Pack(t *testing.T, dir string) (string, []packEntry) {
	t.Helper()
	for tr := range numTiers {
		ps, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tr), "*"+packFileSuffix))
		for _, p := range ps {
			_, es, err := loadPackFile(p)
			mustOK(t, err)
			if len(es) > 0 && isRefRecord(es[0].codec) {
				return p, es
			}
		}
	}
	return "", nil
}

func df132Repack(t *testing.T, dir string, to string) {
	t.Helper()
	_, err := repackStore(dir, repackOptions{Tier: to, TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true})
	mustOK(t, err)
}

// df132Store is a store whose objects maintenance put into a pack with a reference.
func df132Store(t *testing.T, objs map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	b5PutAll(t, s, objs)
	mustOK(t, s.Close())
	_, err = compactStore(dir, authCompactOpts())
	mustOK(t, err)
	df132Repack(t, dir, "")
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	df132Reset()
	return dir
}

func df132Check(t *testing.T, dir string, objs map[string][]byte) {
	t.Helper()
	df132Reset()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	b5CheckAll(t, s, objs)
	if vr, err := s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
	}
}

// TestDF132StagesPaidReference: a collection gets a reference that is smaller than independent records with every page and
// index row counted; the same batch gives the same pack at any worker count; every record decodes to its own bytes.
func TestDF132StagesPaidReference(t *testing.T) {
	l := newAuthLab(t)
	batch, read := df35Batch(df132Values(df132Collection(1, 80)))
	skip := func(_ compactCandidate, err error) error { return err }
	stage := func(on bool) (string, []packEntry, int64) {
		defer func(v bool) { packRefOn = v }(packRefOn)
		packRefOn = on
		p, es, err := l.s.stagePack(tierHot, batch, read, skip, newPackCompressor())
		mustOK(t, err)
		fi, err := os.Stat(p)
		mustOK(t, err)
		return p, es, fi.Size()
	}
	with, es, n := stage(true)
	plain, _, n0 := stage(false)
	os.Remove(plain)
	pages, rel := 0, 0
	for _, e := range es {
		pages, rel = pages+b2i(isRefRecord(e.codec)), rel+b2i(e.codec == packCodecRel2)
	}
	if pages == 0 || rel < len(batch)*3/4 || len(es) != pages+len(batch) || n*3 > n0*2 {
		t.Fatalf("%d pages, %d relative of %d records, %d bytes against %d", pages, rel, len(batch), n, n0)
	}
	for _, w := range []string{"1", "5"} {
		t.Setenv("ZEROS3_MAINT_WORKERS", w)
		again, _, _ := stage(true)
		a, _ := os.ReadFile(with)
		b, _ := os.ReadFile(again)
		os.Remove(again)
		if !bytes.Equal(a, b) {
			t.Fatalf("%s workers staged another pack", w)
		}
	}
	info, err := l.s.publishPack(tierHot, with, es)
	mustOK(t, err)
	if !slices.Contains(l.s.formatSnapshot().Features, packRef2Feature) {
		t.Fatal("published without its fence")
	}
	for _, e := range es {
		if isRefRecord(e.codec) {
			continue
		}
		want, _ := read(e.sha)
		if got, err := l.s.casRead(e.sha); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("record %x: %v", e.sha[:4], err)
		}
	}
	// No page may answer for the digest of its bytes: it is not a chunk of the store.
	f, err := os.Open(info.path)
	mustOK(t, err)
	defer f.Close()
	buf := make([]byte, es[0].stored)
	_, err = f.ReadAt(buf, int64(es[0].off))
	mustOK(t, err)
	page, err := decodeRefRecord(es[0].codec, buf, es[0].logical, es[0].sha, nil)
	mustOK(t, err)
	if _, err := l.s.casStat(sha256.Sum256(page)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a reference page became a chunk: %v", err)
	}
}

// TestDF132RefusesUnpaidReference: unrelated text, random data, copies too small to pay and batches under the floor stay
// as they were.
func TestDF132RefusesUnpaidReference(t *testing.T) {
	var random, unrelated, header [][]byte
	hdr := b5Text(9, 200)
	for i := range 60 {
		random = append(random, genRandomBytes(int64(i), 30000))
		unrelated = append(unrelated, b5Text(uint64(7000+i), 20000))
		header = append(header, append(slices.Clone(hdr), genRandomBytes(int64(100+i), 30000)...))
	}
	few := df132Values(df132Collection(2, 3))
	for name, recs := range map[string][][]byte{"random": random, "unrelated": unrelated, "small header": header, "few": few} {
		batch, read := df35Batch(recs)
		if r, err := choosePackReference(batch, read, newPackCompressor(), nil); err != nil || r != nil {
			t.Fatalf("%s: a reference was built (%v)", name, err)
		}
	}
}

// TestDF132FallsBackWithoutMembers: records that can no longer be read when they are staged leave no reference behind.
func TestDF132FallsBackWithoutMembers(t *testing.T) {
	l := newAuthLab(t)
	recs := df132Values(df132Collection(3, 60))
	last := genRandomBytes(5, 9000)
	batch, read := df35Batch(append(recs, last))
	defer func(n int64) { refReadAheadBytes = n }(refReadAheadBytes)
	refReadAheadBytes = 1 << 20 // some records are read again by staging
	calls := map[[32]byte]int{}
	t.Setenv("ZEROS3_MAINT_WORKERS", "1")
	failing := func(sum [32]byte) ([]byte, error) {
		if calls[sum]++; calls[sum] > 1 && sum != sha256.Sum256(last) {
			return nil, errors.New("injected")
		}
		return read(sum)
	}
	skipped := 0
	comp := newPackCompressor()
	p, es, err := l.s.stagePack(tierHot, batch, failing, func(compactCandidate, error) error { skipped++; return nil }, comp)
	mustOK(t, err)
	if skipped == 0 || comp.ref != nil || comp.noRef {
		t.Fatalf("%d skipped, reference left %v, setting left %v", skipped, comp.ref != nil, comp.noRef)
	}
	_, err = l.s.publishPack(tierHot, p, es) // refuses a reference nothing uses
	mustOK(t, err)
}

// TestDF132StoreLifecycle: collection members survive overwrite, deletion, collection, repacking, a move to the cold
// tier and back, bundle transfer to another store and reopening, byte for byte, and a rewritten pack does not keep a
// reference its live records do not use.
func TestDF132StoreLifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout")
	objs := df132Collection(4, 90)
	dir := df132Store(t, objs)
	if p, _ := df132Pack(t, dir); p == "" {
		t.Fatal("maintenance built no reference")
	}
	df132Check(t, dir, objs)

	s, err := OpenStore(dir)
	mustOK(t, err)
	i := 0
	for _, key := range df132Keys(objs) {
		switch i++; i % 5 {
		case 0:
			mustOK(t, s.DeleteObject("b", key))
			delete(objs, key)
		case 1:
			objs[key] = append(b5Text(uint64(i), 700), objs[key]...)
			_, err := s.PutObject("b", key, objs[key], "", nil)
			mustOK(t, err)
		}
	}
	res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: new(int)})
	mustOK(t, err)
	mustOK(t, s.ApplyHistoryPrune(&res))
	mustOK(t, s.Close())
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	df132Check(t, dir, objs)
	_, err = compactStore(dir, authCompactOpts())
	mustOK(t, err)
	df132Repack(t, dir, "")
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	df132Check(t, dir, objs)
	if p, _ := df132Pack(t, dir); p == "" {
		t.Fatal("the replacement pack has no reference")
	}
	for _, move := range [][2]tier{{tierHot, tierWarm}, {tierWarm, tierCold}, {tierCold, tierHot}} {
		_, err := tierMove(dir, tierMoveOptions{From: move[0], To: move[1], All: true, Apply: true})
		mustOK(t, err)
		if p, _ := df132Pack(t, dir); p == "" {
			t.Fatalf("a pack moved to %s lost its reference", move[1])
		}
		df132Check(t, dir, objs)
	}
	df132Repack(t, dir, "cold")
	df132Check(t, dir, objs)
}

func df132Keys(objs map[string][]byte) (ks []string) {
	for k := range objs {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return
}

// TestDF132Damage: a flipped bit in a page, a relative record or the page's index row never yields wrong bytes. Records
// that do not copy from a damaged page stay readable, verification names the damage, and publishing the chunks again
// by their own digests (what repair does with a peer's bytes) restores every object.
func TestDF132Damage(t *testing.T) {
	g1CDCSpecific(t, "corruption")
	objs := df132Collection(5, 45)
	for k, d := range df132Collection(50, 45) { // a second family, whose blocks are on other pages
		objs["other/"+k] = d
	}
	for _, where := range []string{"page", "record", "index"} {
		t.Run(where, func(t *testing.T) {
			dir := df132Store(t, objs)
			path, es := df132Pack(t, dir)
			ref := es[1]
			if ref.codec != packCodecRefPage2 && ref.codec != packCodecRefUnits {
				t.Fatal("one page only")
			}
			fi, _ := os.Stat(path)
			kept := map[[32]byte][]byte{} // what a peer of this store holds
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
			switch where {
			case "page":
				b5Flip(t, path, int64(ref.off)+int64(ref.stored)/2)
			case "record":
				b5Flip(t, path, int64(es[len(es)-1].off)+int64(es[len(es)-1].stored)/2)
			case "index":
				b5Flip(t, path, fi.Size()-packFooterSize-int64(len(es)-1)*packIndexEntrySize+3)
			}
			df132Reset()
			s, err = OpenStore(dir)
			if err != nil {
				return // refused: nothing was served
			}
			defer s.Close()
			bad := 0
			for key, d := range objs {
				_, got, err := s.GetObject("b", key)
				if err != nil {
					bad++
				} else if !bytes.Equal(got, d) {
					t.Fatalf("%s: wrong bytes served", key)
				}
			}
			if bad == 0 || where == "record" && bad > 2 || where == "page" && bad == len(objs) {
				t.Fatalf("%d of %d objects unreadable", bad, len(objs))
			}
			if vr, err := s.Verify(true); err == nil && vr.OK() {
				t.Fatal("verify -deep passed a damaged pack")
			}
			if where == "index" {
				return // the whole pack is refused, as any pack with a damaged index is; its manifests need manifest repair
			}
			for sum, d := range kept {
				if df132Read(s, sum) != nil {
					mustOK(t, s.casRepairPublish(sum, d))
				}
			}
			b5CheckAll(t, s, objs)
		})
	}
}

func df132Read(s *Store, sum [32]byte) error {
	_, err := s.casRead(sum)
	return err
}

// TestDF132PublicationKill: a process killed around the publication of a pack with a reference leaves a store that reads
// everything; when the pack is there, so is its fence.
func TestDF132PublicationKill(t *testing.T) {
	g1CDCSpecific(t, "storelevel")
	opt := repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true}
	if cut := os.Getenv("ZEROS3_DF132_KILL"); cut != "" {
		testHook = func(p string) {
			if p == cut {
				syscall.Kill(os.Getpid(), syscall.SIGKILL)
			}
		}
		_, err := repackStore(os.Getenv("ZEROS3_DF132_STORE"), opt)
		t.Fatalf("missed the cut: %v", err)
	}
	objs := df132Collection(6, 60)
	for _, cut := range []string{hookPackAfterSync, hookPackBeforePublish, hookPackAfterRename} {
		t.Run(cut, func(t *testing.T) {
			dir := t.TempDir()
			s, err := OpenStore(dir)
			mustOK(t, err)
			b5PutAll(t, s, objs)
			mustOK(t, s.Close())
			_, err = compactStore(dir, compactOptions{TargetBytes: defaultPackTargetBytes, MinBytes: 1})
			mustOK(t, err)
			child := exec.Command(os.Args[0], "-test.run=^TestDF132PublicationKill$")
			child.Env = append(os.Environ(), "ZEROS3_DF132_KILL="+cut, "ZEROS3_DF132_STORE="+dir)
			out, err := child.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("no kill at %s: %v\n%s", cut, err, out)
			}
			p, _ := df132Pack(t, dir)
			if cut == hookPackAfterRename && p == "" {
				t.Fatal("the cut left no pack with a reference")
			}
			df132Check(t, dir, objs)
			s, err = OpenStore(dir)
			mustOK(t, err)
			if p != "" && !slices.Contains(s.formatSnapshot().Features, packRef2Feature) {
				t.Fatal("the pack preceded its fence")
			}
			mustOK(t, s.Close())
			_, err = repackStore(dir, opt)
			mustOK(t, err)
			_, err = gcCollect(dir, true)
			mustOK(t, err)
			df132Check(t, dir, objs)
		})
	}
}

// TestDF132Layout: the pack parser refuses misplaced, unused, missing and short-in-the-middle reference pages.
func TestDF132Layout(t *testing.T) {
	pg := func(n uint32) packEntry { return packEntry{codec: packCodecRefPage, logical: n, stored: 1} }
	p2 := func(n uint32) packEntry { return packEntry{codec: packCodecRefPage2, logical: n, stored: 1} }
	ctx, rel2 := packEntry{codec: packCodecRefCtx, logical: 9, stored: 1}, packEntry{codec: packCodecRel2}
	rel, raw := packEntry{codec: packCodecRel}, packEntry{codec: packCodecRaw}
	for name, c := range map[string]struct {
		es []packEntry
		ok bool
	}{
		"plain": {[]packEntry{raw, raw}, true}, "one": {[]packEntry{pg(9), rel}, true}, "two": {[]packEntry{pg(refPageSize), pg(9), raw, rel}, true},
		"late page": {[]packEntry{raw, pg(9), rel}, false}, "short page inside": {[]packEntry{pg(9), pg(9), rel}, false},
		"no page": {[]packEntry{raw, rel}, false}, "unused": {[]packEntry{pg(9), raw}, false},
		"too many": {append(slices.Repeat([]packEntry{pg(refPageSize)}, refMaxPages+1), rel), false},
		"new":      {[]packEntry{p2(refPage2Size), p2(9), raw, rel2}, true}, "with context": {[]packEntry{p2(9), ctx, rel2}, true},
		"context first": {[]packEntry{ctx, p2(9), rel2}, false}, "context alone": {[]packEntry{ctx, rel2}, false}, "two contexts": {[]packEntry{p2(9), ctx, ctx, rel2}, false},
		"context of old pages": {[]packEntry{pg(9), ctx, rel}, false}, "late context": {[]packEntry{p2(9), rel2, ctx}, false},
		"mixed pages": {[]packEntry{p2(refPage2Size), pg(9), rel2}, false}, "old record on new pages": {[]packEntry{p2(9), rel}, false},
		"new record on old pages": {[]packEntry{pg(9), rel2}, false}, "short new page inside": {[]packEntry{p2(refPageSize), p2(9), rel2}, false},
		"too many new": {append(slices.Repeat([]packEntry{p2(refPage2Size)}, refMaxPages2+1), rel2), false}, "new unused": {[]packEntry{p2(9), ctx, raw}, false},
	} {
		var l refLayout
		var err error
		for i := range c.es {
			if err == nil {
				err = l.add(&c.es[i])
			}
		}
		if err == nil {
			err = l.finish()
		}
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, e := range []packEntry{pg(refPageSize + 1), {codec: packCodecRefPage, logical: 4, stored: 5}, {codec: packCodecRel, logical: 4, stored: 4},
		p2(refPage2Size + 1), {codec: packCodecRefCtx, logical: refCtxBytes + 1, stored: 5}, {codec: packCodecRel2, logical: 4, stored: 4}} {
		if checkPackLengths(e.codec, e.stored, e.logical) == nil {
			t.Errorf("accepted %+v", e)
		}
	}
}

// df132Refs is the reference data as pages of the given codec.
func df132Refs(data []byte, codec byte, ctx []byte) *packRefs {
	r := &packRefs{}
	size := refPageSize
	if codec == packCodecRefPage2 {
		size = refPage2Size
	}
	for lo := 0; lo < len(data); lo += size {
		r.add(packEntry{codec: codec, logical: uint32(min(size, len(data)-lo))})
	}
	if ctx != nil {
		r.add(packEntry{codec: packCodecRefCtx, logical: uint32(len(ctx))})
	}
	r.load = func(got *refGot, need []int) error {
		for _, i := range need {
			if i == refMaxPages {
				got[i] = ctx
				continue
			}
			got[i] = data[i*size : min((i+1)*size, len(data))]
		}
		return nil
	}
	return r
}

// df132Program is DF132's program (codec 9) of the copies and literals w found.
func df132Program(w *relCoder) []byte {
	var cs []byte
	next := 0
	for _, c := range w.c {
		cs = binary.AppendUvarint(binary.AppendUvarint(cs, uint64(c.lit)), uint64(c.n))
		cs = binary.AppendVarint(cs, int64(c.off-next-c.lit))
		next = c.off + c.n
	}
	return slices.Concat(binary.AppendUvarint(nil, uint64(len(cs))), cs, w.lits)
}

func df132Record(prog []byte) []byte {
	return append(binary.AppendUvarint(nil, uint64(len(prog))), xdDeflate(prog, 6)...)
}

// TestDF132Programs: relative records of both generations rebuild their data over edits, shifts, runs and unrelated bytes,
// within the program bound the decoder enforces.
func TestDF132Programs(t *testing.T) {
	r := rand.New(rand.NewPCG(132, 2))
	ref := append(b5Text(11, 7*refPageSize), bytes.Repeat([]byte{0}, 5000)...)
	enc, ctx := newPackRefEnc(ref), b5Text(13, 9000)
	old, refs := df132Refs(ref, packCodecRefPage, nil), df132Refs(ref, packCodecRefPage2, ctx)
	cases := [][]byte{ref[:200000], b5Mutate(ref[100:150000], 3, 90), bytes.Repeat([]byte{0}, 100000), b5Text(12, 5000), genRandomBytes(1, 5000), ref[len(ref)-40:], ref[7:23], ctx[100:900]}
	for range 200 {
		var b []byte
		for len(b) < 1+r.IntN(60000) {
			if at := r.IntN(len(ref)); r.IntN(3) > 0 {
				b = append(b, ref[at:min(len(ref), at+r.IntN(400))]...)
			} else {
				b = append(b, genRandomBytes(r.Int64(), r.IntN(40))...)
			}
		}
		cases = append(cases, b)
	}
	for i := range 20 { // mostly literals
		cases = append(cases, slices.Concat(b5Text(uint64(900+i), 30000), ref[i*1000:i*1000+4000], b5Text(uint64(950+i), 9000)))
	}
	for n := 1; n < 60; n++ { // records of a few bytes, whose own header matters
		cases = append(cases, ctx[n*50:n*50+n], ref[n*70:n*70+n])
	}
	used := map[uint64]int{}
	var w relCoder
	for i, d := range cases {
		for k := range 3 {
			if enc.ctx = nil; k == 1 {
				enc.ctx = newPDContext(ctx)
			}
			for _, limit := range []int{len(d) - len(d)/16, len(d) / 2, len(d) / 8, len(d) / 40} {
				if z := w.encode(enc, d, k == 2, limit); z != nil && len(z) >= limit {
					t.Fatalf("case %d: %d bytes for a limit of %d", i, len(z), limit)
				}
			}
			z := w.encode(enc, d, k == 2, len(d)+100)
			if z == nil {
				continue
			}
			v, _ := binary.Uvarint(z)
			used[v&3]++
			got := genRandomBytes(9, len(d)) // a reused buffer
			if err := refs.decode(packCodecRel2, got, z); err != nil || !bytes.Equal(got, d) {
				t.Fatalf("case %d (%d bytes), coding %d: %v", i, len(d), v&3, err)
			}
			if old.decode(packCodecRel2, got, z) == nil {
				t.Fatal("a new record was read against old pages")
			}
			if k == 0 {
				p := df132Program(&w)
				if err := old.decode(packCodecRel, got, df132Record(p)); err != nil || !bytes.Equal(got, d) {
					t.Fatalf("case %d as codec 9: %v", i, err)
				}
			}
		}
	}
	if used[relDeflate] < 150 || used[relContext] < 150 || used[relStatic] < 10 {
		t.Fatalf("codings used: %v", used)
	}
}

// FuzzDF132DecodeRel: no program of either generation reads outside the reference or writes outside the record, whatever it claims.
func FuzzDF132DecodeRel(f *testing.F) {
	ref := b5Text(21, refPage2Size+777)
	enc := newPackRefEnc(ref)
	var w relCoder
	for _, d := range [][]byte{ref[5:9000], b5Mutate(ref[:40000], 1, 20)} {
		p, _ := w.program(enc, d)
		f.Add(bytes.Clone(p), uint32(len(d)))
		f.Add(df132Program(&w), uint32(len(d)))
	}
	old, refs := df132Refs(ref, packCodecRefPage, nil), df132Refs(ref, packCodecRefPage2, ref[:3000])
	f.Fuzz(func(t *testing.T, prog []byte, n uint32) {
		if n == 0 || n > maxPackedChunkBytes {
			return
		}
		guard := make([]byte, n+64)
		for i := range guard[n:] {
			guard[int(n)+i] = 0xa5
		}
		dst := guard[:n:n]
		_ = old.decode(packCodecRel, dst, df132Record(prog))
		_ = old.decode(packCodecRel, dst, prog)
		_ = refs.decode(packCodecRel2, dst, append(binary.AppendUvarint(nil, uint64(len(prog))<<2), xdDeflate(prog, 1)...))
		_ = refs.decode(packCodecRel2, dst, prog)
		for _, b := range guard[n:] {
			if b != 0xa5 {
				t.Fatal("wrote past the record")
			}
		}
	})
}

// TestDF132TransferAndOffload: a store with references exports an exact bundle (the importing store builds its own packs),
// and its packs stay readable when their bodies live in a remote bucket behind index stubs.
func TestDF132TransferAndOffload(t *testing.T) {
	g1CDCSpecific(t, "layout")
	r := newDF22Remote(t)
	old := smallObjectSegments
	smallObjectSegments = false // manifests stay files, so the packs can be offloaded
	t.Cleanup(func() { smallObjectSegments = old })
	objs := df132Collection(7, 60)
	dir := df132Store(t, objs)
	if p, _ := df132Pack(t, dir); p == "" {
		t.Fatal("no reference")
	}
	s, err := OpenStore(dir)
	mustOK(t, err)
	entries, err := s.captureSnapshotEntries("b", "")
	mustOK(t, err)
	snap := newUUIDv7()
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: snap, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
	mustOK(t, s.Close())
	out, dst := filepath.Join(t.TempDir(), "b.zs3b"), filepath.Join(t.TempDir(), "dst")
	_, err = exportBundleFile(dir, snap, out, true)
	mustOK(t, err)
	_, err = importBundleFile(dst, out)
	mustOK(t, err)
	s, err = OpenStore(dst)
	mustOK(t, err)
	d, err := s.readSnapshot(snap)
	mustOK(t, err)
	if len(d.Entries) != len(objs) {
		t.Fatalf("%d entries imported", len(d.Entries))
	}
	for _, e := range d.Entries {
		sum, err := decodeHexSHA256(e.ManifestSHA256)
		mustOK(t, err)
		if !bytes.Equal(df35ReadManifest(t, s, e.ManifestUUID, sum), objs[e.Key]) {
			t.Fatalf("%s differs after import", e.Key)
		}
	}
	mustOK(t, s.Close())

	_, err = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, err)
	s = df23Offload(t, dir, r, "")
	defer s.Close()
	remote := 0
	for _, p := range s.packSnap().packs {
		if _, es, err := loadPackFile(p.path); err == nil && remoteBodyAt(p.path) != nil && isRefRecord(es[0].codec) {
			remote++
		}
	}
	if remote == 0 {
		t.Fatal("no pack with a reference was offloaded")
	}
	df132Reset()
	b5CheckAll(t, s, objs)
}

// TestDF132OnlineReplacement: readers running against online passes that replace packs with references, and against
// writers that keep changing the collection, always get exact bytes.
func TestDF132OnlineReplacement(t *testing.T) {
	g1CDCSpecific(t, "layout")
	objs := df132Collection(8, 60)
	dir := df132Store(t, objs)
	defer func(n int64) { refReadAheadBytes = n }(refReadAheadBytes)
	refReadAheadBytes = 256 << 10
	s := b4OpenMaint(t, dir)
	defer s.Close()
	keys := df132Keys(objs)
	stop, done := make(chan struct{}), make(chan error, 3)
	for w := range 3 {
		go func() {
			r := rand.New(rand.NewPCG(uint64(w), 8))
			for {
				select {
				case <-stop:
					done <- nil
					return
				default:
				}
				k := keys[r.IntN(len(keys)/2)] // the half no one overwrites
				if _, got, err := s.GetObject("b", k); err != nil || !bytes.Equal(got, objs[k]) {
					done <- fmt.Errorf("%s: %v", k, err)
					return
				}
				if r.IntN(20) == 0 {
					df132Reset() // the next reads take the pages from the packs
				}
			}
		}()
	}
	opt := b4Opts()
	opt.TargetBytes = defaultPackTargetBytes
	replaced := map[string]bool{}
	for round := range 5 {
		for i, k := range keys[len(keys)/2:] {
			if i%3 == round%3 {
				_, err := s.PutObject("b", k, append(b5Text(uint64(round*100+i), 300), objs[k]...), "", nil)
				mustOK(t, err)
			}
		}
		s.maintPruneHistory(0)
		s.sealSegments()
		_, err := s.maintainOnline(t.Context(), opt)
		mustOK(t, err)
		if p, _ := df132Pack(t, dir); p != "" {
			replaced[p] = true
		}
	}
	close(stop)
	for range 3 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	if len(replaced) < 2 {
		t.Fatalf("%d packs with references seen: none was replaced", len(replaced))
	}
}
