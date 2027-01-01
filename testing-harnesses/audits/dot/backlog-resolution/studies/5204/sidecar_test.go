package sidecar

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestNativeReceiptsSidecar5204(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_RECEIPT5204"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 65536), 4<<20)
	prev := map[string]map[string]digest{}
	state := map[string]*sidecar{}
	phaseRoot := map[string]digest{}
	phaseNative := map[string]string{}
	count := 0
	for s.Scan() {
		var x struct {
			Store, Phase, Contents, Commitment string
			Rows                               []struct {
				Key, SHA string
				Size     int64
			}
		}
		if e := json.Unmarshal(s.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		if state[x.Store] == nil {
			state[x.Store] = newSidecar()
			prev[x.Store] = map[string]digest{}
		}
		want := map[string]digest{}
		var full, ops []operation
		for _, r := range x.Rows {
			b, e := hex.DecodeString(r.SHA)
			if e != nil || len(b) != 32 {
				t.Fatal("native receipt digest")
			}
			var d digest
			copy(d[:], b)
			if r.Key == "" || strings.ContainsRune(r.Key, 0) {
				t.Fatal("path key outside verified prefix-free profile")
			}
			key := r.Key + "\x00" // existing 5015 canonical path terminator, no change to native key
			if _, ok := want[key]; ok {
				t.Fatal("duplicate native key")
			}
			want[key] = d
			full = append(full, makeOp(key, d, false))
			if v, ok := prev[x.Store][key]; !ok || v != d {
				ops = append(ops, makeOp(key, d, false))
			}
		}
		for k := range prev[x.Store] {
			if _, ok := want[k]; !ok {
				ops = append(ops, makeOp(k, digest{}, true))
			}
		}
		prev[x.Store] = want
		a, b := state[x.Store], newSidecar()
		if e := a.apply(ops); e != nil {
			t.Fatal(e)
		}
		q, e := a.commit()
		if e != nil || q.discarded != 0 {
			t.Fatal(q, e)
		}
		if e = b.apply(full); e != nil {
			t.Fatal(e)
		}
		fullReceipt, e := b.commit()
		if e != nil || a.root.hash != b.root.hash {
			t.Fatal("exact sidecar full rebuild", e)
		}
		_, got, bytesInRoot, e := a.verify()
		if e != nil || len(got) != len(want) {
			t.Fatal(e)
		}
		for k, d := range want {
			if got[k] != d {
				t.Fatal("native receipt sidecar value")
			}
		}
		if prior, ok := phaseRoot[x.Phase]; ok {
			if prior != a.root.hash {
				t.Fatal("semantic sidecar differs across native stores")
			}
			if x.Contents == "unmeasured-reference-only" {
				fmt.Printf("phase=%s exact_semantic_equal=true native_contents_equal=unmeasured\n", x.Phase)
			} else {
				fmt.Printf("phase=%s exact_semantic_equal=true native_contents_equal=%t\n", x.Phase, phaseNative[x.Phase] == x.Contents)
			}
		} else {
			phaseRoot[x.Phase] = a.root.hash
			phaseNative[x.Phase] = x.Contents
		}
		fmt.Printf("store=%s phase=%s native=%s semantic=%x rows=%d new_nodes=%d new_bytes=%d full_bytes=%d root_bytes=%d\n", x.Store, x.Phase, x.Contents, a.root.hash, len(want), q.nodes, q.bytes, fullReceipt.bytes, bytesInRoot)
		count++
	}
	if e = s.Err(); e != nil || count != 10 || len(phaseRoot) != 5 || phaseRoot["base"] != phaseRoot["revert"] || phaseRoot["base"] != phaseRoot["reinsert"] {
		t.Fatal("actual complete semantic coverage", count, e)
	}
}
