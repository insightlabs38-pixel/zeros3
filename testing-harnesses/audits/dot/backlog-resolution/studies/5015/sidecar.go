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

type digest = [32]byte

type operation struct {
	key, path string
	value     digest
	remove    bool
}

func makeOp(key string, value digest, remove bool) operation {
	return operation{key: key, path: hex.EncodeToString([]byte(key)), value: value, remove: remove}
}

type child struct {
	edge byte
	node *node
}
type node struct {
	key, prefix string
	value, hash digest
	kids        []child
	wire        []byte
}
type sidecar struct {
	root              *node
	published, staged map[digest]*node
	encoded           int
	encodedBytes      int64
}

func newSidecar() *sidecar {
	return &sidecar{published: map[digest]*node{}, staged: map[digest]*node{}}
}
func nibble(c byte) byte {
	if c >= '0' && c <= '9' {
		return c - '0'
	}
	return c - 'a' + 10
}
func common(a, b string) string {
	n := min(len(a), len(b))
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return a[:i]
}
func (s *sidecar) intern(n *node) *node {
	n.hash = sha256.Sum256(n.wire)
	s.encoded++
	s.encodedBytes += int64(len(n.wire))
	prior := s.published[n.hash]
	if prior == nil {
		prior = s.staged[n.hash]
	}
	if prior != nil {
		if !bytes.Equal(prior.wire, n.wire) {
			panic("different node bytes")
		}
		return prior
	}
	s.staged[n.hash] = n
	return n
}
func (s *sidecar) leaf(o operation) *node {
	b := make([]byte, 0, 4+len(o.key)+32)
	b = append(b, 'L', '2')
	b = binary.LittleEndian.AppendUint16(b, uint16(len(o.key)))
	b = append(b, o.key...)
	b = append(b, o.value[:]...)
	return s.intern(&node{key: o.key, prefix: o.path, value: o.value, wire: b})
}
func (s *sidecar) branch(prefix string, kids [16]*node) *node {
	count := 0
	var one *node
	for _, n := range kids {
		if n != nil {
			count++
			one = n
		}
	}
	if count <= 1 {
		return one
	}
	b := make([]byte, 0, 5+len(prefix)+33*count)
	b = append(b, 'R', '2')
	b = binary.LittleEndian.AppendUint16(b, uint16(len(prefix)))
	b = append(b, byte(count))
	b = append(b, prefix...)
	cs := make([]child, 0, count)
	for i, n := range kids {
		if n != nil {
			b = append(b, byte(i))
			b = append(b, n.hash[:]...)
			cs = append(cs, child{byte(i), n})
		}
	}
	return s.intern(&node{prefix: prefix, kids: cs, wire: b})
}
func groupOps(ops []operation, at int) (groups [16][]operation) {
	for i := 0; i < len(ops); {
		g := nibble(ops[i].path[at])
		j := i + 1
		for j < len(ops) && nibble(ops[j].path[at]) == g {
			j++
		}
		groups[g] = ops[i:j]
		i = j
	}
	return
}
func (s *sidecar) build(ops []operation) *node {
	if len(ops) == 0 {
		return nil
	}
	if len(ops) == 1 {
		return s.leaf(ops[0])
	}
	p := common(ops[0].path, ops[len(ops)-1].path)
	groups := groupOps(ops, len(p))
	var kids [16]*node
	for i, g := range groups {
		if len(g) > 0 {
			kids[i] = s.build(g)
		}
	}
	return s.branch(p, kids)
}
func (s *sidecar) batch(n *node, ops []operation) *node {
	if len(ops) == 0 {
		return n
	}
	if n == nil {
		live := make([]operation, 0, len(ops))
		for _, o := range ops {
			if !o.remove {
				live = append(live, o)
			}
		}
		return s.build(live)
	}
	filtered := make([]operation, 0, len(ops))
	shared := n.prefix
	for _, o := range ops {
		if !o.remove || strings.HasPrefix(o.path, n.prefix) {
			filtered = append(filtered, o)
			if !o.remove {
				shared = common(shared, o.path)
			}
		}
	}
	if len(filtered) == 0 {
		return n
	}
	var kids [16]*node
	if len(shared) < len(n.prefix) {
		at := len(shared)
		groups := groupOps(filtered, at)
		edge := nibble(n.prefix[at])
		kids[edge] = s.batch(n, groups[edge])
		groups[edge] = nil
		for i, g := range groups {
			if len(g) > 0 {
				kids[i] = s.batch(nil, g)
			}
		}
	} else if n.key != "" {
		if len(filtered) != 1 || filtered[0].key != n.key {
			panic("leaf group")
		}
		o := filtered[0]
		if o.remove {
			return nil
		}
		if n.value == o.value {
			return n
		}
		return s.leaf(o)
	} else {
		shared = n.prefix
		groups := groupOps(filtered, len(shared))
		for _, c := range n.kids {
			kids[c.edge] = c.node
		}
		changed := false
		for i, g := range groups {
			if len(g) > 0 {
				old := kids[i]
				kids[i] = s.batch(old, g)
				changed = changed || kids[i] != old
			}
		}
		if !changed {
			return n
		}
	}
	return s.branch(shared, kids)
}
func (s *sidecar) apply(ops []operation) error {
	// Keys are canonical prefix-free for this research profile only.
	ops = slices.Clone(ops)
	slices.SortFunc(ops, func(a, b operation) int { return strings.Compare(a.key, b.key) })
	for i, o := range ops {
		if len(o.key) < 2 || o.key[len(o.key)-1] != 0 || strings.ContainsRune(o.key[:len(o.key)-1], 0) || len(o.key) > 32767 || i > 0 && ops[i-1].key == o.key {
			return fmt.Errorf("noncanonical or duplicate key")
		}
	}
	s.encoded = 0
	s.encodedBytes = 0
	s.root = s.batch(s.root, ops)
	return nil
}

