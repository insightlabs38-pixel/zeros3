package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"math/rand"
	"os"
	"slices"
	"testing"
	"time"
)

type tree5417 struct {
	readers     []*bagReader
	rows        [][]byte
	at          []int16
	base, live  int
	comparisons int64
}

func (q *tree5417) winner(a, b int16) int16 {
	if a < 0 {
		return b
	}
	if b < 0 {
		return a
	}
	q.comparisons++
	if bytes.Compare(q.rows[a][bagHead:], q.rows[b][bagHead:]) <= 0 {
		return a
	}
	return b
}
func (q *tree5417) begin(runs []*bagRun) error {
	q.base = 1
	for q.base < len(runs) {
		q.base *= 2
	}
	q.at = make([]int16, 2*q.base)
	for i := range q.at {
		q.at[i] = -1
	}
	q.readers = make([]*bagReader, len(runs))
	q.rows = make([][]byte, len(runs))
	for i, r := range runs {
		x := &bagReader{r: r, eat: true}
		row, e := x.next()
		if e != nil {
			x.close()
			return e
		}
		if row == nil {
			x.close()
			continue
		}
		q.readers[i] = x
		q.rows[i] = row
		q.at[q.base+i] = int16(i)
		q.live++
	}
	for i := q.base - 1; i > 0; i-- {
		q.at[i] = q.winner(q.at[i*2], q.at[i*2+1])
	}
	return nil
}
func (q *tree5417) peek() []byte {
	if q.live == 0 {
		return nil
	}
	return q.rows[q.at[1]]
}
func (q *tree5417) pass() error {
	i := int(q.at[1])
	row, e := q.readers[i].next()
	if e != nil {
		return e
	}
	q.rows[i] = row
	j := q.base + i
	if row == nil {
		q.readers[i].close()
		q.readers[i] = nil
		q.at[j] = -1
		q.live--
	}
	for j /= 2; j > 0; j /= 2 {
		q.at[j] = q.winner(q.at[j*2], q.at[j*2+1])
	}
	return nil
}
func (q *tree5417) close() {
	for _, r := range q.readers {
		if r != nil {
			r.close()
		}
	}
	q.readers = nil
	q.rows = nil
	q.at = nil
}
func TestActualCachedMerge5419(t *testing.T) {
	fs := []tqField{{Name: "project", Type: TypedType{Kind: TypedText}}, {Name: "key", Type: TypedType{Kind: TypedText}}, {Name: "filename", Type: TypedType{Kind: TypedText}}, {Name: "sha256", Type: TypedType{Kind: TypedText}}, {Name: "t", Type: TypedType{Kind: TypedInt64}}, {Name: "v", Type: TypedType{Kind: TypedInt64}}, {Name: "id", Type: TypedType{Kind: TypedText}}}
	for i := range fs {
		fs[i].seal()
	}
	for _, name := range []string{"ZS_PYPI5419", "ZS_SQLITE5419"} {
		f, e := os.Open(os.Getenv(name))
		if e != nil {
			t.Fatal(e)
		}
		g, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		var rows []row5394
		sc := bufio.NewScanner(g)
		sc.Buffer(make([]byte, 65536), 1<<20)
		for sc.Scan() {
			var z row5394
			if name == "ZS_SQLITE5419" {
				var w wrapped5394
				if e = json.Unmarshal(sc.Bytes(), &w); e != nil {
					t.Fatal(e)
				}
				e = json.Unmarshal([]byte(w.Value), &z)
			} else {
				e = json.Unmarshal(sc.Bytes(), &z)
			}
			if e != nil {
				t.Fatal(e)
			}
			rows = append(rows, z)
		}
		if e = sc.Err(); e != nil {
			t.Fatal(e)
		}
		g.Close()
		f.Close()
		want := 21559
		if name == "ZS_SQLITE5419" {
			want = 16000
		}
		if len(rows) != want {
			t.Fatal("rows", len(rows))
		}
		cs := make([]tqCol, len(fs))
		for i := range fs {
			cs[i].reset(fs[i].class, len(rows))
			for j := range rows {
				cs[i].state[j] = TypedPresent
			}
		}
		for i, z := range rows {
			for j, v := range []string{z.Project, z.Key, z.Filename, z.SHA} {
				cs[j].b[i] = []byte(v)
			}
			cs[4].n[i] = typedOfInt(z.T)
			cs[5].n[i] = typedOfInt(z.V)
			cs[6].b[i] = []byte(z.ID)
		}
		for _, key := range []int{0, 4, 6} {
			x := bagSort{fs: fs, by: []bagOrder{{field: key}}}
			for j := range fs {
				if j != key {
					x.by = append(x.by, bagOrder{field: j})
				}
			}
			input := make([][]byte, len(rows))
			for i := range rows {
				b := x.encode(cs, i)
				input[i] = bytes.Clone(b)
			}
			cmp := func(a, b []byte) int { return bytes.Compare(a[bagHead:], b[bagHead:]) }
			all := slices.Clone(input)
			slices.SortFunc(all, cmp)
			for _, layout := range []string{"natural", "disjoint", "shuffled", "duplicate"} {
				if os.Getenv("ZS_MERGE_RACE5419") != "" && (name != "ZS_PYPI5419" || key != 0 || layout == "disjoint" || layout == "duplicate") {
					continue
				}
				in := slices.Clone(input)
				switch layout {
				case "disjoint":
					in = all
				case "shuffled", "duplicate":
					if layout == "duplicate" {
						in = append(in, in[:1024]...)
					}
					rand.New(rand.NewSource(5419)).Shuffle(len(in), func(i, j int) { in[i], in[j] = in[j], in[i] })
				}
				wantRows := slices.Clone(in)
				slices.SortFunc(wantRows, cmp)
				for _, fan := range []int{1, 2, 3, 4, 16, 64, 128} {
					if os.Getenv("ZS_MERGE_RACE5419") != "" && fan != 3 && fan != 16 && fan != 128 {
						continue
					}
					parts := make([][][]byte, fan)
					for i, row := range in {
						j := min(i*fan/len(in), fan-1)
						parts[j] = append(parts[j], row)
					}
					for j := range parts {
						slices.SortFunc(parts[j], cmp)
					}
					for _, limit := range []int{128, len(wantRows)} {
						for _, tree := range []bool{false} {
							m, e := bagMemory(context.Background(), 8<<20, t.TempDir(), 1<<30)
							if e != nil {
								t.Fatal(e)
							}
							rs := make([]*bagRun, fan)
							st := BagStats{}
							for j := range parts {
								r := &bagRun{m: m, st: &st}
								rs[j] = r
								w := bagWriter{r: r}
								for _, row := range parts[j] {
									b, e := w.room(len(row))
									if e != nil {
										t.Fatal(e)
									}
									copy(b, row)
								}
								if e = w.end(); e != nil {
									t.Fatal(e)
								}
							}
							var h bagHeads
							var q tree5417
							start := time.Now()
							if tree {
								e = q.begin(rs)
							} else {
								e = h.begin(rs)
							}
							if e != nil {
								t.Fatal(e)
							}
							for i := 0; i < limit; i++ {
								var row []byte
								if tree {
									row = q.peek()
								} else {
									if h.Len() > 0 {
										row = h.rows[0]
									}
								}
								if !bytes.Equal(row, wantRows[i]) {
									t.Fatal("merge exact", name, key, layout, fan, limit, tree, i)
								}
								if tree {
									e = q.pass()
								} else {
									e = h.pass()
								}
								if e != nil {
									t.Fatal(e)
								}
							}
							if limit == len(wantRows) {
								if tree && q.live != 0 || !tree && h.Len() != 0 {
									t.Fatal("extra rows")
								}
							}
							elapsed := time.Since(start)
							count := h.compareCount5417
							extra := 0
							if tree {
								count = q.comparisons
								extra = len(q.at) * 2
							}
							h.close()
							q.close()
							for _, r := range rs {
								r.clear()
							}
							t.Logf("source%s key%d layout%s fan%d limit%d tree%t comparisons%d read%d written%d extraTreeBytes%d peak%d elapsedNs%d", name, key, layout, fan, limit, tree, count, m.read, m.written, extra, m.peak, elapsed.Nanoseconds())
							m.close()
							if m.used != 0 {
								t.Fatal("cleanup", m.used)
							}
						}
					}
				}
			}
		}
	}
}
