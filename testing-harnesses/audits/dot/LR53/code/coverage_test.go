package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func lr53Distribution(b []byte, n int, h *[33]int) error {
	uv := func() uint64 {
		v, k := binary.Uvarint(b)
		if k <= 0 {
			panic("valid prefix")
		}
		b = b[k:]
		return v
	}
	sv := func() {
		_, k := binary.Varint(b)
		if k <= 0 {
			panic("valid prefix")
		}
		b = b[k:]
	}
	block, m, total := int(uv()), int(uv()), int(uv())
	if total != n || m < 1 || block%m != 0 {
		return fmt.Errorf("geometry")
	}
	if n == 0 {
		return nil
	}
	sv()
	n--
	for n > 0 {
		sv()
		if len(b) < m {
			return fmt.Errorf("widths")
		}
		widths := b[:m]
		b = b[m:]
		for _, w := range widths {
			per := block / m
			l := per * int(w) / 8
			if w > 32 || len(b) < l {
				return fmt.Errorf("payload")
			}
			b = b[l:]
			sim := min(n, per)
			h[w] += sim
			n -= sim
		}
	}
	return nil
}
func TestLR53RealWidths(t *testing.T) {
	for _, f := range lr53Files(t) {
		p, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		var hs [33]int
		for _, a := range lr53Pages(t, p) {
			if e = lr53Distribution(a.raw, a.count, &hs); e != nil {
				t.Fatal(e)
			}
		}
		var labels []string
		var total int
		for w, n := range hs {
			total += n
			if n > 0 {
				labels = append(labels, fmt.Sprintf("%d:%d", w, n))
			}
		}
		t.Logf("distribution %s values=%d bywidth=%v", filepath.Base(f), total, labels)
	}
}
func FuzzLR53Exact(f *testing.F) {
	for _, w := range []int{0, 2, 4, 7, 8, 13, 16, 24, 31, 32} {
		f.Add(lr53Packed(w, 145, 1), uint16(145))
	}
	f.Fuzz(func(t *testing.T, b []byte, n uint16) {
		if len(b) > 32768 || n > 32768 {
			t.Skip()
		}
		ref, a, x := lr53Slow(b, int(n))
		got, z, e := repPQdeltaLengths(b, int(n))
		if a != z || fmt.Sprint(e) != fmt.Sprint(x) || !slices.Equal(lr53ValuesOf(ref), lr53ValuesOf(got)) {
			t.Fatalf("exact delta prefix differs: pos=%d/%d err=%v/%v", a, z, x, e)
		}
	})
}

func TestLR53Legacy(t *testing.T) {
	src, e := os.ReadFile(os.Getenv("LR53_LEGACY"))
	if e != nil {
		t.Fatal(e)
	}
	raw, st, get, _, e := ma88Native(t, src, repPQOptions{Limits: repPQLimits{Hard: true}})
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e = repPQDecode(&out, raw, get, repPQLimits{Hard: true}); e != nil || !bytes.Equal(out.Bytes(), src) {
		t.Fatal("legacy exact output", e)
	}
	t.Logf("legacy source=%x recipe=%x pages=%d logical=%d opaque=%d", sha256.Sum256(src), sha256.Sum256(raw), st.Pages, st.LogicalChunks, st.OpaqueChunks)
}
