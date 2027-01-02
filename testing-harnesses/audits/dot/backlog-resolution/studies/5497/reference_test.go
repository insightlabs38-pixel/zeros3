package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type ends5489 struct{ A, B uint64 }
type window5489 struct {
	Quarter   string
	Snapshots []struct{ Name, SHA256 string }
}

func read5489(t *testing.T, p string) map[ends5489]string {
	t.Helper()
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	m := map[ends5489]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		a := strings.Fields(sc.Text())
		if len(a) == 0 || strings.HasPrefix(a[0], "#") {
			continue
		}
		if len(a) != 3 {
			t.Fatal(a)
		}
		v, e := strconv.ParseUint(a[0], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		w, e := strconv.ParseUint(a[1], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		k := ends5489{v, w}
		if _, ok := m[k]; ok {
			t.Fatal("duplicate ends")
		}
		m[k] = a[2]
	}
	if e := sc.Err(); e != nil {
		t.Fatal(e)
	}
	return m
}

type edge5489 struct {
	A, B uint64
	L    string
}
type span5489 struct{ Lo, Hi int }
type lifetime5489 struct {
	Edge  edge5489
	Spans []span5489
}
type receipt5489 struct {
	ID                 string
	Gen                uint64
	Commitment, Schema string
	Ordinal            int
}
type catalogue5489 struct {
	Receipts  []receipt5489
	Lifetimes []lifetime5489
}

func fromRow5489(r *TypedRow) (edge5489, error) {
	if r == nil || len(r.Values) != 3 {
		return edge5489{}, fmt.Errorf("row shape")
	}
	v := r.Values
	for _, x := range v {
		if x.State != TypedPresent {
			return edge5489{}, fmt.Errorf("nonpresent graph edge")
		}
	}
	return edge5489{uint64(v[0].Int()), uint64(v[1].Int()), string(v[2].B)}, nil
}
func rootReceipt5489(r *RecordsRoot, i int) receipt5489 {
	return receipt5489{r.ID, r.Gen, fmt.Sprintf("%x", r.Commitment()), fmt.Sprintf("%x", r.SchemaHash), i}
}
func nativeEdges5489(s *Store, p receipt5489) (map[edge5489]bool, error) {
	r, e := s.RecordsRootAt(p.ID, p.Gen)
	if e != nil {
		return nil, e
	}
	if rootReceipt5489(r, p.Ordinal) != p {
		return nil, fmt.Errorf("foreign generation receipt")
	}
	tr, e := s.TypedOpen(p.ID, p.Gen)
	if e != nil {
		return nil, e
	}
	defer tr.Close()
	out := map[edge5489]bool{}
	q := TypedScan{Fields: []string{"from", "to", "label"}, Limit: 4096}
	for {
		st, e := tr.Scan(q, func(r *TypedRow) error {
			x, e := fromRow5489(r)
			if e != nil {
				return e
			}
			if out[x] {
				return fmt.Errorf("duplicate edge")
			}
			out[x] = true
			return nil
		})
		if e != nil {
			return nil, e
		}
		if st.Next == "" {
			break
		}
		if st.Next == q.After {
			return nil, fmt.Errorf("stalled scan")
		}
		q.After = st.Next
	}
	return out, nil
}
func equalEdges5489(a, b map[edge5489]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}
func (c *catalogue5489) at(s *Store, i int, p receipt5489) (map[edge5489]bool, error) {
	if i < 0 || i >= len(c.Receipts) || c.Receipts[i] != p || p.Ordinal != i {
		return nil, fmt.Errorf("invalid historical receipt")
	}
	r, e := s.RecordsRootAt(p.ID, p.Gen)
	if e != nil {
		return nil, e
	}
	if rootReceipt5489(r, i) != p {
		return nil, fmt.Errorf("root commitment changed")
	}
	out := map[edge5489]bool{}
	for _, e := range c.Lifetimes {
		for _, v := range e.Spans {
			if v.Lo <= i && i < v.Hi {
				out[e.Edge] = true
				break
			}
		}
	}
	return out, nil
}
func TestNativeCompactTemporalIntervals5497(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZS_CAIDA_WINDOWS5485"))
	if e != nil {
		t.Fatal(e)
	}
	var windows []window5489
	if e = json.Unmarshal(raw, &windows); e != nil || len(windows) != 2 {
		t.Fatal(e)
	}
	for _, w := range windows {
		db := t.TempDir()
		s, e := OpenStore(db)
		if e != nil {
			t.Fatal(e)
		}
		schema := &TypedSchema{}
		if e = schema.UnmarshalJSON([]byte(`{"fields":[{"id":1,"name":"from","type":"uint64"},{"id":2,"name":"to","type":"uint64"},{"id":4,"name":"label","type":"text"}],"key":["from","to"]}`)); e != nil {
			t.Fatal(e)
		}
		src, e := s.TypedCreate(schema, "history")
		if e != nil {
			t.Fatal(e)
		}
		prev := map[ends5489]string{}
		active := map[edge5489]int{}
		closed := map[edge5489][]span5489{}
		var roots []receipt5489
		var truths []map[edge5489]bool
		var changed, full int
		for i, shot := range w.Snapshots {
			now := read5489(t, filepath.Join(os.Getenv("ZS_CAIDA_DIR5485"), shot.Name))
			truth := map[edge5489]bool{}
			batch := &TypedBatch{}
			var keys []ends5489
			for k, l := range now {
				truth[edge5489{k.A, k.B, l}] = true
				if old, ok := prev[k]; !ok || old != l {
					keys = append(keys, k)
				}
			}
			for k := range prev {
				if _, ok := now[k]; !ok {
					keys = append(keys, k)
				}
			}
			slices.SortFunc(keys, func(a, b ends5489) int {
				if a.A < b.A {
					return -1
				}
				if a.A > b.A {
					return 1
				}
				if a.B < b.B {
					return -1
				}
				if a.B > b.B {
					return 1
				}
				return 0
			})
			for _, k := range keys {
				l, ok := now[k]
				op := TypedOp{Op: "delete", Key: []TypedValue{TypedUint(k.A), TypedUint(k.B)}}
				if ok {
					op.Op = "put"
					op.Set = []TypedCell{{4, TypedBytes(l)}}
				}
				batch.Ops = append(batch.Ops, op)
			}
			res, e := s.TypedCommit(src.ID, batch)
			if e != nil {
				t.Fatal(e)
			}
			p := rootReceipt5489(res.Root, i)
			roots = append(roots, p)
			truths = append(truths, truth)
			full += len(truth)
			if i == 0 {
				all, e := nativeEdges5489(s, p)
				if e != nil || !equalEdges5489(all, truth) {
					t.Fatal("initial", e)
				}
				for k := range all {
					active[k] = 0
				}
			} else {
				n := 0
				a, b, e := s.TypedDiff(src.ID, roots[i-1].Gen, src.ID, p.Gen, []string{"from", "to", "label"}, false, func(ch *TypedRowChange) error {
					n++
					if ch.From != nil {
						v, e := fromRow5489(ch.From)
						if e != nil {
							return e
						}
						start, ok := active[v]
						if !ok {
							return fmt.Errorf("inactive removal")
						}
						closed[v] = append(closed[v], span5489{start, i})
						delete(active, v)
					}
					if ch.To != nil {
						v, e := fromRow5489(ch.To)
						if e != nil {
							return e
						}
						if _, ok := active[v]; ok {
							return fmt.Errorf("duplicate addition")
						}
						active[v] = i
					}
					return nil
				})
				if e != nil || rootReceipt5489(a, i-1) != roots[i-1] || rootReceipt5489(b, i) != p || n != len(batch.Ops) {
					t.Fatal("native diff identity", n, len(batch.Ops), e)
				}
				changed += n
			}
			if len(active) != len(truth) {
				t.Fatal("active cardinality")
			}
			for x := range active {
				if !truth[x] {
					t.Fatal("active source exact")
				}
			}
			prev = now
			t.Logf("window%s epoch%d rows%d diffRows%d gen%d", w.Quarter, i, len(truth), len(batch.Ops), p.Gen)
		}
		for k, v := range active {
			closed[k] = append(closed[k], span5489{v, len(roots)})
		}
		c := catalogue5489{Receipts: roots}
		for k, v := range closed {
			for i, p := range v {
				if p.Lo < 0 || p.Hi > len(roots) || p.Lo >= p.Hi || i > 0 && v[i-1].Hi >= p.Lo {
					t.Fatal("interval")
				}
			}
			c.Lifetimes = append(c.Lifetimes, lifetime5489{k, v})
		}
		slices.SortFunc(c.Lifetimes, func(a, b lifetime5489) int {
			if a.Edge.A < b.Edge.A {
				return -1
			}
			if a.Edge.A > b.Edge.A {
				return 1
			}
			if a.Edge.B < b.Edge.B {
				return -1
			}
			if a.Edge.B > b.Edge.B {
				return 1
			}
			return strings.Compare(a.Edge.L, b.Edge.L)
		})
		encoded, e := json.Marshal(&c)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(encoded)
		var decoded catalogue5489
		if e = json.Unmarshal(encoded, &decoded); e != nil {
			t.Fatal(e)
		}
		round, e := json.Marshal(&decoded)
		if e != nil || !bytes.Equal(round, encoded) {
			t.Fatal("carrier replay", e)
		}
		compact := make([]*temporal5497, 2)
		for dir := range 2 {
			blob, e := encodeTemporal5497(c, dir == 1)
			if e != nil {
				t.Fatal(e)
			}
			arc, e := openTemporal5497(bytes.NewReader(blob), int64(len(blob)), c.Receipts, dir == 1)
			if e != nil {
				t.Fatal(e)
			}
			// Full local authority proof before treating the carrier as an answer.
			actual := map[edge5489][]span5489{}
			for _, r := range arc.blocks {
				m, e := arc.load(r)
				if e != nil {
					t.Fatal(e)
				}
				for k, v := range m {
					if _, ok := actual[k]; ok {
						t.Fatal("duplicate trailing block")
					}
					actual[k] = v
				}
			}
			if len(actual) != len(c.Lifetimes) {
				t.Fatal("carrier coverage", len(actual), len(c.Lifetimes))
			}
			for _, v := range c.Lifetimes {
				if !slices.Equal(actual[v.Edge], v.Spans) {
					t.Fatal("exact interval")
				}
			}
			bad := bytes.Clone(blob)
			bad[48+len(arc.manifest)] ^= 1
			if _, e = openTemporal5497(bytes.NewReader(bad), int64(len(bad)), c.Receipts, dir == 1); e == nil {
				t.Fatal("table digest")
			}
			if _, e = openTemporal5497(bytes.NewReader(blob[:len(blob)-1]), int64(len(blob)-1), c.Receipts, dir == 1); e == nil {
				t.Fatal("truncation")
			}
			bad = bytes.Clone(blob)
			bad[arc.blocks[0].off] ^= 1
			broken, e := openTemporal5497(bytes.NewReader(bad), int64(len(bad)), c.Receipts, dir == 1)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = broken.load(broken.blocks[0]); e == nil {
				t.Fatal("payload corrupt")
			}
			compact[dir] = arc
			t.Logf("window%s direction%d actualCompactBytes%d blocks%d JSONbytes%d", w.Quarter, dir, len(blob), len(arc.blocks), len(encoded))
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(db)
		if e != nil {
			t.Fatal(e)
		}
		for i, p := range roots {
			actual, e := decoded.at(s, i, p)
			if e != nil {
				t.Fatal(e)
			}
			fullNative, e := nativeEdges5489(s, p)
			if e != nil || !equalEdges5489(actual, fullNative) || !equalEdges5489(actual, truths[i]) {
				t.Fatal("historical exact root", i, e)
			}
			for dir := range 2 {
				groups := map[uint64]map[edge5489]bool{}
				for k := range fullNative {
					v := k.A
					if dir == 1 {
						v = k.B
					}
					if groups[v] == nil {
						groups[v] = map[edge5489]bool{}
					}
					groups[v][k] = true
				}
				keys := make([]uint64, 0, len(groups))
				for v := range groups {
					keys = append(keys, v)
				}
				slices.Sort(keys)
				for j := 0; j < len(keys); j += max(1, len(keys)/48) {
					v := keys[j]
					got, e := compact[dir].query(s, i, p, v)
					if e != nil || !equalEdges5489(got, groups[v]) {
						t.Fatal("native compact selected", dir, v, e)
					}
				}
			}

		}
		bad := roots[0]
		bad.Commitment = roots[1].Commitment
		if _, e = decoded.at(s, 0, bad); e == nil {
			t.Fatal("mismatched root")
		}
		bad = roots[0]
		bad.ID = newUUIDv7()
		if _, e = decoded.at(s, 0, bad); e == nil {
			t.Fatal("foreign root")
		}
		if _, e = s.RecordsRetain(src.ID, 1); e != nil {
			t.Fatal(e)
		}
		if _, e = decoded.at(s, 0, roots[0]); e == nil {
			t.Fatal("pruned authority must refuse")
		}
		if _, e = compact[0].query(s, 0, roots[0], 0); e == nil {
			t.Fatal("compact pruned refusal")
		}

		if a, e := decoded.at(s, len(roots)-1, roots[len(roots)-1]); e != nil || !equalEdges5489(a, truths[len(roots)-1]) {
			t.Fatal("retained head", e)
		}
		t.Logf("window%s captures%d uniqueEdges%d changedRows%d fullRows%d receiptCarrierBytes%d digest%x", w.Quarter, len(roots), len(closed), changed, full, len(encoded), h)
		s.Close()
	}
}

type temporalBlock5497 struct {
	first, last      uint64
	off, raw, stored int64
	sum              [32]byte
}
type temporal5497 struct {
	r        io.ReaderAt
	reverse  bool
	manifest []byte
	roots    []receipt5498
	blocks   []temporalBlock5497
}

// Alias makes the native receipt representation explicit.
type receipt5498 = receipt5489

func appendVar5497(b []byte, n uint64) []byte { return binary.AppendUvarint(b, n) }
func encodeTemporal5497(c catalogue5489, reverse bool) ([]byte, error) {
	nodes := map[uint64][]lifetime5489{}
	for _, x := range c.Lifetimes {
		v := x.Edge.A
		if reverse {
			v = x.Edge.B
		}
		nodes[v] = append(nodes[v], x)
	}
	var keys []uint64
	for v := range nodes {
		keys = append(keys, v)
	}
	slices.Sort(keys)
	manifest, e := json.Marshal(c.Receipts)
	if e != nil {
		return nil, e
	}
	var blocks []temporalBlock5497
	var payload bytes.Buffer
	for start := 0; start < len(keys); start += 128 {
		vs := keys[start:min(start+128, len(keys))]
		raw := appendVar5497(nil, uint64(len(vs)))
		var prev uint64
		for _, v := range vs {
			raw = appendVar5497(raw, v-prev)
			prev = v
			ls := nodes[v]
			near := func(x lifetime5489) uint64 {
				if reverse {
					return x.Edge.A
				}
				return x.Edge.B
			}
			slices.SortFunc(ls, func(a, b lifetime5489) int {
				if near(a) < near(b) {
					return -1
				}
				if near(a) > near(b) {
					return 1
				}
				return strings.Compare(a.Edge.L, b.Edge.L)
			})
			raw = appendVar5497(raw, uint64(len(ls)))
			var last uint64
			for _, x := range ls {
				n := near(x)
				raw = appendVar5497(raw, n-last)
				last = n
				raw = appendVar5497(raw, uint64(len(x.Edge.L)))
				raw = append(raw, x.Edge.L...)
				raw = appendVar5497(raw, uint64(len(x.Spans)))
				end := 0
				for _, p := range x.Spans {
					raw = appendVar5497(raw, uint64(p.Lo-end))
					raw = appendVar5497(raw, uint64(p.Hi-p.Lo))
					end = p.Hi
				}
			}
		}
		var z bytes.Buffer
		w := gzip.NewWriter(&z)
		if _, e = w.Write(raw); e != nil {
			return nil, e
		}
		if e = w.Close(); e != nil {
			return nil, e
		}
		b := z.Bytes()
		blocks = append(blocks, temporalBlock5497{vs[0], vs[len(vs)-1], int64(payload.Len()), int64(len(raw)), int64(len(b)), sha256.Sum256(b)})
		payload.Write(b)
	}
	// 4 magic, u32 reverse, u32 manifest length, u32 block count, SHA256 manifest.
	header := append([]byte("ZNT1"), make([]byte, 12)...)
	binary.LittleEndian.PutUint32(header[4:], uint32(b2i(reverse)))
	binary.LittleEndian.PutUint32(header[8:], uint32(len(manifest)))
	binary.LittleEndian.PutUint32(header[12:], uint32(len(blocks)))
	h := sha256.Sum256(manifest)
	header = append(header, h[:]...)
	header = append(header, manifest...)
	var table []byte
	off := int64(len(header) + len(blocks)*72 + 32)
	for _, b := range blocks {
		table = binary.LittleEndian.AppendUint64(table, b.first)
		table = binary.LittleEndian.AppendUint64(table, b.last)
		table = binary.LittleEndian.AppendUint64(table, uint64(off+b.off))
		table = binary.LittleEndian.AppendUint64(table, uint64(b.raw))
		table = binary.LittleEndian.AppendUint64(table, uint64(b.stored))
		table = append(table, b.sum[:]...)
	}
	h = sha256.Sum256(table)
	out := append(header, table...)
	out = append(out, h[:]...)
	return append(out, payload.Bytes()...), nil
}
func openTemporal5497(r io.ReaderAt, size int64, roots []receipt5489, reverse bool) (*temporal5497, error) {
	bad := func() (*temporal5497, error) { return nil, fmt.Errorf("temporal catalogue geometry") }
	if size < 80 {
		return bad()
	}
	var h [48]byte
	if _, e := r.ReadAt(h[:], 0); e != nil {
		return nil, e
	}
	if string(h[:4]) != "ZNT1" || binary.LittleEndian.Uint32(h[4:]) != uint32(b2i(reverse)) {
		return bad()
	}
	ml, n := int64(binary.LittleEndian.Uint32(h[8:])), int64(binary.LittleEndian.Uint32(h[12:]))
	if ml > 16<<20 || n > 1<<20 || ml+72*n > size-80 {
		return bad()
	}
	b := make([]byte, ml)
	if _, e := r.ReadAt(b, 48); e != nil {
		return nil, e
	}
	if sha256.Sum256(b) != [32]byte(h[16:]) {
		return bad()
	}
	expected, e := json.Marshal(roots)
	if e != nil || !bytes.Equal(b, expected) {
		return bad()
	}
	table := make([]byte, 72*n+32)
	if _, e = r.ReadAt(table, 48+ml); e != nil {
		return nil, e
	}
	if sha256.Sum256(table[:len(table)-32]) != [32]byte(table[len(table)-32:]) {
		return bad()
	}
	a := &temporal5497{r: r, reverse: reverse, manifest: b, roots: slices.Clone(roots)}
	off := 48 + ml + 72*n + 32
	for i := int64(0); i < n; i++ {
		t := table[i*72:]
		z := temporalBlock5497{binary.LittleEndian.Uint64(t), binary.LittleEndian.Uint64(t[8:]), int64(binary.LittleEndian.Uint64(t[16:])), int64(binary.LittleEndian.Uint64(t[24:])), int64(binary.LittleEndian.Uint64(t[32:])), [32]byte(t[40:72])}
		if z.first > z.last || z.off != off || z.raw < 1 || z.raw > 16<<20 || z.stored < 1 || z.stored > size-off || i > 0 && z.first <= a.blocks[len(a.blocks)-1].last {
			return bad()
		}
		off += z.stored
		a.blocks = append(a.blocks, z)
	}
	if off != size {
		return bad()
	}
	return a, nil
}
func (a *temporal5497) load(b temporalBlock5497) (map[edge5489][]span5498, error) {
	bad := func() (map[edge5489][]span5498, error) { return nil, fmt.Errorf("temporal payload") }
	stored := make([]byte, b.stored)
	if _, e := a.r.ReadAt(stored, b.off); e != nil {
		return nil, e
	}
	if sha256.Sum256(stored) != b.sum {
		return bad()
	}
	rd, e := gzip.NewReader(bytes.NewReader(stored))
	if e != nil {
		return nil, e
	}
	raw, e := io.ReadAll(io.LimitReader(rd, b.raw+1))
	closeErr := rd.Close()
	if e != nil || closeErr != nil || int64(len(raw)) != b.raw {
		return bad()
	}
	get := func() (uint64, bool) {
		n, k := binary.Uvarint(raw)
		if k <= 0 {
			return 0, false
		}
		raw = raw[k:]
		return n, true
	}
	n, ok := get()
	if !ok || n == 0 || n > 128 {
		return bad()
	}
	out := map[edge5489][]span5498{}
	var v uint64
	for i := uint64(0); i < n; i++ {
		x, ok := get()
		if !ok || x > math.MaxUint64-v || i > 0 && x == 0 {
			return bad()
		}
		v += x
		if v < b.first || v > b.last || i == 0 && v != b.first || i == n-1 && v != b.last {
			return bad()
		}
		k, ok := get()
		if !ok || k == 0 || k > uint64(len(raw))/3 {
			return bad()
		}
		var near uint64
		var label string
		for j := uint64(0); j < k; j++ {
			x, ok := get()
			if !ok || x > math.MaxUint64-near {
				return bad()
			}
			near += x
			n, ok := get()
			if !ok || n > uint64(len(raw)) {
				return bad()
			}
			l := string(raw[:n])
			raw = raw[n:]
			if j > 0 && x == 0 && l <= label {
				return bad()
			}
			label = l
			c, ok := get()
			if !ok || c == 0 || c > uint64(len(a.roots)) {
				return bad()
			}
			var spans []span5498
			end := uint64(0)
			for z := uint64(0); z < c; z++ {
				gap, ok := get()
				if !ok || gap > uint64(len(a.roots))-end || z > 0 && gap == 0 {
					return bad()
				}
				start := end + gap
				length, ok := get()
				if !ok || length == 0 || length > uint64(len(a.roots))-start {
					return bad()
				}
				end = start + length
				spans = append(spans, span5498{int(start), int(end)})
			}
			key := edge5489{v, near, l}
			if a.reverse {
				key.A, key.B = key.B, key.A
			}
			if _, ok := out[key]; ok {
				return bad()
			}
			out[key] = spans
		}
	}
	if len(raw) != 0 {
		return bad()
	}
	return out, nil
}

type span5498 = span5489

func (a *temporal5497) query(s *Store, i int, p receipt5489, v uint64) (map[edge5489]bool, error) {
	if i < 0 || i >= len(a.roots) || a.roots[i] != p || p.Ordinal != i {
		return nil, fmt.Errorf("wrong temporal receipt")
	}
	r, e := s.RecordsRootAt(p.ID, p.Gen)
	if e != nil {
		return nil, e
	}
	if rootReceipt5489(r, i) != p {
		return nil, fmt.Errorf("native root mismatch")
	}
	out := map[edge5489]bool{}
	j, _ := slices.BinarySearchFunc(a.blocks, v, func(b temporalBlock5497, v uint64) int {
		if b.last < v {
			return -1
		}
		if b.first > v {
			return 1
		}
		return 0
	})
	if j >= len(a.blocks) || a.blocks[j].first > v {
		return out, nil
	}
	m, e := a.load(a.blocks[j])
	if e != nil {
		return nil, e
	}
	for k, sp := range m {
		edge := k.A
		if a.reverse {
			edge = k.B
		}
		if edge == v {
			for _, p := range sp {
				if p.Lo <= i && i < p.Hi {
					out[k] = true
					break
				}
			}
		}
	}
	return out, nil
}
