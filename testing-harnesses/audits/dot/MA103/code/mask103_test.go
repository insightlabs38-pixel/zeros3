package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func ma103MaskCorpus(t testing.TB, name string) ([]byte, []repIXPatch) {
	t.Helper()
	data, e := os.ReadFile(name)
	if e != nil {
		t.Fatal(e)
	}
	r := bytes.NewReader(data)
	f, e := repDXParse(r, int64(len(data)), repDXLimits{})
	if e != nil {
		t.Fatal(e)
	}
	var out []repIXPatch
	if _, e := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(s repDXSlot) error {
		var a [5]byte
		b := s
		b.Off = 0
		repDXMaskSlot(a[:s.Len], &b)
		out = append(out, repIXPatch{Off: s.Off, Bytes: a, Len: s.Len})
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return data, out
}
func TestMA103MaskOrdering(t *testing.T) {
	for _, p := range ma100Files(t) {
		if !strings.HasSuffix(p, ".dex") {
			continue
		}
		data, patch := ma103MaskCorpus(t, p)
		want := bytes.Clone(data)
		for _, v := range patch {
			copy(want[v.Off:v.Off+int64(v.Len)], v.Bytes[:v.Len])
		}
		for _, reverse := range []bool{false, true} {
			c := slices.Clone(patch)
			if reverse {
				slices.Reverse(c)
			}
			view, e := repIXNewWindowView(bytes.NewReader(data), int64(len(data)), nil, c)
			if e != nil {
				t.Fatal(e)
			}
			raw, e := io.ReadAll(io.NewSectionReader(view, 0, view.Size()))
			if e != nil || !bytes.Equal(raw, want) {
				t.Fatal("wrong native mask image", p, reverse, e)
			}
			t.Logf("mask\t%s\t%t\t%d\t%x", filepath.Base(p), reverse, len(c), sha256.Sum256(raw))
		}
	}
}

var ma103View *repIXWindowView

func BenchmarkMA103WindowSetup(b *testing.B) {
	for _, p := range ma100Files(b) {
		name := filepath.Base(p)
		if !strings.Contains(name, "loop") && !strings.Contains(name, "calendar") && !strings.Contains(name, "kiss229-classes.dex") {
			continue
		}
		data, patch := ma103MaskCorpus(b, p)
		r := bytes.NewReader(data)
		n := int64(len(data))
		for _, reverse := range []bool{false, true} {
			if reverse {
				slices.Reverse(patch)
			}
			dst := make([]repIXPatch, len(patch))
			b.Run(fmt.Sprintf("%s/reversed=%v", name, reverse), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					copy(dst, patch)
					q, e := repIXNewWindowView(r, n, nil, dst)
					if e != nil {
						b.Fatal(e)
					}
					ma103View = q
				}
			})
		}
	}
}
