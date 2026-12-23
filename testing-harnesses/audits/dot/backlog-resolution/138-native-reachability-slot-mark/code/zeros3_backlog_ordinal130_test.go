package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math/bits"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"
	"testing"
	"time"
)

// Exact succinct monotone offset index. Full SHA identity still comes from
// native immutable locator; the offset index only finds its bit ordinal.
type ord130EF struct {
	n           int
	l           uint
	maxHi       uint32
	lows, highs []uint64
	checkpoints []uint32 // every 64th zero in unary high parts
}

func ord130EFNew(a []uint32) *ord130EF {
	e := &ord130EF{n: len(a)}
	if len(a) == 0 {
		return e
	}
	universe := uint64(a[len(a)-1]) + 1
	e.l = uint(bits.Len64(universe/uint64(len(a))) - 1)
	e.maxHi = a[len(a)-1] >> e.l
	nbits := uint64(len(a)) * uint64(e.l)
	e.lows = make([]uint64, (nbits+63)/64+1)
	e.highs = make([]uint64, (uint64(len(a))+uint64(e.maxHi)+2+63)/64)
	mask := uint64(1)<<e.l - 1
	for i, v := range a {
		at := uint64(i) * uint64(e.l)
		lo := uint64(v) & mask
		e.lows[at/64] |= lo << uint(at%64)
		if at%64+uint64(e.l) > 64 {
			e.lows[at/64+1] |= lo >> uint(64-at%64)
		}
		h := uint64(v>>e.l) + uint64(i)
		e.highs[h/64] |= 1 << uint(h%64)
	}
	var z uint32
	for i, w := range e.highs {
		x := ^w
		for x != 0 {
			at := uint32(i*64 + bits.TrailingZeros64(x))
			if z%64 == 0 {
				e.checkpoints = append(e.checkpoints, at)
			}
			if z == e.maxHi {
				return e
			}
			z++
			x &= x - 1
		}
	}
	panic("missing unary delimiter")
}
func (e *ord130EF) zero(z uint32) uint32 {
	at := e.checkpoints[z/64]
	k := int(z % 64)
	if k == 0 {
		return at
	}
	at++
	for {
		word := at / 64
		v := ^e.highs[word] & (^uint64(0) << uint(at%64))
		n := bits.OnesCount64(v)
		if k > n {
			k -= n
			at = (word + 1) * 64
			continue
		}
		for ; k > 1; k-- {
			v &= v - 1
		}
		return word*64 + uint32(bits.TrailingZeros64(v))
	}
}
func (e *ord130EF) low(i int) uint32 {
	at := uint64(i) * uint64(e.l)
	v := e.lows[at/64] >> uint(at%64)
	if at%64+uint64(e.l) > 64 {
		v |= e.lows[at/64+1] << uint(64-at%64)
	}
	return uint32(v & (uint64(1)<<e.l - 1))
}
func (e *ord130EF) find(x uint32) int {
	if e.n == 0 {
		return -1
	}
	h := x >> e.l
	if h > e.maxHi {
		return -1
	}
	end := int(e.zero(h) - h)
	start := 0
	if h > 0 {
		start = int(e.zero(h-1) - (h - 1))
	}
	low := x & uint32(uint64(1)<<e.l-1)
	i := start + sort.Search(end-start, func(i int) bool { return e.low(start+i) >= low })
	if i >= end || e.low(i) != low {
		return -1
	}
	return i
}

type ord130Pack struct {
	offs []uint32
	bits []uint64
	ef   *ord130EF
}
type ord130Mark struct {
	st       *packState
	packs    []ord130Pack
	fallback *digestTable
}

