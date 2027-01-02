package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

type key5670 struct {
	p, k    string
	present bool
}
type ring5670 struct{ n, nn, sum int64 }

func (a ring5670) add(b ring5670) ring5670 { return ring5670{a.n + b.n, a.nn + b.nn, a.sum + b.sum} }
func (a ring5670) sub(b ring5670) ring5670 { return ring5670{a.n - b.n, a.nn - b.nn, a.sum - b.sum} }
func (a ring5670) mul(b ring5670) ring5670 {
	return ring5670{a.n * b.n, a.nn * b.nn, a.sum*b.nn + a.nn*b.sum}
}
func join5670(k key5670, a, b ring5670, left bool) ring5670 {
	if !k.present {
		b = ring5670{}
	}
	if left && b.n == 0 {
		return ring5670{n: a.n}
	}
	return a.mul(b)
}
func add5670[K comparable](m map[K]ring5670, k K, v ring5670) {
	x := m[k].add(v)
	if x == (ring5670{}) {
		delete(m, k)
	} else {
		m[k] = x
	}
}
func row5670(r *TypedRow, sign int64) (key5670, ring5670, error) {
	if len(r.Values) != 3 || r.Values[0].State != TypedPresent {
		return key5670{}, ring5670{}, fmt.Errorf("source row")
	}
	k := key5670{p: string(r.Values[0].B), present: r.Values[1].State == TypedPresent}
	if k.present {
		k.k = string(r.Values[1].B)
	}
	v := ring5670{n: sign}
	if r.Values[2].State == TypedPresent {
		v.nn = sign
		v.sum = r.Values[2].Int() * sign
	}
	return k, v, nil
}

var fields5670 = []string{"project", "ext", "v"}

