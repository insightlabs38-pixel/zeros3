package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type event5607 struct {
	a, b     uint64
	from, to int64
}

func read5607(t *testing.T, p string) []event5607 {
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	s := bufio.NewScanner(z)
	var out []event5607
	for s.Scan() {
		x := strings.Fields(s.Text())
		if len(x) != 3 {
			t.Fatal("event row")
		}
		a, e := strconv.ParseUint(x[0], 10, 64)
		b, e2 := strconv.ParseUint(x[1], 10, 64)
		v, e3 := strconv.ParseInt(x[2], 10, 64)
		if e != nil || e2 != nil || e3 != nil {
			t.Fatal("event fields", e, e2, e3)
		}
		// Preserve exact event instants; use explicit one-second interval model.
		out = append(out, event5607{a, b, v, v + 1})
		if len(out) == 8192 {
			break
		}
	}
	if s.Err() != nil || len(out) != 8192 {
		t.Fatal(s.Err(), len(out))
	}
	return out
}
func node5607(x event5607) uint64 {
	a, b := uint64(x.from)^1<<63, uint64(x.to-1)^1<<63
	if a == b {
		return a
	}
	k := bits.Len64(a^b) - 1
	return b >> k << k
}
func key5607(part string, n uint64, d int64, id uint64) string {
	return string(gphAppendID(binary.BigEndian.AppendUint64(binary.BigEndian.AppendUint64([]byte(part), n), uint64(d)^1<<63), id))
}
func rows5607(x event5607, id uint64) map[string][]byte {
	a := string(append(gphAppendID([]byte("\x60"), x.a), 0))
	b := string(append(gphAppendID([]byte("\x60"), x.b), 1))
	parts := []string{"\x10", "\x20", a + "\x00", a + "\x01", b + "\x00", b + "\x01"}
	v := binary.AppendUvarint(nil, uint64(x.to)-uint64(x.from))
	v = binary.AppendUvarint(v, x.a)
	v = binary.AppendUvarint(v, 1)
	v = binary.AppendUvarint(v, x.b)
	out := map[string][]byte{}
	for i, p := range parts {
		out[key5607(p, node5607(x), [2]int64{x.from, x.to}[i%2], id)] = v
	}
	return out
}
func sorted5607(m map[string][]byte) []RecordOp {
	var out []RecordOp
	for k, v := range m {
		if v == nil {
			out = append(out, RecordOp{Op: "delete", Key: k})
		} else {
			out = append(out, RecordOp{Op: "put", Key: k, Value: v})
		}
	}
	slices.SortFunc(out, func(a, b RecordOp) int { return strings.Compare(a.Key, b.Key) })
	return out
}
func apply5607(m map[string][]byte, ops []RecordOp) {
	for _, o := range ops {
		if o.Op == "delete" {
			delete(m, o.Key)
		} else {
			m[o.Key] = o.Value
		}
	}
}
func run5607(ops []RecordOp) []byte {
	b := binary.AppendUvarint(nil, uint64(len(ops)))
	for _, o := range ops {
		b = binary.AppendUvarint(b, uint64(len(o.Key)))
		b = append(b, o.Key...)
		if o.Op == "delete" {
			b = append(b, 0)
		} else {
			b = append(b, 1)
			b = binary.AppendUvarint(b, uint64(len(o.Value)))
			b = append(b, o.Value...)
		}
	}
	return b
}
func decode5607(b []byte) ([]RecordOp, error) {
	get := func() (uint64, bool) {
		n, l := binary.Uvarint(b)
		if l <= 0 {
			return 0, false
		}
		b = b[l:]
		return n, true
	}
	n, ok := get()
	if !ok || n > 128 {
		return nil, fmt.Errorf("run count")
	}
	var out []RecordOp
	for i := uint64(0); i < n; i++ {
		k, ok := get()
		if !ok || k == 0 || k > 128 || k >= uint64(len(b)) {
			return nil, fmt.Errorf("run key")
		}
		key := string(b[:k])
		b = b[k:]
		if i > 0 && key <= out[len(out)-1].Key {
			return nil, fmt.Errorf("run ordering")
		}
		op := b[0]
		b = b[1:]
		v := []byte(nil)
		name := "delete"
		if op == 1 {
			l, ok := get()
			if !ok || l > 128 || l > uint64(len(b)) {
				return nil, fmt.Errorf("run value")
			}
			v = bytes.Clone(b[:l])
			b = b[l:]
			name = "put"
		} else if op != 0 {
			return nil, fmt.Errorf("run op")
		}
		out = append(out, RecordOp{Op: name, Key: key, Value: v})
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("run trailing")
	}
	return out, nil
}
func whole5607(t *testing.T, s *Store, id string, gen uint64, want map[string][]byte) {
	rd, e := s.RecordsOpen(id, gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	got := map[string][]byte{}
	var runs [][]byte
	for after := ""; ; {
		more, e := rd.Scan(RecordsScan{After: after, Values: true, Limit: 32768}, func(r Record) error {
			if r.Key == "\x71" {
				return nil
			}
			if strings.HasPrefix(r.Key, "\x70") {
				runs = append(runs, bytes.Clone(r.Value))
			} else {
				got[r.Key] = bytes.Clone(r.Value)
			}
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		if more == "" {
			break
		}
		if more <= after {
			t.Fatal("progress")
		}
		after = more
	}
	for _, raw := range runs {
		o, e := decode5607(raw)
		if e != nil {
			t.Fatal(e)
		}
		apply5607(got, o)
	}
	if len(got) != len(want) {
		t.Fatal("map count", len(got), len(want))
	}
	for k, v := range want {
		if !bytes.Equal(v, got[k]) {
			t.Fatal("exact map")
		}
	}
}
func copy5607(x map[string][]byte) map[string][]byte {
	m := map[string][]byte{}
	for k, v := range x {
		m[k] = v
	}
	return m
}
func TestNativeTemporalRunReference5607(t *testing.T) {
	for _, name := range []string{"CollegeMsg.txt.gz", "email-Eu-core-temporal.txt.gz"} {
		src := read5607(t, filepath.Join(os.Getenv("ZS_TEMP5607"), name))
		for _, width := range []int{0, 16, 64} {
			t.Run(fmt.Sprintf("%s/%d", name, width), func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() {
					if s != nil {
						s.Close()
					}
				}()
				r, e := s.RecordsCreate("temporal small-event run reference")
				if e != nil {
					t.Fatal(e)
				}
				want := map[string][]byte{}
				events := map[uint64]event5607{}
				for i, x := range src[:4096] {
					events[uint64(i)] = x
					for k, v := range rows5607(x, uint64(i)) {
						want[k] = v
					}
				}
				res, e := s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: sorted5607(want)})
				if e != nil || !res.Committed {
					t.Fatal("initial", e)
				}
				r = res.Root
				first, firstWant := r.Gen, copy5607(want)
				rng := rand.New(rand.NewPCG(5607, 266))
				var pending []RecordOp
				var keys []string
				directory := map[string][]string{}
				var nodes, chunks int64
				var ns int64
				var maxRuns int
				var qsum metrics5607
				for i := 0; i < 96; i++ {
					id := uint64(rng.IntN(4096))
					if i%3 == 0 {
						id = uint64(4096 + i)
					} else if i%3 == 1 {
						for {
							if _, ok := events[id]; ok {
								break
							}
							id = (id + 1) % 4096
						}
					}
					m := map[string][]byte{}
					if old, ok := events[id]; ok {
						for k := range rows5607(old, id) {
							m[k] = nil
						}
						delete(events, id)
					}
					if i%3 != 1 {
						v := src[4096+i]
						events[id] = v
						for k, b := range rows5607(v, id) {
							m[k] = b
						}
					}
					ops := sorted5607(m)
					if len(ops) == 0 {
						t.Fatal("empty mutation")
					}
					apply5607(want, ops)
					batch := ops
					if width != 0 {
						pending = append(pending, ops...)
						key := string(binary.BigEndian.AppendUint64([]byte("\x70"), uint64(i)))
						if len(keys)+1 < width && i < 95 {
							keys = append(keys, key)
							directory[key] = selectors5607(ops)
							batch = []RecordOp{{Op: "put", Key: key, Value: run5607(ops)}, {Op: "put", Key: "\x71", Value: dirEncode5607(directory)}}
							maxRuns = max(maxRuns, len(keys))
						} else {
							co := map[string][]byte{}
							for _, o := range pending {
								if o.Op == "delete" {
									co[o.Key] = nil
								} else {
									co[o.Key] = o.Value
								}
							}
							// A row inserted and deleted entirely in this run may be absent in base; native deletion treats that as a no-op.
							batch = sorted5607(co)
							for _, k := range keys {
								batch = append(batch, RecordOp{Op: "delete", Key: k})
							}
							pending = nil
							keys = nil
							clear(directory)
							batch = append(batch, RecordOp{Op: "delete", Key: "\x71"})
						}
					}
					// Native deletion of a missing row is an exact no-op; no expected preconditions here.
					start := time.Now()
					res, e = s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: batch})
					ns += time.Since(start).Nanoseconds()
					if e != nil || !res.Committed {
						t.Fatal("event publication", i, e)
					}
					r = res.Root
					nodes += res.NodeBytes
					chunks += res.ChunkBytes
					if i%16 == 0 || i == 95 || i%16 == 15 {
						whole5607(t, s, r.ID, r.Gen, want)
						q := queries5607(t, s, r.ID, r.Gen, want, src[4096+i], src[i], width)
						qsum.base += q.base
						qsum.scan += q.scan
						qsum.selected += q.selected
						qsum.dir += q.dir
						qsum.runs += q.runs
						qsum.hits += q.hits
						qsum.queries += q.queries
					}
				}
				whole5607(t, s, r.ID, first, firstWant)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				whole5607(t, s, r.ID, first, firstWant)
				whole5607(t, s, r.ID, r.Gen, want)
				t.Logf("source%s width%d events96 nodeBytes%d chunkBytes%d commitsNs%d maxRuns%d query%d baseB%d fullRunB%d selectedRunB%d directoryB%d fullRuns%d selectedRuns%d exact", name, width, nodes, chunks, ns, maxRuns, qsum.queries, qsum.base, qsum.scan, qsum.selected, qsum.dir, qsum.runs, qsum.hits)
			})
		}
	}
}

