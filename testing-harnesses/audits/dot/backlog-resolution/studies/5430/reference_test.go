package main

import (
	"bufio"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"sync"
	"testing"
	"time"
)

type pyEvent5430 struct {
	Project  string `json:"project"`
	Key      string `json:"key"`
	Filename string `json:"filename"`
	SHA      string `json:"sha256"`
	ID       string `json:"id"`
	T        int64  `json:"t"`
	V        int64  `json:"v"`
}
type src5430 struct {
	fs   []tqField
	rows [][]any
	at   int
	st   BagStats
}

func (x *src5430) fields() []tqField    { return x.fs }
func (x *src5430) ordered() []tqOrdered { return nil }
func (x *src5430) stats() *BagStats     { return &x.st }
func (x *src5430) close()               {}
func (x *src5430) next() (*bagBatch, error) {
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
func collect5430(x bagOp) (out [][]any, e error) {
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
func cmpRow5430(a, b []any, order []int) int {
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

type aggregate5430 struct{ count, sum, min, max int64 }
type task5430 struct {
	part   int
	path   string
	bytes  int64
	maxRow int
}
type reply5430 struct {
	part                     int
	groups                   map[string]aggregate5430
	written, read, peak, end int64
	elapsed                  time.Duration
	err                      error
}

func values5430(t *bagGroups, p *bagTablePart, row []byte, field tqField, aggs []bagAgg) (string, aggregate5430, error) {
	var out aggregate5430
	var key tqCol
	key.reset(field.class, 1)
	arena := bagArena{}
	rest, e := bagReadKey(bagKey(row), &field, &key, 0, &arena)
	if e != nil || len(rest) != 0 {
		return "", out, fmt.Errorf("group key: %w", e)
	}
	k := string(key.b[0])
	vals := []*int64{&out.count, &out.sum, &out.min, &out.max}
	for i, a := range aggs {
		var c tqCol
		c.reset(tqClassInt, 1)
		if e = t.result(p, &a, t.state(row), &c, 0, &arena); e != nil {
			return "", out, e
		}
		v := c.get(tqClassInt, 0)
		if v.State != TypedPresent {
			return "", out, fmt.Errorf("null integer result")
		}
		*vals[i] = v.Int()
	}
	return k, out, nil
}
func execute5430(ctx context.Context, task task5430, dir string, mem, cap int64, aggs []bagAgg, size int, field tqField) (r reply5430) {
	r.part = task.part
	start := time.Now()
	defer func() { r.elapsed = time.Since(start) }()
	m, e := bagMemory(ctx, mem, dir, cap)
	if e != nil {
		r.err = e
		return
	}
	defer func() {
		r.written, r.read, r.peak, r.end = m.written, m.read, m.peak, m.end
		m.close()
		if m.used != 0 && r.err == nil {
			r.err = fmt.Errorf("memory cleanup %d", m.used)
		}
	}()
	u := bagGroupsOf(m, &BagStats{}, aggs, size, 1)
	d := &bagDrain{t: u}
	defer d.close()
	f, e := os.Open(task.path)
	if e != nil {
		r.err = e
		return
	}
	defer f.Close()
	charge := int64(task.maxRow + 65536)
	if !m.take(charge) {
		r.err = errBagMemory
		return
	}
	defer m.charge(-charge)
	in := bufio.NewReaderSize(f, 65536)
	buf := make([]byte, task.maxRow)
	for {
		if e = ctx.Err(); e != nil {
			r.err = e
			return
		}
		_, e = io.ReadFull(in, buf[:bagHead])
		if e == io.EOF {
			break
		}
		if e != nil {
			r.err = e
			return
		}
		n := bagLen(buf)
		if n < bagHead || n > len(buf) {
			r.err = fmt.Errorf("state framing")
			return
		}
		if _, e = io.ReadFull(in, buf[bagHead:n]); e != nil {
			r.err = e
			return
		}
		row := buf[:n]
		k := bagKey(row)
		at := bagHead + len(k) + size
		if at > n {
			r.err = fmt.Errorf("state size")
			return
		}
		more := n - at
		p, state, _, e := u.find(k, more)
		if e != nil {
			r.err = e
			return
		}
		u.merge(p, state, row[at-size:at], row[at:])
	}
	r.groups = map[string]aggregate5430{}
	for {
		t, p, row, e := d.next()
		if e != nil {
			r.err = e
			return
		}
		if row == nil {
			break
		}
		k, v, e := values5430(t, p, row, field, aggs)
		if e != nil {
			r.err = e
			return
		}
		if _, ok := r.groups[k]; ok {
			r.err = fmt.Errorf("duplicate group")
			return
		}
		r.groups[k] = v
	}
	return
}
func TestActualPartitionedGroupDrain5430(t *testing.T) {
	fs := []tqField{{Name: "project", Type: TypedType{Kind: TypedText}}, {Name: "key", Type: TypedType{Kind: TypedText}}, {Name: "filename", Type: TypedType{Kind: TypedText}}, {Name: "sha256", Type: TypedType{Kind: TypedText}}, {Name: "t", Type: TypedType{Kind: TypedInt64}}, {Name: "v", Type: TypedType{Kind: TypedInt64}}, {Name: "id", Type: TypedType{Kind: TypedText}}}
	for i := range fs {
		fs[i].seal()
	}
	ctx := context.Background()
	for _, name := range []string{"ZS_PYPI5430", "ZS_SQLITE5430"} {
		f, e := os.Open(os.Getenv(name))
		if e != nil {
			t.Fatal(e)
		}
		gz, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		sc := bufio.NewScanner(gz)
		sc.Buffer(make([]byte, 65536), 1<<20)
		var rows [][]any
		for sc.Scan() {
			var z pyEvent5430
			if name == "ZS_SQLITE5430" {
				var w struct{ Value string }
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
			rows = append(rows, []any{z.Project, z.Key, z.Filename, z.SHA, z.T, z.V, z.ID})
		}
		if e = sc.Err(); e != nil {
			t.Fatal(e)
		}
		gz.Close()
		f.Close()
		n := 21559
		if name == "ZS_SQLITE5430" {
			n = 16000
		}
		if len(rows) != n {
			t.Fatal("source", len(rows), n)
		}
		for _, key := range []int{0, 2} {
			want := map[string]aggregate5430{}
			for _, row := range rows {
				k := row[key].(string)
				x := row[5].(int64)
				v := want[k]
				if v.count == 0 || x < v.min {
					v.min = x
				}
				if v.count == 0 || x > v.max {
					v.max = x
				}
				v.count++
				v.sum += x
				want[k] = v
			}
			specs := []bagAggSpec{{op: "count", field: -1}, {op: "sum", field: 5}, {op: "min", field: 5}, {op: "max", field: 5}}
			makeGroup := func() (*bagMem, *bagGroup) {
				m, e := bagMemory(ctx, 2<<20, t.TempDir(), 1<<30)
				if e != nil {
					t.Fatal(e)
				}
				g, e := bagGroupBy(m, &src5430{fs: fs, rows: rows}, []int{key}, specs, true)
				if e != nil {
					t.Fatal(e)
				}
				return m, g
			}
			m, g := makeGroup()
			st := time.Now()
			if e = g.read(); e != nil {
				t.Fatal(e)
			}
			buildTime := time.Since(st)
			before := m.written
			d := &bagDrain{t: g.t}
			st = time.Now()
			got := map[string]aggregate5430{}
			for {
				tab, p, row, e := d.next()
				if e != nil {
					t.Fatal(e)
				}
				if row == nil {
					break
				}
				k, v, e := values5430(tab, p, row, fs[key], g.aggs)
				if e != nil {
					t.Fatal(e)
				}
				if _, ok := got[k]; ok {
					t.Fatal("native duplicate")
				}
				got[k] = v
			}
			if len(got) != len(want) {
				t.Fatal("native group count")
			}
			for k, v := range want {
				if got[k] != v {
					t.Fatal("native oracle", name, key, k)
				}
			}
			t.Logf("native source%s key%d groups%d buildNs%d drainNs%d beforeSpill%d totalWritten%d read%d peak%d", name, key, len(got), buildTime.Nanoseconds(), time.Since(st).Nanoseconds(), before, m.written, m.read, m.peak)
			g.drain = d
			g.close()
			m.close()
			if m.used != 0 {
				t.Fatal("native cleanup", m.used)
			}
			m, g = makeGroup()
			st = time.Now()
			if e = g.read(); e != nil {
				t.Fatal(e)
			}
			buildTime = time.Since(st)
			initialSpilled := m.written
			aggs, size := slices.Clone(g.aggs), g.size
			var tasks []task5430
			st = time.Now()
			var exported int64
			for i := range g.t.parts {
				p := &g.t.parts[i]
				if p.groups == 0 && p.out.rows == 0 {
					continue
				}
				if e = g.t.letGo(p); e != nil {
					t.Fatal(e)
				}
				f, e := os.CreateTemp(t.TempDir(), "states-*")
				if e != nil {
					t.Fatal(e)
				}
				rd := bagReader{r: &p.out, eat: true}
				task := task5430{part: i, path: f.Name()}
				for {
					row, e := rd.next()
					if e != nil {
						t.Fatal(e)
					}
					if row == nil {
						break
					}
					n, e := f.Write(row)
					if e != nil || n != len(row) {
						t.Fatal("state copy", e)
					}
					task.bytes += int64(n)
					task.maxRow = max(task.maxRow, n)
				}
				rd.close()
				p.out.clear()
				if e = f.Close(); e != nil {
					t.Fatal(e)
				}
				if task.bytes > 0 {
					tasks = append(tasks, task)
					exported += task.bytes
				}
			}
			prep := time.Since(st)
			t.Logf("prepare source%s key%d tasks%d initialSpilled%d extraWritten%d read%d export%d buildNs%d exportNs%d", name, key, len(tasks), initialSpilled, m.written-initialSpilled, m.read, exported, buildTime.Nanoseconds(), prep.Nanoseconds())
			g.close()
			m.close()
			if m.used != 0 {
				t.Fatal("prepare cleanup", m.used)
			}
			for _, workers := range []int{1, 2, 4} {
				for _, largest := range []bool{false, true} {
					input := slices.Clone(tasks)
					if largest {
						slices.SortStableFunc(input, func(a, b task5430) int { return cmp.Compare(b.bytes, a.bytes) })
					}
					work := make(chan task5430, len(input))
					for _, v := range input {
						work <- v
					}
					close(work)
					replies := make(chan reply5430, len(input))
					var wg sync.WaitGroup
					dir := t.TempDir()
					st = time.Now()
					for range workers {
						wg.Add(1)
						go func() {
							defer wg.Done()
							for v := range work {
								replies <- execute5430(ctx, v, dir, (2<<20)/int64(workers), (1<<30)/int64(workers), aggs, size, fs[key])
							}
						}()
					}
					wg.Wait()
					close(replies)
					merged := map[string]aggregate5430{}
					var writes, reads, maxPeak, maxEnd int64
					var maxTask time.Duration
					for v := range replies {
						if v.err != nil {
							t.Fatal("parallel task", name, key, workers, largest, v.part, v.err)
						}
						for k, a := range v.groups {
							if _, ok := merged[k]; ok {
								t.Fatal("cross-partition duplicate", k)
							}
							merged[k] = a
						}
						writes += v.written
						reads += v.read
						maxPeak = max(maxPeak, v.peak)
						maxEnd = max(maxEnd, v.end)
						maxTask = max(maxTask, v.elapsed)
					}
					if len(merged) != len(want) {
						t.Fatal("parallel count")
					}
					for k, v := range want {
						if merged[k] != v {
							t.Fatal("parallel oracle", k)
						}
					}
					t.Logf("replay source%s key%d workers%d largest%t groups%d bytes%d writes%d reads%d maxWorkerPeak%d peakBound%d maxWorkerEnd%d maxTaskNs%d wallNs%d", name, key, workers, largest, len(merged), exported, writes, reads, maxPeak, maxPeak*int64(workers), maxEnd, maxTask.Nanoseconds(), time.Since(st).Nanoseconds())
				}
			}
		}
	}
}
