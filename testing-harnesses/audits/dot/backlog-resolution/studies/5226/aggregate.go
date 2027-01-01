package sidecar

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"slices"
	"strings"
)

type agg5226 struct{ Count, Sum, Min, Max uint64 }

func addAgg5226(a, b agg5226) (agg5226, error) {
	if a.Count == 0 {
		return b, nil
	}
	if b.Count == 0 {
		return a, nil
	}
	if math.MaxUint64-a.Count < b.Count || math.MaxUint64-a.Sum < b.Sum {
		return agg5226{}, fmt.Errorf("aggregate overflow")
	}
	return agg5226{a.Count + b.Count, a.Sum + b.Sum, min(a.Min, b.Min), max(a.Max, b.Max)}, nil
}
func appendAgg5226(b []byte, a agg5226) []byte {
	for _, n := range []uint64{a.Count, a.Sum, a.Min, a.Max} {
		b = binary.LittleEndian.AppendUint64(b, n)
	}
	return b
}
func readAgg5226(b []byte) (agg5226, bool) {
	if len(b) < 32 {
		return agg5226{}, false
	}
	a := agg5226{binary.LittleEndian.Uint64(b), binary.LittleEndian.Uint64(b[8:]), binary.LittleEndian.Uint64(b[16:]), binary.LittleEndian.Uint64(b[24:])}
	return a, a.Count > 0 && a.Min <= a.Max && a.Min <= a.Sum && a.Max <= a.Sum
}

type aggNode5226 struct {
	prefix, key string
	a           agg5226
	hash        digest
	wire        []byte
	kids        []*aggNode5226
	edges       []byte
}

func buildAgg5226(n *node, sizes map[string]uint64) (*aggNode5226, error) {
	if n == nil {
		return nil, nil
	}
	x := &aggNode5226{prefix: n.prefix, key: n.key}
	if n.key != "" {
		if len(n.key) < 1 || n.key[len(n.key)-1] != 0 {
			return nil, fmt.Errorf("key")
		}
		size, ok := sizes[n.key[:len(n.key)-1]]
		if !ok {
			return nil, fmt.Errorf("missing size")
		}
		x.a = agg5226{1, size, size, size}
		b := appendAgg5226([]byte("AL1"), x.a)
		b = binary.LittleEndian.AppendUint16(b, uint16(len(n.key)))
		b = append(b, n.key...)
		b = append(b, n.value[:]...)
		x.wire = b
	} else {
		for _, c := range n.kids {
			child, e := buildAgg5226(c.node, sizes)
			if e != nil {
				return nil, e
			}
			x.kids = append(x.kids, child)
			x.edges = append(x.edges, c.edge)
			x.a, e = addAgg5226(x.a, child.a)
			if e != nil {
				return nil, e
			}
		}
		b := appendAgg5226([]byte("AB1"), x.a)
		b = binary.LittleEndian.AppendUint16(b, uint16(len(n.prefix)))
		b = append(b, byte(len(x.kids)))
		b = append(b, n.prefix...)
		for i, c := range x.kids {
			b = append(b, x.edges[i])
			b = append(b, c.hash[:]...)
		}
		x.wire = b
	}
	x.hash = sha256.Sum256(x.wire)
	return x, nil
}
func aggPrefixContained5226(p, lo, hi string) bool {
	if p < lo {
		return false
	}
	if hi == "" {
		return true
	}
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] != 'f' {
			k := strings.IndexByte(rangeHex5216, p[i])
			if k < 0 {
				return false
			}
			return p[:i]+string(rangeHex5216[k+1]) <= hi
		}
	}
	return false
}

type aggProof5226 struct {
	Root  digest
	Nodes [][]byte
}

