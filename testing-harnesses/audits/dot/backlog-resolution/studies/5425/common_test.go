package main

import (
	"bufio"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type pyEvent5425 struct {
	Project  string `json:"project"`
	Key      string `json:"key"`
	Filename string `json:"filename"`
	SHA      string `json:"sha256"`
	ID       string `json:"id"`
	T        int64  `json:"t"`
	V        int64  `json:"v"`
}
type src5425 struct {
	fs   []tqField
	rows [][]any
	at   int
	st   BagStats
}

func (x *src5425) fields() []tqField    { return x.fs }
func (x *src5425) ordered() []tqOrdered { return nil }
func (x *src5425) stats() *BagStats     { return &x.st }
func (x *src5425) close()               {}
func (x *src5425) next() (*bagBatch, error) {
	if x.at == len(x.rows) {
		return nil, nil
	}
	n := min(128, len(x.rows)-x.at)
	b := &bagBatch{n: n, cols: make([]tqCol, len(x.fs))}
	for j, f := range x.fs {
		b.cols[j].reset(f.class, n)
		for i := 0; i < n; i++ {
			b.cols[j].state[i] = TypedPresent
			switch v := x.rows[x.at+i][j].(type) {
			case string:
				b.cols[j].b[i] = []byte(v)
			case int64:
				b.cols[j].n[i] = typedOfInt(v)
			default:
				return nil, fmt.Errorf("unsupported test value")
			}
		}
	}
	x.at += n
	return b, nil
}
func collect5425(x bagOp) (out [][]any, e error) {
	fs := x.fields()
	for {
		b, e := x.next()
		if e != nil || b == nil {
			return out, e
		}
		for i := range b.rows() {
			r := make([]any, len(fs))
			at := b.at(i)
			for j, f := range fs {
				if f.class == tqClassInt {
					r[j] = b.cols[j].n[at].lo
					r[j] = int64(r[j].(uint64))
				} else {
					r[j] = string(b.cols[j].b[at])
				}
			}
			out = append(out, r)
		}
	}
}
func cmpRow5425(a, b []any, order []int) int {
	for _, j := range order {
		var c int
		switch v := a[j].(type) {
		case string:
			c = cmp.Compare(v, b[j].(string))
		case int64:
			c = cmp.Compare(v, b[j].(int64))
		}
		if c != 0 {
			return c
		}
	}
	return 0
}

func inputs5425(t *testing.T) ([]tqField, [][]any) {
	f, e := os.Open(os.Getenv("ZS_PYPI5425"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	fs := []tqField{{Name: "project", Type: TypedType{Kind: TypedText}}, {Name: "keytext", Type: TypedType{Kind: TypedText}}, {Name: "filename", Type: TypedType{Kind: TypedText}}, {Name: "sha256", Type: TypedType{Kind: TypedText}}, {Name: "t", Type: TypedType{Kind: TypedInt64}}, {Name: "v", Type: TypedType{Kind: TypedInt64}}, {Name: "id", Type: TypedType{Kind: TypedText}}}
	for i := range fs {
		fs[i].seal()
	}
	var rows [][]any
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var v pyEvent5425
		if e = json.Unmarshal(sc.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, []any{v.Project, v.Key, v.Filename, v.SHA, v.T, v.V, v.ID})
	}
	if e = sc.Err(); e != nil || len(rows) != 21559 {
		t.Fatal("rows", len(rows), e)
	}
	return fs, rows
}
func TestNativeAutoSortSpill5425(t *testing.T) {
	check := func(name string, fs []tqField, rows [][]any, keys []int) {
		for _, key := range keys {
			order := []int{key}
			for j := range fs {
				if j != key {
					order = append(order, j)
				}
			}
			all := slices.Clone(rows)
			slices.SortFunc(all, func(a, b []any) int { return cmpRow5425(a, b, order) })
			for _, budget := range []int64{1 << 20, 2 << 20, 4 << 20, 8 << 20} {
				if os.Getenv("ZS_RACE5425") != "" && (key != keys[0] || budget != 4<<20) {
					continue
				}
				for _, cap := range []int64{0, 3 << 20, 4 << 20, 5 << 20, 1 << 30, bagDefaultSpill} {
					for _, limit := range []int64{-1, 128} {
						if os.Getenv("ZS_RACE5425") != "" && (cap != 4<<20 || limit >= 0) {
							continue
						}
						m, e := bagMemory(context.Background(), budget, t.TempDir(), cap)
						if e != nil {
							t.Fatal(e)
						}
						skip := int64(0)
						if limit >= 0 {
							skip = 7
						}
						x, e := bagSortBy(m, &src5425{fs: fs, rows: rows}, []bagOrder{{field: key}}, limit, skip)
						if e != nil {
							t.Fatal(e)
						}
						st := time.Now()
						got, e := collect5425(x)
						elapsed := time.Since(st)
						x.close()
						ok := e == nil
						if ok {
							want := all[skip:]
							if limit >= 0 {
								want = want[:limit]
							}
							if len(got) != len(want) {
								t.Fatal("rows", name, key, budget, cap, limit, len(got))
							}
							for i := range got {
								if !slices.Equal(got[i], want[i]) {
									t.Fatal("exact sort", name, key, budget, cap, limit, i)
								}
							}
						} else if !errors.Is(e, errBagSpill) && !errors.Is(e, errBagMemory) {
							t.Fatal("unexpected sort", e)
						}
						if cap >= 1<<30 && !ok {
							t.Fatal("unrestricted sort", e)
						}
						if m.end > cap {
							t.Fatal("physical allowance")
						}
						t.Logf("direct source%s key%d budget%d cap%d limit%d ok%t result%d physical%d written%d read%d peak%d elapsedNs%d", name, key, budget, cap, limit, ok, len(got), m.end, m.written, m.read, m.peak, elapsed.Nanoseconds())
						m.close()
						if m.used != 0 {
							t.Fatal("cleanup", m.used)
						}
					}
				}
			}
		}
	}
	fs, rows := inputs5425(t)
	check("pypi", fs, rows, []int{0, 4, 6})
	if os.Getenv("ZS_RACE5425") != "" {
		return
	}
	root := os.Getenv("ZS_ROOT5425")
	b, e := os.ReadFile(filepath.Join(root, "studies/5416/out/manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var m []struct {
		Name        string
		Rows, Bytes int
		SHA256      string
	}
	if e = json.Unmarshal(b, &m); e != nil {
		t.Fatal(e)
	}
	fs = nil
	for _, name := range []string{"vendor", "pickup", "dropoff", "pu", "do", "distance_bits", "ordinal"} {
		f := tqField{Name: name, Type: TypedType{Kind: TypedInt64}}
		f.seal()
		fs = append(fs, f)
	}
	for _, p := range m {
		a, e := os.ReadFile("/tmp/zs-spill5416/" + p.Name + ".bin")
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(a)
		if len(a) != p.Bytes || len(a) != p.Rows*56 || hex.EncodeToString(h[:]) != p.SHA256 {
			t.Fatal("producer", p.Name)
		}
		rows = make([][]any, p.Rows)
		for i := range rows {
			rows[i] = make([]any, 7)
			for j := range rows[i] {
				rows[i][j] = int64(binary.LittleEndian.Uint64(a[(i*7+j)*8:]))
			}
		}
		check(p.Name, fs, rows, []int{1, 3, 5})
	}
}
func TestNativeAutoSpillSQL5425(t *testing.T) {
	_, rows := inputs5425(t)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"keytext","type":"text"},{"name":"filename","type":"text"},{"name":"sha256","type":"text"},{"name":"t","type":"int64"},{"name":"v","type":"int64"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "auto-scoped-sort-source")
	if e != nil {
		t.Fatal(e)
	}
	for at := 0; at < len(rows); at += 256 {
		q := &TypedBatch{}
		for i := at; i < min(at+256, len(rows)); i++ {
			a := rows[i]
			b, e := json.Marshal(map[string]any{"op": "insert", "row": map[string]any{"id": i, "project": a[0], "keytext": a[1], "filename": a[2], "sha256": a[3], "t": a[4], "v": a[5]}})
			if e != nil {
				t.Fatal(e)
			}
			q.Raw = append(q.Raw, b)
		}
		if _, e = s.TypedCommit(r.ID, q); e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	from := map[string]SQLFrom{"a": {Records: r.ID}}
	queries := []string{
		"select id,project,keytext,filename,sha256,t,v from a order by filename,id",
		"select project,count(*) n,sum(v) total from a group by project order by project",
		"select filename,count(*) n,sum(v) total from a group by filename order by filename",
		"select a.id,a.filename,b.project from a join a b on a.filename=b.filename where a.id < 20000 order by a.filename,a.id,b.id",
		"select id,filename from a order by filename,id limit 128",
	}
	run := func(q string, mem, spill int64) (string, int64, *SQLEnd, error) {
		h := sha256.New()
		var n int64
		end, e := s.SQL(ctx, &SQLRequest{Version: sqlVersion, SQL: q, From: from, Memory: mem, Spill: spill}, func(*SQLHead) error { return nil }, func(b []byte) error {
			h.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(b))))
			h.Write(b)
			n++
			return nil
		})
		return hex.EncodeToString(h.Sum(nil)), n, end, e
	}
	for i, q := range queries {
		want, n, _, e := run(q, 32<<20, 0)
		if e != nil {
			t.Fatal("oracle", i, e)
		}
		for _, mem := range []int64{4 << 20, 8 << 20} {
			for _, cap := range []int64{0, 4 << 20, 6 << 20, 16 << 20} {
				st := time.Now()
				got, nn, end, e := run(q, mem, cap)
				elapsed := time.Since(st)
				ok := e == nil
				if ok {
					if nn != n || got != want {
						t.Fatal("public sql exact", i, mem, cap, nn, n, got, want)
					}
				} else if !errors.Is(e, errBagMemory) && !errors.Is(e, errBagSpill) {
					t.Fatal("sql unexpected", i, e)
				}
				var file int64
				if end != nil && len(end.Stats) > 0 {
					var stats struct {
						File int64 `json:"spilled_bytes"`
					}
					_ = json.Unmarshal(end.Stats, &stats)
					file = stats.File
				}
				t.Logf("sql query%d mem%d cap%d ok%t rows%d digest%s spilled%d elapsedNs%d", i, mem, cap, ok, nn, got, file, elapsed.Nanoseconds())
			}
		}
	}
}
