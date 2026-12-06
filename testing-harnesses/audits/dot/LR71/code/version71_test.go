package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestLR71LabMagicBoundary(t *testing.T) {
	n := 0
	for _, x := range assets116(t) {
		var parts [][]byte
		r, e := repCLEncodeAt(x.f, bytes.NewReader(x.buf), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(p []byte) error { parts = append(parts, bytes.Clone(p)); return nil }})
		if e != nil || !bytes.HasPrefix(r.Meta, []byte(repCLrepMagic)) {
			t.Fatal(x.name, e)
		}
		q, e := repCLDecode(r.Meta, parts)
		if e != nil || !bytes.Equal(q, x.buf) {
			t.Fatal(x.name, e)
		}
		wrong := "CL71"
		if repCLrepMagic == "CL71" {
			wrong = "CLR1"
		}
		bad := bytes.Clone(r.Meta)
		copy(bad[:4], wrong)
		if _, e := repCLDecode(bad, parts); e == nil || !strings.Contains(e.Error(), "representation header") {
			t.Fatal(x.name, "tag boundary", e)
		}
		fmt.Printf("BOUNDARY71\t%s\t%04x\t%08x\t%s\t%s\t%v\n", x.name, x.f.Machine, x.f.CLI.ManagedNativeRVA, repCLrepMagic, wrong, r.Stats.RVA)
		n++
	}
	if n == 0 {
		t.Fatal("no tag fixtures")
	}
}
