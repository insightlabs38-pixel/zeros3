package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"
)

func streamCPU1157() int64 {
	var x syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &x); e != nil {
		panic(e)
	}
	return int64(x.Utime.Sec+x.Stime.Sec)*1e9 + int64(x.Utime.Usec+x.Stime.Usec)*1000
}
func jsonPair1157Shared(b []byte, tpath, spath []string) ([]byte, []byte) {
	for len(tpath) > 0 && len(spath) > 0 {
		var o map[string]json.RawMessage
		if json.Unmarshal(b, &o) != nil {
			return nil, nil
		}
		if tpath[0] != spath[0] {
			a := streamJSON(o[tpath[0]], tpath[1:])
			if a == nil {
				return nil, nil
			}
			return a, streamJSON(o[spath[0]], spath[1:])
		}
		b = o[tpath[0]]
		if b == nil {
			return nil, nil
		}
		tpath, spath = tpath[1:], spath[1:]
	}
	a := streamJSON(b, tpath)
	if a == nil {
		return nil, nil
	}
	return a, streamJSON(b, spath)
}

// Validated selective lexical traversal. encoding/json remains the syntax
// authority; this reference only skips values already validated by json.Valid.
func jsonSpace1157(b []byte, i int) int {
	for i < len(b) && (b[i] == ' ' || b[i] == '\t' || b[i] == '\n' || b[i] == '\r') {
		i++
	}
	return i
}
func jsonStringEnd1157(b []byte, i int) (int, bool) {
	if i >= len(b) || b[i] != '"' {
		return 0, false
	}
	for i++; i < len(b); i++ {
		switch b[i] {
		case '\\':
			i++
		case '"':
			return i + 1, true
		}
	}
	return 0, false
}
func jsonValueEnd1157(b []byte, i int) (int, bool) {
	i = jsonSpace1157(b, i)
	if i >= len(b) {
		return 0, false
	}
	if b[i] == '"' {
		return jsonStringEnd1157(b, i)
	}
	if b[i] == '{' || b[i] == '[' {
		depth := 1
		for j := i + 1; j < len(b); {
			switch b[j] {
			case '"':
				var ok bool
				j, ok = jsonStringEnd1157(b, j)
				if !ok {
					return 0, false
				}
			case '{', '[':
				depth++
				j++
			case '}', ']':
				depth--
				j++
				if depth == 0 {
					return j, true
				}
			default:
				j++
			}
		}
		return 0, false
	}
	j := i
	for j < len(b) {
		switch b[j] {
		case ' ', '\t', '\n', '\r', ',', '}', ']':
			return j, j > i
		}
		j++
	}
	return j, j > i
}
func jsonSelect1157(b []byte, i int, t, s []string) (a, c []byte, end int, ok bool) {
	i = jsonSpace1157(b, i)
	if i >= len(b) {
		return nil, nil, 0, false
	}
	if t == nil && s == nil {
		end, ok = jsonValueEnd1157(b, i)
		return
	}
	if t != nil && len(t) == 0 || s != nil && len(s) == 0 {
		end, ok = jsonValueEnd1157(b, i)
		if !ok {
			return
		}
		raw := bytes.Clone(b[i:end])
		if t != nil {
			a = streamJSON(raw, t)
		}
		if s != nil {
			c = streamJSON(raw, s)
		}
		return
	}
	if b[i] != '{' {
		end, ok = jsonValueEnd1157(b, i)
		return
	}
	i++
	for {
		i = jsonSpace1157(b, i)
		if i >= len(b) {
			return nil, nil, 0, false
		}
		if b[i] == '}' {
			return a, c, i + 1, true
		}
		j, valid := jsonStringEnd1157(b, i)
		if !valid {
			return nil, nil, 0, false
		}
		key := b[i+1 : j-1]
		var name string
		if bytes.IndexByte(key, '\\') >= 0 || !utf8.Valid(key) {
			if e := json.Unmarshal(b[i:j], &name); e != nil {
				return nil, nil, 0, false
			}
		} else {
			name = string(key)
		}
		i = jsonSpace1157(b, j)
		if i >= len(b) || b[i] != ':' {
			return nil, nil, 0, false
		}
		i++
		var x, y []string
		if len(t) > 0 && name == t[0] {
			x = t[1:]
		}
		if len(s) > 0 && name == s[0] {
			y = s[1:]
		}
		u, v, k, valid := jsonSelect1157(b, i, x, y)
		if !valid {
			return nil, nil, 0, false
		}
		if x != nil {
			a = u
		}
		if y != nil {
			c = v
		}
		i = jsonSpace1157(b, k)
		if i >= len(b) {
			return nil, nil, 0, false
		}
		if b[i] == '}' {
			return a, c, i + 1, true
		}
		if b[i] != ',' {
			return nil, nil, 0, false
		}
		i++
	}
}
func jsonPair1157Selective(b []byte, t, s []string) ([]byte, []byte) {
	if !json.Valid(b) {
		return jsonPair1157Shared(b, t, s)
	}
	a, c, end, ok := jsonSelect1157(b, 0, t, s)
	if !ok || jsonSpace1157(b, end) != len(b) {
		return jsonPair1157Shared(b, t, s)
	}
	if a == nil {
		return nil, nil
	}
	return a, c
}
func (p *streamParser) line1157(b []byte, mode int) (m streamMark, ok bool) {
	if mode == 0 {
		return p.line(b)
	}
	var ts []byte
	if mode == 1 {
		ts, m.series = jsonPair1157Shared(b, p.tpath, p.spath)
	} else {
		ts, m.series = jsonPair1157Selective(b, p.tpath, p.spath)
	}
	if ts == nil {
		return streamMark{}, false
	}
	m.series = m.series[:min(len(m.series), streamMaxSeries)]
	m.time, m.set = streamTime(ts, p.rule.TimeFormat)
	return m, m.set
}

