package main

import (
	"bytes"
	"container/heap"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"sort"
)

type tuple [40]byte
type cell struct {
	n int64
	x tuple
	h uint64
}

func (c cell) nonzero() bool { return c.n != 0 || c.x != (tuple{}) || c.h != 0 }
func (c *cell) add(n int64, x tuple, h uint64) {
	c.n += n
	for i := range x {
		c.x[i] ^= x[i]
	}
	c.h ^= h
}
func h64(k []byte, tag string, x tuple, seq *uint64) uint64 {
	h := hmac.New(sha256.New, k)
	h.Write([]byte(tag))
	h.Write(x[:])
	if seq != nil {
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], *seq)
		h.Write(b[:])
	}
	return binary.BigEndian.Uint64(h.Sum(nil)[:8])
}
func check(k []byte, x tuple) uint64 { return h64(k, "check\x00", x, nil) }
func isqrt(n uint64) uint64 {
	if n == 0 {
		return 0
	}
	x := uint64(1) << ((bits.Len64(n) + 1) / 2)
	for {
		y := (x + n/x) / 2
		if y >= x {
			return x
		}
		x = y
	}
}
func jump(k []byte, x tuple, i, seq, cap uint64) uint64 {
	if cap <= i+1 {
		return cap
	}
	u := h64(k, "map\x00", x, &seq) + 1
	if u == 0 {
		return i + 1
	}
	t := (i + 1) * (i + 2)
	if t >= u {
		return cap
	}
	q, r := bits.Div64(t, 0, u)
	if r != 0 {
		if q == ^uint64(0) {
			return cap
		}
		q++
	}
	if q > cap*(cap+1) {
		return cap
	}
	// Find least positive z with z(z+1)>=q; z is bounded by cap.
	z := isqrt(q)
	if z < i+2 {
		z = i + 2
	}
	if z*(z+1) < q {
		z++
	}
	return min(z-1, cap)
}
func mappings(k []byte, x tuple, cap uint64, fn func(int)) {
	for i, c := uint64(0), uint64(0); i < cap; c++ {
		fn(int(i))
		i = jump(k, x, i, c, cap)
	}
}

type item struct {
	next, seq uint64
	x         tuple
	h         uint64
}
type items []item

func (h items) Len() int           { return len(h) }
func (h items) Less(i, j int) bool { return h[i].next < h[j].next }
func (h items) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *items) Push(v any)        { *h = append(*h, v.(item)) }
func (h *items) Pop() any          { x := (*h)[len(*h)-1]; *h = (*h)[:len(*h)-1]; return x }

type enc struct {
	k      []byte
	h      items
	i, cap uint64
}

func newEnc(k []byte, a map[tuple]bool, cap uint64) *enc {
	e := &enc{k: k, cap: cap}
	for x := range a {
		e.h = append(e.h, item{x: x, h: check(k, x)})
	}
	heap.Init(&e.h)
	return e
}
func (e *enc) next() (c cell) {
	for len(e.h) > 0 && e.h[0].next == e.i {
		x := heap.Pop(&e.h).(item)
		c.add(1, x.x, x.h)
		x.next = jump(e.k, x.x, x.next, x.seq, e.cap)
		x.seq++
		if x.next < e.cap {
			heap.Push(&e.h, x)
		}
	}
	e.i++
	return
}
func wire(c cell, n, i uint64) []byte {
	v := c.n - int64(2*n/(i+2))
	q := uint64(v << 1)
	if v < 0 {
		q = uint64((-v << 1) - 1)
	}
	b := binary.AppendUvarint(nil, q)
	b = append(b, c.x[:]...)
	return binary.BigEndian.AppendUint64(b, c.h)
}
func unwire(b []byte, n, i uint64) (c cell, ok bool) {
	q, p := binary.Uvarint(b)
	if p <= 0 || p+48 != len(b) || !bytes.Equal(binary.AppendUvarint(nil, q), b[:p]) {
		return
	}
	v := int64(q >> 1)
	if q&1 != 0 {
		v = -v - 1
	}
	c.n = int64(2*n/(i+2)) + v
	if c.n < 0 || uint64(c.n) > n {
		return cell{}, false
	}
	copy(c.x[:], b[p:p+40])
	c.h = binary.BigEndian.Uint64(b[p+40:])
	return c, true
}

type header struct {
	File, SHA256, ID, Commitment string
	Generation                   uint64
	Count                        int
}
type receipt struct {
	head, tail, raw []byte
	set             map[tuple]bool
	h               header
}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func load(dir string, r header) receipt {
	b, e := os.ReadFile(filepath.Join(dir, r.File))
	must(e)
	h := sha256.Sum256(b)
	if hex.EncodeToString(h[:]) != r.SHA256 || len(b) < 40 || string(b[:6]) != "ZRCI1\n" {
		panic("native receipt")
	}
	end := bytes.IndexByte(b[6:], '\n') + 7
	if end < 7 {
		panic("header")
	}
	var p header
	must(json.Unmarshal(b[6:end], &p))
	if p.ID != r.ID || p.Generation != r.Generation || p.Commitment != r.Commitment || p.Count != r.Count || len(b)-end-32 != 40*p.Count {
		panic("native root")
	}
	c := sha256.Sum256(b[:len(b)-32])
	if !bytes.Equal(c[:], b[len(b)-32:]) {
		panic("native digest")
	}
	out := receipt{b[:end], b[len(b)-32:], b, map[tuple]bool{}, r}
	var prev tuple
	for i := 0; i < p.Count; i++ {
		x := tuple(b[end+i*40:])
		if binary.LittleEndian.Uint64(x[32:]) == 0 || i > 0 && bytes.Compare(prev[:32], x[:32]) >= 0 {
			panic("native order")
		}
		out.set[x] = true
		prev = x
	}
	return out
}
func nativeExact(r receipt, m map[tuple]bool) bool {
	if len(m) != r.h.Count {
		return false
	}
	x := make([]tuple, 0, len(m))
	for v := range m {
		x = append(x, v)
	}
	sort.Slice(x, func(i, j int) bool { return bytes.Compare(x[i][:], x[j][:]) < 0 })
	h := sha256.New()
	h.Write(r.head)
	for _, v := range x {
		h.Write(v[:])
	}
	return bytes.Equal(h.Sum(nil), r.tail)
}

