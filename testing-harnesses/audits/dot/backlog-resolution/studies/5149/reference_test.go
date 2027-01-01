package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"testing"
)

type event5149 struct {
	ID       string `json:"id"`
	Key      string `json:"key"`
	T        uint64 `json:"t"`
	V        uint64 `json:"v"`
	Filename string `json:"filename"`
}
type range5149 struct{ lo, n, state int }

func rowBytes5149(v event5149) []byte {
	id, e := hex.DecodeString(v.ID)
	if e != nil || len(id) != 32 {
		panic("source id")
	}
	b := append([]byte(nil), id...)
	b = binary.LittleEndian.AppendUint64(b, v.T)
	b = binary.LittleEndian.AppendUint64(b, v.V)
	b = binary.AppendUvarint(b, uint64(len(v.Filename)))
	return append(b, v.Filename...)
}
func frame5149(r range5149, events []event5149) []byte {
	b := binary.AppendUvarint([]byte{byte(r.state)}, uint64(r.n))
	for _, v := range events[r.lo : r.lo+r.n] {
		b = append(b, rowBytes5149(v)...)
	}
	return b
}
func TestNativeSharedNestedViews5149(t *testing.T) {
	root := os.Getenv("ZS_ROOT5149")
	f, e := os.Open(filepath.Join(root, "fixtures/pypi4979/events.jsonl.gz"))
	if e != nil {
		t.Fatal(e)
	}
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	var events []event5149
	for sc.Scan() {
		var v event5149
		if e = json.Unmarshal(sc.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		events = append(events, v)
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
	z.Close()
	f.Close()
	if len(events) != 21559 {
		t.Fatal(len(events))
	}
	sort.Slice(events, func(i, j int) bool {
		a, b := events[i], events[j]
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		if a.T != b.T {
			return a.T < b.T
		}
		return a.ID < b.ID
	})
	var groups [][2]int
	for i := 0; i < len(events); {
		j := i + 1
		for j < len(events) && events[j].Key == events[i].Key {
			j++
		}
		groups = append(groups, [2]int{i, j})
		i = j
	}
	if len(groups) != 16 {
		t.Fatal("groups", len(groups))
	}
	key := func(i int) []TypedValue { return []TypedValue{TypedUint(uint64(i))} }
	field := func(id uint32, name string, k TypedKind) TypedField {
		return TypedField{ID: id, Name: name, Type: TypedType{Kind: k}, Since: 1}
	}
	schema := func(fields ...TypedField) *TypedSchema {
		return &TypedSchema{Number: 1, Next: uint32(len(fields) + 1), Key: []uint32{1}, Fields: fields}
	}
	kf := field(1, "ordinal", TypedUint64)
	for _, stride := range []int{64, 16, 8} {
		t.Run(fmt.Sprintf("stride_%d", stride), func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			var ranges []range5149
			for _, g := range groups {
				for i := g[0]; i < g[1]; i += stride {
					ranges = append(ranges, range5149{i, min(64, g[1]-i), 0})
				}
			}
			ranges = append(ranges, range5149{0, 0, 1}, range5149{0, 0, 2}, range5149{len(events), 0, 0})
			if stride == 8 {
				rand.New(rand.NewSource(5148+64+8)).Shuffle(len(ranges), func(i, j int) { ranges[i], ranges[j] = ranges[j], ranges[i] })
			}
			size := func(p string) (logical, alloc int64) {
				must(filepath.WalkDir(p, func(_ string, d fs.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if d.IsDir() {
						return nil
					}
					s, e := d.Info()
					if e != nil {
						return e
					}
					logical += s.Size()
					alloc += s.Sys().(*syscall.Stat_t).Blocks * 512
					return nil
				}))
				return
			}
			storePacked := t.TempDir()
			stock, e := OpenStore(storePacked)
			must(e)
			defer stock.Close()
			storeView := t.TempDir()
			s, e := OpenStore(storeView)
			must(e)
			defer s.Close()
			packed, e := stock.TypedCreate(schema(kf, field(2, "payload", TypedBinary)), "materialized nested parents")
			must(e)
			child, e := s.TypedCreate(schema(kf, field(2, "event", TypedBinary), field(3, "timestamp", TypedUint64), field(4, "size", TypedUint64), field(5, "filename", TypedText)), "immutable shared child source")
			must(e)
			views, e := s.TypedCreate(schema(kf, field(2, "start", TypedUint64), field(3, "count", TypedUint64), field(4, "state", TypedUint64)), "shared range descriptors")
			must(e)
			fill := func(s *Store, h *RecordsRoot, n int, makeOp func(int) TypedOp) *RecordsRoot {
				for i := 0; i < n; {
					b := TypedBatch{Expect: h.Gen}
					end := n
					for ; i < end; i++ {
						b.Ops = append(b.Ops, makeOp(i))
					}
					q, e := s.TypedCommit(h.ID, &b)
					must(e)
					h = q.Root
				}
				return h
			}
			put := func(i int, v ...TypedCell) TypedOp { return TypedOp{Op: "put", Key: key(i), Set: v} }
			cell := func(i uint32, v TypedValue) TypedCell { return TypedCell{ID: i, TypedValue: v} }
			child = fill(s, child, len(events), func(i int) TypedOp {
				v := events[i]
				id, e := hex.DecodeString(v.ID)
				must(e)
				return put(i, cell(2, TypedBytes(id)), cell(3, TypedUint(v.T)), cell(4, TypedUint(v.V)), cell(5, TypedBytes(v.Filename)))
			})
			views = fill(s, views, len(ranges), func(i int) TypedOp {
				v := ranges[i]
				return put(i, cell(2, TypedUint(uint64(v.lo))), cell(3, TypedUint(uint64(v.n))), cell(4, TypedUint(uint64(v.state))))
			})
			packed = fill(stock, packed, len(ranges), func(i int) TypedOp { return put(i, cell(2, TypedBytes(frame5149(ranges[i], events)))) })
			// Capture current heads exactly before either changes. All subsequent reader
			// bindings explicitly verify the historical commitment and schema identity.
			cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "nested-view-test", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "child", Kind: "records", ID: child.ID}, {Name: "parents", Kind: "records", ID: views.ID}}}, nil)
			must(e)
			if len(cap.Members) != 2 || len(cap.Missing) != 0 {
				t.Fatal(cap)
			}
			var cm, vm CaptureMember
			for _, m := range cap.Members {
				if m.Name == "child" {
					cm = m
				}
				if m.Name == "parents" {
					vm = m
				}
			}
			if cm.Generation != child.Gen || vm.Generation != views.Gen || cm.Commitment != hex.EncodeToString(child.commit[:]) || vm.Commitment != hex.EncodeToString(views.commit[:]) {
				t.Fatal("wrong capture")
			}
			childSchema := child.SchemaHash
			viewSchema := views.SchemaHash
			openBound := func(s *Store, m CaptureMember, h [32]byte, gen uint64) (*TypedReader, error) {
				rd, e := s.TypedOpen(m.ID, gen)
				if e != nil {
					return nil, e
				}
				r := rd.Root()
				if r.Gen != m.Generation || hex.EncodeToString(r.commit[:]) != m.Commitment || r.SchemaHash != h {
					rd.Close()
					return nil, fmt.Errorf("wrong immutable view source")
				}
				return rd, nil
			}
			verify := func(s *Store, c, v CaptureMember, begin, end int) (int64, int, int, [32]byte) {
				pr, e := openBound(s, v, viewSchema, v.Generation)
				must(e)
				defer pr.Close()
				cr, e := openBound(s, c, childSchema, c.Generation)
				must(e)
				defer cr.Close()
				var rr []range5149
				stat, e := pr.Scan(TypedScan{Fields: []string{"ordinal", "start", "count", "state"}, From: key(begin), To: key(end), MaxBytes: 1 << 30, Limit: recScanMax}, func(r *TypedRow) error {
					v := r.Values
					i := len(rr) + begin
					if int(v[0].Uint()) != i {
						return fmt.Errorf("parent order")
					}
					q := range5149{int(v[1].Uint()), int(v[2].Uint()), int(v[3].Uint())}
					if q.lo < 0 || q.n < 0 || q.lo > len(events) || q.n > len(events)-q.lo || q.state > 2 || q.state != 0 && q.n != 0 || q != ranges[i] {
						return fmt.Errorf("bad descriptor")
					}
					rr = append(rr, q)
					return nil
				})
				must(e)
				if len(rr) != end-begin || stat.Next != "" {
					t.Fatal("short parent scan")
				}
				var cuts [][2]int
				for _, r := range rr {
					if r.n != 0 {
						cuts = append(cuts, [2]int{r.lo, r.lo + r.n})
					}
				}
				sort.Slice(cuts, func(i, j int) bool { return cuts[i][0] < cuts[j][0] })
				unique := make([][2]int, 0, len(cuts))
				for _, q := range cuts {
					if len(unique) > 0 && q[0] <= unique[len(unique)-1][1] {
						p := &unique[len(unique)-1]
						p[1] = max(p[1], q[1])
					} else {
						unique = append(unique, q)
					}
				}
				vals := map[int][]byte{}
				raw := stat.RowBytes + stat.LargeBytes
				for _, q := range unique {
					st, e := cr.Scan(TypedScan{Fields: []string{"ordinal", "event", "timestamp", "size", "filename"}, From: key(q[0]), To: key(q[1]), Limit: recScanMax, MaxBytes: 1 << 30}, func(r *TypedRow) error {
						v := r.Values
						i := int(v[0].Uint())
						if i < q[0] || i >= q[1] || vals[i] != nil {
							return fmt.Errorf("child key")
						}
						b := append([]byte(nil), v[1].B...)
						b = binary.LittleEndian.AppendUint64(b, v[2].Uint())
						b = binary.LittleEndian.AppendUint64(b, v[3].Uint())
						b = binary.AppendUvarint(b, uint64(len(v[4].B)))
						b = append(b, v[4].B...)
						if !bytes.Equal(b, rowBytes5149(events[i])) {
							return fmt.Errorf("child value %d", i)
						}
						vals[i] = b
						return nil
					})
					must(e)
					if st.Rows != q[1]-q[0] || st.Next != "" {
						t.Fatal("short child range")
					}
					raw += st.RowBytes + st.LargeBytes
				}
				h := sha256.New()
				logical := 0
				for _, r := range rr {
					b := binary.AppendUvarint([]byte{byte(r.state)}, uint64(r.n))
					for i := r.lo; i < r.lo+r.n; i++ {
						v := vals[i]
						if v == nil {
							t.Fatal("missing child", i)
						}
						b = append(b, v...)
						logical++
					}
					if !bytes.Equal(b, frame5149(r, events)) {
						t.Fatal("parent frame mismatch")
					}
					h.Write(b)
				}
				var sum [32]byte
				copy(sum[:], h.Sum(nil))
				return raw, logical, len(vals), sum
			}
			for _, span := range [][2]int{{0, len(ranges)}, {len(ranges) / 3, min(len(ranges), len(ranges)/3+64)}, {len(ranges) - 3, len(ranges)}} {
				rd, e := stock.TypedOpen(packed.ID, packed.Gen)
				must(e)
				i := span[0]
				h := sha256.New()
				st, e := rd.Scan(TypedScan{Fields: []string{"ordinal", "payload"}, From: key(span[0]), To: key(span[1]), Limit: recScanMax, MaxBytes: 1 << 30}, func(row *TypedRow) error {
					if i >= span[1] || int(row.Values[0].Uint()) != i || !bytes.Equal(row.Values[1].B, frame5149(ranges[i], events)) {
						return fmt.Errorf("materialized parent %d", i)
					}
					h.Write(row.Values[1].B)
					i++
					return nil
				})
				must(e)
				must(rd.Close())
				if st.Next != "" || i != span[1] {
					t.Fatal("packed scan")
				}
				raw, logical, unique, sum := verify(s, cm, vm, span[0], span[1])
				if !bytes.Equal(sum[:], h.Sum(nil)) {
					t.Fatal("exact root projection")
				}
				t.Logf("stride=%d span=%v parents=%d logical_children=%d unique_children=%d packed_raw=%d shared_raw=%d exact=true", stride, span, i-span[0], logical, unique, st.RowBytes+st.LargeBytes, raw)
			}
			pl, pa := size(storePacked)
			vl, va := size(storeView)
			t.Logf("stride=%d packed_logical=%d shared_logical=%d packed_allocated=%d shared_allocated=%d", stride, pl, vl, pa, va)
			for _, ss := range []*Store{stock, s} {
				v, e := ss.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v)
				}
			}
			// Shift the child head but retain exact old capture. Wrong-generation reuse
			// must fail before a child range is scanned; source retention must honor pin.
			q, e := s.TypedCommit(child.ID, &TypedBatch{Expect: child.Gen, Ops: []TypedOp{{Op: "update", Key: key(0), Set: []TypedCell{cell(4, TypedUint(events[0].V+1))}}}})
			must(e)
			if rd, e := openBound(s, cm, childSchema, q.Root.Gen); e == nil {
				rd.Close()
				t.Fatal("wrong generation accepted")
			}
			_, e = s.RecordsRetain(child.ID, 1)
			must(e)
			must(s.Close())
			s, e = OpenStore(storeView)
			must(e)
			defer s.Close()
			c, e := s.CaptureAt(cap.Series, cap.Generation, true)
			must(e)
			if len(c.Missing) != 0 || c.Commitment != cap.Commitment || len(c.Members) != 2 {
				t.Fatal(c)
			}
			for _, m := range c.Members {
				var want CaptureMember
				switch m.Name {
				case "child":
					want = cm
				case "parents":
					want = vm
				default:
					t.Fatal("unknown capture member")
				}
				if m.ID != want.ID || m.Generation != want.Generation || m.Commitment != want.Commitment {
					t.Fatal("changed captured member", m)
				}
			}
			_, _, _, _ = verify(s, cm, vm, 0, len(ranges))
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v)
			}
			t.Log("historical immutable child and parent roots exact after source head advance, retention and reopen")
		})
	}
}
