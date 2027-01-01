package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"

	"time"
	"unicode/utf8"
)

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
func project(b []byte, keys []string, fast bool) ([]byte, error) {
	if !utf8.Valid(b) || len(bytes.TrimSpace(b)) == 0 || bytes.TrimSpace(b)[0] != '{' {
		return nil, fmt.Errorf("not valid UTF-8 JSON object")
	}
	if fast && !json.Valid(b) {
		return nil, fmt.Errorf("invalid JSON")
	}
	var m map[string]json.RawMessage
	var e error
	if !fast {
		m, e = rawMap(b)
		if e != nil {
			return nil, e
		}
	}
	out := []byte("{")
	for _, key := range keys {
		var v []byte
		if fast && m == nil {
			var ok bool
			v, ok = streamMember(b, key)
			if !ok {
				m, e = rawMap(b)
				if e != nil {
					return nil, e
				}
				v = m[key]
			}
		} else {
			v = m[key]
		}
		if v == nil {
			continue
		}
		if len(out) > 1 {
			out = append(out, ',')
		}
		// Keys are canonical JSON strings, values retain exact raw lexemes.
		k, _ := json.Marshal(key)
		out = append(append(append(out, k...), ':'), v...)
	}
	return append(out, '}', '\n'), nil
}
func oldRun(path, out string, keys []string, fast bool) (int, int64, [32]byte, int64, time.Duration, error) {
	f, e := os.Open(path)
	if e != nil {
		return 0, 0, [32]byte{}, 0, 0, e
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		return 0, 0, [32]byte{}, 0, 0, e
	}
	defer z.Close()
	dest, e := os.Create(out)
	if e != nil {
		return 0, 0, [32]byte{}, 0, 0, e
	}
	defer dest.Close()
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	start := time.Now()
	h := sha256.New()
	w := bufio.NewWriterSize(io.MultiWriter(dest, h), 64<<10)
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	rows := 0
	var n int64
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		q, e := project(line, keys, fast)
		if e != nil {
			return rows, n, [32]byte{}, 0, 0, e
		}
		k, e := w.Write(q)
		if e != nil || k != len(q) {
			return rows, n, [32]byte{}, 0, 0, fmt.Errorf("output")
		}
		rows++
		n += int64(k)
	}
	if e = sc.Err(); e != nil {
		return rows, n, [32]byte{}, 0, 0, e
	}
	if e = w.Flush(); e != nil {
		return rows, n, [32]byte{}, 0, 0, e
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&b)
	return rows, n, [32]byte(h.Sum(nil)), int64(b.TotalAlloc - a.TotalAlloc), elapsed, nil
}
