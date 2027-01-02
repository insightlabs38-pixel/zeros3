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

type event5601 struct {
	a, b     uint64
	from, to int64
}

func read5601(t *testing.T, p string) []event5601 {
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
	var out []event5601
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
		out = append(out, event5601{a, b, v, v + 1})
		if len(out) == 8192 {
			break
		}
	}
	if s.Err() != nil || len(out) != 8192 {
		t.Fatal(s.Err(), len(out))
	}
	return out
}
func node5601(x event5601) uint64 {
	a, b := uint64(x.from)^1<<63, uint64(x.to-1)^1<<63
	if a == b {
		return a
	}
	k := bits.Len64(a^b) - 1
	return b >> k << k
}
func key5601(part string, n uint64, d int64, id uint64) string {
	return string(gphAppendID(binary.BigEndian.AppendUint64(binary.BigEndian.AppendUint64([]byte(part), n), uint64(d)^1<<63), id))
}
func rows5601(x event5601, id uint64) map[string][]byte {
	a := string(append(gphAppendID([]byte("\x60"), x.a), 0))
	b := string(append(gphAppendID([]byte("\x60"), x.b), 1))
	parts := []string{"\x10", "\x20", a + "\x00", a + "\x01", b + "\x00", b + "\x01"}
	v := binary.AppendUvarint(nil, uint64(x.to)-uint64(x.from))
	v = binary.AppendUvarint(v, x.a)
	v = binary.AppendUvarint(v, 1)
	v = binary.AppendUvarint(v, x.b)
	out := map[string][]byte{}
	for i, p := range parts {
		out[key5601(p, node5601(x), [2]int64{x.from, x.to}[i%2], id)] = v
	}
	return out
}
func sorted5601(m map[string][]byte) []RecordOp {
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
func apply5601(m map[string][]byte, ops []RecordOp) {
	for _, o := range ops {
		if o.Op == "delete" {
			delete(m, o.Key)
		} else {
			m[o.Key] = o.Value
		}
	}
}
func run5601(ops []RecordOp) []byte {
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
func decode5601(b []byte) ([]RecordOp, error) {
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
func whole5601(t *testing.T, s *Store, id string, gen uint64, want map[string][]byte) {
	rd, e := s.RecordsOpen(id, gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	got := map[string][]byte{}
	var runs [][]byte
	for after := ""; ; {
		more, e := rd.Scan(RecordsScan{After: after, Values: true, Limit: 32768}, func(r Record) error {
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
		o, e := decode5601(raw)
		if e != nil {
			t.Fatal(e)
		}
		apply5601(got, o)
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
func copy5601(x map[string][]byte) map[string][]byte {
	m := map[string][]byte{}
	for k, v := range x {
		m[k] = v
	}
	return m
}
func TestNativeTemporalRunReference5601(t *testing.T) {
	for _, name := range []string{"CollegeMsg.txt.gz", "email-Eu-core-temporal.txt.gz"} {
		src := read5601(t, filepath.Join(os.Getenv("ZS_TEMP5601"), name))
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
				events := map[uint64]event5601{}
				for i, x := range src[:4096] {
					events[uint64(i)] = x
					for k, v := range rows5601(x, uint64(i)) {
						want[k] = v
					}
				}
				res, e := s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: sorted5601(want)})
				if e != nil || !res.Committed {
					t.Fatal("initial", e)
				}
				r = res.Root
				first, firstWant := r.Gen, copy5601(want)
				rng := rand.New(rand.NewPCG(5601, 266))
				var pending []RecordOp
				var keys []string
				var nodes, chunks int64
				var ns int64
				var maxRuns int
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
						for k := range rows5601(old, id) {
							m[k] = nil
						}
						delete(events, id)
					}
					if i%3 != 1 {
						v := src[4096+i]
						events[id] = v
						for k, b := range rows5601(v, id) {
							m[k] = b
						}
					}
					ops := sorted5601(m)
					if len(ops) == 0 {
						t.Fatal("empty mutation")
					}
					apply5601(want, ops)
					batch := ops
					if width != 0 {
						pending = append(pending, ops...)
						key := string(binary.BigEndian.AppendUint64([]byte("\x70"), uint64(i)))
						if len(keys)+1 < width && i < 95 {
							keys = append(keys, key)
							batch = []RecordOp{{Op: "put", Key: key, Value: run5601(ops)}}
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
							batch = sorted5601(co)
							for _, k := range keys {
								batch = append(batch, RecordOp{Op: "delete", Key: k})
							}
							pending = nil
							keys = nil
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
						whole5601(t, s, r.ID, r.Gen, want)
					}
				}
				whole5601(t, s, r.ID, first, firstWant)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				whole5601(t, s, r.ID, first, firstWant)
				whole5601(t, s, r.ID, r.Gen, want)
				t.Logf("source%s width%d events96 nodeBytes%d chunkBytes%d commitsNs%d maxRuns%d exact historical and current", name, width, nodes, chunks, ns, maxRuns)
			})
		}
	}
}
