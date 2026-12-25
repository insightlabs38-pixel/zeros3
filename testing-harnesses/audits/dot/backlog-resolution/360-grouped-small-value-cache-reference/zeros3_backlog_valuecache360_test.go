package main

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

type v360View struct {
	block, body [32]byte
	off, n      int
}
type v360CacheEntry struct {
	id [32]byte
	b  []byte
}
type v360Cache struct {
	max, bytes, peak, peakEntries int
	q                             *list.List
	m                             map[[32]byte]*list.Element
	hits, misses, decoded         int64
}

func (c *v360Cache) get(s *Store, id [32]byte) ([]byte, error) {
	if el := c.m[id]; el != nil {
		c.hits++
		c.q.MoveToFront(el)
		return el.Value.(v360CacheEntry).b, nil
	}
	c.misses++
	b, e := s.casRead(id)
	if e != nil {
		return nil, e
	}
	c.decoded += int64(len(b))
	if len(b) > c.max || c.max == 0 {
		return b, nil
	}
	for c.bytes+len(b) > c.max {
		el := c.q.Back()
		if el == nil {
			return nil, fmt.Errorf("cache charge")
		}
		v := el.Value.(v360CacheEntry)
		c.q.Remove(el)
		delete(c.m, v.id)
		c.bytes -= len(v.b)
	}
	el := c.q.PushFront(v360CacheEntry{id, b})
	c.m[id] = el
	c.bytes += len(b)
	c.peak = max(c.peak, c.bytes)
	c.peakEntries = max(c.peakEntries, len(c.m))
	return b, nil
}
func v360Make(t *testing.T, s *Store, items []ot357Item, width int) ([]v360View, int64, int, int64) {
	t.Helper()
	data := map[[32]byte][]byte{}
	var batch []compactCandidate
	put := func(b []byte) [32]byte {
		id := sha256.Sum256(b)
		if old, ok := data[id]; ok {
			if !bytes.Equal(old, b) {
				t.Fatal("digest mismatch")
			}
		} else {
			data[id] = bytes.Clone(b)
			batch = append(batch, compactCandidate{sum: id, size: int64(len(b))})
		}
		return id
	}
	type pending struct {
		body   [32]byte
		off, n int
	}
	var block []byte
	var wait []pending
	byBody := map[[32]byte]v360View{}
	seen := map[[32]byte]bool{}
	flush := func() {
		if len(block) == 0 {
			return
		}
		id := put(block)
		for _, v := range wait {
			byBody[v.body] = v360View{id, v.body, v.off, v.n}
		}
		block = nil
		wait = nil
	}
	for _, v := range items {
		if seen[v.bodySHA] {
			continue
		}
		seen[v.bodySHA] = true
		if width == 0 {
			byBody[v.bodySHA] = v360View{put(v.body), v.bodySHA, 0, len(v.body)}
			continue
		}
		if len(block)+len(v.body) > width {
			flush()
		}
		wait = append(wait, pending{v.bodySHA, len(block), len(v.body)})
		block = append(block, v.body...)
	}
	flush()
	rows := make([]v360View, len(items))
	root := binary.AppendUvarint(nil, uint64(len(items)))
	for i, v := range items {
		w, ok := byBody[v.bodySHA]
		if !ok {
			t.Fatal("exact unique body index")
		}
		rows[i] = w
		root = binary.AppendUvarint(root, uint64(len(v.key)))
		root = append(root, v.key...)
		root = append(root, w.body[:]...)
		if w.block == w.body && w.off == 0 {
			root = append(root, 0)
		} else {
			root = append(root, 1)
			root = append(root, w.block[:]...)
			root = binary.AppendUvarint(root, uint64(w.off))
		}
		root = binary.AppendUvarint(root, uint64(w.n))
	}
	rootID := put(root)
	get := func(id [32]byte) ([]byte, error) {
		b, ok := data[id]
		if !ok {
			return nil, fmt.Errorf("unknown component")
		}
		return b, nil
	}
	p, ents, e := s.stagePack(tierHot, batch, get, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
	if e != nil {
		t.Fatal(e)
	}
	info, e := s.publishPack(tierHot, p, ents)
	if e != nil {
		t.Fatal(e)
	}
	for id, b := range data {
		got, e := s.casRead(id)
		if e != nil || !bytes.Equal(got, b) {
			t.Fatal("verified exact native block", e)
		}
	}
	raw, e := s.casRead(rootID)
	if e != nil || !bytes.Equal(raw, root) {
		t.Fatal("exact directory", e)
	}
	// Independently decode persisted root, not the encoder's in-memory views.
	n, k := binary.Uvarint(raw)
	if k <= 0 || int(n) != len(items) {
		t.Fatal("directory count")
	}
	raw = raw[k:]
	decoded := make([]v360View, 0, n)
	for _, v := range items {
		sz, k := binary.Uvarint(raw)
		if k <= 0 {
			t.Fatal("key length")
		}
		raw = raw[k:]
		if sz > uint64(len(raw)) || uint64(len(raw))-sz < 33 {
			t.Fatal("directory geometry")
		}
		key := string(raw[:sz])
		if key != v.key {
			t.Fatal("exact directory key")
		}
		raw = raw[sz:]
		body := [32]byte(raw[:32])
		flag := raw[32]
		raw = raw[33:]
		block := body
		var off uint64
		switch flag {
		case 0:
		case 1:
			if len(raw) < 32 {
				t.Fatal("block identity")
			}
			block = [32]byte(raw[:32])
			raw = raw[32:]
			var k int
			off, k = binary.Uvarint(raw)
			if k <= 0 {
				t.Fatal("offset")
			}
			raw = raw[k:]
		default:
			t.Fatal("directory flag")
		}
		sz, k = binary.Uvarint(raw)
		if k <= 0 {
			t.Fatal("length")
		}
		raw = raw[k:]
		w := v360View{block, body, int(off), int(sz)}
		if w != rows[len(decoded)] {
			t.Fatal("exact encoded row")
		}
		decoded = append(decoded, w)
	}
	if len(raw) != 0 {
		t.Fatal("directory trailing")
	}
	return decoded, info.size, len(batch), int64(len(root))
}
func TestBacklogValueCache360(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, family := range []string{"cldr", "wheel"} {
		t.Run(family, func(t *testing.T) {
			items := ot357Fixture(t, root, family)
			workloads := map[string][]int{}
			for i := 0; i < len(items)*2; i++ {
				workloads["scan"] = append(workloads["scan"], i%len(items))
			}
			rng := rand.New(rand.NewPCG(360, 1))
			zipf := rand.NewZipf(rng, 1.1, 1, uint64(len(items)-1))
			for i := 0; i < 3072; i++ {
				workloads["zipf"] = append(workloads["zipf"], int(zipf.Uint64()))
				q := i % len(items)
				if i%2 == 0 {
					q = (i / 2) % 32
				}
				workloads["hot-scan"] = append(workloads["hot-scan"], q)
			}
			for _, width := range []int{0, 16 << 10, 64 << 10} {
				t.Run(fmt.Sprint(width), func(t *testing.T) {
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					rows, packed, records, dir := v360Make(t, s, items, width)
					t.Logf("family=%s group=%d complete_pack_bytes=%d native_components=%d directory_logical=%d", family, width, packed, records, dir)
					for _, work := range []string{"scan", "zipf", "hot-scan"} {
						for _, cap := range []int{0, 64 << 10, 256 << 10, 1 << 20, 4 << 20} {
							c := v360Cache{max: cap, q: list.New(), m: map[[32]byte]*list.Element{}}
							var requested int64
							at := time.Now()
							for _, i := range workloads[work] {
								w := rows[i]
								b, e := c.get(s, w.block)
								if e != nil || w.off < 0 || w.n < 0 || w.off > len(b) || w.n > len(b)-w.off {
									t.Fatal("native grouped read", e)
								}
								got := b[w.off : w.off+w.n]
								if sha256.Sum256(got) != w.body || !bytes.Equal(got, items[i].body) {
									t.Fatal("exact body in verified block")
								}
								requested += int64(w.n)
							}
							if c.peak > cap {
								t.Fatal("bounded cache")
							}
							t.Logf("family=%s group=%d workload=%s cache=%d requests=%d requested_bytes=%d decoded_on_misses=%d hits=%d misses=%d peak_decoded=%d peak_entries=%d wall=%s", family, width, work, cap, len(workloads[work]), requested, c.decoded, c.hits, c.misses, c.peak, c.peakEntries, time.Since(at))
						}
					}
				})
			}
		})
	}
}
