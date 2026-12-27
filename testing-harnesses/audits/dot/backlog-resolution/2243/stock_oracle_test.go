package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type splitConsume2243 struct {
	p         ConsumeProgress
	path      [3][]string // key, id, time
	del       []string
	delVal    string
	shards    []map[string]*consumeEntry
	ids       []map[string]bool
	order     [][]string // of ids, as applied
	added     []int      // of order, ids since the last generation
	loaded    []bool
	idsLoaded []bool
	loadPart  func(int, bool) ([]byte, error)
	dirty     []bool // entries changed
	newIDs    []bool
	size      []int64 // of a shard's files, about
	load      func(shard int) (entries, ids []byte, err error)
	keys      int64
}

func newSplitConsume2243(p ConsumeProgress, load func(int) ([]byte, []byte, error)) (*splitConsume2243, error) {
	if err := p.Rule.check(); err != nil {
		return nil, err
	}
	if p.Shards < 1 || p.Shards > consumeShards {
		return nil, errors.New("consume: 1 to 256 shards")
	}
	s := &splitConsume2243{p: p, load: load}
	split := func(f string) []string {
		if f == "" {
			return nil
		}
		return strings.Split(f, ".")
	}
	s.path = [3][]string{split(p.Rule.Key), split(p.Rule.ID), split(p.Rule.Time)}
	if f, v, ok := strings.Cut(p.Rule.Delete, "="); ok {
		s.del, s.delVal = split(f), v
	}
	s.shards, s.ids = make([]map[string]*consumeEntry, p.Shards), make([]map[string]bool, p.Shards)
	s.order, s.added = make([][]string, p.Shards), make([]int, p.Shards)
	s.loaded, s.dirty, s.newIDs, s.size = make([]bool, p.Shards), make([]bool, p.Shards), make([]bool, p.Shards), make([]int64, p.Shards)
	s.idsLoaded = make([]bool, p.Shards)
	s.keys = p.Counts.Keys
	return s, nil
}

func (s *splitConsume2243) shard(key string) int {
	h := sha256.Sum256([]byte(key))
	return int(h[0]) % s.p.Shards
}

func (s *splitConsume2243) get(i int) error {
	if err := s.getState(i); err != nil {
		return err
	}
	return s.getIDs(i)
}
func (s *splitConsume2243) getState(i int) error {
	if s.loaded[i] {
		return nil
	}
	var b []byte
	var err error
	if s.loadPart != nil {
		b, err = s.loadPart(i, false)
	} else if s.load != nil {
		b, _, err = s.load(i)
	}
	if err != nil {
		return err
	}
	ents := map[string]*consumeEntry{}
	for n, line := range bytes.Split(b, []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		e := &consumeEntry{}
		if err := json.Unmarshal(line, e); err != nil {
			return fmt.Errorf("consume: shard %02x, line %d: %w", i, n+1, err)
		}
		ents[e.K] = e
	}
	s.shards[i], s.size[i], s.loaded[i] = ents, int64(len(b)), true
	return nil
}
func (s *splitConsume2243) getIDs(i int) error {
	if s.idsLoaded[i] {
		return nil
	}
	var b []byte
	var err error
	if s.loadPart != nil {
		b, err = s.loadPart(i, true)
	} else if s.load != nil {
		_, b, err = s.load(i)
	}
	if err != nil {
		return err
	}
	ids := map[string]bool{}
	var order []string
	for _, id := range strings.Split(string(b), "\n") {
		if id != "" {
			ids[id] = true
			order = append(order, id)
		}
	}
	s.ids[i], s.order[i], s.added[i], s.idsLoaded[i] = ids, order, len(order), true
	return nil
}

