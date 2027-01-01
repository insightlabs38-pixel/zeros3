package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type recordNeed5102 struct {
	n    uint32
	node bool
}

// Full native descriptor closure is the independent oracle. Never read value
// bodies for planning; the receiver subsequently checks all actual bytes.
func closure5102(s *Store, r *RecordsRoot) (map[[32]byte]recordNeed5102, error) {
	out := map[[32]byte]recordNeed5102{}
	var walk func(volRef) error
	walk = func(ref volRef) error {
		if ref.n == 0 {
			return nil
		}
		if _, ok := out[ref.sum]; ok {
			return nil
		}
		out[ref.sum] = recordNeed5102{ref.n, true}
		x, e := s.mapNode(recMap, ref)
		if e != nil {
			return e
		}
		for _, k := range x.kids {
			if e = walk(k); e != nil {
				return e
			}
		}
		for _, raw := range x.vals {
			v, e := recDecode(raw)
			if e != nil {
				return e
			}
			for _, c := range v.chunks {
				out[c.sum] = recordNeed5102{uint32(c.n), false}
			}
		}
		return nil
	}
	return out, walk(r.tree)
}

// Candidate planner for a sequence, intentionally not a production archive.
// Dictionary candidates come ONLY from the initial named base. In particular
// a transient predecessor may not supply a dictionary before its data arrives.
func plan5102(s *Store, base *RecordsRoot, roots []*RecordsRoot, reuseBase bool) (*changesPlan, error) {
	p := &changesPlan{raw: map[[32]byte][]byte{}, seen: map[[32]byte]bool{}, place: map[[32]byte]string{}}
	var prev volRef
	if base != nil {
		prev = base.tree
	}
	baseHave := map[[32]byte]int64{}
	for i, r := range roots {
		have := map[[32]byte]int64{}
		var want []changesOld
		st := RecordsDiffResult{second: func(ref volRef) {
			if !p.seen[ref.sum] {
				p.seen[ref.sum] = true
				p.meta = append(p.meta, archiveRec{sum: ref.sum, n: ref.n, kind: archNode})
			}
		}}
		e := s.recDiffTrees(prev, r.tree, &st, func(key string, a, b []byte) error {
			// Hex is order-preserving for arbitrary binary keys. A separator cannot
			// alias a valid hex character; the offset is fixed width.
			place := func(off int64) string { return fmt.Sprintf("%x!%016x", key, off) }
			if a != nil {
				v, e := recDecode(a)
				if e != nil {
					return e
				}
				off := int64(0)
				for _, c := range v.chunks {
					have[c.sum] = c.n
					if i == 0 && base != nil {
						baseHave[c.sum] = c.n
						p.at(place(off), c.sum, uint32(c.n), true)
					}
					off += c.n
				}
			}
			if b != nil {
				v, e := recDecode(b)
				if e != nil {
					return e
				}
				off := int64(0)
				for _, c := range v.chunks {
					want = append(want, changesOld{place(off), c.sum, uint32(c.n)})
					off += c.n
				}
			}
			return nil
		})
		if e != nil {
			return nil, e
		}
		for _, c := range want {
			if have[c.sum] != int64(c.n) && (!reuseBase || baseHave[c.sum] != int64(c.n)) {
				p.chunk(c.sum, c.n)
				p.at(c.place, c.sum, c.n, false)
			}
		}
		p.record(archRecordsRoot, sha256.Sum256(r.raw), r.raw)
		prev = r.tree
	}
	p.order()
	return p, nil
}
func TestRecordChangesHistoricalClosure5102(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	d, e := OpenStore(t.TempDir())
	must(e)
	defer d.Close()
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	raw, e := os.ReadFile(os.Getenv("ZS_PIN5102"))
	must(e)
	must(json.Unmarshal(raw, &inv))
	names := []string{"cmd/compile/internal/ssa/opGen.go", "cmd/compile/internal/ssa/rewrite386.go", "cmd/compile/internal/ssa/_gen/simdAMD64ops.go", "cmd/cgo/gcc.go"}
	v := make([][]byte, len(names))
	for i, k := range names {
		for _, x := range inv {
			if x.Name == k {
				b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", k))
				must(e)
				sum := sha256.Sum256(b)
				if len(b) != x.Bytes || hex.EncodeToString(sum[:]) != x.SHA256 {
					t.Fatal("source pin", k)
				}
				v[i] = b
				break
			}
		}
		if len(v[i]) == 0 {
			t.Fatal(k)
		}
	}
	keys := []string{"x\x00", "x\xff", "x", "x\x00\xff"}
	for _, typed := range []bool{false, true} {
		var r *RecordsRoot
		if typed {
			r, e = s.TypedCreate(&TypedSchema{Number: 1, Next: 3, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedBinary}, Since: 1}, {ID: 2, Name: "payload", Type: TypedType{Kind: TypedBinary}, Since: 1}}}, "actual historical typed")
		} else {
			r, e = s.RecordsCreate("actual historical opaque")
		}
		must(e)
		put := func(id int, b []byte) *RecordsRoot {
			if typed {
				x, e := s.TypedCommit(r.ID, &TypedBatch{Expect: r.Gen, Ops: []TypedOp{{Op: "put", Key: []TypedValue{TypedBytes([]byte(keys[id]))}, Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(b)}}}}})
				must(e)
				r = x.Root
			} else {
				x, e := s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: keys[id], Value: b}}})
				must(e)
				r = x.Root
			}
			return r
		}
		put(0, v[0])
		put(1, v[1])
		base := r
		var b bytes.Buffer
		_, e = s.RecordsExport(&b, base.ID, 0, base.Gen)
		must(e)
		_, e = d.RecordsImport(bytes.NewReader(b.Bytes()), false)
		must(e)
		mid := put(0, v[2])
		mid2 := put(2, v[3])
		end := put(0, v[0])
		roots := []*RecordsRoot{mid, mid2, end}
		first, e := closure5102(s, base)
		must(e)
		union := map[[32]byte]recordNeed5102{}
		last, e := closure5102(s, end)
		must(e)
		for _, x := range roots {
			c, e := closure5102(s, x)
			must(e)
			for k, n := range c {
				if _, ok := first[k]; !ok {
					union[k] = n
				}
			}
		}
		targetOnly, e := plan5102(s, base, []*RecordsRoot{end}, false)
		must(e)
		unfiltered, e := plan5102(s, base, roots, false)
		must(e)
		p, e := plan5102(s, base, roots, true)
		must(e)
		missing := 0
		for k := range union {
			if !targetOnly.seen[k] {
				missing++
			}
		}
		if missing == 0 {
			t.Fatal("transient history must matter")
		}
		for k := range union {
			if !p.seen[k] {
				t.Fatalf("missing closure member %x", k)
			}
		}
		for _, x := range p.old {
			n, ok := first[x.sum]
			if !ok || n.node || n.n != x.n {
				t.Fatal("dictionary not from initial base")
			}
		}
		// Exercise the exact incumbent archive block codecs with dictionaries
		// retrieved from the independently imported original destination base.
		// No intermediate root has yet been installed there.
		for arm, plan := range []*changesPlan{unfiltered, p} {
			var plainBytes, basedBytes, dictBytes, rawBytes int64
			for lo := 0; lo < len(plan.data); {
				hi, size := lo, 0
				for hi < len(plan.data) && (hi == lo || size+int(plan.data[hi].n) <= archiveBlockBytes) {
					size += int(plan.data[hi].n)
					hi++
				}
				var body, dict []byte
				for _, c := range plan.data[lo:hi] {
					b, e := s.casReadH(c.sum, nil, nil)
					must(e)
					body = append(body, b...)
				}
				for _, c := range plan.dict(lo, hi) {
					sum, e := decodeHexSHA256(c.SHA256)
					must(e)
					b, e := d.casReadH(sum, nil, nil)
					must(e)
					if int64(len(b)) != c.Length || sha256.Sum256(b) != sum {
						t.Fatal("dictionary receipt")
					}
					dict = append(dict, b...)
				}
				rawBytes += int64(len(body))
				dictBytes += int64(len(dict))
				plain := encodeArchiveBlock(body, archLZMA)
				plainBytes += plain.stored
				a := plain
				if len(dict) > 0 {
					a = encodeBased(body, dict)
				}
				basedBytes += a.stored
				var check []byte
				var e error
				if a.codec == archLZRCBase {
					check, e = decodeBased(&a.archiveRow, a.data, dict)
				} else {
					check, e = decodeArchiveBlock(&a.archiveRow, a.data)
				}
				must(e)
				if !bytes.Equal(check, body) {
					t.Fatal("dictionary round trip")
				}
				lo = hi
			}
			t.Logf("typed=%v arm=%d raw_content=%d standalone_codec=%d based_codec=%d base_dict_bytes=%d exact=true", typed, arm, rawBytes, plainBytes, basedBytes, dictBytes)
		}
		// The candidate's exact record list becomes a native export-shaped import.
		// This is an independent receiver qualification, not a changes-file claim.
		in := &recImport{head: &RecordsExportHead{ID: base.ID, Base: base.Gen, BaseCommit: hex.EncodeToString(base.commit[:])}, roots: roots, held: map[[32]byte][]byte{}, res: &RecordsImportResult{ID: base.ID}}
		var delivered, necessary, target int64
		for _, n := range union {
			necessary += int64(n.n)
		}
		for k, n := range last {
			if _, ok := first[k]; !ok {
				target += int64(n.n)
			}
		}
		for _, x := range append(p.data, p.meta...) {
			if x.kind == archRecordsRoot {
				continue
			}
			z, e := s.casReadH(x.sum, nil, nil)
			must(e)
			if uint32(len(z)) != x.n || sha256.Sum256(z) != x.sum {
				t.Fatal("raw pin")
			}
			in.held[x.sum] = z
			delivered += int64(x.n)
			if x.kind == archNode {
				in.nodes = append(in.nodes, x.sum)
			} else {
				in.chunks = append(in.chunks, x.sum)
			}
		}
		in.bytes = delivered
		for _, x := range roots {
			in.head.Generations = append(in.head.Generations, x.Gen)
		}
		must(d.recImportChecked(in, false))
		for _, x := range roots {
			q, e := d.RecordsRootAt(x.ID, x.Gen)
			must(e)
			if q.commit != x.commit {
				t.Fatal("receiver commitment")
			}
		}
		check, e := d.Verify(true)
		must(e)
		if !check.OK() {
			t.Fatal(check)
		}
		t.Logf("typed=%v necessary_union=%d target_only=%d delivered=%d missing_target_descriptors=%d base_dictionary_chunks=%d exact=true", typed, necessary, target, delivered, missing, len(p.old))
		full, e := plan5102(s, nil, []*RecordsRoot{end}, false)
		must(e)
		if len(full.old) != 0 {
			t.Fatal("full plan has a dictionary")
		}
		for k := range last {
			if !full.seen[k] {
				t.Fatal("full closure missing", k)
			}
		}
		receiver, e := OpenStore(t.TempDir())
		must(e)
		fi := &recImport{head: &RecordsExportHead{ID: end.ID, Generations: []uint64{end.Gen}}, roots: []*RecordsRoot{end}, held: map[[32]byte][]byte{}, res: &RecordsImportResult{ID: end.ID}}
		for _, x := range append(full.data, full.meta...) {
			if x.kind == archRecordsRoot {
				continue
			}
			z, e := s.casReadH(x.sum, nil, nil)
			must(e)
			fi.held[x.sum] = z
			fi.bytes += int64(x.n)
			if x.kind == archNode {
				fi.nodes = append(fi.nodes, x.sum)
			} else {
				fi.chunks = append(fi.chunks, x.sum)
			}
		}
		must(receiver.recImportChecked(fi, false))
		rr, e := receiver.RecordsRootAt(end.ID, end.Gen)
		must(e)
		if rr.commit != end.commit {
			t.Fatal("full target root")
		}
		check, e = receiver.Verify(true)
		must(e)
		if !check.OK() {
			t.Fatal(check)
		}
		must(receiver.Close())
		t.Logf("typed=%v full_target_bytes=%d exact=true", typed, fi.bytes)

	}
}
