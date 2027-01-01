package main

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

type joinRow5088 struct{ key, display, id string }
type joinGroup5088 struct {
	key, display string
	ids          []string
}
type joinCursor5088 struct {
	r       *TypedReader
	c       *typedSel
	it      *ftIter
	nextRow *joinRow5088
	row     TypedRow
	err     error
}

func newJoinCursor5088(r *TypedReader) (*joinCursor5088, error) {
	c, e := r.pick([]string{"join", "id"}, true)
	if e != nil {
		return nil, e
	}
	return &joinCursor5088{r: r, c: c, it: r.rd.view.iter(typedPartRow)}, nil
}
func (c *joinCursor5088) advance() *joinRow5088 {
	if c.err != nil || !c.it.next() {
		if c.err == nil {
			c.err = c.it.err()
		}
		return nil
	}
	if !strings.HasPrefix(c.it.key, typedPartRow) {
		return nil
	}
	if c.err = c.c.row(c.it.key, c.it.val, &c.row); c.err != nil {
		return nil
	}
	v := c.row.Values[0]
	k, e := c.r.schema.Tuple([]TypedValue{v})
	if e != nil {
		c.err = e
		return nil
	}
	display := string(v.B)
	if c.r.schema.Fields[0].Type.Kind == TypedUint64 {
		display = strconv.FormatUint(v.Uint(), 10)
	}
	return &joinRow5088{string(k), display, string(c.row.Values[1].B)}
}
func (c *joinCursor5088) group() *joinGroup5088 {
	if c.nextRow == nil {
		c.nextRow = c.advance()
	}
	if c.nextRow == nil {
		return nil
	}
	g := &joinGroup5088{key: c.nextRow.key, display: c.nextRow.display}
	for c.nextRow != nil && c.nextRow.key == g.key {
		g.ids = append(g.ids, c.nextRow.id)
		c.nextRow = c.advance()
	}
	return g
}

type joinStats5088 struct {
	Rows, Left, Right, Peak int64
	H                       hash.Hash
}

