package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

type projected5136 struct {
	Key, Size uint64
	State     TypedState
}

func pack5136(v []projected5136) []byte {
	b := []byte("PRJ1")
	for _, x := range v {
		b = binary.LittleEndian.AppendUint64(b, x.Key)
		b = append(b, byte(x.State))
		if x.State == TypedPresent {
			b = binary.LittleEndian.AppendUint64(b, x.Size)
		}
	}
	return b
}
func TestTypedDerivedPartitionInvalidation5136(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "size", Type: TypedType{Kind: TypedUint64}, Since: 1, Nullable: true, Optional: true}, {ID: 3, Name: "name", Type: TypedType{Kind: TypedText}, Since: 1}}}
	head, e := s.TypedCreate(schema, "actual stable derived partitions")
	must(e)
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5136"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	count := 0
	expected := map[uint64]projected5136{}
	names := map[uint64]string{}
	key := func(i uint64) []TypedValue { return []TypedValue{TypedUint(i)} }
	b := TypedBatch{Expect: head.Gen}
	flush := func() {
		if len(b.Ops) == 0 {
			return
		}
		r, e := s.TypedCommit(head.ID, &b)
		must(e)
		head = r.Root
		b = TypedBatch{Expect: head.Gen}
	}
	for sc.Scan() {
		var x struct {
			V        uint64
			Filename string
		}
		must(json.Unmarshal(sc.Bytes(), &x))
		id := uint64(count)
		count++
		v := TypedUint(x.V)
		if id%31 == 0 {
			v = TypedValue{State: TypedNull}
		} else if id%37 == 0 {
			v = TypedValue{State: TypedMissing}
		}
		expected[id] = projected5136{id, v.Uint(), v.State}
		names[id] = x.Filename
		cells := []TypedCell{{ID: 3, TypedValue: TypedBytes(x.Filename)}}
		if v.State != TypedMissing {
			cells = append(cells, TypedCell{ID: 2, TypedValue: v})
		}
		b.Ops = append(b.Ops, TypedOp{Op: "put", Key: key(id), Set: cells})
		if len(b.Ops) == 2048 {
			flush()
		}
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	flush()
	if count != 21559 {
		t.Fatal(count)
	}
	const width = 512
	decode := func(r *TypedRow) projected5136 {
		v := r.Values[1]
		var x uint64
		if v.State == TypedPresent {
			x = v.Uint()
		}
		return projected5136{r.Values[0].Uint(), x, v.State}
	}
	partition := func(rd *TypedReader, field string, p uint64) ([]projected5136, int64) {
		var a []projected5136
		q := TypedScan{Fields: []string{"id", field}, From: key(p * width), To: key((p + 1) * width), Limit: recScanMax, MaxBytes: 1 << 30}
		st, e := rd.Scan(q, func(r *TypedRow) error { a = append(a, decode(r)); return nil })
		must(e)
		if st.Next != "" {
			t.Fatal("partition not complete")
		}
		return a, st.RowBytes + st.LargeBytes
	}
	full := func(rd *TypedReader, field string) (map[uint64][]byte, int64) {
		grouped := map[uint64][]projected5136{}
		st, e := rd.Scan(TypedScan{Fields: []string{"id", field}, Limit: recScanMax, MaxBytes: 1 << 30}, func(r *TypedRow) error {
			x := decode(r)
			grouped[x.Key/width] = append(grouped[x.Key/width], x)
			if want, ok := expected[x.Key]; !ok || x != want {
				return fmt.Errorf("source oracle %d %v %v", x.Key, x, expected[x.Key])
			}
			return nil
		})
		must(e)
		if st.Next != "" || st.Rows != len(expected) {
			t.Fatal("full projection coverage")
		}
		out := map[uint64][]byte{}
		for p, x := range grouped {
			out[p] = pack5136(x)
		}
		return out, st.RowBytes + st.LargeBytes
	}
	baseline := head
	prev := head
	rd, e := s.TypedOpen(head.ID, head.Gen)
	must(e)
	cache, _ := full(rd, "size")
	must(rd.Close())
	oldCache := map[uint64][32]byte{}
	for p, b := range cache {
		oldCache[p] = sha256.Sum256(b)
	}
	for phase := 1; phase <= 5; phase++ {
		field := "size"
		if phase == 5 {
			field = "bytes"
		}
		b := TypedBatch{Expect: head.Gen}
		switch phase {
		case 1: // exact nonselected field edits, no artifact data change
			for i := 0; i < 20; i++ {
				k := uint64(i*773+11) % uint64(count)
				names[k] += ".changed"
				b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(k), Set: []TypedCell{{ID: 3, TypedValue: TypedBytes(names[k])}}})
			}
		case 2, 3:
			n := 20
			if phase == 3 {
				n = 1024
			}
			for i := 0; i < n; i++ {
				k := uint64(i*83+13) % uint64(count)
				x := expected[k]
				x.Size = expected[(k+17)%uint64(count)].Size + 1
				x.State = TypedPresent
				expected[k] = x
				b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(k), Set: []TypedCell{{ID: 2, TypedValue: TypedUint(x.Size)}}})
			}
		case 4: // interior deletion and insertion into new fixed key partitions
			for i := 0; i < 10; i++ {
				k := uint64(i*1231 + 5)
				delete(expected, k)
				b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: key(k)})
				n := uint64(count + i*513)
				v := uint64(i + 5)
				expected[n] = projected5136{n, v, TypedPresent}
				b.Ops = append(b.Ops, TypedOp{Op: "put", Key: key(n), Set: []TypedCell{{ID: 2, TypedValue: TypedUint(v)}, {ID: 3, TypedValue: TypedBytes("explicit insertion control")}}})
			}
		case 5:
			b.Evolve = []TypedChange{{Op: "rename", Name: "size", To: "bytes"}}
		}
		tx, e := s.TypedCommit(head.ID, &b)
		must(e)
		head = tx.Root
		rd, e := s.TypedOpen(head.ID, head.Gen)
		must(e)
		oracle, readAll := full(rd, field)
		rebuild := map[uint64]bool{}
		callbacks := 0
		sameSchema := prev.SchemaHash == head.SchemaHash
		if sameSchema {
			_, _, e = s.TypedDiff(head.ID, prev.Gen, "", head.Gen, []string{"id", field}, false, func(ch *TypedRowChange) error {
				callbacks++
				if ch.From != nil && ch.To != nil && decode(ch.From) == decode(ch.To) {
					return nil
				}
				if ch.From != nil {
					rebuild[decode(ch.From).Key/width] = true
				}
				if ch.To != nil {
					rebuild[decode(ch.To).Key/width] = true
				}
				return nil
			})
			must(e)
		} else { // row-diff sees no schema-only meaning changes: conservative fallback.
			_, _, e = s.TypedDiff(head.ID, prev.Gen, "", head.Gen, []string{"id", field}, false, func(ch *TypedRowChange) error { callbacks++; return nil })
			must(e)
			if callbacks != 0 {
				t.Fatal("schema-only fixture changed row bodies")
			}
			for p := range cache {
				rebuild[p] = true
			}
			for p := range oracle {
				rebuild[p] = true
			}
		}
		var readChanged int64
		var visited int
		var newBytes int
		for p := range rebuild {
			a, n := partition(rd, field, p)
			readChanged += n
			visited += len(a)
			if len(a) == 0 {
				delete(cache, p)
				continue
			}
			b := pack5136(a)
			if !bytes.Equal(cache[p], b) {
				newBytes += len(b)
			}
			cache[p] = b
		}
		if !reflect.DeepEqual(cache, oracle) {
			t.Fatal("invalidated projection differs from full rebuild", phase)
		}
		if phase == 1 && (len(rebuild) != 0 || callbacks != 20) {
			t.Fatal("unselected edit invalidation", callbacks, rebuild)
		}
		if phase == 2 && (len(rebuild) == 0 || len(rebuild) >= len(cache)) {
			t.Fatal("localized update controls")
		}
		if phase == 5 && sameSchema {
			t.Fatal("schema hash unchanged")
		}
		t.Logf("phase=%d same_schema=%t raw_diff_callbacks=%d partitions_recomputed=%d total_partitions=%d projected_rows_touched=%d full_source_logical=%d selected_source_logical=%d changed_payload_bytes=%d exact=true", phase, sameSchema, callbacks, len(rebuild), len(cache), visited, readAll, readChanged, newBytes)
		must(rd.Close())
		prev = head
	}
	// A newly added default changes logical projection even with zero raw row
	// changes. Never reuse a same-row-digest projection across such a schema cut.
	before := head
	r, e := s.TypedCommit(head.ID, &TypedBatch{Expect: head.Gen, Evolve: []TypedChange{{Op: "add", Field: &typedFieldJSON{Name: "new_default", Type: TypedType{Kind: TypedUint64}, Default: json.RawMessage("7")}}}})
	must(e)
	head = r.Root
	changes := 0
	_, _, e = s.TypedDiff(head.ID, before.Gen, "", head.Gen, []string{"id", "new_default"}, false, func(*TypedRowChange) error { changes++; return nil })
	must(e)
	if changes != 0 || head.SchemaHash == before.SchemaHash {
		t.Fatal("schema-only delta", changes)
	}
	d, e := s.TypedOpen(head.ID, head.Gen)
	must(e)
	st, e := d.Scan(TypedScan{Fields: []string{"new_default"}, Limit: recScanMax, MaxBytes: 1 << 30}, func(row *TypedRow) error {
		if row.Values[0].State != TypedPresent || row.Values[0].Uint() != 7 {
			return fmt.Errorf("default semantics")
		}
		return nil
	})
	must(e)
	must(d.Close())
	if st.Rows != len(expected) {
		t.Fatal("new default projected row count")
	}
	// The original root remains byte-identical across all updates.
	first, e := s.TypedOpen(baseline.ID, baseline.Gen)
	must(e)
	if first.Root().commit != baseline.commit {
		t.Fatal("original generation identity")
	}
	keys := mapKeys5136(oldCache)
	slices.Sort(keys)
	for _, p := range keys {
		a, _ := partition(first, "size", p)
		if sha256.Sum256(pack5136(a)) != oldCache[p] {
			t.Fatal("old artifact partition", p)
		}
	}
	must(first.Close())
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
func mapKeys5136(m map[uint64][32]byte) []uint64 {
	var k []uint64
	for p := range m {
		k = append(k, p)
	}
	return k
}