type receipt struct {
	nodes          int
	bytes          int64
	discarded      int
	discardedBytes int64
}

func (s *sidecar) commit() (receipt, error) {
	var r receipt
	seen := map[digest]*node{}
	var visit func(*node) error
	visit = func(n *node) error {
		if n == nil || s.published[n.hash] != nil || seen[n.hash] != nil {
			return nil
		}
		if s.staged[n.hash] != n || sha256.Sum256(n.wire) != n.hash {
			return fmt.Errorf("stage identity")
		}
		seen[n.hash] = n
		r.nodes++
		r.bytes += int64(len(n.wire))
		for _, c := range n.kids {
			if e := visit(c.node); e != nil {
				return e
			}
		}
		return nil
	}
	if e := visit(s.root); e != nil {
		return r, e
	}
	for h, n := range s.staged {
		if seen[h] == nil {
			r.discarded++
			r.discardedBytes += int64(len(n.wire))
		}
	}
	for h, n := range seen {
		s.published[h] = n
	}
	clear(s.staged)
	return r, nil
}
func (s *sidecar) verify() (map[digest]*node, map[string]digest, int64, error) {
	seen := map[digest]*node{}
	leaves := map[string]digest{}
	var total int64
	var walk func(*node) error
	walk = func(n *node) error {
		if n == nil || seen[n.hash] != nil {
			return nil
		}
		if s.published[n.hash] != n || sha256.Sum256(n.wire) != n.hash {
			return fmt.Errorf("published node identity")
		}
		seen[n.hash] = n
		total += int64(len(n.wire))
		if n.key != "" {
			leaves[n.key] = n.value
		} else {
			if len(n.kids) < 2 {
				return fmt.Errorf("noncanonical branch")
			}
			for i, c := range n.kids {
				if i > 0 && n.kids[i-1].edge >= c.edge || !strings.HasPrefix(c.node.prefix, n.prefix+string("0123456789abcdef"[c.edge])) {
					return fmt.Errorf("child geometry")
				}
				if e := walk(c.node); e != nil {
					return e
				}
			}
		}
		return nil
	}
	e := walk(s.root)
	return seen, leaves, total, e
}
