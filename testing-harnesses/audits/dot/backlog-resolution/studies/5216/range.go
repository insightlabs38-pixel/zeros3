package sidecar

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
)

type rangeRow5216 struct {
	Key   string
	Value digest
}
type rangeProof5216 struct {
	Root  digest
	Nodes [][]byte
}

const rangeHex5216 = "0123456789abcdef"

func rangeOverlap5216(prefix, lo, hi string) bool {
	// Hexadecimal ASCII preserves byte ordering. Each prefix spans [prefix,
	// next lexicographic prefix). An all-f prefix has no finite upper bound.
	if hi != "" && prefix >= hi {
		return false
	}
	for i := len(prefix) - 1; i >= 0; i-- {
		if prefix[i] != 'f' {
			k := strings.IndexByte(rangeHex5216, prefix[i])
			if k < 0 {
				return false
			}
			upper := prefix[:i] + string(rangeHex5216[k+1])
			return upper > lo
		}
	}
	return true
}
func rangeBounds5216(lo, hi string) (string, string, error) {
	if strings.IndexByte(lo, 0) >= 0 || strings.IndexByte(hi, 0) >= 0 || hi != "" && lo > hi {
		return "", "", fmt.Errorf("invalid logical range")
	}
	return hex.EncodeToString([]byte(lo)), hex.EncodeToString([]byte(hi)), nil
}
func rangeBuild5216(s *sidecar, lo, hi string) (rangeProof5216, error) {
	l, h, e := rangeBounds5216(lo, hi)
	if e != nil {
		return rangeProof5216{}, e
	}
	var p rangeProof5216
	if s.root == nil {
		return p, nil
	}
	p.Root = s.root.hash
	var walk func(*node)
	walk = func(n *node) {
		p.Nodes = append(p.Nodes, slices.Clone(n.wire))
		if n.key != "" || !rangeOverlap5216(n.prefix, l, h) || lo == hi && hi != "" {
			return
		}
		for _, c := range n.kids {
			if rangeOverlap5216(n.prefix+string(rangeHex5216[c.edge]), l, h) {
				walk(c.node)
			}
		}
	}
	walk(s.root)
	return p, nil
}
func rangeEncode5216(p rangeProof5216) []byte {
	b := append([]byte("ZRP1"), p.Root[:]...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(p.Nodes)))
	for _, n := range p.Nodes {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(n)))
		b = append(b, n...)
	}
	return b
}

// The externally trusted root and caller range are never read from a claim
// inside an untrusted proof. Output is returned only after complete verification.
func rangeVerify5216(wire []byte, root digest, lo, hi string, maxBytes, maxNodes int) ([]rangeRow5216, error) {
	l, h, e := rangeBounds5216(lo, hi)
	if e != nil {
		return nil, e
	}
	bad := fmt.Errorf("invalid or incomplete authenticated range")
	if maxBytes < 40 || maxNodes < 0 || len(wire) > maxBytes || len(wire) < 40 || string(wire[:4]) != "ZRP1" || !bytes.Equal(wire[4:36], root[:]) {
		return nil, bad
	}
	n := binary.LittleEndian.Uint32(wire[36:40])
	if uint64(n) > uint64(maxNodes) {
		return nil, bad
	}
	b := wire[40:]
	if root == (digest{}) {
		if n != 0 || len(b) != 0 {
			return nil, bad
		}
		return nil, nil
	}
	var count uint32
	var rows []rangeRow5216
	var parse func(digest, string, int) error
	parse = func(expected digest, parent string, depth int) error {
		if depth > 2048 || count >= n || len(b) < 4 {
			return bad
		}
		size := int64(binary.LittleEndian.Uint32(b))
		b = b[4:]
		if size < 4 || size > int64(len(b)) {
			return bad
		}
		v := b[:size]
		b = b[size:]
		count++
		if sha256.Sum256(v) != expected {
			return bad
		}
		if string(v[:2]) == "L2" {
			k := int(binary.LittleEndian.Uint16(v[2:4]))
			if k < 1 || len(v) != 4+k+32 {
				return bad
			}
			key := string(v[4 : 4+k])
			if key[len(key)-1] != 0 || strings.IndexByte(key[:len(key)-1], 0) >= 0 {
				return bad
			}
			path := hex.EncodeToString([]byte(key))
			if !strings.HasPrefix(path, parent) {
				return bad
			}
			key = key[:len(key)-1]
			if key >= lo && (hi == "" || key < hi) {
				var val digest
				copy(val[:], v[4+k:])
				if len(rows) > 0 && rows[len(rows)-1].Key >= key {
					return bad
				}
				rows = append(rows, rangeRow5216{key, val})
			}
			return nil
		}
		if string(v[:2]) != "R2" || len(v) < 5 {
			return bad
		}
		k := int(binary.LittleEndian.Uint16(v[2:4]))
		nc := int(v[4])
		if nc < 2 || nc > 16 || len(v) != 5+k+33*nc {
			return bad
		}
		prefix := string(v[5 : 5+k])
		if !strings.HasPrefix(prefix, parent) {
			return bad
		}
		for i := range prefix {
			if strings.IndexByte(rangeHex5216, prefix[i]) < 0 {
				return bad
			}
		}
		kids := v[5+k:]
		last := -1
		for i := 0; i < nc; i++ {
			edge := int(kids[33*i])
			if edge <= last || edge >= 16 {
				return bad
			}
			last = edge
		}
		if !rangeOverlap5216(prefix, l, h) || lo == hi && hi != "" {
			return nil
		}
		for i := 0; i < nc; i++ {
			edge := kids[33*i]
			childPrefix := prefix + string(rangeHex5216[edge])
			if !rangeOverlap5216(childPrefix, l, h) {
				continue
			}
			var d digest
			copy(d[:], kids[33*i+1:33*i+33])
			if e := parse(d, childPrefix, depth+1); e != nil {
				return e
			}
		}
		return nil
	}
	if e = parse(root, "", 0); e != nil || count != n || len(b) != 0 {
		return nil, bad
	}
	return rows, nil
}
