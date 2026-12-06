package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"testing"
	"time"
)

type scan70 struct {
	Name      string
	Raw       []byte
	Put, Get  []uint32
	SourceSHA [32]byte
}
type block70 struct{ end, ce int }
type archive70 struct {
	wire    []byte
	entries []block70
	start   int
	tag     byte
	dict    []byte
}

const (
	raw70 byte = iota
	zip70
	front70
	rear70
	onfront70
	onrear70
	anchor70
	tokens70
	dp70
	zipdict70
)

type plan70 struct {
	name  string
	tag   byte
	n     int
	fixed bool
}

func corpus70(t testing.TB) []scan70 {
	t.Helper()
	var all []scan70
	for _, g := range filepath.SplitList(os.Getenv("LR70_HEAPS")) {
		fs, err := filepath.Glob(g)
		if err != nil || len(fs) == 0 {
			t.Fatal(g, err)
		}
		for _, p := range fs {
			b, err := os.Open(p)
			if err != nil {
				t.Fatal(err)
			}
			var x scan70
			err = gob.NewDecoder(b).Decode(&x)
			b.Close()
			if err != nil {
				t.Fatal(p, err)
			}
			if len(x.Raw) == 0 || len(x.Get) == 0 {
				t.Fatal(p, "not an observed nonempty heap")
			}
			all = append(all, x)
		}
	}
	if len(all) == 0 {
		t.Fatal("set LR70_HEAPS to glob(s) of MA118 Gobs")
	}
	return all
}
func defs70() []plan70 {
	all := []plan70{{"raw", raw70, 0, false}, {"whole-zlib", zip70, 0, false}, {"whole-front", front70, 0, false}, {"whole-rear", rear70, 0, false}, {"whole-onfront", onfront70, 0, false}, {"whole-onrear", onrear70, 0, false}, {"whole-anchor", anchor70, 0, false}}
	for _, n := range []int{1024, 4096, 16384, 65536} {
		all = append(all, plan70{fmt.Sprintf("fixed-%d", n), zip70, n, true})
		for _, a := range []struct {
			k string
			t byte
		}{{"aligned", zip70}, {"front", front70}, {"rear", rear70}, {"onfront", onfront70}, {"onrear", onrear70}, {"anchor", anchor70}, {"symbols", tokens70}, {"symbolsDP", dp70}, {"releaseDict", zipdict70}} {
			all = append(all, plan70{fmt.Sprintf("%s-%d", a.k, n), a.t, n, false})
		}
	}
	return all
}
func cuts70(raw []byte, p plan70) []int {
	if p.n <= 0 {
		return []int{len(raw)}
	}
	var cuts []int
	for start := 0; start < len(raw); {
		end := min(start+p.n, len(raw))
		if end < len(raw) && !p.fixed {
			prev := bytes.LastIndexByte(raw[start:end], 0)
			if prev >= 0 {
				end = start + prev + 1
			} else if after := bytes.IndexByte(raw[end:], 0); after >= 0 {
				end += after + 1
			} else {
				end = len(raw)
			}
		}
		cuts = append(cuts, end)
		start = end
	}
	return cuts
}
func pref70(a, b []byte) int {
	i := 0
	for ; i < min(len(a), len(b)) && a[i] == b[i]; i++ {
	}
	return i
}
func rev70(a []byte) []byte {
	b := make([]byte, len(a))
	for i, c := range a {
		b[len(a)-i-1] = c
	}
	return b
}
func put70(a []byte, k int) []byte { return binary.AppendUvarint(a, uint64(k)) }
func read70(a *[]byte, cap int) (int, error) {
	x, n := binary.Uvarint(*a)
	if n <= 0 || x > uint64(cap) {
		return 0, fmt.Errorf("invalid varint")
	}
	*a = (*a)[n:]
	return int(x), nil
}

