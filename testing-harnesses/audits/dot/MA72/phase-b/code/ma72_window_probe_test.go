package main

import (
	"bytes"
	"fmt"
	"io"
	"testing"
)

type m72ProbeSource struct {
	r    *bytes.Reader
	n, c int64
	hard int64
}

func (s *m72ProbeSource) ReadAt(p []byte, off int64) (int, error) {
	s.c++
	if s.hard > 0 && off+int64(len(p)) > s.hard {
		return 0, io.ErrUnexpectedEOF
	}
	n, e := s.r.ReadAt(p, off)
	s.n += int64(n)
	return n, e
}
func TestMA72SlideOnly(t *testing.T) {
	a := int64(112 << 10)
	want := bytes.Repeat([]byte{1, 2, 3, 4, 5, 6, 7}, (256<<10)/7+1)[:256<<10]
	for _, shape := range [][2]int64{{0, 256 << 10}, {144 << 10, 256 << 10}, {0, 144 << 10}} {
		t.Run(fmt.Sprint(shape), func(t *testing.T) {
			r := m72ProbeSource{r: bytes.NewReader(want), hard: shape[0]}
			w := splBodyWindow{src: &r, size: shape[1]}
			p := make([]byte, 32<<10)
			if n, e := w.ReadAt(p[:1], 0); e != nil || n != 1 || p[0] != want[0] {
				t.Fatal("first read")
			}
			if n, e := w.ReadAt(p, a); e != nil || n != len(p) || !bytes.Equal(p, want[a:a+int64(len(p))]) {
				t.Fatal("straddling read")
			}
			t.Logf("read-end %d window-limit %d logical_bytes %d calls %d", shape[0], shape[1], r.n, r.c)
			if n, e := w.ReadAt(p[:19], 3); e != nil || n != 19 || !bytes.Equal(p[:19], want[3:22]) {
				t.Fatal("backward read")
			}
		})
	}
}
