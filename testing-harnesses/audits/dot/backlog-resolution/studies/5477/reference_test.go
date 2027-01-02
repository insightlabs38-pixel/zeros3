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
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type leafSpan5477 struct {
	sum      [32]byte
	first    uint64
	count, n uint32
}
type countedAt5477 struct {
	r     io.ReaderAt
	bytes int64
	calls int
}

func (c *countedAt5477) ReadAt(b []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(b, off)
	c.bytes += int64(n)
	c.calls++
	return n, e
}
func leafFromCatalogue5477(a *archiveFile, l leafSpan5477) ([]byte, error) {
	node := &ftNode{kind: recMap, level: 0}
	for i := uint64(0); i < uint64(l.count); i++ {
		b, e := a.line(l.first + i)
		if e != nil {
			return nil, e
		}
		var x struct {
			T     string    `json:"t"`
			Key   string    `json:"k"`
			Key64 []byte    `json:"k64"`
			Size  int64     `json:"size"`
			SHA   string    `json:"sha256"`
			Text  string    `json:"v"`
			Data  []byte    `json:"data"`
			Map   [][]int64 `json:"x"`
		}
		if e = exactJSON(b, &x); e != nil {
			return nil, e
		}
		k := x.Key
		if x.Key64 != nil {
			k = string(x.Key64)
		}
		if x.T != "rec" || x.Size < 0 || recKeyOK(k) != nil || len(node.keys) > 0 && k <= node.keys[len(node.keys)-1] {
			return nil, fmt.Errorf("catalogue entry")
		}
		sum, e := decodeHexSHA256(x.SHA)
		if e != nil {
			return nil, e
		}
		var v recVal
		if x.Map == nil {
			v.inline = x.Data
			if v.inline == nil {
				v.inline = []byte(x.Text)
			}
		} else {
			v = recVal{sha: sum, size: x.Size, chunks: []chunkSum{}}
			var at int64
			for _, m := range x.Map {
				if len(m) != 4 || m[0] != at || m[1] <= 0 || m[1] > x.Size-at || m[2] < 0 || m[3] != 0 {
					return nil, fmt.Errorf("map geometry")
				}
				for j, left := m[2], m[1]; left > 0; j++ {
					if j >= int64(a.content) {
						return nil, fmt.Errorf("content index")
					}
					n := int64(a.recLen(int(j)))
					if n <= 0 || n > left {
						return nil, fmt.Errorf("content length")
					}
					v.chunks = append(v.chunks, chunkSum{[32]byte(a.rec(int(j))), n})
					left -= n
					at += n
				}
			}
			if at != x.Size {
				return nil, fmt.Errorf("map coverage")
			}
		}
		if v.length() != x.Size || v.sum() != sum {
			return nil, fmt.Errorf("value identity")
		}
		raw := v.encode()
		if _, e = recDecode(raw); e != nil {
			return nil, e
		}
		node.keys = append(node.keys, k)
		node.vals = append(node.vals, raw)
	}
	b := node.encode()
	if len(b) != int(l.n) || sha256.Sum256(b) != l.sum {
		return nil, fmt.Errorf("leaf identity")
	}
	return b, nil
}

const carrierHeader5477 = 88

