package sidecar

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
)

type cacheEntry5221 struct {
	hash digest
	wire []byte
}
type proofCache5221 struct {
	cap, used int
	m         map[digest]*list.Element
	l         *list.List
}

func newProofCache5221(capacity int) *proofCache5221 {
	return &proofCache5221{cap: capacity, m: map[digest]*list.Element{}, l: list.New()}
}
func (c *proofCache5221) peek(h digest) []byte {
	if e := c.m[h]; e != nil {
		return e.Value.(cacheEntry5221).wire
	}
	return nil
}
func (c *proofCache5221) admit(h digest, b []byte) {
	if e := c.m[h]; e != nil {
		c.l.MoveToFront(e)
		return
	}
	charge := len(b) + 64
	if charge > c.cap {
		return
	}
	for c.used+charge > c.cap && c.l.Len() > 0 {
		e := c.l.Back()
		x := e.Value.(cacheEntry5221)
		c.used -= len(x.wire) + 64
		delete(c.m, x.hash)
		c.l.Remove(e)
	}
	c.m[h] = c.l.PushFront(cacheEntry5221{h, slices.Clone(b)})
	c.used += charge
}
func (c *proofCache5221) known() map[digest]bool {
	out := map[digest]bool{}
	for h := range c.m {
		out[h] = true
	}
	return out
}
func compactProof5221(p rangeProof5216, known map[digest]bool) []byte {
	b := append([]byte("ZPC1"), p.Root[:]...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(p.Nodes)))
	for _, n := range p.Nodes {
		h := sha256.Sum256(n)
		if known[h] && len(n)+4 > 32 {
			b = append(b, 1)
			b = append(b, h[:]...)
		} else {
			b = append(b, 0)
			b = binary.LittleEndian.AppendUint32(b, uint32(len(n)))
			b = append(b, n...)
		}
	}
	return b
}
func (c *proofCache5221) verify(b []byte, root digest, lo, hi string, maxWire, maxExpanded, maxNodes int) ([]rangeRow5216, int, error) {
	bad := fmt.Errorf("invalid cached proof")
	if len(b) < 40 || len(b) > maxWire || maxExpanded < 40 || maxNodes < 0 || string(b[:4]) != "ZPC1" || !bytes.Equal(b[4:36], root[:]) {
		return nil, 0, bad
	}
	n := binary.LittleEndian.Uint32(b[36:])
	b = b[40:]
	if uint64(n) > uint64(maxNodes) || uint64(n) > uint64(len(b)) {
		return nil, 0, bad
	}
	p := rangeProof5216{Root: root}
	expanded, reused := 40, 0
	for i := uint32(0); i < n; i++ {
		if len(b) < 1 {
			return nil, 0, bad
		}
		mode := b[0]
		b = b[1:]
		var data []byte
		switch mode {
		case 0:
			if len(b) < 4 {
				return nil, 0, bad
			}
			size := uint64(binary.LittleEndian.Uint32(b))
			b = b[4:]
			if size > uint64(len(b)) {
				return nil, 0, bad
			}
			data = b[:size]
			b = b[size:]
		case 1:
			if len(b) < 32 {
				return nil, 0, bad
			}
			var h digest
			copy(h[:], b)
			b = b[32:]
			data = c.peek(h)
			if data == nil || sha256.Sum256(data) != h {
				return nil, 0, bad
			}
			reused++
		default:
			return nil, 0, bad
		}
		if len(data) < 4 || len(data) > maxExpanded-expanded-4 {
			return nil, 0, bad
		}
		expanded += len(data) + 4
		p.Nodes = append(p.Nodes, data)
	}
	if len(b) != 0 {
		return nil, 0, bad
	}
	// Rebuild canonical ordinary proof and verify BEFORE mutating cache.
	rows, e := rangeVerify5216(rangeEncode5216(p), root, lo, hi, maxExpanded, maxNodes)
	if e != nil {
		return nil, 0, e
	}
	for _, data := range p.Nodes {
		c.admit(sha256.Sum256(data), data)
	}
	return rows, reused, nil
}