func (j *joinStats5088) match(a, b *joinGroup5088, aggregate bool) {
	j.Rows += int64(len(a.ids)) * int64(len(b.ids))
	if aggregate {
		fmt.Fprintf(j.H, "%s\t%d\t%d\n", a.display, len(a.ids), len(b.ids))
		return
	}
	for _, x := range a.ids {
		for _, y := range b.ids {
			fmt.Fprintf(j.H, "%s\t%s\t%s\n", a.display, x, y)
		}
	}
}
func TestTypedJoinReference5088(t *testing.T) {
	root := os.Getenv("ZS_ROOT5088")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		ID      string `json:"id"`
		Project string `json:"project"`
		V       uint64 `json:"v"`
	}
	var data [2][]row
	for i, p := range []string{"fixtures/sqlite5003/base.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz"} {
		f, e := os.Open(filepath.Join(root, p))
		must(e)
		gz, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(gz)
		sc.Buffer(make([]byte, 64<<10), 2<<20)
		for sc.Scan() {
			b := sc.Bytes()
			if i == 0 {
				var x struct {
					Value string `json:"value"`
				}
				must(json.Unmarshal(b, &x))
				b = []byte(x.Value)
			}
			var r row
			must(json.Unmarshal(b, &r))
			data[i] = append(data[i], r)
		}
		must(sc.Err())
		must(gz.Close())
		must(f.Close())
	}
	type oracle struct {
		Field string
		Rows  int64
		Left  int64  `json:"left_only"`
		Right int64  `json:"right_only"`
		SHA   string `json:"sha256"`
	}
	want := map[string]oracle{}
	f, e := os.Open(filepath.Join(root, "studies/5088/out/oracle.jsonl"))
	must(e)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var x oracle
		must(json.Unmarshal(sc.Bytes(), &x))
		want[x.Field] = x
	}
	must(sc.Err())
	must(f.Close())
	if len(data[0]) != 16000 || len(data[1]) != 21559 {
		t.Fatal("source counts")
	}
	for _, profile := range []string{"id", "size", "project"} {
		t.Run(profile, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			typ := TypedType{Kind: TypedText}
			if profile == "size" {
				typ.Kind = TypedUint64
			}
			schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1, 2}, Fields: []TypedField{{ID: 1, Name: "join", Type: typ, Since: 1}, {ID: 2, Name: "id", Type: TypedType{Kind: TypedText}, Since: 1}, {ID: 3, Name: "project", Type: TypedType{Kind: TypedText}, Since: 1}}}
			var reader [2]*TypedReader
			for i, rows := range data {
				head, e := s.TypedCreate(schema, "native join reference")
				must(e)
				for off := 0; off < len(rows); off += 2048 {
					batch := TypedBatch{Expect: head.Gen}
					for _, r := range rows[off:min(off+2048, len(rows))] {
						v := TypedBytes(r.ID)
						if profile == "size" {
							v = TypedUint(r.V)
						}
						if profile == "project" {
							v = TypedBytes(r.Project)
						}
						batch.Ops = append(batch.Ops, TypedOp{Op: "put", Key: []TypedValue{v, TypedBytes(r.ID)}, Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(r.Project)}}})
					}
					res, e := s.TypedCommit(head.ID, &batch)
					must(e)
					head = res.Root
				}
				reader[i], e = s.TypedOpen(head.ID, head.Gen)
				must(e)
				defer reader[i].Close()
			}
			aggregate := profile == "project"
			for rep := 0; rep < 2; rep++ {
				for off := 0; off < 2; off++ {
					arm := (rep + off) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					j := &joinStats5088{H: sha256.New()}
					l, e := newJoinCursor5088(reader[0])
					must(e)
					r, e := newJoinCursor5088(reader[1])
					must(e)
					if arm == 0 {
						a, b := l.group(), r.group()
						for a != nil || b != nil {
							if a == nil {
								j.Peak = max(j.Peak, int64(len(b.ids)))
								j.Right += int64(len(b.ids))
								b = r.group()
								continue
							}
							if b == nil {
								j.Peak = max(j.Peak, int64(len(a.ids)))
								j.Left += int64(len(a.ids))
								a = l.group()
								continue
							}
							j.Peak = max(j.Peak, int64(len(a.ids)+len(b.ids)))
							if a.key < b.key {
								j.Peak = max(j.Peak, int64(len(a.ids)))
								j.Left += int64(len(a.ids))
								a = l.group()
							} else if a.key > b.key {
								j.Peak = max(j.Peak, int64(len(b.ids)))
								j.Right += int64(len(b.ids))
								b = r.group()
							} else {
								j.match(a, b, aggregate)
								a, b = l.group(), r.group()
							}
						}
					} else {
						m := map[string]*joinGroup5088{}
						var held int64
						for b := r.group(); b != nil; b = r.group() {
							m[b.key] = b
							held += int64(len(b.ids))
						}
						for a := l.group(); a != nil; a = l.group() {
							j.Peak = max(j.Peak, held+int64(len(a.ids)))
							if b := m[a.key]; b != nil {
								j.match(a, b, aggregate)
								held -= int64(len(b.ids))
								delete(m, a.key)
							} else {
								j.Peak = max(j.Peak, int64(len(a.ids)))
								j.Left += int64(len(a.ids))
							}
						}
						j.Right = held
					}
					must(l.err)
					must(r.err)
					dur := time.Since(start)
					runtime.ReadMemStats(&b)
					w := want[profile]
					if j.Rows != w.Rows || j.Left != w.Left || j.Right != w.Right || hex.EncodeToString(j.H.Sum(nil)) != w.SHA {
						t.Fatal("oracle", profile, arm, j.Rows, j.Left, j.Right, hex.EncodeToString(j.H.Sum(nil)), w)
					}
					t.Logf("profile=%s repetition=%d arm=%d matched=%d left_only=%d right_only=%d retained_ids_estimate=%d allocations=%d wall=%s oracle=true", profile, rep, arm, j.Rows, j.Left, j.Right, j.Peak, b.TotalAlloc-a.TotalAlloc, dur)
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v)
			}
		})
	}
}
