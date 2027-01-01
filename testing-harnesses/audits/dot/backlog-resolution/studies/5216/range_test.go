package sidecar

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sort"
	"testing"
)

func TestActualNativeRange5216(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_RECEIPT5216"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 65536), 4<<20)
	cases, queries := 0, 0
	var proofBytes, fullBytes int64
	for sc.Scan() {
		var x struct {
			Store, Phase, Contents string
			Rows                   []struct {
				Key, SHA string
				Size     int64
			}
		}
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		expected := make([]rangeRow5216, 0, len(x.Rows))
		ops := make([]operation, 0, len(x.Rows))
		for _, r := range x.Rows {
			b, e := hex.DecodeString(r.SHA)
			if e != nil || len(b) != 32 {
				t.Fatal(e)
			}
			var d digest
			copy(d[:], b)
			expected = append(expected, rangeRow5216{r.Key, d})
			ops = append(ops, makeOp(r.Key+"\x00", d, false))
		}
		slices.SortFunc(expected, func(a, b rangeRow5216) int { return bytes.Compare([]byte(a.Key), []byte(b.Key)) })
		s := newSidecar()
		if e = s.apply(ops); e != nil {
			t.Fatal(e)
		}
		if _, e = s.commit(); e != nil {
			t.Fatal(e)
		}
		_, _, full, e := s.verify()
		if e != nil {
			t.Fatal(e)
		}
		n := len(expected)
		k := func(i int) string {
			if i == n {
				return ""
			}
			return expected[i].Key
		}
		bounds := [][2]string{{"", ""}, {"", "!"}, {"~", ""}, {"!", "!"}, {k(0), k(1)}, {k(n / 2), k(n/2 + 1)}, {k(n - 1), ""}, {k(n / 2), k(n / 2)}, {k(n / 4), k(n/4 + 8)}, {k(n / 2), k(n/2 + 32)}, {k(n / 3), k(n/3 + 64)}, {k(n / 4), k(n * 3 / 4)}, {"bytes/", "bytes0"}, {"cmd/", "cmd0"}, {"src/absent-not-real/", "src/absent-not-real0"}}
		for _, q := range bounds {
			lo, hi := q[0], q[1]
			p, e := rangeBuild5216(s, lo, hi)
			if e != nil {
				t.Fatal(e)
			}
			wire := rangeEncode5216(p)
			rows, e := rangeVerify5216(wire, p.Root, lo, hi, 8<<20, 100000)
			start := sort.Search(n, func(i int) bool { return expected[i].Key >= lo })
			end := n
			if hi != "" {
				end = sort.Search(n, func(i int) bool { return expected[i].Key >= hi })
			}
			if e != nil || !slices.Equal(rows, expected[start:end]) {
				t.Fatalf("%s/%s range [%q,%q) want=%d got=%d err=%v", x.Store, x.Phase, lo, hi, end-start, len(rows), e)
			}
			if _, e = rangeVerify5216(wire, p.Root, lo, hi, len(wire), len(p.Nodes)); e != nil {
				t.Fatal("exact budget", e)
			}
			if _, e = rangeVerify5216(wire, p.Root, lo, hi, len(wire)-1, len(p.Nodes)); e == nil {
				t.Fatal("byte budget")
			}
			if _, e = rangeVerify5216(wire, p.Root, lo, hi, len(wire), len(p.Nodes)-1); e == nil {
				t.Fatal("node budget")
			}
			bad := p
			bad.Root[0] ^= 1
			if _, e = rangeVerify5216(wire, bad.Root, lo, hi, 8<<20, 100000); e == nil {
				t.Fatal("wrong root")
			}
			bad = p
			bad.Nodes = slices.Clone(p.Nodes[:len(p.Nodes)-1])
			if _, e = rangeVerify5216(rangeEncode5216(bad), p.Root, lo, hi, 8<<20, 100000); e == nil {
				t.Fatal("omitted node")
			}
			bad = p
			bad.Nodes = append(slices.Clone(p.Nodes), p.Nodes[0])
			if _, e = rangeVerify5216(rangeEncode5216(bad), p.Root, lo, hi, 8<<20, 100000); e == nil {
				t.Fatal("extra node")
			}
			if len(p.Nodes) > 1 {
				bad = p
				bad.Nodes = slices.Clone(p.Nodes)
				bad.Nodes[1] = slices.Clone(bad.Nodes[1])
				bad.Nodes[1][len(bad.Nodes[1])-1] ^= 1
				if _, e = rangeVerify5216(rangeEncode5216(bad), p.Root, lo, hi, 8<<20, 100000); e == nil {
					t.Fatal("bad child")
				}
			}
			if _, e = rangeVerify5216(append(slices.Clone(wire), 0), p.Root, lo, hi, 8<<20, 100000); e == nil {
				t.Fatal("trailing")
			}
			plain := 0
			for _, r := range rows {
				plain += len(r.Key) + 32 + 2
			}
			fmt.Printf("store=%s phase=%s query=%q..%q rows=%d proof=%d nodes=%d full_node_bytes=%d plain_key_digest_bytes=%d exact=true\n", x.Store, x.Phase, lo, hi, len(rows), len(wire), len(p.Nodes), full, plain)
			queries++
			proofBytes += int64(len(wire))
			fullBytes += full
		}
		cases++
	}
	if sc.Err() != nil || cases != 10 || queries != 150 {
		t.Fatal(cases, queries, sc.Err())
	}
	if rows, e := rangeVerify5216(rangeEncode5216(rangeProof5216{}), digest{}, "", "", 40, 0); e != nil || len(rows) != 0 {
		t.Fatal("empty tree", e)
	}
	t.Logf("actual native receipts=%d queries=%d total proof bytes=%d full-sidecar repeated bytes=%d exact", cases, queries, proofBytes, fullBytes)
}

func TestRangePrefixControls5216(t *testing.T) {
	keys := []string{"a", "a0", "a00", "a0z", "a1", "aa", "b", "café", "林", "\xff", "\xff\xff"}
	expected := make([]rangeRow5216, 0, len(keys))
	s := newSidecar()
	var ops []operation
	for i, k := range keys {
		var d digest
		d[0] = byte(i + 1)
		ops = append(ops, makeOp(k+"\x00", d, false))
		expected = append(expected, rangeRow5216{k, d})
	}
	if e := s.apply(ops); e != nil {
		t.Fatal(e)
	}
	if _, e := s.commit(); e != nil {
		t.Fatal(e)
	}
	slices.SortFunc(expected, func(a, b rangeRow5216) int { return bytes.Compare([]byte(a.Key), []byte(b.Key)) })
	bounds := append([]string{""}, keys...)
	bounds = append(bounds, "a0a", "bb", "\xff\x01")
	for _, lo := range bounds {
		for _, hi := range bounds {
			if hi != "" && lo > hi {
				continue
			}
			p, e := rangeBuild5216(s, lo, hi)
			if e != nil {
				t.Fatal(e)
			}
			got, e := rangeVerify5216(rangeEncode5216(p), p.Root, lo, hi, 1<<20, 10000)
			var want []rangeRow5216
			for _, r := range expected {
				if r.Key >= lo && (hi == "" || r.Key < hi) {
					want = append(want, r)
				}
			}
			if e != nil || !slices.Equal(got, want) {
				t.Fatal(lo, hi, got, want, e)
			}
		}
	}
	if _, e := rangeBuild5216(s, "z", "a"); e == nil {
		t.Fatal("inverted range")
	}
	if _, e := rangeBuild5216(s, "a\x00", ""); e == nil {
		t.Fatal("invalid bound")
	}
}
