package main

import (
	"bytes"
	"compress/flate"
	"os"
	"path/filepath"
	"testing"
)

// The cached inflater must release its input and reset stream state even
// after an interrupted stream, then decode unrelated ordinary inputs exactly.
func TestBacklogPlan149Reset(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "wholetrace47", "corpus", "f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 16; i++ {
		p := raw[i*1024 : i*1024+32768]
		var z bytes.Buffer
		w, e := flate.NewWriter(&z, flate.BestSpeed)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(p); e != nil {
			t.Fatal(e)
		}
		if e = w.Close(); e != nil {
			t.Fatal(e)
		}
		if _, e = rgPlanInflate(z.Bytes()[:z.Len()/2]); e == nil {
			t.Fatal("ordinary interrupted stream accepted")
		}
		got, e := rgPlanInflate(z.Bytes())
		if e != nil || !bytes.Equal(got, p) {
			t.Fatal("reset changed next entry", e)
		}
	}
}
