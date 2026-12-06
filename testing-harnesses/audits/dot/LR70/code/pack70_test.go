package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"sort"
	"syscall"
	"testing"
	"time"
)

type id70 = [32]byte
type bstore70 struct {
	xs   []blob67
	seen map[id70]int
}

func (s *bstore70) put(data []byte, pre bool) id70 {
	h := sha256.Sum256(data)
	if s.seen == nil {
		s.seen = make(map[id70]int)
	}
	if j, ok := s.seen[h]; ok {
		if !bytes.Equal(s.xs[j].data, data) {
			panic("content receipt not exact")
		}
		return h
	}
	s.seen[h] = len(s.xs)
	s.xs = append(s.xs, blob67{key: h, data: bytes.Clone(data), raw: pre})
	return h
}

type part70 struct {
	id  id70
	end int
}
type manifest70 struct {
	n, off, size, before int
	body                 []id70
	frames               []part70
	hash, heap, dict     id70
	tag                  byte
	native               bool
}

const prefix70 = "LR70P1"

func manifestBytes70(m manifest70) []byte {
	b := append([]byte(prefix70), m.hash[:]...)
	b = append(b, m.heap[:]...)
	b = append(b, m.dict[:]...)
	b = append(b, m.tag)
	if m.native {
		b = append(b, 1)
	} else {
		b = append(b, 0)
	}
	for _, n := range []int{m.n, m.off, m.size, m.before, len(m.body), len(m.frames)} {
		b = put70(b, n)
	}
	for _, h := range m.body {
		b = append(b, h[:]...)
	}
	for _, x := range m.frames {
		b = put70(b, x.end)
		b = append(b, x.id[:]...)
	}
	return b
}
func manifestRead70(t testing.TB, b []byte) manifest70 {
	t.Helper()
	var m manifest70
	if len(b) < len(prefix70)+98 || !bytes.HasPrefix(b, []byte(prefix70)) {
		t.Fatal("bad archive manifest")
	}
	b = b[len(prefix70):]
	copy(m.hash[:], b[:32])
	copy(m.heap[:], b[32:64])
	copy(m.dict[:], b[64:96])
	m.tag = b[96]
	m.native = b[97] == 1
	if !tagOK70(m.tag) || b[97] > 1 {
		t.Fatal("manifest tag")
	}
	b = b[98:]
	vals := make([]int, 6)
	for i := range vals {
		v, e := read70(&b, 64<<20)
		if e != nil {
			t.Fatal(e)
		}
		vals[i] = v
	}
	m.n, m.off, m.size, m.before = vals[0], vals[1], vals[2], vals[3]
	if m.off > m.n || m.size > m.n-m.off || m.before > vals[4] || vals[4] > (len(b))/32 || vals[5] > (len(b)-vals[4]*32)/33 {
		t.Fatal("manifest count")
	}
	m.body = make([]id70, vals[4])
	for i := range m.body {
		copy(m.body[i][:], b[:32])
		b = b[32:]
	}
	m.frames = make([]part70, vals[5])
	p := 0
	for i := range m.frames {
		n, e := read70(&b, m.size)
		if e != nil || n <= p || len(b) < 32 {
			t.Fatal("manifest frame", n, p, e)
		}
		x := &m.frames[i]
		x.end = n
		copy(x.id[:], b[:32])
		b = b[32:]
		p = n
	}
	if len(b) != 0 || p != m.size {
		t.Fatal("manifest extent")
	}
	return m
}

type pkPlan70 struct {
	label       string
	p           plan70
	native, cdc bool
	kind        int
}

