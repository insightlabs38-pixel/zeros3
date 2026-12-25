package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// For a healthy, sealed, read-only fixture only. Exact full digest equality
// in existing immutable in-memory locator rows; no new persistent locator,
// liveness authority, or mutation/deletion. Disk/run levels use exact map.
type slot1008 struct {
	ix   *locIndex
	bits []uint64
}
type mark1008 struct {
	levels   []slot1008
	fallback map[[32]byte]bool
}

func newMark1008(st *packState) *mark1008 {
	m := &mark1008{fallback: map[[32]byte]bool{}}
	for _, ix := range st.levels {
		if ix.run == nil && ix.disk == nil && len(ix.recs) > 0 {
			m.levels = append(m.levels, slot1008{ix, make([]uint64, (len(ix.recs)+63)/64)})
		}
	}
	return m
}
func (m *mark1008) find(id [32]byte) (*slot1008, int) {
	for j := range m.levels {
		l := &m.levels[j]
		ix := l.ix
		if ix.filter != nil && !ix.filter.has(&id) {
			continue
		}
		b := binary.BigEndian.Uint32(id[:4]) >> ix.shift
		lo, hi := ix.tbl[b], ix.tbl[b+1]
		for lo < hi {
			i := (lo + hi) >> 1
			switch c := bytes.Compare(ix.recs[i].sum[:], id[:]); {
			case c < 0:
				lo = i + 1
			case c > 0:
				hi = i
			default:
				return l, int(i)
			}
		}
	}
	return nil, 0
}
func (m *mark1008) put(id [32]byte) {
	l, i := m.find(id)
	if l == nil {
		m.fallback[id] = true
		return
	}
	l.bits[i/64] |= uint64(1) << uint(i%64)
}
func (m *mark1008) has(id [32]byte) bool {
	l, i := m.find(id)
	if l == nil {
		return m.fallback[id]
	}
	return l.bits[i/64]&(uint64(1)<<uint(i%64)) != 0
}
func (m *mark1008) count() int {
	n := len(m.fallback)
	for _, l := range m.levels {
		for _, v := range l.bits {
			n += bits.OnesCount64(v)
		}
	}
	return n
}
func (m *mark1008) bitBytes() int {
	n := 0
	for _, l := range m.levels {
		n += cap(l.bits) * 8
	}
	return n
}

