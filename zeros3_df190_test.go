package main

// DF190: packs whose records are stored as they arrived, some coded by a client, are examined and coded like raw packs (arrivedCoded).

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// df190Arrive stores the chunks of objs in one direct pack, as DEFLATE records where coded accepts the object's place, else raw, and then the objects.
func df190Arrive(t *testing.T, s *Store, want, objs map[string][]byte, coded func(i int) bool) {
	t.Helper()
	p := s.newPackSink(directPackTarget)
	defer p.Abort()
	z := newBlockCompressor(true, 0)
	for i, k := range df132Keys(objs) {
		_, at := buildCut([32]byte{}, objs[k], "")
		if len(at) == 0 { // a short one is one chunk
			at = []buildChunkAt{{sha256.Sum256(objs[k]), "", 0, int64(len(objs[k]))}}
		}
		for _, x := range at {
			data := objs[k][x.off : x.off+x.n]
			wire, codec := data, packCodecRaw
			if coded(i) {
				wire, codec = wireEncode(z, data)
			}
			mustOK(t, p.putEncoded(x.sum, data, slices.Clone(wire), codec))
		}
	}
	mustOK(t, p.Flush())
	for _, k := range df132Keys(objs) {
		_, err := s.PutObject("b", k, objs[k], "text/plain", nil)
		mustOK(t, err)
		want[k] = objs[k]
	}
	s.sealSegments()
}

func df190All(int) bool      { return true }
func df190None(int) bool     { return false }
func df190Fourth(i int) bool { return i%4 == 0 }

// df190Packs counts the sealed packs that hold DEFLATE and raw records only.
func df190Packs(t *testing.T, s *Store) (n int) {
	t.Helper()
	st := s.packSnap()
	for i, p := range st.packs {
		if p.open || st.isGone(uint32(i)) {
			continue
		}
		_, es, err := loadPackFile(p.path)
		mustOK(t, err)
		n += b2i(arrivedCoded(es))
	}
	return
}

// df190Settle runs passes and moves the clock until a hundred days bring nothing. It returns the bytes written.
func df190Settle(t *testing.T, s *Store, move func(time.Duration)) (wrote int64) {
	t.Helper()
	for quiet := 0; quiet < 25; {
		rep := df155Pass(t, s)
		if wrote += rep.BytesWritten; rep.PacksWritten > 0 {
			quiet = 0
			continue
		}
		quiet++
		move(4 * 24 * time.Hour)
	}
	return
}

// TestDF190Settles: however the chunks of a collection arrive, the store ends as small as if they had come raw; it is written once, stays as it is
// after a restart, and reads exactly.
func TestDF190Settles(t *testing.T) {
	useProductionLayout(t)
	size := map[string]int64{}
	for _, c := range []struct {
		name  string
		coded func(int) bool
	}{{"raw", df190None}, {"coded", df190All}, {"mixed", df190Fourth}} {
		move := df155Clock(t)
		dir, s, want := df155Store(t)
		df190Arrive(t, s, want, df137Schemas(190, 80), c.coded)
		if n := df190Packs(t, s); (n > 0) != (c.name != "raw") {
			t.Fatalf("%s: %d packs of arrived records", c.name, n)
		}
		before := df155Size(s)
		df190Settle(t, s, move)
		size[c.name] = df155Size(s)
		if c.name != "raw" && (size[c.name] >= before*3/4 || size[c.name] > size["raw"]+size["raw"]/20) {
			t.Errorf("%s: %d bytes, now %d; raw arrivals take %d", c.name, before, size[c.name], size["raw"])
		}
		mustOK(t, s.Close())
		s = b4OpenMaint(t, dir)
		if n := df190Settle(t, s, move); n != 0 {
			t.Errorf("%s: wrote %d after a restart", c.name, n)
		}
		mustOK(t, s.Close())
		b4Verify(t, dir, want)
	}
}

