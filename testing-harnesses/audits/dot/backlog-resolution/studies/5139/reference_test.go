package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"testing"
)

type rangeKey5139 struct {
	tuple  string
	values []TypedValue
}
type rangeRow5139 struct {
	key     rangeKey5139
	metric  uint64
	project string
}

func rowWire5139(rows []rangeRow5139) []byte {
	b := []byte("KR1")
	for _, r := range rows {
		b = binary.AppendUvarint(b, uint64(len(r.key.tuple)))
		b = append(b, r.key.tuple...)
		b = binary.LittleEndian.AppendUint64(b, r.metric)
	}
	return b
}
func TestNativeAdaptiveDerivedRanges5139(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	head, e := s.TypedCreate(&TypedSchema{Number: 1, Next: 5, Key: []uint32{1, 2, 3}, Fields: []TypedField{{ID: 1, Name: "project", Type: TypedType{Kind: TypedText}, Since: 1}, {ID: 2, Name: "family", Type: TypedType{Kind: TypedUint32}, Since: 1}, {ID: 3, Name: "id", Type: TypedType{Kind: TypedBinary}, Since: 1}, {ID: 4, Name: "metric", Type: TypedType{Kind: TypedUint64}, Since: 1}}}, "actual compound derived ranges")
	must(e)
	rd, e := s.TypedOpen(head.ID, head.Gen)
	must(e)
	schema := rd.Schema()
	must(rd.Close())
	makeKey := func(vals []TypedValue) rangeKey5139 {
		vv := slices.Clone(vals)
		for i := range vv {
			vv[i].B = bytes.Clone(vv[i].B)
		}
		b, e := schema.Tuple(vv)
		must(e)
		return rangeKey5139{string(b), vv}
	}
	var src [2][]rangeRow5139
	for fam, path := range []string{"fixtures/sqlite5003/base.jsonl.gz", "fixtures/pypi4979/events.jsonl.gz"} {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5139"), path))
		must(e)
		z, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(z)
		sc.Buffer(make([]byte, 64<<10), 4<<20)
		for sc.Scan() {
			var x struct {
				Project, ID, Value string
				V                  uint64
			}
			must(json.Unmarshal(sc.Bytes(), &x))
			if fam == 0 {
				must(json.Unmarshal([]byte(x.Value), &x))
			}
			id, e := hex.DecodeString(x.ID)
			must(e)
			if len(id) != 32 {
				t.Fatal("source id", x.ID)
			}
			k := makeKey([]TypedValue{TypedBytes(x.Project), TypedUint(uint64(fam)), TypedBytes(id)})
			src[fam] = append(src[fam], rangeRow5139{k, x.V, x.Project})
		}
		must(sc.Err())
		must(z.Close())
		must(f.Close())
	}
	if len(src[0]) != 16000 || len(src[1]) != 21559 {
		t.Fatal(len(src[0]), len(src[1]))
	}
	source := map[string]rangeRow5139{}
	put := func(rows []rangeRow5139, remove bool) {
		b := TypedBatch{Expect: head.Gen}
		flush := func() {
			if len(b.Ops) == 0 {
				return
			}
			tx, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = tx.Root
			b = TypedBatch{Expect: head.Gen}
		}
		for _, r := range rows {
			if remove {
				delete(source, r.key.tuple)
				b.Ops = append(b.Ops, TypedOp{Op: "delete", Key: r.key.values})
			} else {
				source[r.key.tuple] = r
				b.Ops = append(b.Ops, TypedOp{Op: "put", Key: r.key.values, Set: []TypedCell{{ID: 4, TypedValue: TypedUint(r.metric)}}})
			}
			if len(b.Ops) == 2048 {
				flush()
			}
		}
		flush()
	}
	selected := func(r *TypedRow) rangeRow5139 {
		k := makeKey(r.Values[:3])
		if k.tuple != r.Tuple() {
			t.Fatal("native tuple identity")
		}
		return rangeRow5139{k, r.Values[3].Uint(), string(r.Values[0].B)}
	}
	scan := func(rd *TypedReader, lo, hi []TypedValue) ([]rangeRow5139, int64) {
		var out []rangeRow5139
		st, e := rd.Scan(TypedScan{Fields: []string{"project", "family", "id", "metric"}, From: lo, To: hi, Limit: recScanMax, MaxBytes: 1 << 30}, func(r *TypedRow) error {
			q := selected(r)
			x, ok := source[q.key.tuple]
			if !ok || x.metric != q.metric || x.project != q.project {
				return fmt.Errorf("source oracle %x", q.key.tuple)
			}
			out = append(out, q)
			return nil
		})
		must(e)
		if st.Next != "" || st.Rows != len(out) {
			t.Fatal("incomplete scan")
		}
		return out, st.RowBytes + st.LargeBytes
	}
	put(src[0], false)
	prev := head
	rd, e = s.TypedOpen(head.ID, head.Gen)
	must(e)
	full, _ := scan(rd, nil, nil)
	must(rd.Close())
	const target = 512
	var boundaries []rangeKey5139
	for i := target; i < len(full); i += target {
		boundaries = append(boundaries, full[i].key)
	}
	lower := func(i int) string {
		if i == 0 {
			return ""
		}
		return boundaries[i-1].tuple
	}
	index := func(k string) int {
		return sort.Search(len(boundaries), func(i int) bool { return boundaries[i].tuple > k })
	}
	cache := map[string][]byte{}
	for i := 0; i <= len(boundaries); i++ {
		a, b := i*target, min((i+1)*target, len(full))
		if a < b {
			cache[lower(i)] = rowWire5139(full[a:b])
		}
	}
	var removed []rangeRow5139
	for phase := 1; phase <= 4; phase++ {
		switch phase {
		case 1:
			put(src[1][:512], false)
		case 2:
			put(src[1][512:], false)
		case 3:
			counts := map[string]int{}
			for _, v := range source {
				counts[v.project]++
			}
			hot := ""
			n := 0
			var projects []string
			for k := range counts {
				projects = append(projects, k)
			}
			slices.Sort(projects)
			for _, k := range projects {
				if counts[k] > n {
					hot, n = k, counts[k]
				}
			}
			var keys []string
			for k, v := range source {
				if v.project == hot {
					keys = append(keys, k)
				}
			}
			slices.Sort(keys)
			for i, k := range keys {
				if i%2 == 0 {
					removed = append(removed, source[k])
				}
			}
			put(removed, true)
		case 4:
			var restore []rangeRow5139
			for i, r := range removed {
				if i%2 == 0 {
					restore = append(restore, r)
				}
			}
			put(restore, false)
		}
		changed := map[int]bool{}
		callbacks := 0
		_, _, e = s.TypedDiff(head.ID, prev.Gen, "", head.Gen, []string{"project", "family", "id", "metric"}, false, func(ch *TypedRowChange) error { callbacks++; changed[index(ch.Tuple)] = true; return nil })
		must(e)
		rd, e := s.TypedOpen(head.ID, head.Gen)
		must(e)
		oracle, allBytes := scan(rd, nil, nil)
		if len(oracle) != len(source) {
			t.Fatal("source count")
		}
		newBounds := append([]rangeKey5139{}, boundaries...)
		var added []rangeKey5139
		var visited, split, newPayload int
		var readBytes int64
		for i := range changed {
			var lo, hi []TypedValue
			if i > 0 {
				lo = boundaries[i-1].values
			}
			if i < len(boundaries) {
				hi = boundaries[i].values
			}
			rows, n := scan(rd, lo, hi)
			visited += len(rows)
			readBytes += n
			k := lower(i)
			old := cache[k]
			delete(cache, k)
			var splitRange func([]rangeRow5139, string, []byte)
			splitRange = func(rows []rangeRow5139, k string, old []byte) {
				if len(rows) == 0 {
					return
				}
				if len(rows) > 2*target {
					m := len(rows) / 2
					added = append(added, rows[m].key)
					split++
					splitRange(rows[:m], k, old)
					splitRange(rows[m:], rows[m].key.tuple, nil)
					return
				}
				x := rowWire5139(rows)
				if !bytes.Equal(x, old) {
					newPayload += len(x)
				}
				cache[k] = x
			}
			splitRange(rows, k, old)
		}
		newBounds = append(newBounds, added...)
		slices.SortFunc(newBounds, func(a, b rangeKey5139) int { return bytes.Compare([]byte(a.tuple), []byte(b.tuple)) })
		boundaries = newBounds
		// Independent full regrouping over the new boundaries and exact artifact
		// byte equality. No use of the incremental cache as expected source.
		wantRows := map[string][]rangeRow5139{}
		for _, r := range oracle {
			k := lower(index(r.key.tuple))
			wantRows[k] = append(wantRows[k], r)
		}
		want := map[string][]byte{}
		maxRows := 0
		for k, v := range wantRows {
			want[k] = rowWire5139(v)
			maxRows = max(maxRows, len(v))
		}
		if !reflect.DeepEqual(want, cache) || maxRows > 2*target {
			t.Fatal("derived range coverage", phase, len(want), len(cache), maxRows)
		}
		t.Logf("phase=%d source_rows=%d raw_diff_callbacks=%d affected_original_ranges=%d new_split_boundaries=%d current_ranges=%d nonempty=%d max_rows=%d selected_rows=%d native_scan_logical=%d full_scan_logical=%d changed_payload=%d exact=true", phase, len(source), callbacks, len(changed), split, len(boundaries)+1, len(cache), maxRows, visited, readBytes, allBytes, newPayload)
		must(rd.Close())
		prev = head
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