func ord130New(t *testing.T, st *packState, compact bool) *ord130Mark {
	t.Helper()
	m := &ord130Mark{st: st, packs: make([]ord130Pack, len(st.packs)), fallback: newDigestTable(0)}
	for i, p := range st.packs {
		if p.open {
			t.Fatal("requires sealed immutable snapshot")
		}
		_, es, e := loadPackFile(p.path)
		if e != nil {
			t.Fatal(e)
		}
		v := &m.packs[i]
		for _, x := range es {
			if isPackDict(x.codec) {
				continue
			}
			if x.off > uint64(^uint32(0)) {
				t.Fatal("prototype requires 32-bit pack offsets")
			}
			v.offs = append(v.offs, uint32(x.off))
		}
		sort.Slice(v.offs, func(i, j int) bool { return v.offs[i] < v.offs[j] })
		v.bits = make([]uint64, (len(v.offs)+63)/64)
		if compact {
			v.ef = ord130EFNew(v.offs)
			for i, o := range v.offs {
				if v.ef.find(o) != i {
					t.Fatal("EF offset mismatch")
				}
			}
			v.offs = nil
		}
	}
	return m
}
func (m *ord130Mark) loc(id [32]byte) (*ord130Pack, int) {
	l, ok := m.st.lookup(id)
	if !ok || l.pack < 0 || int(l.pack) >= len(m.packs) || l.off > uint64(^uint32(0)) {
		return nil, 0
	}
	p := &m.packs[l.pack]
	o := uint32(l.off)
	if p.ef != nil {
		if i := p.ef.find(o); i >= 0 {
			return p, i
		}
		return nil, 0
	}
	i := sort.Search(len(p.offs), func(i int) bool { return p.offs[i] >= o })
	if i == len(p.offs) || p.offs[i] != o {
		return nil, 0
	}
	return p, i
}
func (m *ord130Mark) put(id [32]byte, n int64) {
	p, i := m.loc(id)
	if p == nil {
		m.fallback.put(id, n)
		return
	}
	p.bits[i/64] |= 1 << uint(i%64)
}
func (m *ord130Mark) has(id [32]byte) bool {
	p, i := m.loc(id)
	if p == nil {
		return m.fallback.has(id)
	}
	return p.bits[i/64]&(1<<uint(i%64)) != 0
}
func ord130DigestBytes(t *digestTable) int64 {
	return 32*int64(cap(t.keys)) + 8*int64(cap(t.lens)) + 4*int64(cap(t.slots))
}
func (m *ord130Mark) bytes() int64 {
	n := ord130DigestBytes(m.fallback) + 56*int64(cap(m.packs))
	for _, p := range m.packs {
		n += 4*int64(cap(p.offs)) + 8*int64(cap(p.bits))
		if e := p.ef; e != nil {
			n += 96 + 8*int64(cap(e.lows)+cap(e.highs)) + 4*int64(cap(e.checkpoints))
		}
	}
	return n
}

// A direct primary ordinal is even smaller: the exact immutable in-memory
// locator already stores every full digest. Disk/run levels are not assumed
// to expose stable ordinals; their genuinely unlocated keys use exact fallback.
type ord130Level struct {
	ix   *locIndex
	bits []uint64
}
type ord130SlotMark struct {
	levels   []ord130Level
	fallback *digestTable
}

