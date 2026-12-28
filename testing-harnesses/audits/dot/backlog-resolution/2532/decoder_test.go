package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestActualProducer2532(t *testing.T) {
	var f struct {
		SHA  string
		Rows []struct {
			Family, SHA                            string
			Off, Size, Want, TS, Level, BS, Marker int
		}
	}
	b, e := os.ReadFile("fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &f); e != nil {
		t.Fatal(e)
	}
	p, e := os.ReadFile("payload.bin")
	if e != nil {
		t.Fatal(e)
	}
	if fmt.Sprintf("%x", sha256.Sum256(p)) != f.SHA {
		t.Fatal("packet identity")
	}
	counts := map[string]int{}
	compressed, plain := 0, 0
	for _, r := range f.Rows {
		q := p[r.Off : r.Off+r.Size]
		d := make([]byte, r.Want)
		if e := decodeBloscLZ2532(d, q); e != nil {
			t.Fatalf("%+v: %v", r, e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(d)) != r.SHA {
			t.Fatalf("decoded mismatch %+v", r)
		}
		counts[r.Family]++
		compressed += r.Size
		plain += r.Want
	}
	t.Logf("actual external streams=%d compressed=%d plain=%d families=%v", len(f.Rows), compressed, plain, counts)
}
