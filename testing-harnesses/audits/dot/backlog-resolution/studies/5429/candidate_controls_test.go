package main

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestAutoNativeSpillCodec5425(t *testing.T) {
	ctx := context.Background()
	m, e := bagMemory(ctx, 4<<20, t.TempDir(), 1<<20)
	if e != nil {
		t.Fatal(e)
	}
	if !m.enableSortSpill() {
		t.Fatal("scratch grant")
	}
	raw := bytes.Repeat([]byte("immutable test row"), 900)
	at, sum, stored, e := m.writeSortSpill(raw, true)
	if e != nil || stored >= len(raw) {
		t.Fatal("compression control", stored, e)
	}
	r := &bagRun{m: m, st: &BagStats{}, compress: true, pages: []bagPage{{at: at, n: int32(len(raw)), stored: int32(stored), sum: sum}}}
	out, e := r.read(0, make([]byte, len(raw)))
	if e != nil || !bytes.Equal(out, raw) {
		t.Fatal("exact compressed read", e)
	}
	bad := make([]byte, 1)
	if _, e = m.f.ReadAt(bad, at+int64(stored)-1); e != nil {
		t.Fatal(e)
	}
	bad[0] ^= 1
	if _, e = m.f.WriteAt(bad, at+int64(stored)-1); e != nil {
		t.Fatal(e)
	}
	if _, e = r.read(0, make([]byte, len(raw))); e == nil {
		t.Fatal("compressed checksum refusal")
	}
	m.close()
	if m.used != 0 {
		t.Fatal("cleanup", m.used)
	}
	cx, cancel := context.WithCancel(ctx)
	m, e = bagMemory(cx, 4<<20, t.TempDir(), 1<<20)
	if e != nil {
		t.Fatal(e)
	}
	if !m.enableSortSpill() {
		t.Fatal("scratch grant")
	}
	cancel()
	if _, _, _, e = m.writeSortSpill(raw, true); !errors.Is(e, context.Canceled) || m.f != nil {
		t.Fatal("cancel before write", e)
	}
	m.close()
	if m.used != 0 {
		t.Fatal("cancel cleanup", m.used)
	}
}

func capOfWriter5425(m *bagMem) int { return cap(m.sortSpillWriter) }
func TestAutoNativeRawWriter5425(t *testing.T) {
	m, e := bagMemory(context.Background(), 2<<20, t.TempDir(), 8<<20)
	if e != nil {
		t.Fatal(e)
	}
	size := m.size
	if !m.enableSortSpill() || m.size != size || capOfWriter5425(m) <= size {
		t.Fatal("scope geometry", size, capOfWriter5425(m))
	}
	st := BagStats{}
	r := &bagRun{m: m, st: &st}
	w := bagWriter{r: r}
	var want [][]byte
	for i := 0; i < 256; i++ {
		row := make([]byte, 176+i%7)
		bagPutHead(row, 0, len(row)-bagHead, 0)
		for j := bagHead; j < len(row); j++ {
			row[j] = byte(i + j)
		}
		want = append(want, row)
		b, e := w.room(len(row))
		if e != nil {
			t.Fatal(e)
		}
		copy(b, row)
	}
	if e = w.end(); e != nil {
		t.Fatal(e)
	}
	for _, p := range r.pages {
		if p.stored != p.n || int(p.n) > size {
			t.Fatal("raw path geometry", p.stored, p.n, size)
		}
	}
	rd := bagReader{r: r, eat: true}
	for _, a := range want {
		b, e := rd.next()
		if e != nil || !bytes.Equal(a, b) {
			t.Fatal("raw path", e)
		}
	}
	b, e := rd.next()
	if e != nil || b != nil {
		t.Fatal("raw end", e)
	}
	rd.close()
	r.clear()
	m.close()
	if m.used != 0 {
		t.Fatal("scratch cleanup", m.used)
	}
}

func TestLooseSpillPolicy5429(t *testing.T) {
	for _, cap := range []int64{0, 1 << 30, bagDefaultSpill} {
		m, e := bagMemory(context.Background(), 4<<20, t.TempDir(), cap)
		if e != nil {
			t.Fatal(e)
		}
		before := m.used
		if m.enableSortSpill() || m.used != before || capOfWriter5425(m) != 0 {
			t.Fatal("loose/default/no-spill allocation", cap, m.used, before)
		}
		m.close()
		if m.used != 0 {
			t.Fatal("cleanup")
		}
	}
}