// TestDF190Rent: what coded records repeat is not worth a rewrite at once: it is due when the space held has paid for it. Raw records among
// coded ones that shrink by a quarter of the pack are coded at once, as in a raw pack.
func TestDF190Rent(t *testing.T) {
	useProductionLayout(t)
	move := df155Clock(t)
	_, s, want := df155Store(t)
	df190Arrive(t, s, want, df137Schemas(191, 80), df190All)
	rep := df155Pass(t, s) // codes the manifests' own pack
	if df190Packs(t, s) != 1 || rep.RawProbeBytes == 0 || rep.SketchBytes == 0 {
		t.Fatalf("a new pack: probed %d, sketched %d, wrote %d", rep.RawProbeBytes, rep.SketchBytes, rep.PacksWritten)
	}
	size := df155Size(s)
	if rep = df155Pass(t, s); rep.PacksWritten != 0 || rep.RentDue == nil {
		t.Fatalf("wrote %d, due %v", rep.PacksWritten, rep.RentDue)
	}
	due := rep.RentDue.Sub(maintNow())
	if days := due.Hours() / 24; days < realizeDays || days > realizeDays/realizeMin {
		t.Fatalf("due in %.1f days", days)
	}
	move(due - time.Hour)
	if rep = df155Pass(t, s); rep.PacksWritten != 0 || rep.RawProbeBytes+rep.SketchBytes != 0 {
		t.Fatalf("before it is due: %+v", rep)
	}
	move(2 * time.Hour)
	if rep = df155Pass(t, s); rep.RentPaid != 1 || rep.PacksWritten == 0 {
		t.Fatalf("due and not rewritten: %+v", rep)
	}
	if freed := size - df155Size(s); freed*2 < rep.RentGain || freed > 3*rep.RentGain {
		t.Fatalf("freed %d of %d, expected %d", freed, size, rep.RentGain)
	}
	mustOK(t, s.Close())

	_, s, want = df155Store(t)
	defer s.Close()
	df190Arrive(t, s, want, df137Schemas(192, 80), df190Fourth)
	if rep = df155Pass(t, s); rep.PacksWritten == 0 || df190Packs(t, s) != 0 {
		t.Fatalf("raw records beside coded ones: %+v", rep)
	}
	b4Check(t, s, want)
}

// TestDF190NothingToGain: arrived records that repeat nothing are looked at once, also across a restart, and never written again. A lost ledger
// costs one more look.
func TestDF190NothingToGain(t *testing.T) {
	useProductionLayout(t)
	move := df155Clock(t)
	dir, s, want := df155Store(t)
	objs := map[string][]byte{}
	for i := range 24 {
		if objs[fmt.Sprintf("o%02d", i)] = b4Body(i, 60<<10); i%3 == 0 { // letters of six bits: DEFLATE's Huffman codes are all there is
			b := objs[fmt.Sprintf("o%02d", i)]
			for j := range b {
				b[j] = b[j]&63 + 32
			}
		}
	}
	df190Arrive(t, s, want, objs, df190All)
	if df190Packs(t, s) != 1 {
		t.Fatal("not a pack of arrived records")
	}
	if df190Settle(t, s, move); df190Packs(t, s) != 1 {
		t.Fatal("written again")
	}
	mustOK(t, s.Close())
	s = b4OpenMaint(t, dir)
	if rep := df155Pass(t, s); rep.RawProbeBytes+rep.SketchBytes != 0 {
		t.Fatalf("looked at again: %+v", rep)
	}
	mustOK(t, s.Close())
	mustOK(t, os.Remove(filepath.Join(dir, rgPlanCacheDir, packFactsFile)))
	s = b4OpenMaint(t, dir)
	if rep := df155Pass(t, s); rep.RawProbeBytes == 0 || rep.PacksWritten != 0 {
		t.Fatalf("without the ledger: %+v", rep)
	}
	if n := df190Settle(t, s, move); n != 0 {
		t.Fatalf("without the ledger: wrote %d", n)
	}
	mustOK(t, s.Close())
	b4Verify(t, dir, want)
}

// TestDF190ReadsKeep: records that requests fetch many times a day stay as they came, since the reference costs every read more; when the reads end the pack is due.
func TestDF190ReadsKeep(t *testing.T) {
	useProductionLayout(t)
	move := df155Clock(t)
	_, s, want := df155Store(t)
	defer s.Close()
	df190Arrive(t, s, want, df137Schemas(193, 80), df190All)
	for range 8 {
		for range 20 {
			s.purgeReadCaches()
			b4Check(t, s, want)
		}
		move(24 * time.Hour)
		if df155Pass(t, s); df190Packs(t, s) != 1 {
			t.Fatal("rewritten while it is read")
		}
	}
	if df190Settle(t, s, move); df190Packs(t, s) != 0 {
		t.Fatal("never rewritten")
	}
}

