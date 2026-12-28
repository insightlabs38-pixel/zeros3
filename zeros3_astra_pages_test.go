package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"sync"
	"testing"
)

func TestAstraSerialPages(t *testing.T) {
	df127Idle(t)
	s := new(Store)
	st := new(packState)
	tr := new(packTrace)
	var sums [][32]byte
	var locs []packLoc
	var want [][]byte
	w := packRunWindow{start: 123, rh: packRecHdr(false)}

	for i := range 4 {
		data := bytes.Repeat([]byte{byte(i), 3, 7, 2}, 40501+i)
		sum := sha256.Sum256(data)
		var b bytes.Buffer
		z, e := flate.NewWriter(&b, 1)
		mustOK(t, e)
		_, e = z.Write(data)
		mustOK(t, e)
		mustOK(t, z.Close())
		l := packLoc{off: uint64(w.start + int64(len(w.buf)) + w.rh), codec: packCodecDeflate, stored: uint32(b.Len()), logical: uint32(len(data))}
		h := make([]byte, w.rh)
		putPackRecordHeader(h, st.locEntry(sum, l))
		w.buf = append(append(w.buf, h...), b.Bytes()...)
		sums, locs, want = append(sums, sum), append(locs, l), append(want, data)

	}
	reader := func() *manifestReader {
		v := w
		v.buf = bytes.Clone(v.buf)
		return &manifestReader{s: s, sums: append([][32]byte{}, sums...), locs: append([]packLoc{}, locs...), window: v, pr: &packRunReader{stream: s, st: st, trace: tr}}
	}
	get := func(m *manifestReader, i int) []byte {
		b, e := m.serialRecord(i, m.sums[i], m.locs[i])
		if e != nil || !bytes.Equal(b, want[i]) {
			t.Error("bad record", i, e)
		}
		return b
	}
	a := reader()
	a.joinSerial()
	if a.group == nil || a.group.plan.Load() != nil {
		t.Fatal("premature plan")
	}
	for _, kind := range []string{"snapshot", "start", "header", "data", "location", "digest"} {
		c := reader()
		switch kind {
		case "snapshot":
			c.pr.st = new(packState)
		case "start":
			c.window.start++
		case "header":
			c.window.rh++
		case "data":
			c.window.buf[0] ^= 1
		case "location":
			c.locs[2].off++
		case "digest":
			c.sums[1][0] ^= 1
		}
		c.joinSerial()
		if c.group != nil {
			t.Fatal(kind)
		}
		c.close()
	}
	get(a, 0)
	b := reader()
	b.joinSerial()
	if b.group != a.group || authLongHeld.Load() != 0 {
		t.Fatal("join")
	}
	g := a.group
	first := get(b, 1)
	second := get(a, 1)
	const page = maxPackedChunkBytes
	if &first[0] != &second[0] || authLongHeld.Load() != int64(page) || tr.SerialShared.Load() != int64(len(first)) || g.plan.Load().records[0].data != nil || g.plan.Load().records[2].data != nil {
		t.Fatal("private duplicate, speculative decode or wrong charge")
	}
	old := a.window.buf
	a.close()
	clear(old)
	clear(a.sums)
	if g.owner != nil || g.slot.current != nil || g.readers != 1 || !bytes.Equal(first, want[1]) {
		t.Fatal("expired lease")
	}
	get(b, 3)
	b.close()
	b.close()
	df127Idle(t)
	authLongHeld.Store(authLongBudget)
	a, b = reader(), reader()
	a.joinSerial()
	b.joinSerial()
	get(a, 0)
	get(b, 0)
	if tr.SerialRefused.Load() != 1 || a.pr.arena == nil || b.pr.arena == nil {
		t.Fatal("pressure")
	}
	a.close()
	b.close()
	if authLongHeld.Swap(0) != authLongBudget {
		t.Fatal("changed other readers' charges")
	}
	a, b = reader(), reader()
	a.window.buf[0] ^= 1
	b.window.buf[0] ^= 1
	a.joinSerial()
	b.joinSerial()
	for _, m := range []*manifestReader{a, b} {
		if _, e := m.serialRecord(0, sums[0], locs[0]); e == nil {
			t.Fatal("accepted bad header")
		}
		get(m, 1)
	}
	b.close()
	a.close()
	df127Idle(t)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for j := range 24 {
				r := reader()
				r.joinSerial()
				for k := 0; k <= ((i + j) % len(want)); k++ {
					get(r, k)
				}
				backing := r.window.buf
				r.close()
				clear(backing)
				clear(r.locs)
			}
		})
	}
	wg.Wait()
	for i := range s.serialRuns {
		if s.serialRuns[i].current != nil {
			t.Fatal("retained group")
		}
	}
	df127Idle(t)
}