func aggBuildProof5226(root *aggNode5226, lo, hi string) (aggProof5226, error) {
	l, h, e := rangeBounds5216(lo, hi)
	if e != nil {
		return aggProof5226{}, e
	}
	p := aggProof5226{}
	if root == nil {
		return p, nil
	}
	p.Root = root.hash
	var visit func(*aggNode5226)
	visit = func(x *aggNode5226) {
		p.Nodes = append(p.Nodes, slices.Clone(x.wire))
		if x.key != "" || lo == hi && hi != "" || !rangeOverlap5216(x.prefix, l, h) || aggPrefixContained5226(x.prefix, l, h) {
			return
		}
		for i, c := range x.kids {
			if rangeOverlap5216(x.prefix+string(rangeHex5216[x.edges[i]]), l, h) {
				visit(c)
			}
		}
	}
	visit(root)
	return p, nil
}
func aggEncode5226(p aggProof5226) []byte {
	b := append([]byte("ZAG1"), p.Root[:]...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(p.Nodes)))
	for _, n := range p.Nodes {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(n)))
		b = append(b, n...)
	}
	return b
}
func aggVerify5226(b []byte, root digest, lo, hi string, maxBytes, maxNodes int) (agg5226, error) {
	bad := fmt.Errorf("invalid aggregate proof")
	l, h, e := rangeBounds5216(lo, hi)
	if e != nil {
		return agg5226{}, e
	}
	if len(b) < 40 || len(b) > maxBytes || maxNodes < 0 || string(b[:4]) != "ZAG1" || !bytes.Equal(b[4:36], root[:]) {
		return agg5226{}, bad
	}
	count := uint64(binary.LittleEndian.Uint32(b[36:40]))
	b = b[40:]
	if count > uint64(maxNodes) || count > uint64(len(b)/4) {
		return agg5226{}, bad
	}
	if root == (digest{}) {
		if count != 0 || len(b) != 0 {
			return agg5226{}, bad
		}
		return agg5226{}, nil
	}
	var out agg5226
	var used uint64
	var visit func(digest, string, int) error
	visit = func(hash digest, parent string, depth int) error {
		if depth > 2048 || used >= count || len(b) < 4 {
			return bad
		}
		n := uint64(binary.LittleEndian.Uint32(b))
		b = b[4:]
		if n < 37 || n > uint64(len(b)) {
			return bad
		}
		v := b[:n]
		b = b[n:]
		used++
		if sha256.Sum256(v) != hash {
			return bad
		}
		a, ok := readAgg5226(v[3:35])
		if !ok {
			return bad
		}
		k := int(binary.LittleEndian.Uint16(v[35:37]))
		if string(v[:3]) == "AL1" {
			if k < 1 || len(v) != 37+k+32 || a.Count != 1 || a.Min != a.Max || a.Sum != a.Min {
				return bad
			}
			key := string(v[37 : 37+k])
			if key[k-1] != 0 || strings.IndexByte(key[:k-1], 0) >= 0 || !strings.HasPrefix(hex.EncodeToString([]byte(key)), parent) {
				return bad
			}
			key = key[:k-1]
			if key >= lo && (hi == "" || key < hi) {
				out, e = addAgg5226(out, a)
				return e
			}
			return nil
		}
		if string(v[:3]) != "AB1" || len(v) < 38 {
			return bad
		}
		nc := int(v[37])
		if nc < 2 || nc > 16 || len(v) != 38+k+33*nc {
			return bad
		}
		prefix := string(v[38 : 38+k])
		if !strings.HasPrefix(prefix, parent) {
			return bad
		}
		for i := range prefix {
			if strings.IndexByte(rangeHex5216, prefix[i]) < 0 {
				return bad
			}
		}
		kids := v[38+k:]
		last := -1
		for i := 0; i < nc; i++ {
			edge := int(kids[33*i])
			if edge <= last || edge >= 16 {
				return bad
			}
			last = edge
		}
		if lo == hi && hi != "" || !rangeOverlap5216(prefix, l, h) {
			return nil
		}
		if aggPrefixContained5226(prefix, l, h) {
			out, e = addAgg5226(out, a)
			return e
		}
		for i := 0; i < nc; i++ {
			child := prefix + string(rangeHex5216[kids[33*i]])
			if rangeOverlap5216(child, l, h) {
				var d digest
				copy(d[:], kids[33*i+1:33*i+33])
				if e := visit(d, child, depth+1); e != nil {
					return e
				}
			}
		}
		return nil
	}
	if e = visit(root, "", 0); e != nil || used != count || len(b) != 0 {
		return agg5226{}, bad
	}
	return out, nil
}