// apply takes one whole line, without its newline, at offset off.
func (s *splitConsume2243) apply(off int64, line []byte) error {
	c := &s.p.Counts
	c.Lines++
	if len(bytes.TrimSpace(line)) == 0 || !json.Valid(line) {
		c.Skipped++
		return nil
	}
	key, ok := consumeValue(line, s.path[0])
	if !ok {
		c.Skipped++
		return nil
	}
	if s.path[1] != nil {
		if id, ok := consumeValue(line, s.path[1]); ok {
			i := s.shard(id)
			if err := s.getIDs(i); err != nil {
				return err
			}
			if s.ids[i][id] {
				c.Duplicates++
				return nil
			}
			s.ids[i][id], s.order[i], s.newIDs[i] = true, append(s.order[i], id), true
		}
	}
	e := &consumeEntry{K: key, O: off}
	if s.path[2] != nil {
		if v, ok := consumeValue(line, s.path[2]); ok {
			if t, ok := streamTime([]byte(v), s.p.Rule.TimeFormat); ok {
				e.T = &t
			}
		}
	}
	if s.del != nil {
		if v, ok := consumeValue(line, s.del); ok && v == s.delVal {
			e.D = true
		}
	}
	if !e.D {
		e.V = json.RawMessage(slices.Clone(line))
	}
	return s.put(e)
}

// put makes e the entry of its key, unless the rule's order keeps the one there.
func (s *splitConsume2243) put(e *consumeEntry) error {
	c, key := &s.p.Counts, e.K
	i := s.shard(key)
	if err := s.getState(i); err != nil {
		return err
	}
	old := s.shards[i][key]
	if old != nil && old.T != nil && (e.T == nil || *e.T < *old.T) {
		if c.Late++; s.p.Rule.Order == "time" {
			return nil
		}
	}
	switch {
	case old == nil || old.D:
		if !e.D {
			s.keys++
		}
	case e.D:
		s.keys--
	}
	if e.D {
		c.Deletes++
	} else {
		c.Applied++
	}
	if old != nil {
		s.size[i] -= int64(len(old.K) + len(old.V) + 40)
	}
	s.shards[i][key], s.dirty[i], s.size[i] = e, true, s.size[i]+int64(len(e.K)+len(e.V)+40)
	c.Keys = s.keys
	return nil
}

// files is the content of the dirty shards (all with every set), by path in the tree, and what to append to files of IDs.
func (s *splitConsume2243) files(every bool) (put, add map[string][]byte, err error) {
	put, add = map[string][]byte{}, map[string][]byte{}
	for i := range s.shards {
		if !every && !s.dirty[i] && !s.newIDs[i] {
			continue
		}
		if every || s.dirty[i] {
			if err := s.getState(i); err != nil {
				return nil, nil, err
			}
			keys := slices.Sorted(maps.Keys(s.shards[i]))
			var b []byte
			for _, k := range keys {
				line, err := json.Marshal(s.shards[i][k])
				if err != nil {
					return nil, nil, err
				}
				b = append(append(b, line...), '\n')
			}
			put[fmt.Sprintf("state/%02x.jsonl", i)] = b
		}
		if s.path[1] == nil || !every && !s.newIDs[i] {
			continue
		}
		if err := s.getIDs(i); err != nil {
			return nil, nil, err
		}
		from := s.added[i]
		if every {
			from = 0
		}
		var t []byte
		for _, id := range s.order[i][from:] {
			t = append(append(t, id...), '\n')
		}
		if name := fmt.Sprintf("ids/%02x.txt", i); every || from == 0 {
			put[name] = t
		} else if len(t) > 0 {
			add[name] = t
		}
	}
	return put, add, nil
}

// pending is about what the next generation sends.
func (s *splitConsume2243) pending() (n int64) {
	for i, d := range s.dirty {
		if d {
			n += s.size[i]
		}
		if s.newIDs[i] {
			n += 64 * int64(len(s.order[i])-s.added[i])
		}
	}
	return n
}

// published says that what files gave is in a generation.
func (s *splitConsume2243) published() {
	clear(s.dirty)
	clear(s.newIDs)
	for i := range s.order {
		s.added[i] = len(s.order[i])
	}
}
