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

// Only called after the exact complete JSON validity check.
func consumeValue2781(b []byte, path []string) (string, bool) {
	v := streamJSONIn(b, path)
	if v == nil {
		return "", false
	}
	return string(v), true
}

// Keep the last occurrence of each requested top member, with the same
// complete escaped/non-ASCII name fallback as incumbent streamMember.
func selectFields2781(b []byte, paths [4][]string) (out [4][]byte, fast bool) {
	for _, p := range paths {
		if len(p) > 0 && !streamPlain([]byte(p[0])) {
			return out, false
		}
	}
	i := streamSpace(b, 0)
	if i >= len(b) || b[i] != '{' {
		return out, true
	}
	i = streamSpace(b, i+1)
	for i < len(b) && b[i] == '"' {
		end := streamValueEnd(b, i)
		key := b[i+1 : end-1]
		if !streamPlain(key) {
			return out, false
		}
		i = streamSpace(b, end)
		i = streamSpace(b, i+1)
		end = streamValueEnd(b, i)
		for j, p := range paths {
			if len(p) > 0 && string(key) == p[0] {
				out[j] = b[i:end]
			}
		}
		i = streamSpace(b, end)
		if i < len(b) && b[i] == ',' {
			i = streamSpace(b, i+1)
		}
	}
	return out, true
}
func validatedApply2781(s *consumeState, off int64, line []byte) error {
	c := &s.p.Counts
	c.Lines++
	if len(bytes.TrimSpace(line)) == 0 || !json.Valid(line) {
		c.Skipped++
		return nil
	}
	key, ok := consumeValue2781(line, s.path[0])
	if !ok {
		c.Skipped++
		return nil
	}
	if s.path[1] != nil {
		if id, ok := consumeValue2781(line, s.path[1]); ok {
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
		if v, ok := consumeValue2781(line, s.path[2]); ok {
			if t, ok := streamTime([]byte(v), s.p.Rule.TimeFormat); ok {
				e.T = &t
			}
		}
	}
	if s.del != nil {
		if v, ok := consumeValue2781(line, s.del); ok && v == s.delVal {
			e.D = true
		}
	}
	if !e.D {
		e.V = json.RawMessage(slices.Clone(line))
	}
	return s.put(e)
}
func fusedApply2781(s *consumeState, off int64, line []byte) error {
	c := &s.p.Counts
	c.Lines++
	if len(bytes.TrimSpace(line)) == 0 || !json.Valid(line) {
		c.Skipped++
		return nil
	}
	paths := [4][]string{s.path[0], s.path[1], s.path[2], s.del}
	selected, fast := selectFields2781(line, paths)
	field := func(i int) (string, bool) {
		if !fast {
			return consumeValue2781(line, paths[i])
		}
		if selected[i] == nil {
			return "", false
		}
		v := streamJSONIn(selected[i], paths[i][1:])
		if v == nil {
			return "", false
		}
		return string(v), true
	}
	key, ok := field(0)
	if !ok {
		c.Skipped++
		return nil
	}
	if s.path[1] != nil {
		if id, ok := field(1); ok {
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
		if v, ok := field(2); ok {
			if t, ok := streamTime([]byte(v), s.p.Rule.TimeFormat); ok {
				e.T = &t
			}
		}
	}
	if s.del != nil {
		if v, ok := field(3); ok && v == s.delVal {
			e.D = true
		}
	}
	if !e.D {
		e.V = json.RawMessage(slices.Clone(line))
	}
	return s.put(e)
}