// TestDF190Offline: `repack` codes such packs by its fixed bar, with and without -recompress, once; a dry run only says so.
func TestDF190Offline(t *testing.T) {
	useProductionLayout(t)
	for _, recompress := range []bool{false, true} {
		dir, s, want := df155Store(t)
		df190Arrive(t, s, want, df137Schemas(194, 80), df190All)
		size := df155Size(s)
		mustOK(t, s.Close())
		opt := repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 50, Compress: true, RawMinBenefit: archiveMinBenefit, Recompress: recompress, DryRun: true}
		res, err := repackStore(dir, opt)
		mustOK(t, err)
		if res.RawSelected == 0 || df155Size(s) != size {
			t.Fatalf("dry run: selected %d", res.RawSelected)
		}
		opt.DryRun = false
		res, err = repackStore(dir, opt)
		mustOK(t, err)
		if res.PacksWritten == 0 || res.BytesWritten > size*3/4 {
			t.Fatalf("recompress %v: %d bytes, wrote %d", recompress, size, res.BytesWritten)
		}
		if res, err = repackStore(dir, opt); err != nil || !recompress && res.PacksWritten != 0 || res.RawSelected != 0 {
			t.Fatalf("again: %v %+v", err, res)
		}
		b4Verify(t, dir, want)
	}
}

// TestDF190Carry: a rewrite that builds no reference codes the raw and the long DEFLATE records of a pack as they arrived, and copies those of a pack a
// writer of this store coded.
func TestDF190Carry(t *testing.T) {
	useProductionLayout(t)
	old := packRefOn
	packRefOn = false
	t.Cleanup(func() { packRefOn = old })
	_, s, want := df155Store(t)
	defer s.Close()
	objs := map[string][]byte{}
	for i := range 40 {
		objs[fmt.Sprintf("o%02d", i)] = df72Text(1900+i, 40<<10)
	}
	for i := range 40 {
		objs[fmt.Sprintf("s%02d", i)] = df72Text(1950+i, 3000) // too few for a context
	}
	df190Arrive(t, s, want, objs, func(i int) bool { return i%2 == 0 })
	for i, k := range df132Keys(want) {
		if i%4 > 1 {
			mustOK(t, s.DeleteObject("b", k))
			delete(want, k)
		}
	}
	b4Prune(t, s)
	opt := df155Opts()
	opt.MaxLivePercent = 90
	rep, err := s.maintainOnline(context.Background(), opt)
	mustOK(t, err)
	if rep.PacksWritten == 0 {
		t.Fatalf("not rewritten: %+v", rep)
	}
	static := 0
	st := s.packSnap()
	for i, p := range st.packs {
		if p.open || st.isGone(uint32(i)) {
			continue
		}
		_, es, err := loadPackFile(p.path)
		mustOK(t, err)
		for _, e := range es {
			if e.logical == 3000 && e.codec == packCodecRaw || e.logical > packPresetMaxRecord && (e.codec == packCodecRaw || e.codec == packCodecDeflate) {
				t.Fatalf("a record of %d bytes was carried with codec %d", e.logical, e.codec)
			}
			static += b2i(e.codec == packCodecStatic)
		}
	}
	if static == 0 {
		t.Fatal("no record was coded")
	}
	b4Check(t, s, want)
}

// TestDF190Repeated counts what records repeat of one another, and in coded ones not what a record repeats of itself.
func TestDF190Repeated(t *testing.T) {
	segs := []sketchSeg{{1, 0, 8}, {1, 0, 8}, {2, 0, 8}, {1, 1, 8}, {2, 2, 8}, {3, 2, 8}, {3, 2, 8}, {1, 3, 8}, {2, 3, 8}}
	if got, want := repeated(segs, false), sampled(4*8, 4); math.Abs(got-want) > 1e-9 {
		t.Errorf("coded: %v, want %v", got, want)
	}
	if got, want := repeated(segs, true), sampled(6*8, 6); math.Abs(got-want) > 1e-9 {
		t.Errorf("raw: %v, want %v", got, want)
	}
	if got := repeated(segs[:1], true); got != 0 {
		t.Errorf("one window: %v", got)
	}
	d, r, x := packEntry{codec: packCodecDeflate}, packEntry{codec: packCodecRaw}, packEntry{codec: packCodecStatic}
	for i, c := range []struct {
		es   []packEntry
		want bool
	}{{nil, false}, {[]packEntry{r, r}, false}, {[]packEntry{r, d}, true}, {[]packEntry{d}, true}, {[]packEntry{d, x}, false}, {[]packEntry{{codec: packCodecRefPage2}, d}, false}} {
		if arrivedCoded(c.es) != c.want {
			t.Errorf("case %d", i)
		}
	}
}
