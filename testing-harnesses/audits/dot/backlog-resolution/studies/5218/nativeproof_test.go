package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
)

type nativeRangeRow5218 struct {
	Key  string
	SHA  [32]byte
	Size int64
}
type nativeRangeProof5218 struct{ Nodes [][]byte }

func overlap5218(a, b, lo, hi string) bool {
	return (hi == "" || a < hi) && (b == "" || b > lo) && (hi == "" || lo < hi)
}
func rangeNativeBuild5218(rd *RecordsReader, lo, hi string) (nativeRangeProof5218, error) {
	var p nativeRangeProof5218
	defer rd.s.beginRead()()
	if rd.root.tree.n == 0 {
		return p, nil
	}
	var walk func(volRef, string, string) error
	walk = func(ref volRef, low, high string) error {
		b, e := rd.s.volLoad(ref, nil)
		if e != nil {
			return e
		}
		n, e := recMap.parse(b, ref.level)
		if e != nil {
			return e
		}
		p.Nodes = append(p.Nodes, b)
		for i, k := range n.keys {
			if n.kids == nil {
				break
			}
			end := high
			if i+1 < len(n.keys) {
				end = n.keys[i+1]
			}
			if overlap5218(k, end, lo, hi) {
				if e := walk(n.kids[i], k, end); e != nil {
					return e
				}
			}
		}
		return nil
	}
	return p, walk(rd.root.tree, "", "")
}

func nativeEncode5218(root volRef, p nativeRangeProof5218) []byte {
	b := append([]byte("NRP1"), root.sum[:]...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(p.Nodes)))
	for _, n := range p.Nodes {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(n)))
		b = append(b, n...)
	}
	return b
}
func nativeDecode5218(root volRef, b []byte, maxBytes, maxNodes int) (nativeRangeProof5218, error) {
	bad := fmt.Errorf("native proof framing")
	var p nativeRangeProof5218
	if maxBytes < 40 || maxNodes < 0 || len(b) > maxBytes || len(b) < 40 || string(b[:4]) != "NRP1" || !bytes.Equal(b[4:36], root.sum[:]) {
		return p, bad
	}
	n := binary.LittleEndian.Uint32(b[36:])
	b = b[40:]
	if uint64(n) > uint64(maxNodes) || uint64(n) > uint64(len(b)/4) {
		return p, bad
	}
	for i := uint32(0); i < n; i++ {
		if len(b) < 4 {
			return p, bad
		}
		size := uint64(binary.LittleEndian.Uint32(b))
		b = b[4:]
		if size > uint64(len(b)) || size < 12 {
			return p, bad
		}
		p.Nodes = append(p.Nodes, b[:size])
		b = b[size:]
	}
	if len(b) != 0 {
		return p, bad
	}
	return p, nil
}

type disclosure5218 struct {
	OutsideRows, OutsideInlineBytes int64
	RawBytes, WireBytes             int64
}

