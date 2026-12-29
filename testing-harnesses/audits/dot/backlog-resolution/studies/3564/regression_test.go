package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBacklogNativeNixCAPath3564(t *testing.T) {
	type row struct {
		Path       string `json:"store_path"`
		CA         string
		References []string
		Hash       string `json:"recomputed_hash"`
	}
	var rows []row
	b, e := os.ReadFile("/tmp/zs-resume/studies/3563/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, x := range rows {
		var n NixNarInfo
		n.StorePath = x.Path
		n.References = x.References
		n.CA = x.CA
		for _, k := range []string{"fixed:r", "fixed", "text"} {
			if strings.HasPrefix(x.CA, k+":") {
				n.CAKind = k
				n.CAHash, e = nixNarSHA(strings.TrimPrefix(x.CA, k+":"))
				if e != nil {
					t.Fatal(e)
				}
				break
			}
		}
		if n.CAKind == "fixed:r" {
			n.NarHash = n.CAHash
		}
		p, e := n.NixContentAddressPath()
		if e != nil || p != x.Path || filepath.Base(p)[:32] != x.Hash {
			t.Fatal("actual official path identity", p, x.Path, e)
		}
		if e = n.VerifyNixContentAddressPath(); e != nil {
			t.Fatal(e)
		}
		bad := n
		bad.StorePath += "-test"
		if e = bad.VerifyNixContentAddressPath(); e == nil {
			t.Fatal("name change accepted")
		}
		bad = n
		bad.CAHash[0] ^= 1
		if bad.CAKind == "fixed:r" {
			bad.NarHash = bad.CAHash
		}
		if e = bad.VerifyNixContentAddressPath(); e == nil {
			t.Fatal("content change accepted")
		}
		if len(n.References) > 0 {
			bad = n
			bad.References = slices.Clone(n.References[:len(n.References)-1])
			if e = bad.VerifyNixContentAddressPath(); e == nil {
				t.Fatal("ref change accepted")
			}
		}
		reversed := n
		reversed.References = slices.Clone(n.References)
		slices.Reverse(reversed.References)
		if e = reversed.VerifyNixContentAddressPath(); e != nil {
			t.Fatal("reference ordering", e)
		}
		if n.CAKind != "fixed:r" {
			bad = n
			bad.References = append(slices.Clone(n.References), filepath.Base(n.StorePath))
			if _, e = bad.NixContentAddressPath(); e == nil {
				t.Fatal("unsupported self reference accepted")
			}
		}
		t.Logf("actual Nix declared CA path %s type=%s refs=%d exact", filepath.Base(p), n.CAKind, len(n.References))
	}
	if len(rows) != 5 {
		t.Fatal(len(rows))
	}
}