func ord130SlotNew(st *packState) *ord130SlotMark {
	m := &ord130SlotMark{fallback: newDigestTable(0)}
	for _, ix := range st.levels {
		if ix.run == nil && ix.disk == nil && len(ix.recs) > 0 {
			m.levels = append(m.levels, ord130Level{ix, make([]uint64, (len(ix.recs)+63)/64)})
		}
	}
	return m
}
func (m *ord130SlotMark) find(id [32]byte) (*ord130Level, int) {
	for j := range m.levels {
		level := &m.levels[j]
		ix := level.ix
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
				return level, int(i)
			}
		}
	}
	return nil, 0
}
func (m *ord130SlotMark) put(id [32]byte, n int64) {
	level, i := m.find(id)
	if level == nil {
		m.fallback.put(id, n)
		return
	}
	level.bits[i/64] |= 1 << uint(i%64)
}
func (m *ord130SlotMark) has(id [32]byte) bool {
	level, i := m.find(id)
	if level == nil {
		return m.fallback.has(id)
	}
	return level.bits[i/64]&(1<<uint(i%64)) != 0
}
func (m *ord130SlotMark) bytes() int64 {
	n := ord130DigestBytes(m.fallback) + 32*int64(cap(m.levels))
	for _, v := range m.levels {
		n += 8 * int64(cap(v.bits))
	}
	return n
}
func TestBacklogOrdinal130(t *testing.T) {
	b, e := os.ReadFile(os.Getenv("ZEROS3_HISTORY125_BASE"))
	if e != nil {
		t.Fatal(e)
	}
	donor, e := os.ReadFile(os.Getenv("ZEROS3_HISTORY125_EDITS"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var ids [][32]byte
	var lens []int
	seen := map[[32]byte]bool{}
	// Actual distinct variable-length records cut from authentic structured text.
	// Not normal CDC or full namespace workload; isolates sealed locator mark.
	var builder *packBuilder
	flush := func() {
		if builder == nil {
			return
		}
		p, es, e := builder.Finish()
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.publishPack(tierHot, p, es); e != nil {
			t.Fatal(e)
		}
		builder = nil
	}
	for off := 0; off < len(b); {
		n := min(128+int(b[off]), len(b)-off)
		q := b[off : off+n]
		off += n
		id := sha256.Sum256(q)
		if seen[id] {
			continue
		}
		seen[id] = true
		if builder == nil {
			builder, e = s.newPackBuilder(tierHot, nil, 8192)
			if e != nil {
				t.Fatal(e)
			}
		}
		builder.Add(id, q)
		ids = append(ids, id)
		lens = append(lens, n)
		if builder.Records() >= 8192 {
			flush()
		}
		if len(ids) >= 150000 {
			break
		}
	}
	flush()
	if len(ids) < 50000 {
		t.Fatalf("insufficient unique actual records %d", len(ids))
	}
	// Add a real sealed redundant pack of 128 existing records to ensure
	// lookups choose an exact canonical locator and states remain digest-based.
	st0 := s.packSnap()
	duplicate, e := s.newPackBuilder(tierHot, nil, 128)
	if e != nil {
		t.Fatal(e)
	}
	for i := 127; i >= 0; i-- {
		id := ids[i]
		l, ok := st0.lookup(id)
		if !ok {
			t.Fatal("missing duplicate source")
		}
		z, e := st0.readPacked(id, l)
		if e != nil {
			t.Fatal(e)
		}
		duplicate.Add(id, z)
	}
	path, es, e := duplicate.Finish()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.publishPack(tierHot, path, es); e != nil {
		t.Fatal(e)
	}
	st := s.packSnap()
	// Unlocated but semantically live fallback keys and known negatives.
	var fallback, missing [][32]byte
	for i := 0; i+256 <= len(donor) && len(fallback) < 1024; i += 256 {
		id := sha256.Sum256(donor[i : i+256])
		if !seen[id] {
			fallback = append(fallback, id)
		}
	}
	for i := 0; i < 4096; i++ {
		id := sha256.Sum256(binary.LittleEndian.AppendUint64([]byte("independent missing control"), uint64(i)))
		if _, ok := st.lookup(id); ok {
			t.Fatal("unexpected missing control")
		}
		missing = append(missing, id)
	}
	t.Logf("published packs=%d distinct actual records=%d fallback=%d negative=%d", len(st.packs), len(ids), len(fallback), len(missing))
	for _, density := range []int{5, 25, 75, 100} {
		t.Run(strconv.Itoa(density), func(t *testing.T) {
			rng := rand.New(rand.NewPCG(130, uint64(density)))
			live := make([]bool, len(ids))
			count := 0
			for i := range live {
				live[i] = rng.IntN(100) < density
				if live[i] {
					count++
				}
			}
			at, cpu := time.Now(), heat93CPU()
			base := newDigestTable(count + len(fallback))
			for i, id := range ids {
				if live[i] {
					base.put(id, int64(lens[i]))
				}
			}
			for _, id := range fallback {
				base.put(id, 256)
			}
			stockBuild := heat93CPU() - cpu
			_ = at
			at, cpu = time.Now(), heat93CPU()
			mark := ord130New(t, st, false)
			for i, id := range ids {
				if live[i] {
					mark.put(id, int64(lens[i]))
				}
			}
			for _, id := range fallback {
				mark.put(id, 256)
			}
			altBuild := heat93CPU() - cpu
			for i, id := range ids {
				if mark.has(id) != live[i] || base.has(id) != live[i] {
					t.Fatal("packed live/dead mismatch")
				}
			}
			for _, id := range fallback {
				if !mark.has(id) || !base.has(id) {
					t.Fatal("fallback false negative")
				}
			}
			for _, id := range missing {
				if mark.has(id) || base.has(id) {
					t.Fatal("negative false positive")
				}
			}
			cpu = heat93CPU()
			ef := ord130New(t, st, true)
			for i, id := range ids {
				if live[i] {
					ef.put(id, int64(lens[i]))
				}
			}
			for _, id := range fallback {
				ef.put(id, 256)
			}
			efBuild := heat93CPU() - cpu
			for i, id := range ids {
				if ef.has(id) != live[i] {
					t.Fatal("EF packed membership")
				}
			}
			for _, id := range fallback {
				if !ef.has(id) {
					t.Fatal("EF fallback missing")
				}
			}
			for _, id := range missing {
				if ef.has(id) {
					t.Fatal("EF negative false positive")
				}
			}
			cpu = heat93CPU()
			slot := ord130SlotNew(st)
			for i, id := range ids {
				if live[i] {
					slot.put(id, int64(lens[i]))
				}
			}
			for _, id := range fallback {
				slot.put(id, 256)
			}
			slotBuild := heat93CPU() - cpu
			for i, id := range ids {
				if slot.has(id) != live[i] {
					t.Fatal("slot packed membership")
				}
			}
			for _, id := range fallback {
				if !slot.has(id) {
					t.Fatal("slot fallback missing")
				}
			}
			for _, id := range missing {
				if slot.has(id) {
					t.Fatal("slot negative false positive")
				}
			}
			query := append(append(append([][32]byte(nil), ids...), fallback...), missing...)
			rng.Shuffle(len(query), func(i, j int) { query[i], query[j] = query[j], query[i] })
			counts := [4]int{}
			var cpuTimes [4]time.Duration
			for arm := 0; arm < 4; arm++ {
				cpu = heat93CPU()
				for round := 0; round < 3; round++ {
					for _, id := range query {
						var ok bool
						if arm == 0 {
							ok = base.has(id)
						} else if arm == 1 {
							ok = mark.has(id)
						} else if arm == 2 {
							ok = ef.has(id)
						} else {
							ok = slot.has(id)
						}
						if ok {
							counts[arm]++
						}
					}
				}
				cpuTimes[arm] = heat93CPU() - cpu
			}
			if counts[0] != counts[1] || counts[0] != counts[2] || counts[0] != counts[3] {
				t.Fatal("query totals")
			}
			t.Logf("density=%d live=%d stock_bytes=%d ordinal_bytes=%d ef_bytes=%d slot_bytes=%d slot_fallback=%d stock_buildCPU=%s ordinal_buildCPU=%s ef_buildCPU=%s slot_buildCPU=%s queries=%d stock_queryCPU=%s ordinal_queryCPU=%s ef_queryCPU=%s slot_queryCPU=%s exact_hits=%d sourceSHA=%x", density, count, ord130DigestBytes(base), mark.bytes(), ef.bytes(), slot.bytes(), slot.fallback.len(), stockBuild, altBuild, efBuild, slotBuild, len(query)*3, cpuTimes[0], cpuTimes[1], cpuTimes[2], cpuTimes[3], counts[0], sha256.Sum256(b))
		})
	}
}
