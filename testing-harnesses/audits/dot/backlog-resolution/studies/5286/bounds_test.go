package main

import (
	"os"
	"testing"
)

func TestActualNativeCDCGeometry5286(t *testing.T) {
	for _, p := range []string{"../../owner247/zeros3.go", "../../owner251/zeros3.go", "/tmp/zs-owner235-5263.go"} {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		count := 0
		for o := 0; o < len(b); {
			n := findCDCBoundary(b[o:])
			a := boundary(b[o:], 64<<10)
			if a != n {
				t.Fatal(p, o, a, n)
			}
			o += n
			count++
		}
		t.Logf("%s %d exact partitions", p, count)
	}
}
