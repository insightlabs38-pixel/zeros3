package main

import (
	"bytes"
	"encoding/binary"
)

type pageScratch159 struct{ key, prev, payload []byte }

// checkPageRows159 shares the two row walks but keeps page structure
// precedence. An early payload error is recorded; the rest of the page
// is still checked structurally, with immutable bounded views.
func checkPageRows159(b, first, next []byte, hist bool, strs []string,
	s *pageScratch159, buckets map[string]int) (int, error) {
	p, e := nsParsePage(b)
	if e != nil {
		return 0, e
	}
	want := uint64(binary.LittleEndian.Uint32(b[len(b)-8:]))
	nr := len(p.restarts) / 4
	key, prev := s.key[:0], s.prev[:0]
	var payloadErr error
	rows, failed := 0, 0
	for pos := 0; pos < len(p.rows); rows++ {
		if rows%nsRestartEvery == 0 {
			if r := rows / nsRestartEvery; r >= nr || p.restart(r) != pos {
				return 0, errNSCorrupt
			}
			if shared, n := binary.Uvarint(p.rows[pos:]); n < 1 || shared != 0 {
				return 0, errNSCorrupt
			}
			key = key[:0]
		}
		var value []byte
		if pos, key, value, e = p.row(pos, key); e != nil {
			return 0, e
		}
		sep := bytes.IndexByte(key, 0)
		if sep < 0 || (rows == 0 && !bytes.Equal(key, first)) || (rows > 0 && bytes.Compare(prev, key) >= 0) {
			return 0, errNSCorrupt
		}
		prev = append(prev[:0], key...)
		if payloadErr != nil {
			continue
		}
		if hist {
			s.payload, payloadErr = historyRoots(value, s.payload, strs, func([]byte, [32]byte) {})
		} else {
			s.payload, _, payloadErr = objectRoot(value, s.payload[:0], strs)
			buckets[string(key[:sep])]++
		}
		if payloadErr != nil {
			failed = rows
		}
	}
	s.key, s.prev = key, prev
	if rows == 0 || uint64(rows) != want || nr != (rows+nsRestartEvery-1)/nsRestartEvery || (next != nil && bytes.Compare(prev, next) >= 0) {
		return 0, errNSCorrupt
	}
	if payloadErr != nil {
		return failed, payloadErr
	}
	return rows, nil
}