type metrics5607 struct{ base, scan, selected, dir, runs, hits, queries int64 }

func selectors5607(ops []RecordOp) []string {
	set := map[string]bool{}
	for _, o := range ops {
		k := o.Key
		if len(k) > 17 && (k[0] == 0x10 || k[0] == 0x20) {
			set[k[:17]] = true
			continue
		}
		if len(k) > 1 && k[0] == 0x60 {
			_, rest, ok := gphTakeID(k[1:])
			if !ok || len(rest) < 2 {
				panic("vertex selector")
			}
			n := len(k) - len(rest) + 2
			set[k[:n]] = true
			continue
		}
		panic("selector key")
	}
	var out []string
	for k := range set {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
func dirEncode5607(m map[string][]string) []byte {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	b := binary.AppendUvarint(nil, uint64(len(keys)))
	for _, k := range keys {
		if len(k) != 9 || k[0] != 0x70 {
			panic("run key")
		}
		b = append(b, k[1:]...)
		v := m[k]
		b = binary.AppendUvarint(b, uint64(len(v)))
		for _, x := range v {
			b = binary.AppendUvarint(b, uint64(len(x)))
			b = append(b, x...)
		}
	}
	return b
}
func dirDecode5607(b []byte) (map[string][]string, error) {
	get := func() (uint64, bool) {
		v, n := binary.Uvarint(b)
		if n <= 0 {
			return 0, false
		}
		b = b[n:]
		return v, true
	}
	n, ok := get()
	if !ok || n > 64 {
		return nil, fmt.Errorf("directory count")
	}
	m := map[string][]string{}
	last := ""
	for range n {
		if len(b) < 8 {
			return nil, fmt.Errorf("directory key")
		}
		k := string(append([]byte("\x70"), b[:8]...))
		b = b[8:]
		if k <= last {
			return nil, fmt.Errorf("directory order")
		}
		last = k
		l, ok := get()
		if !ok || l > 24 {
			return nil, fmt.Errorf("directory selectors")
		}
		var names []string
		for range l {
			x, ok := get()
			if !ok || x == 0 || x > 32 || x > uint64(len(b)) {
				return nil, fmt.Errorf("selector range")
			}
			v := string(b[:x])
			b = b[x:]
			if len(names) > 0 && v <= names[len(names)-1] {
				return nil, fmt.Errorf("selector order")
			}
			names = append(names, v)
		}
		m[k] = names
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("directory trailing")
	}
	return m, nil
}
func queries5607(t *testing.T, s *Store, id string, gen uint64, want map[string][]byte, x, y event5607, width int) metrics5607 {
	rd, e := s.RecordsOpen(id, gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	data, have, e := rd.Get("\x71")
	if e != nil {
		t.Fatal(e)
	}
	dir := map[string][]string{}
	if have {
		dir, e = dirDecode5607(data)
		if e != nil {
			t.Fatal(e)
		}
	}
	// Verify exact directory against all actual persisted run payloads on this pinned root.
	raw := map[string][]byte{}
	for after := ""; ; {
		more, e := rd.Scan(RecordsScan{Prefix: "\x70", After: after, Values: true, Limit: 32768}, func(r Record) error {
			ops, e := decode5607(r.Value)
			if e != nil {
				return e
			}
			sel := selectors5607(ops)
			if !slices.Equal(sel, dir[r.Key]) {
				return fmt.Errorf("directory mismatch")
			}
			raw[r.Key] = bytes.Clone(r.Value)
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		if more == "" {
			break
		}
		after = more
	}
	if len(raw) != len(dir) {
		t.Fatal("directory root coverage", width, len(raw), len(dir))
	}
	// Independent direct source-key expected queries: start point and vertex sides for new and historical events.
	var prefixes []string
	for _, v := range []event5607{x, y} {
		for _, part := range []string{"\x10", "\x20"} {
			ts := v.from
			if part == "\x20" {
				ts = v.to
			}
			prefixes = append(prefixes, string(binary.BigEndian.AppendUint64(binary.BigEndian.AppendUint64([]byte(part), node5607(v)), uint64(ts)^1<<63)))
		}
		prefixes = append(prefixes, string(append(gphAppendID([]byte("\x60"), v.a), 0, 0)), string(append(gphAppendID([]byte("\x60"), v.b), 1, 0)))
	}
	var m metrics5607
	for _, prefix := range prefixes {
		m.queries++
		m.dir += int64(len(data))
		result := map[string][]byte{}
		for after := ""; ; {
			more, e := rd.Scan(RecordsScan{Prefix: prefix, After: after, Values: true, Limit: 32768}, func(r Record) error {
				m.base += int64(len(r.Key) + len(r.Value))
				result[r.Key] = bytes.Clone(r.Value)
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			if more == "" {
				break
			}
			after = more
		}
		keys := make([]string, 0, len(dir))
		for k := range dir {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			m.runs++
			m.scan += int64(len(raw[k]))
			if !slices.Contains(dir[k], prefix) {
				continue
			}
			got, ok, e := rd.Get(k)
			if e != nil || !ok {
				t.Fatal("selected run", e)
			}
			m.hits++
			m.selected += int64(len(got))
			ops, e := decode5607(got)
			if e != nil {
				t.Fatal(e)
			}
			for _, o := range ops {
				if strings.HasPrefix(o.Key, prefix) {
					apply5607(result, []RecordOp{o})
				}
			}
		}
		n := 0
		for k, v := range want {
			if strings.HasPrefix(k, prefix) {
				n++
				if !bytes.Equal(result[k], v) {
					t.Fatal("selective query identity")
				}
			}
		}
		if len(result) != n {
			t.Fatal("selective query count", len(result), n)
		}
	}
	return m
}
