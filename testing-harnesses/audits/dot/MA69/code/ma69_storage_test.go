package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestMA69DeltaEconomics(t *testing.T) {
	dir, fs := ma69Fixtures(t)
	byName := map[string]ma69Fixture{}
	for _, f := range fs {
		byName[f.Name] = f
	}
	for _, f := range fs {
		if !f.Supported || !strings.Contains(f.Name, "-v1-") {
			continue
		}
		next, ok := byName[strings.Replace(f.Name, "-v1-", "-v2-", 1)]
		if !ok {
			continue
		}
		t.Run(f.Name, func(t *testing.T) {
			raw := [][]byte{ma69Bytes(t, dir, f), ma69Bytes(t, dir, next)}
			var canon [2][]byte
			for i, data := range raw {
				im, e := exeParse(data)
				if e != nil {
					t.Fatal(e)
				}
				r := bytes.Clone(data)
				tab, e := exeNormalize(r, im)
				if e != nil {
					t.Fatal(e)
				}
				ut := exeUnitTable(im.units)
				canon[i] = append(r, ut...)
				t.Logf("version=%d image_B=%d unit_table_B=%d skeleton_B=%d canonical=%x", i+1, len(data), len(ut), len(tab.marshal()), sha256.Sum256(canon[i]))
			}
			b1, bb1, e := xdEncode([]xdSrc{{data: raw[0]}}, raw[1], 1<<20)
			if e != nil {
				t.Fatal(e)
			}
			b2, bb2, e := xdEncode([]xdSrc{{data: canon[0]}}, canon[1], 1<<20)
			if e != nil {
				t.Fatal(e)
			}
			if len(bb1) == 0 || len(bb2) == 0 {
				t.Fatalf("%s: did not exercise a candidate base", f.Name)
			}
			t.Log(fmt.Sprintf("delta_envelope raw=%d canonical=%d raw_digest=%x canonical_digest=%x", len(b1), len(b2), sha256.Sum256(b1), sha256.Sum256(b2)))
		})
	}
}
