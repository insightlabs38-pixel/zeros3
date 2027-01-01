type rskTuple [40]byte
type rskCell struct {
	n int64
	x rskTuple
	h uint64
}

func (c rskCell) nonzero() bool { return c.n != 0 || c.x != (rskTuple{}) || c.h != 0 }
func (c *rskCell) add(n int64, x rskTuple, h uint64) {
	c.n += n
	for i := range x {
		c.x[i] ^= x[i]
	}
	c.h ^= h
}
func rskH64(k []byte, tag string, x rskTuple, seq *uint64) uint64 {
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
func rskCheck(k []byte, x rskTuple) uint64 { return rskH64(k, "check\x00", x, nil) }
func rskISqrt(n uint64) uint64 {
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
func rskJump(k []byte, x rskTuple, i, seq, cap uint64) uint64 {
	if cap <= i+1 {
		return cap
	}
	u := rskH64(k, "map\x00", x, &seq) + 1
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
	z := rskISqrt(q)
	if z < i+2 {
		z = i + 2
	}
	if z*(z+1) < q {
		z++
	}
	return min(z-1, cap)
}
func rskMappings(k []byte, x rskTuple, cap uint64, fn func(int)) {
	for i, c := uint64(0), uint64(0); i < cap; c++ {
		fn(int(i))
		i = rskJump(k, x, i, c, cap)
	}
}

type rskItem struct {
	next, seq uint64
	x         rskTuple
	h         uint64
}
type rskItems []rskItem

func (h rskItems) Len() int           { return len(h) }
func (h rskItems) Less(i, j int) bool { return h[i].next < h[j].next }
func (h rskItems) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *rskItems) Push(v any)        { *h = append(*h, v.(rskItem)) }
func (h *rskItems) Pop() any          { x := (*h)[len(*h)-1]; *h = (*h)[:len(*h)-1]; return x }

type rskEncoder struct {
	k      []byte
	h      rskItems
	i, cap uint64
}

func rskNewEncoder(k []byte, a map[rskTuple]bool, cap uint64) *rskEncoder {
	e := &rskEncoder{k: k, cap: cap}
	for x := range a {
		e.h = append(e.h, rskItem{x: x, h: rskCheck(k, x)})
	}
	heap.Init(&e.h)
	return e
}
func (e *rskEncoder) next() (c rskCell) {
	for len(e.h) > 0 && e.h[0].next == e.i {
		x := heap.Pop(&e.h).(rskItem)
		c.add(1, x.x, x.h)
		x.next = rskJump(e.k, x.x, x.next, x.seq, e.cap)
		x.seq++
		if x.next < e.cap {
			heap.Push(&e.h, x)
		}
	}
	e.i++
	return
}
func rskWire(c rskCell, n, i uint64) []byte {
	v := c.n - int64(2*n/(i+2))
	q := uint64(v << 1)
	if v < 0 {
		q = uint64((-v << 1) - 1)
	}
	b := binary.AppendUvarint(nil, q)
	b = append(b, c.x[:]...)
	return binary.BigEndian.AppendUint64(b, c.h)
}
func rskUnwire(b []byte, n, i uint64) (c rskCell, ok bool) {
	q, p := binary.Uvarint(b)
	if p <= 0 || p+48 != len(b) || !bytes.Equal(binary.AppendUvarint(nil, q), b[:p]) {
		return
	}
	v := int64(q >> 1)
	if q&1 != 0 {
		v = -v - 1
	}
	expected:=int64(2*n/(i+2));if v < -expected || v > int64(n)-expected{return rskCell{},false};c.n=expected+v
	if c.n < 0 || uint64(c.n) > n {
		return rskCell{}, false
	}
	copy(c.x[:], b[p:p+40])
	c.h = binary.BigEndian.Uint64(b[p+40:])
	return c, true
}