func plansPack70() []pkPlan70 {
	ps := []pkPlan70{{"native-stock-cdc", plan70{"", zip70, 0, false}, true, false, 3}}
	for _, n := range []int{1024, 4096, 16384, 65536, 196608} {
		ps = append(ps, pkPlan70{fmt.Sprintf("native-aligned-%d", n), plan70{"", zip70, n, false}, true, false, 0})
		if n < 196608 {
			ps = append(ps, pkPlan70{fmt.Sprintf("native-fixed-%d", n), plan70{"", zip70, n, true}, true, false, 0})
			ps = append(ps, pkPlan70{fmt.Sprintf("native-cdc-%d", n), plan70{"", zip70, n, false}, true, true, 0})
			ps = append(ps, pkPlan70{fmt.Sprintf("native-cdcNorm-%d", n), plan70{"", zip70, n, false}, true, true, 1})
			ps = append(ps, pkPlan70{fmt.Sprintf("native-reuse-%d", n), plan70{"", zip70, n, false}, true, false, 2})
			for _, p := range []struct {
				s string
				v byte
			}{{"plain", zip70}, {"onrear", onrear70}, {"releasedict", zipdict70}, {"symbolsDP", dp70}} {
				ps = append(ps, pkPlan70{fmt.Sprintf("%s-%d", p.s, n), plan70{"", p.v, n, false}, false, false, 0})
			}
		}
	}
	if os.Getenv("LR70_DICT_SWEEP") != "" {
		ps = nil
		for _, n := range []int{1024, 4096} {
			ps = append(ps, pkPlan70{fmt.Sprintf("native-aligned-%d", n), plan70{"", zip70, n, false}, true, false, 0})
			for i, sz := range []int{512, 2048, 8192, 32768} {
				ps = append(ps, pkPlan70{fmt.Sprintf("d%d-%d", sz, n), plan70{"", zipdict70, n, false}, false, false, 4 + i})
			}
		}
	}
	return ps
}

