package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
)

type row struct {
	Name     string
	OldFile  string              `json:"old_file"`
	NewFile  string              `json:"new_file"`
	OldParts [][]json.RawMessage `json:"old_parts"`
	NewParts [][]json.RawMessage `json:"new_parts"`
	NewSHA   string              `json:"new_sha"`
}
type seg struct{ off, n int }

func part(r [][]json.RawMessage) []seg {
	var out []seg
	for _, v := range r {
		var x, y int
		if json.Unmarshal(v[0], &x) != nil || json.Unmarshal(v[1], &y) != nil {
			panic("geometry")
		}
		out = append(out, seg{x, y})
	}
	return out
}
func scans(b []byte, parts []seg, cdc bool) []seg {
	var out []seg
	for _, p := range parts {
		for a := p.off; a < p.off+p.n; {
			n := p.off + p.n - a
			if cdc {
				n = findCDCBoundary(b[a : p.off+p.n])
			}
			out = append(out, seg{a, n})
			a += n
		}
	}
	return out
}
func compare(name, arm string, a, b []byte, pa, pb []seg) {
	m := map[[32]byte][]byte{}
	for _, p := range pa {
		v := a[p.off : p.off+p.n]
		m[sha256.Sum256(v)] = v
	}
	miss, known := 0, 0
	var out bytes.Buffer
	for _, p := range pb {
		v := b[p.off : p.off+p.n]
		h := sha256.Sum256(v)
		if w, ok := m[h]; ok {
			if !bytes.Equal(w, v) {
				panic("identity")
			}
			known++
			out.Write(w)
		} else {
			miss += len(v)
			out.Write(v)
		}
	}
	if !bytes.Equal(out.Bytes(), b) {
		panic("reconstruction")
	}
	fmt.Printf("%s %s old=%d new=%d known=%d missing=%d total=%d\n", name, arm, len(pa), len(pb), known, miss, len(b))
}
func main() {
	f, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	var rows []row
	if json.Unmarshal(f, &rows) != nil {
		panic("geometry")
	}
	for _, r := range rows {
		a, e := os.ReadFile(r.OldFile)
		if e != nil {
			panic(e)
		}
		b, e := os.ReadFile(r.NewFile)
		if e != nil {
			panic(e)
		}
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != r.NewSHA {
			panic("sha")
		}
		pa, pb := part(r.OldParts), part(r.NewParts)
		compare(r.Name, "ordinary-CDC", a, b, scans(a, []seg{{0, len(a)}}, true), scans(b, []seg{{0, len(b)}}, true))
		compare(r.Name, "exact-components", a, b, pa, pb)
		compare(r.Name, "component-CDC", a, b, scans(a, pa, true), scans(b, pb, true))
	}
}