func ferr70(why string) error { return fmt.Errorf("LR70: %s", why) }
func fenc70(s []byte, tag byte) []byte {
	fields := bytes.Split(s, []byte{0})
	ids := make([]int, len(fields))
	for i := range fields {
		ids[i] = i
		if tag == rear70 || tag == onrear70 {
			fields[i] = rev70(fields[i])
		}
	}
	sorted := tag == front70 || tag == rear70
	if sorted {
		sort.Slice(ids, func(i, j int) bool {
			c := bytes.Compare(fields[ids[i]], fields[ids[j]])
			return c < 0 || c == 0 && ids[i] < ids[j]
		})
	}
	dst := put70(nil, len(ids))
	var prev []byte
	if sorted {
		for _, i := range ids {
			dst = put70(dst, i)
		}
	}
	for _, i := range ids {
		cur := fields[i]
		p := pref70(prev, cur)
		dst = put70(dst, p)
		dst = put70(dst, len(cur)-p)
		dst = append(dst, cur[p:]...)
		prev = cur
	}
	return dst
}
func fdec70(s []byte, tag byte, want int) ([]byte, error) {
	n, e := read70(&s, want+1)
	if e != nil || n < 1 {
		return nil, ferr70("field count")
	}
	fields := make([][]byte, n)
	ids := make([]int, n)
	sorted := tag == front70 || tag == rear70
	if sorted {
		seen := make([]bool, n)
		for i := range ids {
			id, e := read70(&s, n-1)
			if e != nil || seen[id] {
				return nil, ferr70("invalid permutation")
			}
			seen[id] = true
			ids[i] = id
		}
	} else {
		for i := range ids {
			ids[i] = i
		}
	}
	var prev []byte
	total := n - 1
	for _, id := range ids {
		p, e := read70(&s, len(prev))
		if e != nil {
			return nil, e
		}
		m, e := read70(&s, len(s))
		if e != nil || m > len(s) || p+m > want-total {
			return nil, ferr70("field length")
		}
		cur := append(bytes.Clone(prev[:p]), s[:m]...)
		s = s[m:]
		prev = cur
		if tag == rear70 || tag == onrear70 {
			fields[id] = rev70(cur)
		} else {
			fields[id] = cur
		}
		total += p + m
	}
	if len(s) != 0 || total != want {
		return nil, ferr70("front extent")
	}
	return bytes.Join(fields, []byte{0}), nil
}

// Anchor mode chooses prefix or suffix of the first field in each fixed group;
// all other fields can be reconstructed with one anchor and no chain.
func aenc70(s []byte) []byte {
	fs := bytes.Split(s, []byte{0})
	d := put70(nil, len(fs))
	var base, rb []byte
	for i, q := range fs {
		if i%16 == 0 {
			base = q
			rb = rev70(q)
			d = put70(d, len(q))
			d = append(d, q...)
			continue
		}
		p, r := pref70(q, base), pref70(rev70(q), rb)
		if r > p {
			d = put70(d, r*2+1)
			d = put70(d, len(q)-r)
			d = append(d, q[:len(q)-r]...)
		} else {
			d = put70(d, p*2)
			d = put70(d, len(q)-p)
			d = append(d, q[p:]...)
		}
	}
	return d
}
func adec70(s []byte, want int) ([]byte, error) {
	n, e := read70(&s, want+1)
	if e != nil || n < 1 {
		return nil, ferr70("anchor count")
	}
	out := make([]byte, 0, want)
	var base []byte
	for i := 0; i < n; i++ {
		if i > 0 {
			if len(out) == want {
				return nil, ferr70("anchor extent")
			}
			out = append(out, 0)
		}
		k := 0
		if i%16 != 0 {
			k, e = read70(&s, 2*len(base)+1)
			if e != nil {
				return nil, e
			}
		}
		m, e := read70(&s, len(s))
		if e != nil || m > len(s) || m+k/2 > want-len(out) {
			return nil, ferr70("anchor bounds")
		}
		if i%16 == 0 {
			base = s[:m]
		}
		if k&1 == 0 {
			out = append(out, base[:k/2]...)
			out = append(out, s[:m]...)
		} else {
			out = append(out, s[:m]...)
			out = append(out, base[len(base)-k/2:]...)
		}
		s = s[m:]
	}
	if len(s) != 0 || len(out) != want {
		return nil, ferr70("anchor end")
	}
	return out, nil
}

