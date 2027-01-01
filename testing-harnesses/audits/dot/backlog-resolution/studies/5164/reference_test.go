package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
)

const magic5164 = "ZRC5164\x00"

type header5164 struct {
	Format  string
	Source  string
	Root    archiveRoot
	RootSHA string
	Content int
}
type measures5164 struct {
	metadataStored, metadataRaw, catalogStored, contentStored, indexBytes int64
	nodes                                                                 int
}

func carrier5164(a *archiveFile) ([]byte, measures5164, error) {
	var m measures5164
	if len(a.hdr.Roots) != 1 || a.hdr.External != 0 || a.hdr.Roots[0].Kind != "records" || a.hdr.Roots[0].Record == nil || len(a.hdr.Bases) != 0 {
		return nil, m, errors.New("only standalone single records root")
	}
	ar := a.hdr.Roots[0]
	root, e := a.record(int(*ar.Record))
	if e != nil {
		return nil, m, e
	}
	rh := sha256.Sum256(root)
	ar.Record = nil
	h, e := json.Marshal(header5164{"zrc5164", hex.EncodeToString(a.id[:]), ar, hex.EncodeToString(rh[:]), a.content})
	if e != nil {
		return nil, m, e
	}
	var rows []archiveRow
	for _, r := range a.rows {
		switch r.typ {
		case archMemberCatalog:
			rows = append(rows, r)
			m.catalogStored += r.stored
		case archMemberBlock:
			end := r.first + uint64(r.count)
			if r.first >= uint64(a.content) {
				m.metadataStored += r.stored
				m.metadataRaw += r.raw
				continue
			}
			if end > uint64(a.content) {
				return nil, m, errors.New("mixed content/metadata block not supported by reference")
			}
			rows = append(rows, r)
			m.contentStored += r.stored
		case archMemberRecords:
			m.indexBytes = r.stored
		}
	}
	for i := a.content; i < int(a.hdr.Records); i++ {
		if a.rec(i)[36] == archNode {
			m.nodes++
		} else if a.rec(i)[36] != archRecordsRoot {
			return nil, m, errors.New("unexpected non-node extra metadata")
		}
	}
	out := append([]byte{}, magic5164...)
	out = binary.BigEndian.AppendUint32(out, uint32(len(h)))
	out = binary.BigEndian.AppendUint32(out, uint32(len(root)))
	out = binary.BigEndian.AppendUint64(out, uint64(a.content*archiveRecSize))
	out = binary.BigEndian.AppendUint32(out, uint32(len(rows)))
	out = append(out, h...)
	out = append(out, root...)
	out = append(out, a.recs[:a.content*archiveRecSize]...)
	for _, r := range rows {
		b, e := a.member(&r)
		if e != nil {
			return nil, m, e
		}
		r.off = 0
		out = r.append(out)
		out = append(out, b...)
	}
	digest := sha256.Sum256(out)
	return append(out, digest[:]...), m, nil
}
func openCarrier5164(b []byte, wantSource [32]byte) (*archiveFile, archiveRoot, *RecordsRoot, error) {
	fail := func(s string) (*archiveFile, archiveRoot, *RecordsRoot, error) {
		return nil, archiveRoot{}, nil, errors.New(s)
	}
	if len(b) < len(magic5164)+20+32 || string(b[:len(magic5164)]) != magic5164 {
		return fail("short or magic")
	}
	body := b[:len(b)-32]
	d := sha256.Sum256(body)
	if !bytes.Equal(d[:], b[len(b)-32:]) {
		return fail("outer digest")
	}
	q := body[len(magic5164):]
	hn := uint64(binary.BigEndian.Uint32(q))
	rn := uint64(binary.BigEndian.Uint32(q[4:]))
	in := binary.BigEndian.Uint64(q[8:])
	rows := uint64(binary.BigEndian.Uint32(q[16:]))
	q = q[20:]
	if hn == 0 || rn == 0 || hn > uint64(len(q)) || rn > uint64(len(q))-hn || in > uint64(len(q))-hn-rn || in%archiveRecSize != 0 {
		return fail("header lengths")
	}
	var h header5164
	if e := exactJSON(q[:hn], &h); e != nil || h.Format != "zrc5164" || h.Source != hex.EncodeToString(wantSource[:]) || h.Root.Kind != "records" || h.Root.Record != nil || h.Root.Base != "" || h.Content < 0 || uint64(h.Content) != in/archiveRecSize {
		return fail("header identity")
	}
	rootRaw := q[hn : hn+rn]
	rh := sha256.Sum256(rootRaw)
	if h.RootSHA != hex.EncodeToString(rh[:]) {
		return fail("root digest")
	}
	root, e := parseRecordsRoot(rootRaw)
	if e != nil || root.ID != h.Root.ID || root.Gen != h.Root.Generation || root.Records != h.Root.Keys {
		return fail("native root identity")
	}
	a := &archiveFile{f: bytes.NewReader(body), name: "test-only serialized carrier", size: int64(len(body)), content: h.Content, recs: bytes.Clone(q[hn+rn : hn+rn+in])}
	q = q[hn+rn+in:]
	if rows > uint64(len(q))/archiveRowSize {
		return fail("row count")
	}
	for i := 0; i < a.content; i++ {
		x := a.rec(i)
		if x[36] != archChunk || x[37] != 0 || x[38] != 0 || x[39] != 0 || a.recLen(i) == 0 {
			return fail("content record kind/size")
		}
	}
	var nextContent, nextLine uint64
	for j := uint64(0); j < rows; j++ {
		if len(q) < archiveRowSize || q[2] != 0 || q[3] != 0 {
			return fail("directory")
		}
		r := parseArchiveRow(q[:archiveRowSize])
		q = q[archiveRowSize:]
		if r.off != 0 || r.raw <= 0 || r.stored <= 0 || r.stored > int64(len(q)) || r.count == 0 || r.codec > archLZMA {
			return fail("member bounds")
		}
		r.off = int64(len(body) - len(q))
		bh := sha256.Sum256(q[:r.stored])
		if bh != r.sha {
			return fail("member digest")
		}
		switch r.typ {
		case archMemberBlock:
			if r.first != nextContent || uint64(r.count) > uint64(a.content)-nextContent {
				return fail("content coverage")
			}
			var declared int64
			for i := r.first; i < r.first+uint64(r.count); i++ {
				declared += int64(a.recLen(int(i)))
			}
			if declared != r.raw || declared > math.MaxUint32 {
				return fail("content block raw geometry")
			}
			nextContent += uint64(r.count)
			a.blocks = append(a.blocks, r)
		case archMemberCatalog:
			if r.first != nextLine {
				return fail("catalog coverage")
			}
			nextLine += uint64(r.count)
		default:
			return fail("row kind")
		}
		a.rows = append(a.rows, r)
		q = q[r.stored:]
	}
	if len(q) != 0 || nextContent != uint64(a.content) || h.Root.Line != 0 || h.Root.Lines == 0 || h.Root.Lines != nextLine {
		return fail("final coverage")
	}
	return a, h.Root, root, nil
}
func TestCatalogCarrier5164(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	rt, e := s.RecordsCreate("catalog wire actual SQLite")
	must(e)
	readBatch := func(label string) *RecordsRoot {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5164"), "fixtures/sqlite5003", label+".jsonl.gz"))
		must(e)
		g, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(g)
		sc.Buffer(make([]byte, 64<<10), 4<<20)
		var ops []RecordOp
		for sc.Scan() {
			var x struct {
				Key   string
				Value *string
			}
			must(json.Unmarshal(sc.Bytes(), &x))
			op := RecordOp{Op: "delete", Key: x.Key}
			if x.Value != nil {
				op.Op = "put"
				op.Value = []byte(*x.Value)
			}
			ops = append(ops, op)
		}
		must(sc.Err())
		must(g.Close())
		must(f.Close())
		v, e := s.RecordsCommit(rt.ID, &RecordBatch{Expect: rt.Gen, Ops: ops})
		must(e)
		rt = v.Root
		return rt
	}
	first := readBatch("base")
	settled := readBatch("settled")
	vf, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5164"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	vg, e := gzip.NewReader(vf)
	must(e)
	sc := bufio.NewScanner(vg)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "source", Type: TypedType{Kind: TypedBinary}, Since: 1}, {ID: 3, Name: "vector", Type: TypedType{Kind: TypedVector, Elem: TypedFloat32, Dim: 64}, Since: 1}}}
	typed, e := s.TypedCreate(schema, "catalog wire actual typed vectors")
	must(e)
	var ops []TypedOp
	for i := 0; i < 4096 && sc.Scan(); i++ {
		b := bytes.Clone(sc.Bytes())
		var bins [64]uint32
		for _, v := range b {
			bins[int(v)&63]++
		}
		var vec []byte
		for _, n := range bins {
			vec = binary.LittleEndian.AppendUint32(vec, math.Float32bits(float32(n)))
		}
		ops = append(ops, TypedOp{Op: "put", Key: []TypedValue{TypedUint(uint64(i))}, Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(b)}, {ID: 3, TypedValue: TypedBytes(vec)}}})
	}
	must(sc.Err())
	must(vg.Close())
	must(vf.Close())
	if len(ops) != 4096 {
		t.Fatal(len(ops))
	}
	tr, e := s.TypedCommit(typed.ID, &TypedBatch{Expect: typed.Gen, Ops: ops})
	must(e)
	typed = tr.Root
	for _, r := range []struct {
		name string
		root *RecordsRoot
	}{{"sqlite-base", first}, {"sqlite-settled", settled}, {"typed-vector", typed}} {
		for _, codec := range []uint8{archLZMA, archGzip} {
			n := fmt.Sprintf("%s-%d", r.name, codec)
			file := filepath.Join(t.TempDir(), n+".archive")
			f, e := os.Create(file)
			must(e)
			st, e := writeArchive(s, nil, []archiveRoot{{Kind: "records", ID: r.root.ID, Generation: r.root.Gen}}, f, archiveOptions{codec: codec, workers: 2})
			must(e)
			must(f.Close())
			v, e := verifyArchives([]string{file})
			must(e)
			if len(v) != 1 || v[0].Status != "verified" {
				t.Fatal(v)
			}
			f, e = os.Open(file)
			must(e)
			fi, e := f.Stat()
			must(e)
			a, e := openArchive(f, fi.Size(), file)
			must(e)
			carrier, m, e := carrier5164(a)
			must(e)
			id := a.id
			must(f.Close())
			cf := filepath.Join(t.TempDir(), n+".carrier")
			must(os.WriteFile(cf, carrier, 0600))
			carrier, e = os.ReadFile(cf)
			must(e)
			ca, ar, recorded, e := openCarrier5164(carrier, id)
			must(e)
			if recorded.commit != r.root.commit || !bytes.Equal(recorded.raw, r.root.raw) {
				t.Fatal("root receipt")
			}
			for i := 0; i < ca.content; i++ {
				_, e = ca.record(i)
				must(e)
			}
			dst, e := OpenStore(t.TempDir())
			must(e)
			stats := VolumeCommitStats{}
			sink := dst.newVolSink(r.root.ValueBytes, &stats)
			c := newCascade5058(dst, sink)
			h := sha256.New()
			nr, kb, vb := catalogVisit5058(t, ca, ar, sink, func(row ftRow) { rowDigest5058(h, row.key, row.val); must(c.add(row)) })
			tree, e := c.finish()
			must(e)
			must(sink.flush())
			sink.abort()
			if nr != r.root.Records || kb != r.root.KeyBytes || vb != r.root.ValueBytes || tree != r.root.tree || int64(m.nodes) != stats.NodesNew {
				t.Fatal("canonical map proof", nr, kb, vb, tree, m.nodes, stats.NodesNew)
			}
			re := *recorded
			re.tree = tree
			re.seal()
			if re.commit != r.root.commit || !bytes.Equal(re.raw, r.root.raw) {
				t.Fatal("reconstructed receipt")
			}
			actual := sha256.New()
			it := (&ftView{s: dst, kind: recMap, tree: tree}).iter("")
			var got int64
			for it.next() {
				rowDigest5058(actual, it.key, it.val)
				got++
			}
			must(it.err())
			if got != nr || !bytes.Equal(actual.Sum(nil), h.Sum(nil)) {
				t.Fatal("complete ordered row proof")
			}
			must(dst.Close())
			bad := bytes.Clone(carrier)
			bad[len(bad)/2] ^= 1
			if _, _, _, e = openCarrier5164(bad, id); e == nil {
				t.Fatal("outer corruption")
			}
			if _, _, _, e = openCarrier5164(carrier[:len(carrier)-1], id); e == nil {
				t.Fatal("truncated accepted")
			}
			wrong := id
			wrong[0] ^= 1
			if _, _, _, e = openCarrier5164(carrier, wrong); e == nil {
				t.Fatal("source mismatch")
			}
			bad = bytes.Clone(carrier)
			bad[len(magic5164)+19] ^= 1
			sum := sha256.Sum256(bad[:len(bad)-32])
			copy(bad[len(bad)-32:], sum[:])
			if _, _, _, e = openCarrier5164(bad, id); e == nil {
				t.Fatal("bad directory count with outer seal")
			}
			t.Logf("%s nodes=%d records=%d original=%d carrier=%d omitted_metadata_stored=%d omitted_metadata_raw=%d content_stored=%d catalog_stored=%d original_record_index=%d carrier_content_index=%d root_bytes=%d exact=true sha=%x", n, m.nodes, nr, st.ArchiveBytes, len(carrier), m.metadataStored, m.metadataRaw, m.contentStored, m.catalogStored, m.indexBytes, len(ca.recs), len(recorded.raw), sha256.Sum256(carrier))
		}
	}
}
