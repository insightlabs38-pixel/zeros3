package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestMA150HeaderReuse(t *testing.T) {
	pairs := []struct {
		name string
		a, b builder150
	}{
		{"standalone", buildSidecar150base, buildSidecar150reuseOnly},
		{"combined", buildSidecar150noDict, buildSidecar150reuseHeader},
	}
	fixture := func(pk packInfo, shape string) {
		t.Helper()
		data, e := os.ReadFile(pk.path)
		if e != nil {
			t.Fatal(e)
		}
		f := bytes.NewReader(data)
		for _, v := range pairs {
			a, b := &metered150{r: f}, &metered150{r: f}
			want, e := v.a(a, pk.size, pk.id, 14)
			if e != nil {
				t.Fatal(e)
			}
			got, e := v.b(b, pk.size, pk.id, 14)
			if e != nil || !bytes.Equal(want, got) || a.calls != b.calls || a.bytes != b.bytes {
				t.Fatal("reuse changed bytes or reads", shape, v.name, e)
			}
			measure := func(f0 builder150) float64 {
				return testing.AllocsPerRun(8, func() {
					wire, e := f0(f, pk.size, pk.id, 14)
					if e != nil {
						t.Fatal(e)
					}
					wireSink150 = wire
				})
			}
			fmt.Printf("REUSE150\t%s\t%s\t%.0f\t%.0f\t%d\n", shape, v.name, measure(v.a), measure(v.b), a.calls)
		}
	}
	for _, mode := range []string{"short", "raw", "blocked", "mixed", "long"} {
		fixture(make150(t, mode, 64), mode)
	}
	old := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = old }()
	dir := df23Native(t, df23NativeObjs())
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	seen := false
	for _, p := range s.packSnap().packs {
		_, rows, e := loadPackFile(p.path)
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range rows {
			if r.codec == packCodecNativeDict {
				fixture(p, "lzrc-dictionary")
				seen = true
				break
			}
		}
	}
	if !seen {
		t.Fatal("missing LZRC dictionary pack")
	}
}
