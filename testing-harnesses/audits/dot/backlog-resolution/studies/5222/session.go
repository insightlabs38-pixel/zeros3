package sidecar

import (
	"container/list"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
)

type shadowItem5222 struct {
	h      digest
	charge int
}
type shadow5222 struct {
	cap, used int
	m         map[digest]*list.Element
	l         *list.List
}

func newShadow5222(capacity int) *shadow5222 {
	return &shadow5222{cap: capacity, m: map[digest]*list.Element{}, l: list.New()}
}
func (c *shadow5222) known() map[digest]bool {
	out := map[digest]bool{}
	for h := range c.m {
		out[h] = true
	}
	return out
}
func (c *shadow5222) admit(h digest, n int) {
	if e := c.m[h]; e != nil {
		c.l.MoveToFront(e)
		return
	}
	charge := n + 64
	if charge > c.cap {
		return
	}
	for c.used+charge > c.cap && c.l.Len() > 0 {
		e := c.l.Back()
		v := e.Value.(shadowItem5222)
		c.used -= v.charge
		delete(c.m, v.h)
		c.l.Remove(e)
	}
	c.m[h] = c.l.PushFront(shadowItem5222{h, charge})
	c.used += charge
}

type sessionAck5222 struct {
	Seq  uint64
	Hash digest
}

func encodeAck5222(a sessionAck5222) []byte {
	b := binary.LittleEndian.AppendUint64(nil, a.Seq)
	return append(b, a.Hash[:]...)
}
func decodeAck5222(b []byte) (sessionAck5222, error) {
	var a sessionAck5222
	if len(b) != 40 {
		return a, fmt.Errorf("ack framing")
	}
	a.Seq = binary.LittleEndian.Uint64(b)
	copy(a.Hash[:], b[8:])
	return a, nil
}

type pending5222 struct {
	seq     uint64
	frame   []byte
	hash    digest
	nodes   [][]byte
	request []byte
}
type sendSession5222 struct {
	epoch, seq uint64
	cache      *shadow5222
	pending    *pending5222
}
type recvSession5222 struct {
	epoch, seq uint64
	cache      *proofCache5221
	last       sessionAck5222
}

func request5222(root digest, lo, hi string) []byte {
	b := append([]byte("ZRQ1"), root[:]...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(lo)))
	b = append(b, lo...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(hi)))
	return append(b, hi...)
}
func sessionDigest5222(frame, request []byte) digest {
	h := sha256.New()
	h.Write(request)
	h.Write(frame)
	var d digest
	copy(d[:], h.Sum(nil))
	return d
}
func (s *sendSession5222) begin(p rangeProof5216, lo, hi string) ([]byte, []byte, error) {
	if s.pending != nil {
		return nil, nil, fmt.Errorf("ack pending")
	}
	if s.seq == ^uint64(0) {
		return nil, nil, fmt.Errorf("sequence exhausted")
	}
	n := s.seq + 1
	frame := binary.LittleEndian.AppendUint64(nil, s.epoch)
	frame = binary.LittleEndian.AppendUint64(frame, n)
	frame = append(frame, compactProof5221(p, s.cache.known())...)
	req := request5222(p.Root, lo, hi)
	nodes := make([][]byte, len(p.Nodes))
	for i, b := range p.Nodes {
		nodes[i] = slices.Clone(b)
	}
	s.pending = &pending5222{n, slices.Clone(frame), sessionDigest5222(frame, req), nodes, slices.Clone(req)}
	return frame, req, nil
}
func (s *sendSession5222) retry() ([]byte, []byte, error) {
	if s.pending == nil {
		return nil, nil, fmt.Errorf("no pending proof")
	}
	return slices.Clone(s.pending.frame), slices.Clone(s.pending.request), nil
}
func (s *sendSession5222) ack(a sessionAck5222) error {
	p := s.pending
	if p == nil || a.Seq != p.seq || a.Hash != p.hash {
		return fmt.Errorf("ack mismatch")
	}
	for _, n := range p.nodes {
		s.cache.admit(sha256.Sum256(n), len(n))
	}
	s.seq = p.seq
	s.pending = nil
	return nil
}
func (r *recvSession5222) receive(frame, request []byte, root digest, lo, hi string) ([]rangeRow5216, sessionAck5222, bool, error) {
	bad := fmt.Errorf("session request or sequence mismatch")
	if !slices.Equal(request, request5222(root, lo, hi)) || len(frame) < 56 || binary.LittleEndian.Uint64(frame[:8]) != r.epoch {
		return nil, sessionAck5222{}, false, bad
	}
	seq := binary.LittleEndian.Uint64(frame[8:16])
	hash := sessionDigest5222(frame, request)
	if seq == r.seq && seq != 0 && r.last.Hash == hash {
		return nil, r.last, true, nil
	}
	if r.seq == ^uint64(0) || seq != r.seq+1 {
		return nil, sessionAck5222{}, false, bad
	}
	rows, _, e := r.cache.verify(frame[16:], root, lo, hi, 8<<20, 8<<20, 100000)
	if e != nil {
		return nil, sessionAck5222{}, false, e
	}
	r.seq = seq
	r.last = sessionAck5222{seq, hash}
	return rows, r.last, false, nil
}
func newSessions5222(epoch uint64, cap int) (*sendSession5222, *recvSession5222) {
	return &sendSession5222{epoch: epoch, cache: newShadow5222(cap)}, &recvSession5222{epoch: epoch, cache: newProofCache5221(cap)}
}
func synchronized5222(s *sendSession5222, r *recvSession5222) bool {
	if s.epoch != r.epoch || s.seq != r.seq || s.pending != nil || s.cache.used != r.cache.used || len(s.cache.m) != len(r.cache.m) {
		return false
	}
	a, b := s.cache.l.Front(), r.cache.l.Front()
	for a != nil && b != nil {
		v := a.Value.(shadowItem5222)
		p := b.Value.(cacheEntry5221)
		if v.h != p.hash || v.charge != len(p.wire)+64 {
			return false
		}
		a, b = a.Next(), b.Next()
	}
	return a == nil && b == nil
}