type result struct {
	Exact bool `json:"exact"`
	Cells int  `json:"cells"`
	Wire  int  `json:"wire"`
}

func reconcile(a, b receipt, k []byte, flip int) result {
	full := len(b.raw)
	header := len(b.head) + 32
	budget := full / 4
	cap := uint64(budget/49 + 1)
	if cap >= 1<<31 {
		panic("reference cap")
	}
	if nativeExact(b, a.set) {
		return result{true, 0, header}
	}
	A, B := newEnc(k, a.set, cap), newEnc(k, b.set, cap)
	var cells []cell
	future := map[int]cell{}
	plus, minus := map[tuple]bool{}, map[tuple]bool{}
	nz, used := 0, 0
	update := func(i int, n int64, x tuple, h uint64) {
		old := cells[i].nonzero()
		cells[i].add(n, x, h)
		now := cells[i].nonzero()
		if old != now {
			if now {
				nz++
			} else {
				nz--
			}
		}
	}
	pure := func(i int) (c cell, ok bool) {
		c = cells[i]
		if c.n != 1 && c.n != -1 || check(k, c.x) != c.h {
			return c, false
		}
		mappings(k, c.x, uint64(i)+1, func(j int) {
			if j == i {
				ok = true
			}
		})
		return
	}
	for i := uint64(0); i < cap; i++ {
		w := wire(B.next(), uint64(len(b.set)), i)
		if int(i) == flip {
			w[len(w)-1] ^= 1
		}
		if used+len(w) > budget {
			break
		}
		used += len(w)
		c, ok := unwire(w, uint64(len(b.set)), i)
		if !ok {
			break
		}
		p := A.next()
		c.add(-p.n, p.x, p.h)
		if f, ok := future[int(i)]; ok {
			c.add(f.n, f.x, f.h)
			delete(future, int(i))
		}
		cells = append(cells, c)
		if c.nonzero() {
			nz++
		}
		queue := []int{int(i)}
		bad := false
		for j := 0; j < len(queue); j++ {
			p, ok := pure(queue[j])
			if !ok {
				continue
			}
			x := p.x
			if plus[x] || minus[x] {
				bad = true
				break
			}
			if p.n > 0 {
				plus[x] = true
			} else {
				minus[x] = true
			}
			mappings(k, x, cap, func(at int) {
				if at <= int(i) {
					update(at, -p.n, x, p.h)
					queue = append(queue, at)
				} else {
					f := future[at]
					f.add(-p.n, x, p.h)
					future[at] = f
				}
			})
		}
		if bad {
			break
		}
		if nz == 0 {
			m := make(map[tuple]bool, len(a.set))
			valid := true
			for x := range a.set {
				if !minus[x] {
					m[x] = true
				}
			}
			for x := range minus {
				if !a.set[x] {
					valid = false
				}
			}
			for x := range plus {
				if a.set[x] {
					valid = false
				}
				m[x] = true
			}
			if valid && nativeExact(b, m) {
				return result{true, len(cells), header + used}
			}
		}
	}
	return result{false, len(cells), full + header + used}
}
func main() {
	if len(os.Args) != 2 {
		panic("native receipt dir")
	}
	dir := os.Args[1]
	p, e := os.ReadFile(filepath.Join(dir, "receipt.json"))
	must(e)
	var hs []header
	must(json.Unmarshal(p, &hs))
	if len(hs) != 2 {
		panic("receipt list")
	}
	arms := []receipt{load(dir, hs[0]), load(dir, hs[1])}
	for j, b := range arms {
		a := arms[1-j]
		var rr []result
		for i := 0; i < 5; i++ {
			raw := binary.BigEndian.AppendUint32([]byte("ZeroS3 reference session"), uint32(i))
			k := sha256.Sum256(raw)
			v := reconcile(a, b, k[:], -1)
			if !v.Exact {
				panic("actual reconciliation failed")
			}
			rr = append(rr, v)
		}
		v, e := json.Marshal(struct {
			Receiver string   `json:"receiver"`
			Results  []result `json:"results"`
		}{b.h.File, rr})
		must(e)
		fmt.Println(string(v))
		k := []byte("local verification control")
		wrongDigest := b
		wrongDigest.tail = bytes.Clone(b.tail)
		wrongDigest.tail[0] ^= 1
		wrongCount := b
		wrongCount.h.Count++
		if reconcile(a, b, k, 0).Exact || reconcile(a, wrongDigest, k, -1).Exact || reconcile(a, wrongCount, k, -1).Exact {
			panic("invalid proof accepted")
		}
		fmt.Printf("{\"receiver\":%q,\"controls\":\"wrong digest, count and altered symbol refused\"}\n", b.h.File)
	}
}