// Reference-only carrier: compact checked prefix-sum table and independent
// native gzip member payloads. Authority is still the exact native leaf SHA.
func makeCarrier5477(root [32]byte, rows []archiveRow, payload []byte) ([]byte, error) {
	table := binary.AppendUvarint(nil, uint64(len(rows)))
	var first uint64
	var offset int64
	for _, r := range rows {
		if r.typ != archMemberCatalog || (r.codec != archGzip && r.codec != archRaw) || (r.codec == archRaw && r.raw != r.stored) || r.count == 0 || r.raw <= 0 || r.stored <= 0 || r.first != first || r.off != offset || r.stored > int64(len(payload))-offset {
			return nil, fmt.Errorf("carrier row geometry")
		}
		table = binary.AppendUvarint(table, uint64(r.count))
		table = binary.AppendUvarint(table, uint64(r.raw))
		table = binary.AppendUvarint(table, uint64(r.stored))
		table = append(table, r.codec)
		table = append(table, r.sha[:]...)
		first += uint64(r.count)
		offset += r.stored
	}
	if offset != int64(len(payload)) {
		return nil, fmt.Errorf("carrier coverage")
	}
	h := sha256.Sum256(table)
	b := append([]byte("ZCAT5477"), root[:]...)
	b = binary.BigEndian.AppendUint64(b, uint64(len(table)))
	b = binary.BigEndian.AppendUint64(b, uint64(len(payload)))
	b = append(b, h[:]...)
	if len(b) != carrierHeader5477 {
		return nil, fmt.Errorf("header")
	}
	b = append(b, table...)
	return append(b, payload...), nil
}
func openCarrier5477(r io.ReaderAt, size int64, root [32]byte) ([]archiveRow, error) {
	bad := fmt.Errorf("carrier invalid")
	if size < carrierHeader5477 {
		return nil, bad
	}
	h := make([]byte, carrierHeader5477)
	if _, e := r.ReadAt(h, 0); e != nil {
		return nil, e
	}
	if string(h[:8]) != "ZCAT5477" || !bytes.Equal(h[8:40], root[:]) {
		return nil, bad
	}
	tableLen, payloadLen := binary.BigEndian.Uint64(h[40:]), binary.BigEndian.Uint64(h[48:])
	if tableLen == 0 || tableLen > 16<<20 || tableLen > uint64(size-carrierHeader5477) || payloadLen != uint64(size-carrierHeader5477)-tableLen {
		return nil, bad
	}
	table := make([]byte, int(tableLen))
	if _, e := r.ReadAt(table, carrierHeader5477); e != nil {
		return nil, e
	}
	digest := sha256.Sum256(table)
	if !bytes.Equal(digest[:], h[56:]) {
		return nil, bad
	}
	count, n := binary.Uvarint(table)
	if n <= 0 || count == 0 || count > 1<<20 || count > uint64(len(table))/36 {
		return nil, bad
	}
	table = table[n:]
	read := func() (uint64, bool) {
		v, n := binary.Uvarint(table)
		if n <= 0 {
			return 0, false
		}
		table = table[n:]
		return v, true
	}
	rows := make([]archiveRow, 0, count)
	var first uint64
	off := int64(carrierHeader5477) + int64(tableLen)
	for i := uint64(0); i < count; i++ {
		c, ok := read()
		raw, a := read()
		stored, b := read()
		if !ok || !a || !b || c == 0 || c > math.MaxUint32 || first > math.MaxUint64-c || raw == 0 || raw > uint64(maxBundleDescriptor) || stored == 0 || stored > uint64(size-off) || len(table) < 33 || (table[0] != archGzip && table[0] != archRaw) || (table[0] == archRaw && raw != stored) {
			return nil, bad
		}
		x := archiveRow{typ: archMemberCatalog, codec: table[0], count: uint32(c), first: first, off: off, raw: int64(raw), stored: int64(stored)}
		copy(x.sha[:], table[1:33])
		table = table[33:]
		rows = append(rows, x)
		first += c
		off += int64(stored)
	}
	if len(table) != 0 || off != size {
		return nil, bad
	}
	return rows, nil
}
func TestCompactSelectiveCatalogueCarrier5477(t *testing.T) {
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
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5477"), "fixtures/sqlite5003", label+".jsonl.gz"))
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
	vf, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5477"), "fixtures/pypi4979/events.jsonl.gz"))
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
		file := filepath.Join(t.TempDir(), "native.arc")
		f, e := os.Create(file)
		must(e)
		st, e := writeArchive(s, nil, []archiveRoot{{Kind: "records", ID: r.root.ID, Generation: r.root.Gen}}, f, archiveOptions{codec: archGzip, workers: 2})
		must(e)
		must(f.Close())
		_, e = verifyArchives([]string{file})
		must(e)
		f, e = os.Open(file)
		must(e)
		fi, e := f.Stat()
		must(e)
		a, e := openArchive(f, fi.Size(), file)
		must(e)
		var spans []leafSpan5477
		var internal [][]byte
		var next uint64 = 1
		var walk func(volRef)
		walk = func(ref volRef) {
			n, e := s.mapNode(recMap, ref)
			must(e)
			b, e := s.volLoad(ref, nil)
			must(e)
			if ref.level == 0 {
				spans = append(spans, leafSpan5477{ref.sum, next, uint32(len(n.keys)), ref.n})
				next += uint64(len(n.keys))
				return
			}
			internal = append(internal, b)
			for _, ch := range n.kids {
				walk(ch)
			}
		}
		walk(r.root.tree)
		if next != a.hdr.Roots[0].Lines {
			t.Fatal("leaf catalogue span mismatch")
		}
		rootBytes, e := a.record(int(*a.hdr.Roots[0].Record))
		must(e)
		internal = append(internal, rootBytes)
		ordered := slices.Clone(spans)
		slices.SortFunc(spans, func(a, b leafSpan5477) int { return bytes.Compare(a.sum[:], b.sum[:]) })
		d := append([]byte("ZLD5477\x00"), r.root.commit[:]...)
		d = binary.BigEndian.AppendUint64(d, uint64(len(spans)))
		for _, l := range spans {
			d = append(d, l.sum[:]...)
			d = binary.BigEndian.AppendUint64(d, l.first)
			d = binary.BigEndian.AppendUint32(d, l.count)
			d = binary.BigEndian.AppendUint32(d, l.n)
		}
		h := sha256.Sum256(d)
		d = append(d, h[:]...)
		dirPath := filepath.Join(t.TempDir(), "leaf.directory")
		must(os.WriteFile(dirPath, d, 0600))
		d, e = os.ReadFile(dirPath)
		must(e)
		h = sha256.Sum256(d[:len(d)-32])
		if !bytes.Equal(h[:], d[len(d)-32:]) || !bytes.Equal(d[8:40], r.root.commit[:]) || binary.BigEndian.Uint64(d[40:48]) != uint64(len(spans)) {
			t.Fatal("directory receipt")
		}
		index := map[[32]byte]leafSpan5477{}
		q := d[48 : len(d)-32]
		for len(q) > 0 {
			if len(q) < 48 {
				t.Fatal("short span")
			}
			l := leafSpan5477{[32]byte(q), binary.BigEndian.Uint64(q[32:]), binary.BigEndian.Uint32(q[40:]), binary.BigEndian.Uint32(q[44:])}
			if _, ok := index[l.sum]; ok {
				t.Fatal("duplicate")
			}
			index[l.sum] = l
			q = q[48:]
		}
		if len(index) != len(ordered) {
			t.Fatal("directory")
		}
		// Actual gzip member compression with native spool boundaries; measure
		// framed estimates separately from actual compressed input read.
		framed := func(n int64) int64 { return 512 + (n+511)/512*512 + 72 }
		sp := newArchiveSpool(archGzip, 2, archiveBlockBytes/4)
		for _, v := range internal {
			sp.add(v)
		}
		var retainedMemberBytes int64
		for _, b := range sp.finish() {
			retainedMemberBytes += framed(b.stored)
		}
		var oldMeta, oldCat int64
		for _, r := range a.rows {
			if r.typ == archMemberCatalog {
				oldCat += framed(r.stored)
			}
			if r.typ == archMemberBlock && r.first >= uint64(a.content) {
				oldMeta += framed(r.stored)
			}
		}
		dirBytes := framed(int64(len(d)))
		oldRec := framed(int64(len(a.recs)))
		newRec := framed(int64(len(a.recs)) - int64(len(ordered))*archiveRecSize)
		perm := slices.Clone(ordered)
		rng := rand.New(rand.NewPCG(5189, 251))
		rng.Shuffle(len(perm), func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })
		repeated := make([]leafSpan5477, 0, 3*min(64, len(perm)))
		for i := 0; i < 3; i++ {
			repeated = append(repeated, perm[:min(64, len(perm))]...)
		}
		patterns := []struct {
			name string
			seq  []leafSpan5477
		}{{"one", perm[:1]}, {"cluster16", ordered[:min(16, len(ordered))]}, {"random16", perm[:min(16, len(perm))]}, {"random64", perm[:min(64, len(perm))]}, {"repeat64x3", repeated}, {"all_ordered", ordered}}
		stock := map[string]int64{}
		for _, p := range patterns {
			c := &countedAt5477{r: f}
			open, e := openArchive(c, fi.Size(), file)
			must(e)
			c.bytes = 0
			c.calls = 0
			for _, l := range p.seq {
				k, ok := open.find(&l.sum)
				if !ok {
					t.Fatal("leaf missing")
				}
				b, e := open.record(k)
				must(e)
				if sha256.Sum256(b) != l.sum {
					t.Fatal("stock leaf")
				}
			}
			stock[p.name] = c.bytes
		}
		for _, profile := range []struct {
			name            string
			target          int
			aligned, single bool
		}{{"fixed64", 64 << 10, false, false}, {"leaf-single", 64 << 10, true, true}, {"aligned32", 32 << 10, true, false}} {
			target := profile.target
			limit := target
			if profile.aligned {
				limit = math.MaxInt
			}
			cat := newArchiveSpool(archGzip, 2, limit)
			if !profile.aligned {
				for i := uint64(0); i < a.hdr.Roots[0].Lines; i++ {
					line, e := a.line(i)
					must(e)
					cat.add(append(bytes.Clone(line), '\n'))
				}
			} else {
				line, e := a.line(0)
				must(e)
				cat.add(append(bytes.Clone(line), '\n'))
				for _, l := range ordered {
					var lines [][]byte
					size := 0
					for j := uint64(0); j < uint64(l.count); j++ {
						b, e := a.line(l.first + j)
						must(e)
						b = append(bytes.Clone(b), '\n')
						size += len(b)
						lines = append(lines, b)
					}
					if cat.count > 0 && len(cat.cur)+size > target {
						cat.cut()
					}
					for _, b := range lines {
						cat.add(b)
					}
					if profile.single {
						cat.cut()
					}
				}
			}
			var payload bytes.Buffer
			var newRows []archiveRow
			var newCat, maxMember int64
			for _, b := range cat.finish() {
				r := b.archiveRow
				r.typ = archMemberCatalog
				r.off = int64(payload.Len())
				payload.Write(b.data)
				newRows = append(newRows, r)
				newCat += framed(r.stored)
				maxMember = max(maxMember, int64(len(b.data)))
			}
			carrier, e := makeCarrier5477(r.root.commit, newRows, payload.Bytes())
			must(e)
			parsed, e := openCarrier5477(bytes.NewReader(carrier), int64(len(carrier)), r.root.commit)
			must(e)
			if len(parsed) != len(newRows) {
				t.Fatal("table count")
			}
			for i, x := range parsed {
				old := newRows[i]
				old.off += int64(len(carrier) - payload.Len())
				if x != old {
					t.Fatal("carrier row identity", i, x, old)
				}
			}
			bad := bytes.Clone(carrier)
			bad[carrierHeader5477] ^= 1
			if _, e = openCarrier5477(bytes.NewReader(bad), int64(len(bad)), r.root.commit); e == nil {
				t.Fatal("table corruption")
			}
			wrong := r.root.commit
			wrong[0] ^= 1
			if _, e = openCarrier5477(bytes.NewReader(carrier), int64(len(carrier)), wrong); e == nil {
				t.Fatal("wrong root")
			}
			if _, e = openCarrier5477(bytes.NewReader(carrier[:len(carrier)-1]), int64(len(carrier)-1), r.root.commit); e == nil {
				t.Fatal("truncation")
			}
			leaf := ordered[0]
			member := slices.IndexFunc(parsed, func(x archiveRow) bool { return leaf.first >= x.first && leaf.first-x.first < uint64(x.count) })
			if member < 0 {
				t.Fatal("leaf member")
			}
			bad = bytes.Clone(carrier)
			bad[parsed[member].off+parsed[member].stored/2] ^= 1
			corrupt := &archiveFile{f: bytes.NewReader(bad), name: "bad carrier member", rows: parsed, recs: a.recs, content: a.content}
			if _, e = leafFromCatalogue5477(corrupt, leaf); e == nil {
				t.Fatal("requested payload checksum")
			}
			packedFramed := framed(int64(len(carrier)))
			sizeDelta := oldMeta + oldCat + oldRec - retainedMemberBytes - packedFramed - newRec - dirBytes
			t.Logf("name=%s profile=%s actual_carrier=%d payload=%d metadata=%d outer_framed=%d individual_framed=%d carrier_saving=%d", r.name, profile.name, len(carrier), payload.Len(), len(carrier)-payload.Len(), packedFramed, newCat, newCat-packedFramed)
			t.Logf("name=%s profile=%s target=%d maxStoredMember=%d catalogue_members=%d old_catalogue_framed=%d new_catalogue_framed=%d old_metadata_framed=%d retained_metadata_framed=%d directory_framed=%d estimated_total_archive_reduction=%d original_archive=%d", r.name, profile.name, target, maxMember, len(newRows), oldCat, newCat, oldMeta, retainedMemberBytes, dirBytes, sizeDelta, st.ArchiveBytes)
			for _, p := range patterns {
				c := &countedAt5477{r: bytes.NewReader(carrier)}
				rows, e := openCarrier5477(c, int64(len(carrier)), r.root.commit)
				must(e)
				metadataBytes := c.bytes
				c.bytes = 0
				c.calls = 0
				virtual := &archiveFile{f: c, name: "compact selective catalogue carrier test", rows: rows, recs: a.recs, content: a.content}
				start := time.Now()
				for _, l := range p.seq {
					b, e := leafFromCatalogue5477(virtual, index[l.sum])
					must(e)
					if sha256.Sum256(b) != l.sum || len(b) != int(l.n) {
						t.Fatal("derived leaf mismatch")
					}
				}
				t.Logf("name=%s profile=%s target=%d pattern=%s leaves=%d stock_input=%d derived_input=%d metadata_open=%d calls=%d derived_wall=%v exact=true", r.name, profile.name, target, p.name, len(p.seq), stock[p.name], c.bytes, metadataBytes, c.calls, time.Since(start))
			}
		}

		must(f.Close())
	}
}
