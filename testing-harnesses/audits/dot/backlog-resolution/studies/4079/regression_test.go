package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeORCIntegerCodec4079(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/4079/out/witness.json")
	if e != nil {
		t.Fatal(e)
	}
	var cases []struct {
		Kind, Wire, SHA string
		Version         uint64
		Count           int
	}
	if e = json.Unmarshal(b, &cases); e != nil {
		t.Fatal(e)
	}
	if len(cases) < 200 {
		t.Fatal("fixture coverage")
	}
	kinds := map[string]int{}
	for i, c := range cases {
		b, e := hex.DecodeString(c.Wire)
		if e != nil {
			t.Fatal(e)
		}
		r := orcIntCursor{b: b}
		var out [512]int64
		n, e := r.run(c.Version, &out)
		if e != nil || r.p != len(b) || n != c.Count {
			t.Fatalf("case=%d %s n=%d offset=%d: %v", i, c.Kind, n, r.p, e)
		}
		v := make([]byte, 0, n*8)
		for _, q := range out[:n] {
			v = binary.LittleEndian.AppendUint64(v, uint64(q))
		}
		if fmt.Sprintf("%x", sha256.Sum256(v)) != c.SHA {
			t.Fatalf("case %d kind %s", i, c.Kind)
		}
		kinds[c.Kind]++
	}
	t.Logf("independent legal integer run cases %d families=%v", len(cases), kinds)
}
