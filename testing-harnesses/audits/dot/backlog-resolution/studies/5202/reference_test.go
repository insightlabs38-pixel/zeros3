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

type leafSpan5202 struct {
	sum      [32]byte
	first    uint64
	count, n uint32
}
type countedAt5202 struct {
	r     io.ReaderAt
	bytes int64
	calls int
}

func (c *countedAt5202) ReadAt(b []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(b, off)
	c.bytes += int64(n)
	c.calls++
	return n, e
}
func leafFromCatalogue5202(a *archiveFile, l leafSpan5202, line func(uint64) ([]byte, error)) ([]byte, error) {
	node := &ftNode{kind: recMap, level: 0}
	for i := uint64(0); i < uint64(l.count); i++ {
		b, e := line(l.first + i)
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

type textCacheEntry5202 struct {
	first  uint64
	lines  [][]byte
	charge int64
}
type textLRU5202 struct {
	a               *archiveFile
	cap, used, peak int64
	entries         []textCacheEntry5202
	hit, miss       int
}

func (c *textLRU5202) line(n uint64) ([]byte, error) {
	for i, x := range c.entries {
		if n >= x.first && n-x.first < uint64(len(x.lines)) {
			c.hit++
			c.entries = append(slices.Delete(c.entries, i, i+1), x)
			return x.lines[n-x.first], nil
		}
	}
	c.miss++
	for i := range c.a.rows {
		r := &c.a.rows[i]
		if r.typ != archMemberCatalog || n < r.first || n-r.first >= uint64(r.count) {
			continue
		}
		p, e := c.a.member(r)
		if e != nil {
			return nil, e
		}
		p, e = decodeArchiveBlock(r, p)
		if e != nil {
			return nil, e
		}
		lines := bytes.Split(p, []byte{'\n'})
		if len(lines) == 0 || len(lines[len(lines)-1]) != 0 || len(lines)-1 != int(r.count) {
			return nil, fmt.Errorf("catalogue count")
		}
		lines = lines[:len(lines)-1]
		x := textCacheEntry5202{r.first, lines, int64(cap(p)) + int64(cap(lines))*24 + 48}
		if x.charge <= c.cap {
			for c.used+x.charge > c.cap && len(c.entries) > 0 {
				c.used -= c.entries[0].charge
				c.entries = slices.Delete(c.entries, 0, 1)
			}
			c.entries = append(c.entries, x)
			c.used += x.charge
			c.peak = max(c.peak, c.used)
			if c.used > c.cap {
				return nil, fmt.Errorf("byte budget")
			}
		}
		return x.lines[n-r.first], nil
	}
	return nil, fmt.Errorf("missing line")
}
func TestCatalogueBlockGeometry5202(t *testing.T) {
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
		f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5202"), "fixtures/sqlite5003", label+".jsonl.gz"))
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
	vf, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5202"), "fixtures/pypi4979/events.jsonl.gz"))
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
		var spans []leafSpan5202
		var internal [][]byte
		var next uint64 = 1
		var walk func(volRef)
		walk = func(ref volRef) {
			n, e := s.mapNode(recMap, ref)
			must(e)
			b, e := s.volLoad(ref, nil)
			must(e)
			if ref.level == 0 {
				spans = append(spans, leafSpan5202{ref.sum, next, uint32(len(n.keys)), ref.n})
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
		slices.SortFunc(spans, func(a, b leafSpan5202) int { return bytes.Compare(a.sum[:], b.sum[:]) })
		d := append([]byte("ZLD5202\x00"), r.root.commit[:]...)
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
		index := map[[32]byte]leafSpan5202{}
		q := d[48 : len(d)-32]
		for len(q) > 0 {
			if len(q) < 48 {
				t.Fatal("short span")
			}
			l := leafSpan5202{[32]byte(q), binary.BigEndian.Uint64(q[32:]), binary.BigEndian.Uint32(q[40:]), binary.BigEndian.Uint32(q[44:])}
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
		rng := rand.New(rand.NewPCG(5202, 251))
		rng.Shuffle(len(perm), func(i, j int) { perm[i], perm[j] = perm[j], perm[i] })
		patterns := []struct {
			name string
			seq  []leafSpan5202
		}{{"one", perm[:1]}, {"cluster16", ordered[:min(16, len(ordered))]}, {"random16", perm[:min(16, len(perm))]}, {"random64", perm[:min(64, len(perm))]}, {"all_ordered", ordered}, {"repeat64x3", append(append(slices.Clone(perm[:min(64, len(perm))]), perm[:min(64, len(perm))]...), perm[:min(64, len(perm))]...)}}
		stock := map[string]int64{}
		for _, p := range patterns {
			c := &countedAt5202{r: f}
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
		for _, target := range []int{64 << 10, 256 << 10} {
			cat := newArchiveSpool(archGzip, 2, target)
			for i := uint64(0); i < a.hdr.Roots[0].Lines; i++ {
				line, e := a.line(i)
				must(e)
				cat.add(append(bytes.Clone(line), '\n'))
			}
			var payload bytes.Buffer
			var newRows []archiveRow
			var newCat int64
			for _, b := range cat.finish() {
				r := b.archiveRow
				r.typ = archMemberCatalog
				r.off = int64(payload.Len())
				payload.Write(b.data)
				newRows = append(newRows, r)
				newCat += framed(r.stored)
			}
			sizeDelta := oldMeta + oldCat + oldRec - retainedMemberBytes - newCat - newRec - dirBytes
			t.Logf("name=%s target=%d catalogue_members=%d old_catalogue_framed=%d new_catalogue_framed=%d old_metadata_framed=%d retained_metadata_framed=%d directory_framed=%d estimated_total_archive_reduction=%d original_archive=%d", r.name, target, len(newRows), oldCat, newCat, oldMeta, retainedMemberBytes, dirBytes, sizeDelta, st.ArchiveBytes)
			for _, p := range patterns {
				for _, budget := range []int64{-1, 128 << 10, 512 << 10, 2 << 20, 8 << 20} {
					c := &countedAt5202{r: bytes.NewReader(payload.Bytes())}
					virtual := &archiveFile{f: c, name: "same verified catalogue geometry", rows: newRows, recs: a.recs, content: a.content}
					cache := &textLRU5202{a: virtual, cap: budget}
					line := virtual.line
					if budget >= 0 {
						line = cache.line
					}
					start := time.Now()
					for _, l := range p.seq {
						b, e := leafFromCatalogue5202(virtual, index[l.sum], line)
						must(e)
						if sha256.Sum256(b) != l.sum || len(b) != int(l.n) {
							t.Fatal("derived leaf mismatch")
						}
					}
					t.Logf("name=%s target=%d pattern=%s budget=%d leaves=%d stock_input=%d derived_input=%d calls=%d cache_hits=%d cache_misses=%d peak_charged=%d wall=%v exact=true", r.name, target, p.name, budget, len(p.seq), stock[p.name], c.bytes, c.calls, cache.hit, cache.miss, cache.peak, time.Since(start))
				}
			}
		}

		must(f.Close())
	}
}
