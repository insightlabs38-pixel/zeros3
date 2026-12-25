package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"sort"
	"strings"
)

type repMerkleBuilder struct {
	hash  func([]byte) []byte
	nodes [][]byte
	ids   map[string][]byte
}

func (mb *repMerkleBuilder) leaf(keys []uint64, val func(uint64) []byte) string {
	p := []byte{0x01, 0x00}
	p = binary.AppendUvarint(p, uint64(len(keys)))
	for _, k := range keys {
		v := val(k)
		p = binary.BigEndian.AppendUint64(p, k)
		p = binary.AppendUvarint(p, uint64(len(v)))
		p = append(p, v...)
	}
	return mb.add(p)
}

func (mb *repMerkleBuilder) add(p []byte) string {
	id := string(mb.hash(p))
	if _, ok := mb.ids[id]; !ok {
		mb.ids[id] = p
	}
	return id
}

func (mb *repMerkleBuilder) build(keys []uint64, shift uint, val func(uint64) []byte) string {
	if len(keys) <= 8 || shift == 0 {
		return mb.leaf(keys, val)
	}
	shift -= 4
	var kids [16][]uint64
	for _, k := range keys {
		kids[(k>>shift)&0xf] = append(kids[(k>>shift)&0xf], k)
	}
	p := []byte{0x02, 0x00}
	var bm uint16
	var body []byte
	for i := range kids {
		if len(kids[i]) == 0 {
			continue
		}
		bm |= 1 << uint(i)
		id := mb.build(kids[i], shift, val)
		body = binary.AppendUvarint(body, uint64(len(id)))
		body = append(body, id...)
	}
	p = binary.BigEndian.AppendUint16(p, bm)
	return mb.add(append(p, body...))
}

// repTestMerkleSnapshot returns the exact snapshot archive for the key set.
func repTestMerkleSnapshot(hashTag byte, keys []uint64, version map[uint64]int) []byte {
	mb := &repMerkleBuilder{ids: map[string][]byte{}, hash: merkleHashes[hashTag].sum}
	val := func(k uint64) []byte {
		return []byte(fmt.Sprintf("value-%d-v%d-%s", k, version[k], strings.Repeat("x", int(k%37))))
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	root := mb.build(keys, 64, val)
	var out bytes.Buffer
	st := repTestMStore{mb}
	if err := merkleSnapshot(st, root, &out); err != nil {
		panic(err)
	}
	return out.Bytes()
}

type repTestMStore struct{ mb *repMerkleBuilder }

func (s repTestMStore) get(id string) ([]byte, []string, error) {
	p, ok := s.mb.ids[id]
	if !ok {
		return nil, nil, errRepMissing
	}
	kids, err := merkleKids(p)
	return p, kids, err
}

// Original test-only convenience API; production uses the same native ingest/commit.
func (s *Store) PutObject(bucket, key string, body []byte, contentType string, metadata map[string]string) (*objectEntry, error) {
	defer s.beginOp()()
	if e := s.HeadBucket(bucket); e != nil {
		return nil, e
	}
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if e != nil {
		return nil, e
	}
	return s.commitIngested(bucket, key, ing, contentType, metadata, putCondition{})
}
