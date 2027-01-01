package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"unicode/utf8"
)

type selector struct {
	lookup map[string]int
	keys   []string
	tokens [][]byte
	vals   [][]byte
	out    []byte
}

func newSelector(keys []string) *selector {
	s := &selector{lookup: map[string]int{}, keys: slices.Clone(keys), vals: make([][]byte, len(keys))}
	slices.Sort(s.keys)
	for i, k := range s.keys {
		s.lookup[k] = i
		b, _ := json.Marshal(k)
		s.tokens = append(s.tokens, append(b, ':'))
	}
	return s
}
func (s *selector) selectLine(b []byte) ([]byte, error) {
	if !utf8.Valid(b) || !json.Valid(b) {
		return nil, fmt.Errorf("invalid UTF8/JSON")
	}
	i := streamSpace(b, 0)
	if i == len(b) || b[i] != '{' {
		return nil, fmt.Errorf("not an object")
	}
	clear(s.vals)
	i = streamSpace(b, i+1)
	for i < len(b) && b[i] == '"' {
		end := streamValueEnd(b, i)
		key := b[i+1 : end-1]
		if !streamPlain(key) {
			m, e := rawMap(b)
			if e != nil {
				return nil, e
			}
			for j, k := range s.keys {
				s.vals[j] = m[k]
			}
			break
		}
		i = streamSpace(b, end)
		i = streamSpace(b, i+1)
		end = streamValueEnd(b, i)
		if j, ok := s.lookup[string(key)]; ok {
			s.vals[j] = b[i:end]
		}
		i = streamSpace(b, end)
		if i < len(b) && b[i] == ',' {
			i = streamSpace(b, i+1)
		}
	}
	s.out = append(s.out[:0], '{')
	for j, v := range s.vals {
		if v == nil {
			continue
		}
		if len(s.out) > 1 {
			s.out = append(s.out, ',')
		}
		s.out = append(s.out, s.tokens[j]...)
		s.out = append(s.out, v...)
	}
	s.out = append(s.out, '}', '\n')
	clear(s.vals) // do not retain prior oversized input lines
	return s.out, nil
}
func rawMap(b []byte) (map[string]json.RawMessage, error) {
	var m map[string]json.RawMessage
	if !utf8.Valid(b) || len(bytes.TrimSpace(b)) == 0 || bytes.TrimSpace(b)[0] != '{' {
		return nil, fmt.Errorf("not valid UTF-8 JSON object")
	}
	if e := json.Unmarshal(b, &m); e != nil {
		return nil, e
	}
	return m, nil
}