func TestBacklogRawOrdinal1010(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1010_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	mode := os.Getenv("ZEROS3_1010_MODE")
	key := func(i int) string {
		p := "free"
		if i%3 == 0 {
			p = "snap"
		}
		return fmt.Sprintf("%s/%05d", p, i)
	}
	for ep := 0; ep < 2; ep++ {
		for i := 0; i < 4096; i++ {
			if ep == 1 && i%4 != 0 {
				continue
			}
			j := i
			if mode == "shared" {
				j %= 128
			}
			sz := 4096
			off := (j*1237 + ep*7919) % (len(raw) - sz)
			b := raw[off : off+sz]
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(sz), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
		}
		s.sealSegments()
		if ep == 0 {
			entries, e := s.captureSnapshotEntries("b", "snap")
			if e != nil || len(entries) < 1000 {
				t.Fatal("actual snapshot", len(entries), e)
			}
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "snap", Entries: entries}
			if e = s.publishSnapshot(d); e != nil {
				t.Fatal(e)
			}
		}
	}
	for i := 0; i < 4096; i += 9 {
		if e = s.DeleteObject("b", key(i)); e != nil {
			t.Fatal(e)
		}
	}
	zero := 0
	plan, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Prefix: "free/", KeepLast: &zero})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.ApplyHistoryPrune(&plan); e != nil {
		t.Fatal(e)
	}
	s.sealSegments()
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	for phase := 0; phase < 2; phase++ {
		if phase == 1 {
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
		}
		vr, e := s.Verify(true)
		if e != nil || !vr.OK() {
			t.Fatal("deep", e, vr.Issues)
		}
		st := s.packSnap()
		for trial := 0; trial < 3; trial++ {
			runtime.GC()
			var a, b, c, d runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			chunks, mans := newMark1008(st), newMark1008(st)
			refs := 0
			e = rawOrdinalProducer1010(s, st, chunks, mans, &refs)
			if e != nil {
				t.Fatal(e)
			}
			direct := time.Since(at)
			runtime.ReadMemStats(&b)
			runtime.GC()
			runtime.ReadMemStats(&c)
			at = time.Now()
			rr, e := s.reachabilityScanOpts(reachOpts{dependencies: true})
			base := time.Since(at)
			runtime.ReadMemStats(&d)
			if e != nil || !rr.ok() || rr.listNodes != nil && rr.listNodes.len() > 0 || chunks.count() != rr.tbl.len() || mans.count() != rr.manTbl.len() {
				t.Fatal("native geometry", e, chunks.count(), mans.count(), rr.tbl.len(), rr.manTbl.len(), rr.Issues)
			}
			for _, id := range rr.tbl.keys {
				if !chunks.has(id) {
					t.Fatal("missing chunk")
				}
			}
			for _, id := range rr.manTbl.keys {
				if !mans.has(id) {
					t.Fatal("missing manifest")
				}
			}
			for i := 0; i < 4096; i++ {
				id := sha256.Sum256(binary.LittleEndian.AppendUint64([]byte("independent negative"), uint64(i)))
				if chunks.has(id) != rr.tbl.has(id) || mans.has(id) != rr.manTbl.has(id) {
					t.Fatal("negative")
				}
			}
			live := rr.liveSet()
			dead := 0
			phys := 0
			for id, loc := range st.primaries() {
				if st.packs[loc.pack].open || isPackDict(loc.codec) {
					continue
				}
				phys++
				if (chunks.has(*id) || mans.has(*id)) != live.has(*id) || mans.has(*id) != live.hasManifest(*id) {
					t.Fatal("physical primary discrepancy")
				}
				if !live.has(*id) {
					dead++
				}
			}
			if dead == 0 {
				t.Fatal("no real dead primary controls")
			}
			nativeBytes := func(q *digestTable) int { return cap(q.keys)*32 + cap(q.lens)*8 + cap(q.slots)*4 }
			t.Logf("rawordinal1010 mode=%s phase=%d trial=%d refs=%d chunks=%d manifests=%d levels=%d physical=%d dead=%d fallback=%d bit_bytes=%d native_arrays=%d direct_alloc=%d native_alloc=%d direct_ns=%d native_ns=%d", mode, phase, trial, refs, chunks.count(), mans.count(), len(chunks.levels), phys, dead, len(chunks.fallback)+len(mans.fallback), chunks.bitBytes()+mans.bitBytes(), nativeBytes(rr.tbl)+nativeBytes(rr.manTbl), b.TotalAlloc-a.TotalAlloc, d.TotalAlloc-c.TotalAlloc, direct.Nanoseconds(), base.Nanoseconds())
		}
	}
}

// Read-only ordinary fixture producer; full native SHA-256 verification and
// raw decoded chunk rows are retained. Exact locator row checks length in
// the same lookup. Native root enumeration and snapshot verified root-table
// APIs are reused; this is not a maintenance authority.
func rawOrdinalProducer1010(s *Store, st *packState, chunks, mans *mark1008, refs *int) error {
	h := &packHandles{}
	defer h.close()
	seen := map[string][32]byte{}
	emit := func(sum [32]byte, n int64) error {
		*refs++
		l, i := chunks.find(sum)
		if l != nil {
			if !st.recLive(&l.ix.recs[i]) || int64(l.ix.recs[i].logical()) != n {
				return fmt.Errorf("nonmatching live locator row")
			}
			l.bits[i/64] |= uint64(1) << uint(i%64)
		} else {
			if loc, ok := st.lookup(sum); ok && int64(loc.logical) != n {
				return fmt.Errorf("fallback length")
			}
			chunks.fallback[sum] = true
		}
		return nil
	}
	add := func(uuid string, sum [32]byte) error {
		if v, ok := seen[uuid]; ok {
			if v != sum {
				return fmt.Errorf("root identity mismatch")
			}
			return nil
		}
		rows, cs, e := s.readVerifiedManifestRows(uuid, sum, h)
		if e != nil {
			return e
		}
		if rows != nil {
			var e error
			listRowsEach(rows, func(d [32]byte, n int64) bool { e = emit(d, n); return e == nil })
			if e != nil {
				return e
			}
		} else {
			for _, c := range cs {
				d, e := decodeHexSHA256(c.SHA256)
				if e != nil {
					return e
				}
				if e = emit(d, c.Length); e != nil {
					return e
				}
			}
		}
		seen[uuid] = sum
		mans.put(sum)
		return nil
	}
	if e := s.nsEachRoot(nil, func(_ bool, _, id []byte, sha [32]byte) error { return add(string(id), sha) }); e != nil {
		return e
	}
	snaps, issues := s.scanSnapshotRoots()
	if len(issues) != 0 {
		return fmt.Errorf("native snapshot issues: %v", issues)
	}
	for _, sn := range snaps {
		for _, r := range sn.roots {
			if e := add(r.uuid, r.sha); e != nil {
				return e
			}
		}
	}
	return nil
}