type streamIndex1157 struct {
	*streamIndexer
	mode int
}

func (x *streamIndex1157) add(b []byte) {
	for len(b) > 0 {
		n := bytes.IndexByte(b, '\n') + 1
		if n == 0 {
			n = len(b)
		}
		line := b[:n]
		b = b[n:]
		m, ok := x.p.line1157(bytes.TrimSuffix(line, []byte("\n")), x.mode)
		switch {
		case ok:
			m.series = bytes.Clone(m.series)
			x.mark = m
			x.cur.records++
			x.note(m)
		case !x.mark.set:
			x.cur.undated = true
		case len(x.buf) == 0:
			x.cur.begin = x.mark
			x.note(x.mark)
		}
		if x.buf = append(x.buf, line...); int64(len(x.buf)) >= x.blockSize {
			x.endBlock()
		}
	}
}
func TestBacklogStreamJSON1157Pair(t *testing.T) {
	data := []string{`{"t":1,"s":"A","m":{"t":2,"s":"B"}}`, `{"t":"1","s":"a\u263a","m":{"t":null,"s":true}}`, `{"t":1,"t":2,"s":"","m":{"t":3,"s":[1,2]}}`, `{"t":null,"s":"present"}`, `{"s":"missing"}`, `{"t":2}`, `{"m":{"t":1},"m":{},"t":2,"s":{"key":4}}`, `{"m":{"t":1,"s":null},"t":[1,2],"s":false}`}
	paths := []string{"t", "s", "m", "m.t", "m.s", "missing", "m.missing"}
	for _, b := range data {
		for _, a := range paths {
			for _, z := range paths {
				p, e := newStreamParser(streamRule{Time: a, Series: z, TimeFormat: "unix"})
				if e != nil {
					t.Fatal(e)
				}
				m, ok := p.line1157([]byte(b), 0)
				for mode := 1; mode <= 2; mode++ {
					n, yes := p.line1157([]byte(b), mode)
					if ok != yes || !reflect.DeepEqual(m, n) {
						t.Fatal("exact parser mark", mode, a, z)
					}
				}
			}
		}
	}
}
func TestBacklogStreamJSON1157Random(t *testing.T) {
	rng := rand.New(rand.NewPCG(1157, 1))
	for range 3000 {
		obj := map[string]any{"t": rng.IntN(100000), "s": fmt.Sprintf("λ-%d", rng.IntN(512)), "m": map[string]any{"t": rng.IntN(100000), "s": []any{rng.IntN(1000), "escaped\\quote\""}}, "junk": []any{map[string]any{"xx": "a"}, true, nil}}
		b, e := json.Marshal(obj)
		if e != nil {
			t.Fatal(e)
		}
		for _, q := range [][2]string{{"t", "s"}, {"m.t", "m.s"}, {"t", "m.s"}, {"m", "m.t"}, {"m.t", "m"}, {"missing", "s"}} {
			p, e := newStreamParser(streamRule{Time: q[0], Series: q[1], TimeFormat: "unix"})
			if e != nil {
				t.Fatal(e)
			}
			a, ok := p.line1157(b, 0)
			z, yes := p.line1157(b, 2)
			if ok != yes || !reflect.DeepEqual(a, z) {
				t.Fatal("valid randomized parity")
			}
		}
	}
}

