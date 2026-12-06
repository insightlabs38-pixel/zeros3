package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type ma104Ref struct {
	kind repDXOffKind
	off  int64
}

func ma104Offsets(t testing.TB, f *repDXFile, path string) []ma104Ref {
	d, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var refs []ma104Ref
	_, e = repDXWalkAtVisit(f, bytes.NewReader(d), repDXWalkOpts{Offsets: true, Debug: true}, func(s repDXSlot) error {
		if s.Space == repDXSpOffset {
			refs = append(refs, ma104Ref{s.Kind, int64(s.Val)})
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return refs
}
func TestMA104OffsetLocality(t *testing.T) {
	for _, path := range lr59LocalDex(t) {
		f, w, view, _, _ := lr59Extract(t, path)
		a := ma104Offsets(t, f, path)
		o, e := repDXnewOffCoderAt(f, w, view, 3)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		var prev [repDXnumOffKinds]int64
		var active [repDXnumOffKinds]bool
		var smallLookup, near, plain int
		for _, k := range a {
			if active[k.kind] && prev[k.kind] == k.off {
				near++
			}
			active[k.kind] = true
			prev[k.kind] = k.off
			x := o.kinds[k.kind]
			if len(x.list) < 512 {
				smallLookup++
			}
			if d, ok := slices.BinarySearch(x.list, k.off); ok && o.kinds[k.kind].seen[d/64]&(1<<uint(d%64)) == 0 {
				plain++
			}
			var scratch [48]byte
			s, e := o.put(scratch[:0], k.kind, k.off)
			if e != nil {
				t.Fatal(e)
			}
			h.Write(s)
		}
		t.Logf("locality\t%s\t%d\t%d\t%d\t%d\t%x", filepath.Base(path), len(a), near, smallLookup, plain, h.Sum(nil))
	}
}

var ma104LookupSink int

func BenchmarkMA104EncodeRefs(b *testing.B) {
	for _, path := range lr59LocalDex(b) {
		f, w, view, _, _ := lr59Extract(b, path)
		a := ma104Offsets(b, f, path)
		o, e := repDXnewOffCoderAt(f, w, view, 3)
		if e != nil {
			b.Fatal(e)
		}
		b.Run(fmt.Sprintf("%s", filepath.Base(path)), func(b *testing.B) {
			b.ReportAllocs()
			var scratch [48]byte
			for b.Loop() {
				for _, k := range o.kinds {
					if k != nil {
						clear(k.seen)
						k.prevNew = -1
					}
				}
				n := 0
				for _, r := range a {
					s, e := o.put(scratch[:0], r.kind, r.off)
					if e != nil {
						b.Fatal(e)
					}
					n += len(s)
				}
				ma104LookupSink = n
			}
		})
	}
}
