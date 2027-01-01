package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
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
func bench(path string, keys []string, arm int) ([32]byte, int, int64, int64, float64) {
	f, e := os.Open(path)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer z.Close()
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	h := sha256.New()
	s := newSelector(keys)
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	start := time.Now()
	rows := 0
	var n int64
	for sc.Scan() {
		raw := sc.Bytes()
		if len(raw) == 0 {
			continue
		}
		var q []byte
		if arm == 2 {
			q, e = s.selectLine(raw)
		} else {
			q, e = project(raw, keys, arm == 1)
		}
		if e != nil {
			panic(e)
		}
		h.Write(q)
		n += int64(len(q))
		rows++
	}
	if e := sc.Err(); e != nil {
		panic(e)
	}
	elapsed := float64(time.Since(start).Microseconds()) / 1000
	runtime.ReadMemStats(&b)
	return [32]byte(h.Sum(nil)), rows, n, int64(b.TotalAlloc - a.TotalAlloc), elapsed
}
func main() {
	root := os.Args[1]
	for _, d := range []struct {
		name, path string
		keys       []string
	}{
		{"pypi-one", "fixtures/pypi4979/events.jsonl.gz", []string{"project"}},
		{"pypi-seven", "fixtures/pypi4979/events.jsonl.gz", []string{"filename", "id", "key", "project", "sha256", "t", "v"}},
		{"sqlite-two", "fixtures/sqlite5003/base.jsonl.gz", []string{"key", "value"}},
		{"sidecar-two", "fixtures/sidecar5015/base.jsonl.gz", []string{"key", "value"}},
		{"wide-four", "/tmp/zs-json5066/wide.jsonl.gz", []string{"k00", "k07", "k21", "k63"}},
		{"wide-sixteen", "/tmp/zs-json5066/wide.jsonl.gz", wideKeys(16)},
		{"wide-sixtyfour", "/tmp/zs-json5066/wide.jsonl.gz", wideKeys(64)},
	} {
		slices.Sort(d.keys)
		path := d.path
		if !filepath.IsAbs(path) {
			path = filepath.Join(root, path)
		}
		var want [32]byte
		var wn int
		var wb int64
		for rep := 0; rep < 3; rep++ {
			for j := 0; j < 3; j++ {
				arm := (j + rep) % 3
				h, n, b, a, w := bench(path, d.keys, arm)
				if rep == 0 && j == 0 {
					want, wn, wb = h, n, b
				}
				if h != want || n != wn || b != wb {
					panic("mismatch")
				}
				fmt.Printf("%s rep=%d arm=%d rows=%d bytes=%d sha=%x alloc=%d wall_ms=%.3f exact=true\n", d.name, rep, arm, n, b, h, a, w)
			}
		}
	}
	keys := []string{"a", "b", "c", "λ", "\ufffd", "empty"}
	slices.Sort(keys)
	s := newSelector(keys)
	rng := rand.New(rand.NewSource(5066))
	vs := []string{"null", "-0.00012e+300", "123456789012345678901234567890", "\"a\\\"b\"", "[1,{\"nested\":null}]", "{\"x\":true}", "\"λ\"", "false"}
	ks := []string{`"a"`, `"b"`, `"c"`, `"\u0061"`, `"λ"`, `"\ud800"`, `"empty"`, `"unused"`}
	for i := 0; i < 4096; i++ {
		var p []string
		for j := 0; j < rng.Intn(30); j++ {
			p = append(p, ks[rng.Intn(len(ks))]+" : "+vs[rng.Intn(len(vs))])
		}
		b := []byte("{" + strings.Join(p, ", ") + "}")
		old, e := project(b, keys, false)
		q, f := s.selectLine(b)
		if e != nil || f != nil || !bytes.Equal(old, q) {
			panic(fmt.Sprintf("control %s, %s != %s", b, old, q))
		}
	}
	for _, b := range [][]byte{[]byte(`{"a":}`), []byte(`[1]`), {0xff}} {
		if _, e := s.selectLine(b); e == nil {
			panic("malformed accepted")
		}
	}
	fmt.Println("4096 randomized exact raw-token controls, three bad-input refusals")
}
func wideKeys(n int) []string {
	var k []string
	for i := 0; i < n; i++ {
		k = append(k, fmt.Sprintf("k%02d", i))
	}
	return k
}
