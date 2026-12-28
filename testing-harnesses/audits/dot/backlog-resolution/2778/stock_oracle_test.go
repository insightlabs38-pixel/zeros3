package main

import (
	"bytes"
	"encoding/json"
	"slices"
)

func stockConsumeApply2778(s *consumeState, off int64, line []byte) error {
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
			if err := s.get(i); err != nil {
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
