package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

type nestedGroupKey5130 struct {
	Project string
	Day     int64
}
type nestedEvent5130 struct {
	ID   string `json:"id"`
	File string `json:"filename"`
	Size uint64 `json:"v"`
	Time int64  `json:"t"`
	SHA  string `json:"sha256"`
}
type nestedRow5130 struct {
	State byte
	Items []nestedEvent5130
}

var nestedNames5130 = []string{"shape", "event_id", "filename", "size", "timestamp", "sha256"}

func encodeNested5130(row nestedRow5130) [][]byte {
	p := make([][]byte, 6)
	p[0] = binary.AppendUvarint([]byte{row.State}, uint64(len(row.Items)))
	add := func(b []byte, s string) []byte { return append(binary.AppendUvarint(b, uint64(len(s))), s...) }
	for _, v := range row.Items {
		p[1] = add(p[1], v.ID)
		p[2] = add(p[2], v.File)
		p[3] = binary.LittleEndian.AppendUint64(p[3], v.Size)
		p[4] = binary.LittleEndian.AppendUint64(p[4], uint64(v.Time))
		p[5] = add(p[5], v.SHA)
	}
	return p
}
func packNested5130(p [][]byte) []byte {
	b := []byte{'N', 'R', '1'}
	for _, x := range p {
		b = binary.AppendUvarint(b, uint64(len(x)))
		b = append(b, x...)
	}
	return b
}
func unpackNested5130(b []byte) ([][]byte, error) {
	if len(b) < 3 || string(b[:3]) != "NR1" {
		return nil, fmt.Errorf("row frame")
	}
	r := bytes.NewReader(b[3:])
	p := make([][]byte, 6)
	for i := range p {
		n, e := binary.ReadUvarint(r)
		if e != nil || n > uint64(r.Len()) {
			return nil, fmt.Errorf("field length")
		}
		p[i] = make([]byte, n)
		if _, e = io.ReadFull(r, p[i]); e != nil {
			return nil, e
		}
	}
	if r.Len() != 0 {
		return nil, fmt.Errorf("trailing row")
	}
	return p, nil
}
func decodeNested5130(p [][]byte) (r nestedRow5130, e error) {
	if len(p) != 6 || len(p[0]) < 2 || p[0][0] > 2 {
		return r, fmt.Errorf("shape")
	}
	r.State = p[0][0]
	n, k := binary.Uvarint(p[0][1:])
	if k != len(p[0])-1 || n > 256 || r.State != 2 && n != 0 {
		return r, fmt.Errorf("list count")
	}
	if n == 0 {
		for _, b := range p[1:] {
			if len(b) != 0 {
				return r, fmt.Errorf("nonempty absent values")
			}
		}
		return r, nil
	}
	if uint64(len(p[3])) != n*8 || uint64(len(p[4])) != n*8 {
		return r, fmt.Errorf("numeric count")
	}
	readers := []*bytes.Reader{bytes.NewReader(p[1]), bytes.NewReader(p[2]), bytes.NewReader(p[5])}
	get := func(rd *bytes.Reader) (string, error) {
		n, e := binary.ReadUvarint(rd)
		if e != nil || n > uint64(rd.Len()) {
			return "", fmt.Errorf("string count")
		}
		b := make([]byte, n)
		_, e = io.ReadFull(rd, b)
		return string(b), e
	}
	for i := 0; i < int(n); i++ {
		v := nestedEvent5130{Size: binary.LittleEndian.Uint64(p[3][8*i:]), Time: int64(binary.LittleEndian.Uint64(p[4][8*i:]))}
		if v.ID, e = get(readers[0]); e != nil {
			return r, e
		}
		if v.File, e = get(readers[1]); e != nil {
			return r, e
		}
		if v.SHA, e = get(readers[2]); e != nil {
			return r, e
		}
		r.Items = append(r.Items, v)
	}
	for _, rd := range readers {
		if rd.Len() != 0 {
			return r, fmt.Errorf("trailing child values")
		}
	}
	return r, nil
}
func TestNativeNestedProjectionEconomics5130(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5130"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	groups := map[nestedGroupKey5130][]nestedEvent5130{}
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	n := 0
	for sc.Scan() {
		var v struct {
			Project string `json:"project"`
			nestedEvent5130
		}
		must(json.Unmarshal(sc.Bytes(), &v))
		if v.Project == "" || v.ID == "" || v.File == "" {
			t.Fatal("missing real values")
		}
		k := nestedGroupKey5130{v.Project, v.Time / 86400000000}
		groups[k] = append(groups[k], v.nestedEvent5130)
		n++
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if n != 21559 || len(groups) != 3531 {
		t.Fatal(n, len(groups))
	}
	var keys []nestedGroupKey5130
	for k := range groups {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b nestedGroupKey5130) int {
		if a.Project < b.Project {
			return -1
		}
		if a.Project > b.Project {
			return 1
		}
		if a.Day < b.Day {
			return -1
		}
		if a.Day > b.Day {
			return 1
		}
		return 0
	})
	var orig []nestedRow5130
	for _, k := range keys {
		v := groups[k]
		for i := 0; i < len(v); i += 256 {
			orig = append(orig, nestedRow5130{2, slices.Clone(v[i:min(len(v), i+256)])})
		}
	}
	// These are explicit synthetic state controls, never labeled as real source rows.
	orig = append(orig, nestedRow5130{State: 0}, nestedRow5130{State: 1}, nestedRow5130{State: 2})
	for _, r := range orig {
		p := encodeNested5130(r)
		v, e := unpackNested5130(packNested5130(p))
		must(e)
		got, e := decodeNested5130(v)
		must(e)
		if !reflect.DeepEqual(got, r) {
			t.Fatal("wire oracle", r, got)
		}
	}
	// Malformed, independently altered parent and child frames must fail the
	// test-only representation before interpretation; native storage is opaque.
	p := encodeNested5130(orig[0])
	p[0] = []byte{2, 0}
	if _, e := decodeNested5130(p); e == nil {
		t.Fatal("accepted mismatched shape")
	}
	bad := append(packNested5130(encodeNested5130(orig[0])), 1)
	if _, e := unpackNested5130(bad); e == nil {
		t.Fatal("accepted extra row bytes")
	}
	key := func(i int) []TypedValue { return []TypedValue{TypedUint(uint64(i))} }
	type arm struct {
		root      string
		s         *Store
		head, old *RecordsRoot
		vertical  bool
	}
	var arms []arm
	size := func(root string) (logical, allocated int64) {
		must(filepath.WalkDir(root, func(_ string, de fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if de.IsDir() {
				return nil
			}
			st, e := de.Info()
			if e != nil {
				return e
			}
			logical += st.Size()
			allocated += st.Sys().(*syscall.Stat_t).Blocks * 512
			return nil
		}))
		return
	}
	for _, vertical := range []bool{false, true} {
		d := t.TempDir()
		s, e := OpenStore(d)
		must(e)
		fields := []TypedField{{ID: 1, Name: "key", Type: TypedType{Kind: TypedUint64}, Since: 1}}
		names := []string{"packed"}
		if vertical {
			names = nestedNames5130
		}
		for i, name := range names {
			fields = append(fields, TypedField{ID: uint32(i + 2), Name: name, Type: TypedType{Kind: TypedBinary}, Since: 1})
		}
		h, e := s.TypedCreate(&TypedSchema{Number: 1, Next: uint32(len(fields) + 1), Key: []uint32{1}, Fields: fields}, "nested projection test")
		must(e)
		arms = append(arms, arm{d, s, h, nil, vertical})
	}
	update := func(a *arm, base []nestedRow5130, indices []int, full bool) {
		b := TypedBatch{Expect: a.head.Gen}
		flush := func() {
			if len(b.Ops) == 0 {
				return
			}
			r, e := a.s.TypedCommit(a.head.ID, &b)
			must(e)
			a.head = r.Root
			b = TypedBatch{Expect: a.head.Gen}
		}
		for _, i := range indices {
			p := encodeNested5130(base[i])
			var cells []TypedCell
			op := "put"
			if a.vertical {
				for j, x := range p {
					if !full && j != 3 {
						continue
					}
					cells = append(cells, TypedCell{ID: uint32(j + 2), TypedValue: TypedBytes(x)})
				}
				if !full {
					op = "update"
				}
			} else {
				cells = []TypedCell{{ID: 2, TypedValue: TypedBytes(packNested5130(p))}}
			}
			b.Ops = append(b.Ops, TypedOp{Op: op, Key: key(i), Set: cells})
			if len(b.Ops) == 256 {
				flush()
			}
		}
		flush()
	}
	ids := make([]int, len(orig))
	for i := range ids {
		ids[i] = i
	}
	rows := slices.Clone(orig)
	for i := range arms {
		update(&arms[i], rows, ids, true)
		arms[i].old = arms[i].head
	}
	check := func(a *arm, h *RecordsRoot, want []nestedRow5130, phase int, profile string) {
		rd, e := a.s.TypedOpen(h.ID, h.Gen)
		must(e)
		defer rd.Close()
		if profile == "full" {
			names := []string{"packed"}
			if a.vertical {
				names = nestedNames5130
			}
			idx := 0
			var m1, m2 runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m1)
			st := time.Now()
			scan, e := rd.Scan(TypedScan{Fields: names, Limit: recScanMax, MaxBytes: 1 << 30}, func(row *TypedRow) error {
				var p [][]byte
				if a.vertical {
					for _, v := range row.Values {
						p = append(p, v.B)
					}
				} else {
					var e error
					p, e = unpackNested5130(row.Values[0].B)
					if e != nil {
						return e
					}
				}
				got, e := decodeNested5130(p)
				if e != nil {
					return e
				}
				if idx >= len(want) || !reflect.DeepEqual(got, want[idx]) {
					return fmt.Errorf("row %d mismatch", idx)
				}
				idx++
				return nil
			})
			must(e)
			runtime.ReadMemStats(&m2)
			if idx != len(want) || scan.Next != "" {
				t.Fatal("incomplete full scan")
			}
			t.Logf("phase=%d vertical=%t full_rows=%d logical=%d alloc=%d elapsed=%s", phase, a.vertical, idx, scan.RowBytes+scan.LargeBytes, m2.TotalAlloc-m1.TotalAlloc, time.Since(st))
			return
		}
		names := []string{"packed"}
		if a.vertical {
			names = []string{"shape", "size"}
		}
		for _, span := range [][2]int{{0, len(want)}, {len(want) / 3, len(want)/3 + 16}, {len(want) - 5, len(want)}} {
			idx := span[0]
			var m1, m2 runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m1)
			st := time.Now()
			scan, e := rd.Scan(TypedScan{Fields: names, From: key(span[0]), To: key(span[1]), Limit: recScanMax, MaxBytes: 1 << 30}, func(row *TypedRow) error {
				var shape, values []byte
				if a.vertical {
					shape, values = row.Values[0].B, row.Values[1].B
				} else {
					p, e := unpackNested5130(row.Values[0].B)
					if e != nil {
						return e
					}
					shape, values = p[0], p[3]
				}
				if idx >= span[1] {
					return fmt.Errorf("range count")
				}
				w := encodeNested5130(want[idx])
				if !bytes.Equal(shape, w[0]) || !bytes.Equal(values, w[3]) {
					return fmt.Errorf("projected size shape mismatch %d", idx)
				}
				idx++
				return nil
			})
			must(e)
			runtime.ReadMemStats(&m2)
			if idx != span[1] || scan.Next != "" {
				t.Fatal("incomplete projection")
			}
			t.Logf("phase=%d vertical=%t span=%v selected_rows=%d logical=%d alloc=%d elapsed=%s", phase, a.vertical, span, scan.Rows, scan.RowBytes+scan.LargeBytes, m2.TotalAlloc-m1.TotalAlloc, time.Since(st))
		}
	}
	for phase := 0; phase < 3; phase++ {
		if phase > 0 {
			count := 20
			if phase == 2 {
				count = 1024
			}
			var edit []int
			for i := 0; i < count; i++ {
				ix := (i*83 + 19) % (len(rows) - 3)
				if slices.Contains(edit, ix) {
					continue
				}
				r := rows[ix]
				r.Items = slices.Clone(r.Items)
				r.Items[0].Size = orig[(ix+13)%(len(rows)-3)].Items[0].Size
				rows[ix] = r
				edit = append(edit, ix)
			}
			for i := range arms {
				update(&arms[i], rows, edit, false)
			}
		}
		for i := range arms {
			a := &arms[i]
			check(a, a.head, rows, phase, "full")
			check(a, a.head, rows, phase, "selected")
			l, p := size(a.root)
			t.Logf("phase=%d vertical=%t store_logical=%d store_allocated=%d", phase, a.vertical, l, p)
		}
	}
	for i := range arms {
		a := &arms[i]
		check(a, a.old, orig, 3, "full")
		v, e := a.s.Verify(true)
		must(e)
		if len(v.Issues) != 0 {
			t.Fatal("native deep", v.Issues)
		}
		must(a.s.Close())
		a.s, e = OpenStore(a.root)
		must(e)
		check(a, a.head, rows, 4, "full")
		must(a.s.Close())
	}
	// Hash the independently ordered actual nested values for external replay.
	h := sha256.New()
	for _, r := range orig {
		h.Write(packNested5130(encodeNested5130(r)))
	}
	t.Logf("source_events=%d original_group_rows=%d canonical_sha=%x", n, len(orig)-3, h.Sum(nil))
	var witness struct {
		Groups       int
		Events       int
		Rows         int
		CanonicalSHA string `json:"canonical_sha"`
	}
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_ROOT5130"), "studies/5130/out/oracle.json"))
	must(e)
	must(json.Unmarshal(b, &witness))
	if witness.Groups != len(groups) || witness.Events != n || witness.Rows != len(orig)-3 || fmt.Sprintf("%x", h.Sum(nil)) != witness.CanonicalSHA {
		t.Fatal("independent Python canonical witness", witness)
	}
}
