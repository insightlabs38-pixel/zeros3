package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"slices"
	"testing"
)

func TestMA104FragmentedNativeTypes(t *testing.T) {
	p := make([]byte, 64)
	for i := range p {
		p[i] = byte(i)
	}
	file := &repDXFile{Size: int64(len(p))}
	w := &repDXWalked{Items: []repDXItem{
		{Type: repDXTypeTypeList, Off: 1, Len: 4},
		{Type: repDXTypeAnnoDir, Off: 5, Len: 4},
		{Type: repDXTypeTypeList, Off: 9, Len: 3},
		{Type: repDXTypeAnnoDir, Off: 12, Len: 7},
		{Type: repDXTypeTypeList, Off: 21, Len: 2},
	}, StrOff: []uint32{40, 47}, StrEnd: []uint32{45, 53}}
	marker := &lr59FaultMeter{inner: bytes.NewReader(p), at: 0}
	oc, e := repDXnewOffCoderAt(file, w, marker, 3)
	if e != nil {
		t.Fatal(e)
	}
	sums := sha256.New()
	for k, v := range oc.kinds {
		if k == 0 || v == nil {
			continue
		}
		tag := repDXOffTarget[k]
		var offs []int64
		var lengths []int64
		for _, z := range w.Items {
			if z.Type == tag {
				offs = append(offs, z.Off)
				lengths = append(lengths, z.Len)
			}
		}
		if tag == repDXTypeStringData {
			for i, z := range w.StrOff {
				offs = append(offs, int64(z))
				lengths = append(lengths, int64(w.StrEnd[i]-z))
			}
		}
		if !slices.Equal(offs, v.list) {
			t.Fatal(k, v.list, offs)
		}
		for i, off := range offs {
			want := sha256.Sum256(append([]byte{'O', byte(tag), byte(tag >> 8)}, p[off:off+lengths[i]]...))
			token, e := v.cls.Put(nil, i)
			if e != nil {
				t.Fatal(e)
			}
			idx, _, e := v.cls.pi.Get(token)
			if e != nil || want != v.cls.pi.ids[idx] {
				t.Fatal(k, i, e)
			}
			sums.Write(want[:])
		}
	}
	t.Logf("fragmented\t%d\t%x\t%x", marker.calls, sha256.Sum256(marker.trace), sums.Sum(nil))
}
func TestMA104InventoryShape(t *testing.T) {
	for _, path := range lr59LocalDex(t) {
		f, w, view, m, ex := lr59Extract(t, path)
		runs := map[uint16]int{}
		counts := map[uint16]int{}
		for i, x := range w.Items {
			counts[x.Type]++
			if i == 0 || w.Items[i-1].Type != x.Type {
				runs[x.Type]++
			}
		}
		fragmented, totalRuns := 0, 0
		for _, n := range runs {
			totalRuns += n
			if n != 1 {
				fragmented++
			}
		}
		alias := map[uint16][]int64{}
		for _, x := range ex {
			alias[x.tag] = append(alias[x.tag], x.off)
		}
		res, e := repDXnewOffCoderAt(f, w, view, 3)
		if e != nil {
			t.Fatal(e)
		}
		for kind, tag := range repDXOffTarget {
			if kind != 0 && !slices.Equal(res.kinds[kind].list, alias[tag]) {
				t.Fatal("native shape", kind, tag)
			}
		}
		t.Logf("inventory\t%s\t%d\t%d\t%d\t%d\t%d\t%d", path, len(w.Items), len(counts), totalRuns, fragmented, m.calls, m.bytes)
	}
}

var ma104Dummy io.ReaderAt
var ma104Inv *repDXstreamOffCoder

func BenchmarkMA104InventoryLookup(b *testing.B) {
	for _, path := range lr59LocalDex(b) {
		f, w, view, _, _ := lr59Extract(b, path)
		b.Run(fmt.Sprintf("%dB", f.Size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				o, e := repDXnewOffCoderAt(f, w, view, 3)
				if e != nil {
					b.Fatal(e)
				}
				ma104Inv = o
			}
		})
	}
}