func TestBacklogStreamJSON1157Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1157_ROOT")
	cases := []struct {
		name, path, sha, tp, sp string
		zip                     bool
	}{
		{"actual-tenant", "weightedplace1036-study/chunks-ho-tenants.jsonl.gz", "7022e204078aa0db9140b262fff68b70005169c0a5408d7b2fe90ce64c9f38dd", "v", "b", true},
		{"actual-branch", "weightedplace1036-study/chunks-ho-branches.jsonl.gz", "c0032a3b39ffd706820c8d19a0c6bc08a5687fe6e24f3220e59aef385af6bfeb", "v", "b", true},
		{"actual-lifetime", "lifetime1035-study/derived/trace.jsonl", "4c1f796e425b46ab75f1df19c58676a2f0a1a98d3ca7b0f2be3cfd03db63a09b", "t", "step", false}}
	for _, c := range cases {
		for _, nested := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/nested=%t", c.name, nested), func(t *testing.T) {
				data, e := os.ReadFile(filepath.Join(root, c.path))
				if e != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != c.sha {
					t.Fatal("source", e)
				}
				if c.zip {
					r, e := gzip.NewReader(bytes.NewReader(data))
					if e != nil {
						t.Fatal(e)
					}
					data, e = io.ReadAll(r)
					ce := r.Close()
					if e != nil || ce != nil {
						t.Fatal(e, ce)
					}
				}
				tp, sp := c.tp, c.sp
				if nested {
					var w []byte
					for _, l := range bytes.Split(data, []byte("\n")) {
						if len(l) > 0 {
							w = append(w, []byte(`{"event":`)...)
							w = append(w, l...)
							w = append(w, '}', '\n')
						}
					}
					data = w
					tp, sp = "event."+tp, "event."+sp
				}
				p, e := newStreamParser(streamRule{Time: tp, Series: sp, TimeFormat: "unix"})
				if e != nil {
					t.Fatal(e)
				}
				valid := 0
				for _, l := range bytes.Split(data, []byte("\n")) {
					if len(l) == 0 {
						continue
					}
					a, ok := p.line1157(l, 0)
					if ok {
						valid++
					}
					for mode := 1; mode <= 2; mode++ {
						b, yes := p.line1157(l, mode)
						if ok != yes || !reflect.DeepEqual(a, b) {
							t.Fatal("actual mark parity", mode)
						}
					}
				}
				if valid == 0 {
					t.Fatal("no valid actual records")
				}
				h := streamHeader{Version: streamCatalogVersion, ID: "json1157", Rule: p.rule, Segment: 64 << 20, Block: 64 << 10}
				run := func(mode int) *streamIndexer {
					x := h.indexer(p, 0, streamMark{})
					if mode == 0 {
						x.add(data)
					} else {
						(&streamIndex1157{x, mode}).add(data)
					}
					x.finish()
					return x
				}
				a := run(0)
				for mode := 1; mode <= 2; mode++ {
					b := run(mode)
					if !bytes.Equal(bytes.Join(a.frames, nil), bytes.Join(b.frames, nil)) || a.chain != b.chain || !reflect.DeepEqual(a.spans, b.spans) {
						t.Fatal("exact native index", mode)
					}
				}
				for rot := range 3 {
					for arm := range 3 {
						mode := (rot + arm) % 3
						runtime.GC()
						var b, a runtime.MemStats
						runtime.ReadMemStats(&b)
						cpu := streamCPU1157()
						at := time.Now()
						for range 3 {
							_ = run(mode)
						}
						wall := time.Since(at)
						used := streamCPU1157() - cpu
						runtime.ReadMemStats(&a)
						t.Logf("streamjson1157 native=%s nested=%t mode=%d round=%d records=%d reps=3 alloc=%d ns=%d cpu=%d", c.name, nested, mode, rot, valid, a.TotalAlloc-b.TotalAlloc, wall.Nanoseconds(), used)
					}
				}
			})
		}
	}
}