func rangeNativeVerify5218(root volRef, p nativeRangeProof5218, lo, hi string, maxBytes, maxNodes int) ([]nativeRangeRow5218, disclosure5218, error) {
	bad := fmt.Errorf("invalid native range proof")
	var d disclosure5218
	d.WireBytes = 40
	if root.n == 0 {
		if root.sum != ([32]byte{}) || len(p.Nodes) != 0 {
			return nil, d, bad
		}
		return nil, d, nil
	}
	if maxBytes < 40 || maxNodes < 0 || len(p.Nodes) > maxNodes || root.level == volRunLevel {
		return nil, d, bad
	}
	var rows []nativeRangeRow5218
	at := 0
	var walk func(volRef, string, string) error
	walk = func(ref volRef, low, high string) error {
		if at >= len(p.Nodes) {
			return bad
		}
		b := p.Nodes[at]
		at++
		d.RawBytes += int64(len(b))
		d.WireBytes += int64(len(b)) + 4
		if int64(maxBytes) < d.WireBytes || len(b) != int(ref.n) || sha256.Sum256(b) != ref.sum || ref.level == volRunLevel {
			return bad
		}
		n, e := recMap.parse(b, ref.level)
		if e != nil || len(n.keys) == 0 || low != "" && n.keys[0] != low || high != "" && n.keys[len(n.keys)-1] >= high {
			return bad
		}
		for i, k := range n.keys {
			if n.kids != nil {
				end := high
				if i+1 < len(n.keys) {
					end = n.keys[i+1]
				}
				if overlap5218(k, end, lo, hi) {
					if e = walk(n.kids[i], k, end); e != nil {
						return e
					}
				}
				continue
			}
			v, e := recDecode(n.vals[i])
			if e != nil {
				return e
			}
			if k >= lo && (hi == "" || k < hi) {
				if len(rows) > 0 && rows[len(rows)-1].Key >= k {
					return bad
				}
				rows = append(rows, nativeRangeRow5218{k, v.sum(), v.length()})
			} else {
				d.OutsideRows++
				if !v.chunked() {
					d.OutsideInlineBytes += v.length()
				}
			}
		}
		return nil
	}
	if e := walk(root, "", ""); e != nil || at != len(p.Nodes) {
		return nil, d, bad
	}
	return rows, d, nil
}
func checkActualRange5218(t *testing.T, rd *RecordsReader, phase, store string, rows []row5204) {
	t.Helper()
	n := len(rows)
	key := func(i int) string {
		if i == n {
			return ""
		}
		return rows[i].Key
	}
	bounds := [][2]string{{"", ""}, {"", "!"}, {"~", ""}, {"!", "!"}, {key(0), key(1)}, {key(n / 2), key(n/2 + 1)}, {key(n - 1), ""}, {key(n / 2), key(n / 2)}, {key(n / 4), key(n/4 + 8)}, {key(n / 2), key(n/2 + 32)}, {key(n / 3), key(n/3 + 64)}, {key(n / 4), key(n * 3 / 4)}, {"bytes/", "bytes0"}, {"cmd/", "cmd0"}, {"src/absent-not-real/", "src/absent-not-real0"}}
	for _, q := range bounds {
		p, e := rangeNativeBuild5218(rd, q[0], q[1])
		if e != nil {
			t.Fatal(e)
		}
		wire := nativeEncode5218(rd.root.tree, p)
		decoded, e := nativeDecode5218(rd.root.tree, wire, len(wire), len(p.Nodes))
		if e != nil {
			t.Fatal(e)
		}
		if _, e = nativeDecode5218(rd.root.tree, append(slices.Clone(wire), 0), len(wire)+1, len(p.Nodes)); e == nil {
			t.Fatal("trailing native proof")
		}
		got, d, e := rangeNativeVerify5218(rd.root.tree, decoded, q[0], q[1], 16<<20, 10000)
		if d.WireBytes != int64(len(wire)) {
			t.Fatal("wire accounting")
		}
		if e != nil {
			t.Fatal(e)
		}
		var want []nativeRangeRow5218
		_, e = rd.Scan(RecordsScan{From: q[0], To: q[1], Limit: 2048}, func(r Record) error { want = append(want, nativeRangeRow5218{r.Key, r.SHA256, r.Size}); return nil })
		if e != nil || !slices.Equal(want, got) {
			t.Fatal("native range", q, e, len(want), len(got))
		}
		for _, r := range want {
			if i, ok := slices.BinarySearchFunc(rows, r.Key, func(a row5204, b string) int {
				if a.Key < b {
					return -1
				}
				if a.Key > b {
					return 1
				}
				return 0
			}); !ok || rows[i].SHA != fmt.Sprintf("%x", r.SHA) || rows[i].Size != r.Size {
				t.Fatal("independent native source")
			}
		}
		if _, _, e = rangeNativeVerify5218(rd.root.tree, p, q[0], q[1], int(d.WireBytes), len(p.Nodes)); e != nil {
			t.Fatal("exact budgets", e)
		}
		if _, _, e = rangeNativeVerify5218(rd.root.tree, p, q[0], q[1], int(d.WireBytes)-1, len(p.Nodes)); e == nil {
			t.Fatal("byte budget")
		}
		if _, _, e = rangeNativeVerify5218(rd.root.tree, nativeRangeProof5218{p.Nodes[:len(p.Nodes)-1]}, q[0], q[1], 16<<20, 10000); e == nil {
			t.Fatal("missing proof node")
		}
		bad := slices.Clone(p.Nodes)
		bad[0] = slices.Clone(bad[0])
		bad[0][len(bad[0])-1] ^= 1
		if _, _, e = rangeNativeVerify5218(rd.root.tree, nativeRangeProof5218{bad}, q[0], q[1], 16<<20, 10000); e == nil {
			t.Fatal("wrong proof root")
		}
		t.Logf("store=%s phase=%s query=%q..%q rows=%d native_proof=%d nodes=%d outside_rows=%d outside_inline_bytes=%d exact=true", store, phase, q[0], q[1], len(got), d.WireBytes, len(p.Nodes), d.OutsideRows, d.OutsideInlineBytes)
	}
}