// Size-normalized cuts use a stricter trigger before target and an easier
// trigger after the target. Each hash is based on an existing physical
// entry, never on a guessed logical reordering. Min/max still bound outliers.
func cdc70(b []byte, n int, normalized bool) []int {
	var cuts []int
	st := 0
	const prime = uint64(1099511628211)
	h := uint64(14695981039346656037)
	stride := max(2, n/18)
	baseMask := 1
	for baseMask < stride {
		baseMask = baseMask*2 + 1
	}
	for i, c := range b {
		h = (h ^ uint64(c)) * prime
		if c != 0 && i != len(b)-1 {
			continue
		}
		span := i + 1 - st
		z := h
		z ^= z >> 30
		z *= 0xbf58476d1ce4e5b9
		z ^= z >> 27
		z *= 0x94d049bb133111eb
		z ^= z >> 31
		mask := baseMask
		if normalized {
			if span < n {
				mask = mask*2 + 1
			} else {
				mask = mask / 2
			}
		}
		if i == len(b)-1 || span >= 2*n || span >= n/2 && z&uint64(mask) == 0 {
			cuts = append(cuts, i+1)
			st = i + 1
		}
		h = 14695981039346656037
	}
	return cuts
}
func partsPack70(t *testing.T, bs *bstore70, x scan70, a asset116, base, sy []byte, plan pkPlan70, prior []manifest70) (manifest70, id70) {
	t.Helper()
	off := int(a.f.Str.Off)
	if !a.f.HasStr || off < 0 || len(x.Raw) != int(a.f.Str.Size) || off > len(a.buf)-len(x.Raw) || !bytes.Equal(x.Raw, a.buf[off:off+len(x.Raw)]) || sha256.Sum256(a.buf) != x.SourceSHA {
		t.Fatal("native source receipt", x.Name)
	}
	m := manifest70{n: len(a.buf), off: off, size: len(x.Raw), hash: x.SourceSHA, heap: sha256.Sum256(x.Raw), tag: plan.p.tag, native: plan.native}
	split := func(b []byte) {
		for i := 0; i < len(b); i += 32768 {
			m.body = append(m.body, bs.put(b[i:min(i+32768, len(b))], false))
		}
	}
	split(a.buf[:off])
	m.before = len(m.body)
	split(a.buf[off+m.size:])
	es := cuts70(x.Raw, plan.p)
	if plan.cdc {
		es = cdc70(x.Raw, plan.p.n, plan.kind == 1)
	}
	if plan.kind == 2 && len(prior) != 0 {
		es = reuseCuts70(x.Raw, plan.p.n, bs, prior)
	}
	if plan.kind == 3 {
		es = nil
		for at := 0; at < len(x.Raw); {
			end := min(at+cdcMaxChunkSize, len(x.Raw))
			n := findCDCBoundary(x.Raw[at:end], end == len(x.Raw))
			if n <= 0 || n > cdcMaxChunkSize || at+n > len(x.Raw) {
				t.Fatal("stock CDC extent")
			}
			at += n
			es = append(es, at)
		}
	}

	if plan.native {
		st := 0
		for _, end := range es {
			m.frames = append(m.frames, part70{bs.put(x.Raw[st:end], false), end})
			st = end
		}
	} else {
		if plan.kind >= 4 {
			cap := []int{512, 2048, 8192, 32768}[plan.kind-4]
			base = base[max(0, len(base)-cap):]
		}
		w, e := writeCuts70(x.Raw, plan.p, sy, base, es)
		if e != nil {
			t.Fatal(e)
		}
		a, e := open70(w)
		if e != nil {
			t.Fatal(e)
		}
		if len(a.dict) > 0 {
			m.dict = bs.put(a.dict, false)
		}
		at := a.start
		for i, x := range a.entries {
			m.frames = append(m.frames, part70{bs.put(w[at:a.start+x.ce], true), x.end})
			at = a.start + x.ce
			if x.end != es[i] {
				t.Fatal("logical cut drift")
			}
		}
	}
	return m, bs.put(manifestBytes70(m), false)
}
func rawPack70(t testing.TB, r *replay67, p file67, id id70) []byte {
	t.Helper()
	e, ok := p.ix[id]
	if !ok {
		t.Fatal("missing pack record")
	}
	b, err := r.get(at67{sha: id, n: int(e.logical), whole: true})
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func framePack70(t testing.TB, r *replay67, p file67, m manifest70, i int, dict []byte) []byte {
	t.Helper()
	part := m.frames[i]
	q := rawPack70(t, r, p, part.id)
	n := part.end
	if i > 0 {
		n -= m.frames[i-1].end
	}
	if m.native {
		if len(q) != n {
			t.Fatal("native frame extent")
		}
		return q
	}
	if len(q) > 0 && q[0] == 1 && dict == nil && m.dict != (id70{}) {
		dict = rawPack70(t, r, p, m.dict)
	}
	a := archive70{wire: q, entries: []block70{{n, len(q)}}, tag: m.tag, dict: dict}
	b, _, _, e := a.frame(0)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func restored70(t testing.TB, p file67, id id70, source asset116) (int64, int) {
	t.Helper()
	r := replay67{p: p}
	m := manifestRead70(t, rawPack70(t, &r, p, id))
	var out, h []byte
	var dict []byte
	if m.dict != (id70{}) {
		dict = rawPack70(t, &r, p, m.dict)
	}
	for _, id := range m.body[:m.before] {
		out = append(out, rawPack70(t, &r, p, id)...)
	}
	if len(out) != m.off {
		t.Fatal("prefix extent")
	}
	for i := range m.frames {
		h = append(h, framePack70(t, &r, p, m, i, dict)...)
	}
	if len(h) != m.size || sha256.Sum256(h) != m.heap {
		t.Fatal("heap receipt")
	}
	out = append(out, h...)
	for _, id := range m.body[m.before:] {
		out = append(out, rawPack70(t, &r, p, id)...)
	}
	if len(out) != m.n || sha256.Sum256(out) != m.hash || !bytes.Equal(out, source.buf) {
		t.Fatal("DLL receipt", source.name)
	}
	return r.bytes, int(r.reads)
}
func samplePack70(t *testing.T, p file67, id id70, x scan70, warmDict bool) (int, int, int, int, int64) {
	m := manifestRead70(t, rawPack70(t, &replay67{p: p}, p, id))
	var dict []byte
	if warmDict && m.dict != (id70{}) {
		dict = rawPack70(t, &replay67{p: p}, p, m.dict)
	}
	ps := points70(t, x.Raw, x.Get)
	n := min(96, len(ps))
	h, r := map[int]int{}, map[int]int{}
	peak, readsPeak := 0, 0
	ts := time.Now()
	for i := 0; i < n; i++ {
		q := ps[i*len(ps)/n]
		rs := replay67{p: p}
		f := sort.Search(len(m.frames), func(j int) bool { return m.frames[j].end > q.o })
		var out []byte
		end := false
		for j := f; j < len(m.frames); j++ {
			b := framePack70(t, &rs, p, m, j, dict)
			if j == f && j > 0 {
				b = b[q.o-m.frames[j-1].end:]
			} else if j == 0 {
				b = b[q.o:]
			}
			k := bytes.IndexByte(b, 0)
			if k >= 0 {
				out = append(out, b[:k]...)
				end = true
				break
			}
			out = append(out, b...)
		}
		if !end || !bytes.Equal(out, x.Raw[q.o:q.last]) {
			t.Fatal(x.Name, "pack point", q)
		}
		b := int(rs.bytes)
		h[b]++
		r[int(rs.reads)]++
		peak = max(peak, b)
		readsPeak = max(readsPeak, int(rs.reads))
	}
	return percent70(h, n, 95), percent70(r, n, 95), peak, readsPeak, time.Since(ts).Microseconds()
}
func alloc70(f *os.File) int64 {
	st, e := f.Stat()
	if e != nil {
		return -1
	}
	s, ok := st.Sys().(*syscall.Stat_t)
	if !ok {
		return -1
	}
	return s.Blocks * 512
}
func retained70(bs bstore70, m manifest70, id id70) []blob67 {
	keep := map[id70]bool{id: true}
	if m.dict != (id70{}) {
		keep[m.dict] = true
	}
	for _, h := range m.body {
		keep[h] = true
	}
	for _, x := range m.frames {
		keep[x.id] = true
	}
	var out []blob67
	for _, x := range bs.xs {
		if keep[x.key] {
			out = append(out, x)
		}
	}
	return out
}
func TestLR70Pack(t *testing.T) {
	x := corpus70(t)
	inputs := assets116(t)
	src := map[string]asset116{}
	for _, a := range inputs {
		src[a.name] = a
	}
	sort.Slice(x, func(i, j int) bool { return order70(x[i], x[j]) })
	fmt.Println("PACK\tfamily\tplan\tversions\tpack_B\tpack_disk_B\tsurvivor_B\tsurvivor_disk_B\tappend_records\thistory_frames\tunique_latest\tlatest_frames\tlatest_cold95_B\tlatest_cold95_reads\tlatest_max_B\tlatest_max_reads\tlatest_point_us\tfull_restore_B\tfull_restore_reads\tpack_records\tcatalog_B\tsource_sha")
	for i := 0; i < len(x); {
		j := i + 1
		for j < len(x) && family70(x[j].Name) == family70(x[i].Name) {
			j++
		}
		xs := x[i:j]
		i = j
		if len(xs) < 2 {
			continue
		}
		if v := os.Getenv("LR70_PACK_FAMILY"); v != "" && family70(xs[0].Name) != v {
			continue
		}
		base := xs[0].Raw
		sy := sytrain70(base)
		for _, plan := range plansPack70() {
			var bs bstore70
			ms := make([]manifest70, len(xs))
			ids := make([]id70, len(xs))
			before := 0
			frames := 0
			for k, y := range xs {
				before = len(bs.xs)
				a, ok := src[y.Name]
				if !ok {
					t.Fatal("missing DLL", y.Name)
				}
				ms[k], ids[k] = partsPack70(t, &bs, y, a, base, sy, plan, ms[:k])
				frames += len(ms[k].frames)
			}
			p := openPack67(t, bs.xs)
			var nr int
			var nb int64
			for k, y := range xs {
				b, r := restored70(t, p, ids[k], src[y.Name])
				nb += b
				nr += r
			}
			k := len(xs) - 1
			p95, r95, bmax, rmax, usec := samplePack70(t, p, ids[k], xs[k], false)
			if os.Getenv("LR70_DICT_SWEEP") != "" {
				w95, wr95, _, _, wus := samplePack70(t, p, ids[k], xs[k], true)
				liveDict := uint32(0)
				if ms[k].dict != (id70{}) {
					liveDict = p.ix[ms[k].dict].logical
				}
				fmt.Printf("WARM\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\n", family70(xs[0].Name), plan.label, p95, r95, w95, wr95, wus, liveDict)
			}
			kept := retained70(bs, ms[k], ids[k])
			one := openPack67(t, kept)
			restored70(t, one, ids[k], src[xs[k].Name])
			fmt.Printf("PACK\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\n", family70(xs[0].Name), plan.label, len(xs), p.size, alloc70(p.f), one.size, alloc70(one.f), len(bs.xs)-before, frames, len(kept), len(ms[k].frames), p95, r95, bmax, rmax, usec, nb, nr, len(bs.xs), len(manifestBytes70(ms[k])), xs[k].SourceSHA)
			one.close()
			p.close()
		}
	}
}

// Key on the first two physical records of an already materialized independent
// frame. Hits are only hints: the entire prior frame must compare exactly.
// A fixed limit keeps frequent/empty entries from creating exhaustive scans.
func prefixKey70(b []byte) string {
	a := bytes.IndexByte(b, 0)
	if a < 0 {
		return ""
	}
	z := bytes.IndexByte(b[a+1:], 0)
	if z < 0 || a+z+2 > 96 {
		return ""
	}
	return string(b[:a+z+2])
}
func reuseCuts70(b []byte, n int, bs *bstore70, prior []manifest70) []int {
	index := map[string][][]byte{}
	seen := map[id70]bool{}
	for _, m := range prior {
		for _, p := range m.frames {
			if seen[p.id] {
				continue
			}
			seen[p.id] = true
			q := bs.xs[bs.seen[p.id]].data
			if len(q) < n/2 || len(q) > n || q[len(q)-1] != 0 {
				continue
			}
			if h := prefixKey70(q); h != "" && len(index[h]) < 8 {
				index[h] = append(index[h], q)
			}
		}
	}
	var cuts []int
	end := 0
	for end < len(b) {
		mx := min(end+n, len(b))
		first := mx
		if mx < len(b) {
			if prev := bytes.LastIndexByte(b[end:mx], 0); prev >= 0 {
				first = end + prev + 1
			} else if d := bytes.IndexByte(b[mx:], 0); d >= 0 {
				first = mx + d + 1
			} else {
				first = len(b)
			}
		}
		second := 0
		for i := end; i < first; {
			best := 0
			if i == end || i-end >= n/8 {
				if k := prefixKey70(b[i:]); k != "" {
					for _, q := range index[k] {
						if len(q) > best && bytes.HasPrefix(b[i:], q) {
							best = len(q)
						}
					}
				}
			}
			if best != 0 {
				first = i
				second = i + best
				break
			}
			j := bytes.IndexByte(b[i:first], 0)
			if j < 0 {
				break
			}
			i += j + 1
		}
		if first > end {
			cuts = append(cuts, first)
			end = first
		}
		if second > first {
			cuts = append(cuts, second)
			end = second
		}
	}
	return cuts
}
