package main

import (
	"bytes"
	"context"
	"testing"
)

func capOfWriter5421(m *bagMem) int { return cap(m.scopedSortWriter) }
func TestScopedSpillOtherWriter5421(t *testing.T) {
	m, e := bagMemory(context.Background(), 2<<20, t.TempDir(), 1<<30)
	if e != nil {
		t.Fatal(e)
	}
	size := m.size
	if !enableScoped5421(m) || m.size != size || capOfWriter5421(m) <= size {
		t.Fatal("scope geometry", size, capOfWriter5421(m))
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