// Deliberately small symbol-table control, not an implementation of FSST.
// ASCII is always literal, non-ASCII escapes, tokens never cross NUL.
type sym70 struct {
	tok [][]byte
	by  [256][]int
}

func sytrain70(x []byte) []byte {
	counts := make(map[string]int)
	for _, q := range bytes.Split(x, []byte{0}) {
		for i := range q {
			for n := 2; n <= 8 && i+n <= len(q); n++ {
				counts[string(q[i:i+n])]++
			}
		}
	}
	type score struct {
		s string
		n int
	}
	var ks []score
	for k, v := range counts {
		if gain := v*(len(k)-1) - len(k) - 1; gain > 0 {
			ks = append(ks, score{k, gain})
		}
	}
	sort.Slice(ks, func(i, j int) bool {
		if ks[i].n != ks[j].n {
			return ks[i].n > ks[j].n
		}
		if len(ks[i].s) != len(ks[j].s) {
			return len(ks[i].s) > len(ks[j].s)
		}
		return ks[i].s < ks[j].s
	})
	d := []byte{byte(min(len(ks), 127))}
	for i := 0; i < int(d[0]); i++ {
		d = append(d, byte(len(ks[i].s)))
		d = append(d, ks[i].s...)
	}
	return d
}
func syopen70(d []byte) (sym70, error) {
	var x sym70
	if len(d) == 0 || d[0] > 127 {
		return x, ferr70("symbols header")
	}
	n := int(d[0])
	d = d[1:]
	for i := 0; i < n; i++ {
		if len(d) == 0 || d[0] < 2 || d[0] > 8 || int(d[0]) > len(d)-1 {
			return x, ferr70("symbol width")
		}
		k := int(d[0])
		q := d[1 : k+1]
		d = d[k+1:]
		x.tok = append(x.tok, q)
		x.by[q[0]] = append(x.by[q[0]], i)
	}
	if len(d) != 0 {
		return x, ferr70("symbols trailing bytes")
	}
	return x, nil
}
func syenc70(s []byte, x sym70, dp bool) []byte {
	choices := make([]int, len(s))
	if dp {
		// Exact shortest path for this fixed table. Ties prefer a literal.
		cost := make([]int, len(s)+1)
		for i := len(s) - 1; i >= 0; i-- {
			cost[i] = cost[i+1] + 1
			if s[i] >= 128 {
				cost[i]++
			}
			choices[i] = -1
			for _, j := range x.by[s[i]] {
				q := x.tok[j]
				if bytes.HasPrefix(s[i:], q) && cost[i+len(q)]+1 < cost[i] {
					choices[i] = j
					cost[i] = cost[i+len(q)] + 1
				}
			}
		}
	}
	var out []byte
	for i := 0; i < len(s); {
		j := choices[i]
		if !dp {
			j = -1
			for _, k := range x.by[s[i]] {
				if (j < 0 || len(x.tok[k]) > len(x.tok[j])) && bytes.HasPrefix(s[i:], x.tok[k]) {
					j = k
				}
			}
		}
		if j >= 0 {
			out = append(out, byte(128+j))
			i += len(x.tok[j])
			continue
		}
		if s[i] >= 128 {
			out = append(out, 255)
		}
		out = append(out, s[i])
		i++
	}
	return out
}
func sydec70(s []byte, x sym70, want int) ([]byte, error) {
	out := make([]byte, 0, want)
	for len(s) > 0 {
		id := s[0]
		s = s[1:]
		if len(out) == want {
			return nil, ferr70("symbol overshoot")
		}
		if id < 128 {
			out = append(out, id)
			continue
		}
		if id == 255 {
			if len(s) == 0 {
				return nil, ferr70("bad escape")
			}
			out = append(out, s[0])
			s = s[1:]
			continue
		}
		i := int(id) - 128
		if i >= len(x.tok) || len(x.tok[i]) > want-len(out) {
			return nil, ferr70("symbol bounds")
		}
		out = append(out, x.tok[i]...)
	}
	if len(out) != want {
		return nil, ferr70("symbol end")
	}
	return out, nil
}
func comp70(s, dict []byte) ([]byte, error) {
	var b bytes.Buffer
	var w *zlib.Writer
	var err error
	if len(dict) == 0 {
		w, err = zlib.NewWriterLevel(&b, 6)
	} else {
		w, err = zlib.NewWriterLevelDict(&b, 6, dict)
	}
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(s); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
func uncomp70(s, dict []byte, limit int) ([]byte, error) {
	r, e := zlib.NewReaderDict(bytes.NewReader(s), dict)
	if e != nil {
		return nil, e
	}
	b, e := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	ce := r.Close()
	if e != nil {
		return nil, e
	}
	if ce != nil {
		return nil, ce
	}
	if len(b) > limit {
		return nil, ferr70("inflation bounds")
	}
	return b, nil
}
func tagOK70(t byte) bool { return t <= zipdict70 }
func write70(x []byte, p plan70, sy []byte, dict []byte) ([]byte, error) {
	return writeCuts70(x, p, sy, dict, cuts70(x, p))
}

func writeCuts70(x []byte, p plan70, sy, dict []byte, es []int) ([]byte, error) {
	if len(x) == 0 || len(x) > 64<<20 || !tagOK70(p.tag) {
		return nil, ferr70("encoder bounds")
	}
	switch p.tag {
	case tokens70, dp70:
		dict = sy
	case zipdict70:
		if len(dict) > 32768 {
			dict = dict[len(dict)-32768:]
		}
	default:
		dict = nil
	}
	var symbols sym70
	if p.tag == tokens70 || p.tag == dp70 {
		var e error
		symbols, e = syopen70(dict)
		if e != nil {
			return nil, e
		}
	}
	// 13-byte header; 8-byte monotonic logical/physical ends per frame.
	// The footer is a SHA-256 of the original complete heap; per-frame
	// authentication belongs to the physical pack comparison.
	out := make([]byte, 13+8*len(es))
	copy(out, "LR70")
	out[4] = p.tag
	binary.LittleEndian.PutUint32(out[5:], uint32(len(es)))
	binary.LittleEndian.PutUint32(out[9:], uint32(len(dict)))
	out = append(out, dict...)
	start, base := 0, len(out)
	for j, end := range es {
		q := x[start:end]
		var b []byte
		var e error
		switch p.tag {
		case raw70:
			b = q
		case zip70:
			b, e = comp70(q, nil)
		case zipdict70:
			b, e = comp70(q, dict)
		case tokens70, dp70:
			b = syenc70(q, symbols, p.tag == dp70)
		case front70, rear70, onfront70, onrear70:
			b, e = comp70(fenc70(q, p.tag), nil)
		case anchor70:
			b, e = comp70(aenc70(q), nil)
		}
		if e != nil {
			return nil, e
		}
		// Explicit raw escape ensures transformed variants can never lose
		// more than one common mode byte per frame to an unprofitable trial.
		if p.tag != raw70 && len(b) >= len(q) {
			out = append(out, 0)
			out = append(out, q...)
		} else {
			out = append(out, 1)
			out = append(out, b...)
		}
		binary.LittleEndian.PutUint32(out[13+j*8:], uint32(end))
		binary.LittleEndian.PutUint32(out[17+j*8:], uint32(len(out)-base))
		start = end
	}
	return append(out, sha70(x)...), nil
}
func sha70(b []byte) []byte { h := sha256.Sum256(b); return h[:] }
func open70(w []byte) (archive70, error) {
	a := archive70{wire: w}
	if len(w) < 13+8+1+32 || string(w[:4]) != "LR70" || !tagOK70(w[4]) {
		return a, ferr70("archive header")
	}
	a.tag = w[4]
	n := int(binary.LittleEndian.Uint32(w[5:]))
	nd := int(binary.LittleEndian.Uint32(w[9:]))
	if n <= 0 || n > (len(w)-45)/8 || nd > len(w)-45-n*8 || nd > 32768 {
		return a, ferr70("directory bounds")
	}
	a.start = 13 + 8*n + nd
	a.dict = w[13+8*n : a.start]
	if nd != 0 && a.tag != tokens70 && a.tag != dp70 && a.tag != zipdict70 {
		return a, ferr70("unexpected dictionary")
	}
	a.entries = make([]block70, n)
	p := block70{}
	for i := range a.entries {
		q := block70{int(binary.LittleEndian.Uint32(w[13+i*8:])), int(binary.LittleEndian.Uint32(w[17+i*8:]))}
		if q.end <= p.end || q.ce <= p.ce || q.end > 64<<20 || q.ce > len(w)-32-a.start {
			return a, ferr70("directory extent")
		}
		a.entries[i] = q
		p = q
	}
	if p.ce != len(w)-32-a.start {
		return a, ferr70("frame tail")
	}
	return a, nil
}
func (a archive70) frame(i int) (data []byte, rawStart, n int, err error) {
	if i < 0 || i >= len(a.entries) {
		return nil, 0, 0, ferr70("frame index")
	}
	q := a.entries[i]
	p := block70{}
	if i > 0 {
		p = a.entries[i-1]
	}
	b := a.wire[a.start+p.ce : a.start+q.ce]
	n = q.end - p.end
	f := b[0]
	b = b[1:]
	if f == 0 || a.tag == raw70 {
		if f > 1 || len(b) != n {
			return nil, 0, 0, ferr70("stored frame bounds")
		}
		return b, p.end, n, nil
	}
	if f != 1 {
		return nil, 0, 0, ferr70("frame mode")
	}
	switch a.tag {
	case zip70, zipdict70:
		data, err = uncomp70(b, a.dict, n)
	case tokens70, dp70:
		var x sym70
		x, err = syopen70(a.dict)
		if err == nil {
			data, err = sydec70(b, x, n)
		}
	case front70, rear70, onfront70, onrear70:
		var s []byte
		s, err = uncomp70(b, nil, 8*n+64)
		if err == nil {
			data, err = fdec70(s, a.tag, n)
		}
	case anchor70:
		var s []byte
		s, err = uncomp70(b, nil, 8*n+64)
		if err == nil {
			data, err = adec70(s, n)
		}
	}
	if err != nil {
		return nil, 0, 0, err
	}
	if len(data) != n {
		return nil, 0, 0, ferr70("frame logical length")
	}
	return data, p.end, n, nil
}
func (a archive70) restore() ([]byte, error) {
	var out []byte
	for i := range a.entries {
		b, _, _, e := a.frame(i)
		if e != nil {
			return nil, e
		}
		out = append(out, b...)
	}
	if !bytes.Equal(sha70(out), a.wire[len(a.wire)-32:]) {
		return nil, ferr70("heap identity")
	}
	return out, nil
}

var rx70 = regexp.MustCompile(`^(.*)-(\d+)\.(\d+)\.(\d+)\.dll$`)

func family70(name string) string {
	m := rx70.FindStringSubmatch(name)
	if m == nil {
		return name
	}
	return m[1]
}
func order70(x, y scan70) bool {
	a, b := rx70.FindStringSubmatch(x.Name), rx70.FindStringSubmatch(y.Name)
	fa, fb := family70(x.Name), family70(y.Name)
	if fa != fb {
		return fa < fb
	}
	if a == nil || b == nil {
		return x.Name < y.Name
	}
	for i := 2; i < 5; i++ {
		u, _ := strconv.Atoi(a[i])
		v, _ := strconv.Atoi(b[i])
		if u != v {
			return u < v
		}
	}
	return x.Name < y.Name
}
func (a archive70) rangeFor(off, end int) (int, int) {
	i := sort.Search(len(a.entries), func(b int) bool { return off < a.entries[b].end })
	j := sort.Search(len(a.entries), func(b int) bool { return end < a.entries[b].end })
	return i, j
}
func (a archive70) cold(off int) (data []byte, nRead, nWire, nRaw int, err error) {
	i, j := a.rangeFor(off, off)
	if i == len(a.entries) || off < 0 || i != j {
		return nil, 0, 0, 0, ferr70("point offset")
	}
	for ; i < len(a.entries); i++ {
		q, s, n, e := a.frame(i)
		if e != nil {
			return nil, 0, 0, 0, e
		}
		f := 0
		if i > 0 {
			f = a.entries[i-1].ce
		}
		nRead++
		nWire += a.entries[i].ce - f
		nRaw += n
		q = q[max(off-s, 0):]
		k := bytes.IndexByte(q, 0)
		if k >= 0 {
			return append(data, q[:k]...), nRead, nWire, nRaw, nil
		}
		data = append(data, q...)
	}
	return nil, nRead, nWire, nRaw, ferr70("point terminator")
}

type point70 struct {
	o, last int
	alias   bool
}

func points70(t *testing.T, raw []byte, offs []uint32) []point70 {
	ps := make([]point70, len(offs))
	for i, o := range offs {
		if int(o) >= len(raw) {
			t.Fatal("observed out of range", o)
		}
		end := bytes.IndexByte(raw[o:], 0)
		if end < 0 {
			t.Fatal("observed unterminated", o)
		}
		ps[i] = point70{int(o), int(o) + end, o > 0 && raw[o-1] != 0}
	}
	return ps
}
func percent70(hist map[int]int, n int, q int) int {
	keys := make([]int, 0, len(hist))
	for x := range hist {
		keys = append(keys, x)
	}
	sort.Ints(keys)
	k := (n*q + 99) / 100
	for _, x := range keys {
		k -= hist[x]
		if k <= 0 {
			return x
		}
	}
	return 0
}
func measures70(a archive70, ps []point70) (p50, p95, peak, frame95, decoded95, sumWire, lruReads, lruWire int) {
	h, r, d := map[int]int{}, map[int]int{}, map[int]int{}
	var recent [4]int
	for i := range recent {
		recent[i] = -1
	}
	for _, q := range ps {
		i, j := a.rangeFor(q.o, q.last)
		if i == len(a.entries) || j == len(a.entries) {
			panic("bad expected point")
		}
		p := block70{}
		if i > 0 {
			p = a.entries[i-1]
		}
		e := a.entries[j]
		x := e.ce - p.ce
		h[x]++
		r[j-i+1]++
		d[e.end-p.end]++
		peak = max(peak, x)
		sumWire += x
		for k := i; k <= j; k++ {
			n := 0
			for ; n < len(recent) && recent[n] != k; n++ {
			}
			if n == len(recent) {
				lruReads++
				lruWire += a.entries[k].ce - p.ce
				n--
			}
			copy(recent[1:n+1], recent[:n])
			recent[0] = k
			p = a.entries[k]
		}
	}
	return percent70(h, len(ps), 50), percent70(h, len(ps), 95), peak, percent70(r, len(ps), 95), percent70(d, len(ps), 95), sumWire, lruReads, lruWire
}
func TestLR70Geometry(t *testing.T) {
	xs := corpus70(t)
	sort.Slice(xs, func(i, j int) bool { return order70(xs[i], xs[j]) })
	fmt.Println("HEAP\tfile\tsha\tbytes\tfields\tput\tget\tunique_get\tinterior_calls\tunique_interior\tsuffix_B")
	fmt.Println("MATRIX\tfile\tplan\twire_B\tdirectory_B\tdictionary_B\tframes\tdecoded_max\tencode_us\tdecode_us\tput_p95_B\tget_p50_B\tget_p95_B\tget_max_B\tget_p95_frames\tget_p95_decode_B\tget_total_cold_B\tget_lru4_fetches\tget_lru4_B\traw_escape_blocks\tsha")
	bases := map[string][]byte{}
	for _, x := range xs {
		if len(x.Raw) > 64<<20 {
			t.Fatal("asset cap")
		}
		f := family70(x.Name)
		b, ok := bases[f]
		if !ok {
			b = x.Raw
			bases[f] = b
		}
		enc, get := points70(t, x.Raw, x.Put), points70(t, x.Raw, x.Get)
		var uniq, ui int
		seen := map[int]bool{}
		var interior, suf int
		for _, q := range get {
			if !seen[q.o] {
				seen[q.o] = true
				uniq++
				if q.alias {
					ui++
				}
			}
			if q.alias {
				interior++
				suf += q.last - q.o
			}
		}
		fmt.Printf("HEAP\t%s\t%x\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", x.Name, sha70(x.Raw), len(x.Raw), bytes.Count(x.Raw, []byte{0}), len(enc), len(get), uniq, interior, ui, suf)
		// Fit control symbols to historical training as well as whole-object
		// compression. All modern contenders use the same older release material.
		sy := sytrain70(b)
		for _, p := range defs70() {
			ts := time.Now()
			w, e := write70(x.Raw, p, sy, b)
			en := time.Since(ts).Microseconds()
			if e != nil {
				t.Fatal(x.Name, p.name, e)
			}
			td := time.Now()
			a, e := open70(w)
			if e != nil {
				t.Fatal(x.Name, p.name, e)
			}
			h, e := a.restore()
			de := time.Since(td).Microseconds()
			if e != nil || !bytes.Equal(h, x.Raw) {
				t.Fatal(x.Name, p.name, "not byte exact", e)
			}
			// Full restore proves all contiguous logical bytes. Independently replay
			// 32 real nonzero/mixed cold offsets from the archive itself.
			for i := 0; i < min(32, len(get)); i++ {
				j := i * len(get) / min(32, len(get))
				q := get[j]
				got, _, _, _, e := a.cold(q.o)
				if e != nil || !bytes.Equal(got, x.Raw[q.o:q.last]) {
					t.Fatal(x.Name, p.name, q, e)
				}
			}
			_, ep, _, _, _, _, _, _ := measures70(a, enc)
			gp50, gp, gm, gr, gd, gs, lr, lw := measures70(a, get)
			escape, span := 0, 0
			p0 := block70{}
			for _, z := range a.entries {
				if w[a.start+p0.ce] == 0 {
					escape++
				}
				span = max(span, z.end-p0.end)
				p0 = z
			}
			fmt.Printf("MATRIX\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\n", x.Name, p.name, len(w), a.start-len(a.dict)+32, len(a.dict), len(a.entries), span, en, de, ep, gp50, gp, gm, gr, gd, gs, lr, lw, escape, sha70(w))
		}
	}
}
func TestLR70OddShapes(t *testing.T) {
	cases := [][]byte{{0}, {1}, {0, 0, 0}, {1, 0, 2}, {128, 255, 0, 0, 0, 128, 0}, {120, 128, 0, 117, 128, 0, 118, 128, 0}, append(make([]byte, 2048), 'x', 'y', 'z'), append(bytes.Repeat([]byte{'p'}, 2000), 0)}
	for _, x := range cases {
		for _, p := range defs70() {
			w, e := write70(x, p, sytrain70(x), x)
			if e != nil {
				t.Fatal(p, e)
			}
			a, e := open70(w)
			if e != nil {
				t.Fatal(p, e)
			}
			b, e := a.restore()
			if e != nil || !bytes.Equal(x, b) {
				t.Fatal(p, e)
			}
			for i := range x {
				n := bytes.IndexByte(x[i:], 0)
				got, _, _, _, e := a.cold(i)
				if n < 0 && e == nil || n >= 0 && (e != nil || !bytes.Equal(got, x[i:i+n])) {
					t.Fatal(p, i, n, e)
				}
				if i > 5 && i < len(x)-5 {
					i = len(x) - 5
				}
			}
		}
	}
}
