package sidecar

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestActualStorageAggregate5226(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_RECEIPT5216"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 65536), 4<<20)
	cases, queries := 0, 0
	roots := map[string]digest{}
	for sc.Scan() {
		var x struct {
			Store, Phase string
			Rows         []struct {
				Key, SHA string
				Size     uint64
			}
		}
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		s := newSidecar()
		var ops []operation
		sizes := map[string]uint64{}
		for _, r := range x.Rows {
			b, e := hex.DecodeString(r.SHA)
			if e != nil || len(b) != 32 {
				t.Fatal(e)
			}
			var d digest
			copy(d[:], b)
			ops = append(ops, makeOp(r.Key+"\x00", d, false))
			sizes[r.Key] = r.Size
		}
		if e = s.apply(ops); e != nil {
			t.Fatal(e)
		}
		if _, e = s.commit(); e != nil {
			t.Fatal(e)
		}
		_, _, base, e := s.verify()
		if e != nil {
			t.Fatal(e)
		}
		ar, e := buildAgg5226(s.root, sizes)
		if e != nil {
			t.Fatal(e)
		}
		if h, ok := roots[x.Phase]; ok && h != ar.hash {
			t.Fatal("cross store aggregate commitment")
		}
		roots[x.Phase] = ar.hash
		var nodeBytes int64
		var count int
		var walk func(*aggNode5226)
		walk = func(n *aggNode5226) {
			nodeBytes += int64(len(n.wire))
			count++
			for _, c := range n.kids {
				walk(c)
			}
		}
		walk(ar)
		n := len(x.Rows)
		slices.SortFunc(x.Rows, func(a, b struct {
			Key, SHA string
			Size     uint64
		}) int { return strings.Compare(a.Key, b.Key) })
		k := func(i int) string {
			if i == n {
				return ""
			}
			return x.Rows[i].Key
		}
		bounds := [][2]string{{"", ""}, {"", "!"}, {"~", ""}, {"!", "!"}, {k(0), k(1)}, {k(n / 2), k(n/2 + 1)}, {k(n - 1), ""}, {k(n / 2), k(n / 2)}, {k(n / 4), k(n/4 + 8)}, {k(n / 2), k(n/2 + 32)}, {k(n / 3), k(n/3 + 64)}, {k(n / 4), k(n * 3 / 4)}, {"bytes/", "bytes0"}, {"cmd/", "cmd0"}, {"src/absent-not-real/", "src/absent-not-real0"}}
		for _, q := range bounds {
			var want agg5226
			for _, r := range x.Rows {
				if r.Key >= q[0] && (q[1] == "" || r.Key < q[1]) {
					if want.Count == 0 {
						want.Min, want.Max = r.Size, r.Size
					} else {
						want.Min = min(want.Min, r.Size)
						want.Max = max(want.Max, r.Size)
					}
					want.Count++
					want.Sum += r.Size
				}
			}
			proof, e := aggBuildProof5226(ar, q[0], q[1])
			if e != nil {
				t.Fatal(e)
			}
			wire := aggEncode5226(proof)
			got, e := aggVerify5226(wire, ar.hash, q[0], q[1], len(wire), len(proof.Nodes))
			if e != nil || got != want {
				t.Fatal(q, want, got, e)
			}
			p, e := rangeBuild5216(s, q[0], q[1])
			if e != nil {
				t.Fatal(e)
			}
			bad := proof
			bad.Nodes = slices.Clone(proof.Nodes[:len(proof.Nodes)-1])
			if _, e = aggVerify5226(aggEncode5226(bad), ar.hash, q[0], q[1], 1<<20, 100000); e == nil {
				t.Fatal("missing node")
			}
			changed := slices.Clone(wire)
			changed[len(changed)-1] ^= 1
			if _, e = aggVerify5226(changed, ar.hash, q[0], q[1], len(wire), len(proof.Nodes)); e == nil {
				t.Fatal("wrong committed summary")
			}
			if _, e = aggVerify5226(wire, ar.hash, q[0], q[1], len(wire)-1, len(proof.Nodes)); e == nil {
				t.Fatal("byte budget")
			}
			fmt.Printf("aggregate store=%s phase=%s query=%q..%q rows=%d sum=%d min=%d max=%d proof=%d row_proof=%d sidecar_bytes=%d base_bytes=%d nodes=%d exact=true\n", x.Store, x.Phase, q[0], q[1], got.Count, got.Sum, got.Min, got.Max, len(wire), len(rangeEncode5216(p)), nodeBytes, base, count)
			queries++
		}
		cases++
	}
	if sc.Err() != nil || cases != 10 || queries != 150 || roots["base"] != roots["revert"] || roots["base"] != roots["reinsert"] || roots["base"] == roots["changed"] || roots["base"] == roots["remove"] {
		t.Fatal("coverage/revert", cases, queries, sc.Err())
	}
	if _, e = addAgg5226(agg5226{1, ^uint64(0), 1, 1}, agg5226{1, 1, 1, 1}); e == nil {
		t.Fatal("overflow")
	}
}