func scan5670(s *Store, r *RecordsRoot) (map[key5670]ring5670, error) {
	t, e := s.TypedOpen(r.ID, r.Gen)
	if e != nil {
		return nil, e
	}
	defer t.Close()
	out := map[key5670]ring5670{}
	q := TypedScan{Fields: fields5670}
	for {
		st, e := t.Scan(q, func(r *TypedRow) error {
			k, v, e := row5670(r, 1)
			if e == nil {
				add5670(out, k, v)
			}
			return e
		})
		if e != nil {
			return nil, e
		}
		if st.Next == "" {
			break
		}
		q.After = st.Next
	}
	return out, nil
}
func diff5670(ctx context.Context, s *Store, a, b *RecordsRoot) (map[key5670]ring5670, int, error) {
	if e := ctx.Err(); e != nil {
		return nil, 0, e
	}
	if a.ID != b.ID || a.SchemaHash != b.SchemaHash {
		return nil, 0, fmt.Errorf("source schema or id")
	}
	out := map[key5670]ring5670{}
	count := 0
	x, y, e := s.TypedDiff(a.ID, a.Gen, b.ID, b.Gen, fields5670, false, func(ch *TypedRowChange) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		count++
		for i, r := range []*TypedRow{ch.From, ch.To} {
			if r != nil {
				k, v, e := row5670(r, int64(i*2-1))
				if e != nil {
					return e
				}
				add5670(out, k, v)
			}
		}
		return nil
	})
	if e != nil {
		return nil, count, e
	}
	if x.Commitment() != a.Commitment() || y.Commitment() != b.Commitment() {
		return nil, count, fmt.Errorf("source binding")
	}
	return out, count, nil
}
func whole5670(l, r map[key5670]ring5670, left bool) map[string]ring5670 {
	m := map[string]ring5670{}
	for k, a := range l {
		add5670(m, k.p, join5670(k, a, r[k], left))
	}
	return m
}
func eq5670[K comparable](a, b map[K]ring5670) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
func answer5670(ctx context.Context, s *Store, c *CaptureResult, left bool) (map[string]ring5670, error) {
	how := " JOIN "
	if left {
		how = " LEFT JOIN "
	}
	q := &SQLRequest{Version: sqlVersion, SQL: "SELECT a.project, COUNT(*), COUNT(a.v+b.v), SUM(a.v+b.v) FROM a" + how + "b ON a.project=b.project AND a.ext=b.ext GROUP BY a.project ORDER BY a.project", Capture: c.Series, Generation: c.Generation}
	out := map[string]ring5670{}
	_, e := s.SQL(ctx, q, func(*SQLHead) error { return nil }, func(b []byte) error {
		d := json.NewDecoder(bytes.NewReader(b))
		d.UseNumber()
		var a []any
		if e := d.Decode(&a); e != nil || len(a) != 4 {
			return fmt.Errorf("SQL response")
		}
		p, ok := a[0].(string)
		if !ok {
			return fmt.Errorf("project")
		}
		n := []int64{0, 0, 0}
		for i, v := range a[1:] {
			if v == nil {
				continue
			}
			b, ok := new(big.Rat).SetString(fmt.Sprint(v))
			if !ok || !b.IsInt() || !b.Num().IsInt64() {
				return fmt.Errorf("nonexact numeric SQL")
			}
			n[i] = b.Num().Int64()
		}
		out[p] = ring5670{n[0], n[1], n[2]}
		return nil
	})
	return out, e
}
func binding5670(c *CaptureResult) []byte {
	b := []byte(fmt.Sprintf("%s/%d/%s", c.Series, c.Generation, c.Commitment))
	for _, m := range c.Members {
		b = fmt.Appendf(b, "/%s/%s/%d/%s", m.Name, m.ID, m.Generation, m.Commitment)
	}
	return b
}
func payload5670(a [2]map[string]ring5670, c *CaptureResult) map[string][]byte {
	m := map[string][]byte{"binding": binding5670(c)}
	for i, x := range a {
		for k, v := range x {
			m[fmt.Sprintf("%d:%s", i, k)] = []byte(fmt.Sprintf("%d/%d/%d", v.n, v.nn, v.sum))
		}
	}
	return m
}
func verifyCarrier5670(t *testing.T, s *Store, root *RecordsRoot, a [2]map[string]ring5670, c *CaptureResult) {
	t.Helper()
	r, e := s.RecordsOpen(root.ID, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	m := payload5670(a, c)
	if int64(len(m)) != root.Records {
		t.Fatal("carrier count")
	}
	for k, v := range m {
		b, ok, e := r.Get(k)
		if e != nil || !ok || !bytes.Equal(b, v) {
			t.Fatal("capture-bound persisted aggregate", k, e)
		}
	}
}
func TestNativeCapturedJoinDelta5670(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5670"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type raw struct {
		Project, Filename string
		V                 int64
	}
	var data []raw
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var v raw
		if e = json.Unmarshal(sc.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		data = append(data, v)
	}
	if sc.Err() != nil || len(data) != 21559 {
		t.Fatal("source")
	}
	rootDir := t.TempDir()
	s, e := OpenStore(rootDir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"ext","type":"text","nullable":true},{"name":"v","type":"int64","nullable":true}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	op := func(id, at int, kind string) json.RawMessage {
		q := data[at]
		ext := ""
		if i := strings.LastIndex(q.Filename, "."); i >= 0 {
			ext = q.Filename[i+1:]
		}
		var ev, v any = ext, q.V
		if at%97 == 0 {
			ev = nil
		}
		if at%53 == 0 {
			v = nil
		}
		b, _ := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"id": id, "project": q.Project, "ext": ev, "v": v}})
		return b
	}
	var roots [2]*RecordsRoot
	members := []CaptureMember{}
	for k, n := range []int{2048, 3072} {
		r, e := s.TypedCreate(&schema, "actual independent captured join input")
		if e != nil {
			t.Fatal(e)
		}
		offset := k * 2048
		for i := 0; i < n; i += 256 {
			b := &TypedBatch{}
			for j := i; j < min(n, i+256); j++ {
				b.Raw = append(b.Raw, op(j, offset+j, "insert"))
			}
			if _, e = s.TypedCommit(r.ID, b); e != nil {
				t.Fatal(e)
			}
		}
		roots[k], e = s.RecordsRootAt(r.ID, 0)
		if e != nil {
			t.Fatal(e)
		}
		members = append(members, CaptureMember{Name: []string{"a", "b"}[k], Kind: "records", ID: r.ID})
	}
	series := newUUIDv7()
	carrier, e := s.RecordsCreate("test-only captured join aggregate")
	if e != nil {
		t.Fatal(e)
	}
	var states [2]map[key5670]ring5670
	var result [2]map[string]ring5670
	var prevCap *CaptureResult
	var baseCap *CaptureResult
	var firstCarrier *RecordsRoot
	var firstAnswer [2]map[string]ring5670
	var prev map[string][]byte
	for epoch := 0; epoch < 6; epoch++ {
		oldRoots := roots
		if epoch > 0 {
			count := []int{0, 16, 64, 16, 64, 256}[epoch]
			q := TransactionRequest{Version: transactionVersionAPI}
			for k, r := range roots {
				b := &TypedBatch{}
				for i := 0; i < count; i++ {
					id := i + epoch*128
					if epoch == 3 {
						b.Raw = append(b.Raw, json.RawMessage(fmt.Sprintf(`{"op":"delete","key":[%d]}`, id)))
					} else {
						b.Raw = append(b.Raw, op(id, 10000+k*5000+epoch*211+i*7, "put"))
					}
				}
				if epoch == 4 {
					for i := 0; i < 16; i++ {
						b.Raw = append(b.Raw, op(10000+i, 14000+k*3000+i, "insert"))
					}
				}
				q.Roots = append(q.Roots, TransactionRoot{Records: r.ID, Expect: r.Gen, Typed: b})
			}
			if _, e = s.Transact(t.Context(), q); e != nil {
				t.Fatal("atomic input edit", e)
			}
			for k, r := range roots {
				roots[k], e = s.RecordsRootAt(r.ID, 0)
				if e != nil {
					t.Fatal(e)
				}
			}
		}
		cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), New: epoch == 0, Name: "captured-incremental-join", Members: members}, nil)
		if e != nil {
			t.Fatal(e)
		}
		proof, e := s.CaptureVerify(cap.Series, cap.Generation)
		if e != nil || proof.Commitment != cap.Commitment {
			t.Fatal("capture proof", e)
		}
		for i, m := range cap.Members {
			if m.ID != roots[i].ID || m.Generation != roots[i].Gen || m.Commitment != fmt.Sprintf("%x", roots[i].Commitment()) {
				t.Fatal("captured source", i)
			}
		}
		touched, cross, changed := 0, int64(0), 0
		if epoch == 0 {
			for i, r := range roots {
				states[i], e = scan5670(s, r)
				if e != nil {
					t.Fatal(e)
				}
			}
			for i := range result {
				result[i] = whole5670(states[0], states[1], i == 1)
			}
		} else {
			ds := [2]map[key5670]ring5670{}
			keys := map[key5670]bool{}
			for k := range roots {
				var n int
				ds[k], n, e = diff5670(t.Context(), s, oldRoots[k], roots[k])
				if e != nil {
					t.Fatal(e)
				}
				changed += n
				for k := range ds[k] {
					keys[k] = true
				}
			}
			touched = len(keys)
			for k := range keys {
				a, b := states[0][k], states[1][k]
				x, y := ds[0][k], ds[1][k]
				u, v := a.add(x), b.add(y)
				if u.n < 0 || v.n < 0 || u.nn < 0 || u.nn > u.n || v.nn < 0 || v.nn > v.n {
					t.Fatal("negative state")
				}
				if k.present {
					p := x.mul(b).add(u.mul(y))
					q := a.mul(y).add(x.mul(v))
					r := x.mul(b).add(a.mul(y)).add(x.mul(y))
					if p != q || q != r || r != u.mul(v).sub(a.mul(b)) {
						t.Fatal("cross delta")
					}
					cross += max(x.mul(y).n, -x.mul(y).n)
				}
				for i := range result {
					add5670(result[i], k.p, join5670(k, u, v, i == 1).sub(join5670(k, a, b, i == 1)))
				}
				add5670(states[0], k, x)
				add5670(states[1], k, y)
			}
		}
		for i, r := range roots {
			a, e := scan5670(s, r)
			if e != nil || !eq5670(a, states[i]) {
				t.Fatal("actual native source state", i, e)
			}
		}
		for i := range result {
			q, e := answer5670(t.Context(), s, cap, i == 1)
			if e != nil || !eq5670(q, result[i]) || !eq5670(q, whole5670(states[0], states[1], i == 1)) {
				t.Fatal("native captured SQL exact", epoch, i, e, q, result[i])
			}
		}
		payload := payload5670(result, cap)
		batch := &RecordBatch{Expect: carrier.Gen}
		var keys []string
		for k := range payload {
			keys = append(keys, k)
		}
		for k := range prev {
			if _, ok := payload[k]; !ok {
				keys = append(keys, k)
			}
		}
		slices.Sort(keys)
		for _, k := range keys {
			v, ok := payload[k]
			if !ok {
				batch.Ops = append(batch.Ops, RecordOp{Op: "delete", Key: k})
			} else if !bytes.Equal(v, prev[k]) {
				batch.Ops = append(batch.Ops, RecordOp{Op: "put", Key: k, Value: v})
			}
		}
		rr, e := s.RecordsCommit(carrier.ID, batch)
		if e != nil || !rr.Committed {
			t.Fatal("carrier publish", e)
		}
		carrier = rr.Root
		verifyCarrier5670(t, s, carrier, result, cap)
		if epoch == 0 {
			baseCap = cap
			firstCarrier = carrier
			for i := range result {
				firstAnswer[i] = map[string]ring5670{}
				for k, v := range result[i] {
					firstAnswer[i][k] = v
				}
			}
		} else {
			if epoch == 1 || epoch == 5 {
				for i := range firstAnswer {
					q, e := answer5670(t.Context(), s, baseCap, i == 1)
					if e != nil || !eq5670(q, firstAnswer[i]) {
						t.Fatal("historical capture", e)
					}
				}
			}
			verifyCarrier5670(t, s, firstCarrier, firstAnswer, baseCap)
		}
		var joins int64
		for _, v := range result[0] {
			joins += v.n
		}
		t.Logf("epoch%d exact captured source changes%d distinct join keys%d/%d touched%d crossCount%d joinRows%d nativeNodeB%d nativeChunkB%d carrierOps%d", epoch, changed, len(states[0]), len(states[1]), touched, cross, joins, rr.NodeBytes, rr.ChunkBytes, len(batch.Ops))
		prevCap = cap
		prev = payload
	}
	cc, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, e = diff5670(cc, s, roots[0], roots[0]); e == nil {
		t.Fatal("canceled source diff")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(rootDir)
	if e != nil {
		t.Fatal(e)
	}
	verifyCarrier5670(t, s, carrier, result, prevCap)
	verifyCarrier5670(t, s, firstCarrier, firstAnswer, baseCap)
}
