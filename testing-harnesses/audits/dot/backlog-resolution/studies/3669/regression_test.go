package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

type pageGzipSink3650 struct {
	plain []byte
	units [][]byte
	limit int64
}

func (s *pageGzipSink3650) Plain(p []byte) error {
	if int64(len(p)) > s.limit-int64(len(s.plain)) {
		return errRepLimit
	}
	s.plain = append(s.plain, p...)
	return nil
}
func (s *pageGzipSink3650) Unit(i int, b []byte) error {
	if i != len(s.units) {
		return errRepCorrupt
	}
	s.units = append(s.units, bytes.Clone(b))
	return nil
}
func stdGzipPage3650(payload []byte, want int64) ([]byte, error) {
	if want < 0 || want > 16<<20 {
		return nil, errRepLimit
	}
	r := bytes.NewReader(payload)
	g, e := gzip.NewReader(r)
	if e != nil {
		return nil, e
	}
	g.Multistream(false)
	b, e := io.ReadAll(io.LimitReader(g, want+1))
	ce := g.Close()
	if e != nil {
		return nil, e
	}
	if ce != nil {
		return nil, ce
	}
	if int64(len(b)) != want || r.Len() != 0 {
		return nil, errRepMismatch
	}
	return b, nil
}
func repGzipPage3650(payload, plain []byte, exact bool) ([]byte, error) {
	header, e := repDFGzipHeader(bytes.NewReader(payload))
	if e != nil || len(header) > maxGzHeader || len(payload) < len(header)+8 {
		return nil, errRepCorrupt
	}
	trailer := payload[len(payload)-8:]
	if binary.LittleEndian.Uint32(trailer) != crc32.ChecksumIEEE(plain) || binary.LittleEndian.Uint32(trailer[4:]) != uint32(len(plain)) {
		return nil, errRepMismatch
	}
	sink := &pageGzipSink3650{limit: int64(len(plain))}
	cfg := repIRStreamConfig{Target: 16 << 10, PlainHint: int64(len(plain)), Profile: repIRAutoProfile, Mode: "balanced", Workers: 1, Exact: exact}
	st, _, e := repIREncodeStream(bytes.NewReader(payload[len(header):len(payload)-8]), cfg, sink)
	if e != nil {
		return nil, e
	}
	if st.StreamLen != int64(len(payload)-len(header)-8) || len(sink.units) != st.Units || !bytes.Equal(sink.plain, plain) {
		return nil, errRepMismatch
	}
	var out bytes.Buffer
	out.Write(header)
	if e = repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) {
		if i < 0 || i >= len(sink.units) {
			return nil, errRepCorrupt
		}
		return sink.units[i], nil
	}, bytes.NewReader(plain), repIRStreamDecodeOptions{Workers: 1}); e != nil {
		return nil, e
	}
	out.Write(trailer)
	if !bytes.Equal(out.Bytes(), payload) {
		return nil, errRepMismatch
	}
	recipe := binary.AppendUvarint(nil, uint64(len(header)))
	recipe = append(recipe, header...)
	recipe = append(recipe, trailer...)
	recipe = binary.AppendUvarint(recipe, uint64(len(st.Skeleton)))
	recipe = append(recipe, st.Skeleton...)
	recipe = binary.AppendUvarint(recipe, uint64(len(sink.units)))
	for _, u := range sink.units {
		recipe = binary.AppendUvarint(recipe, uint64(len(u)))
		recipe = append(recipe, u...)
	}
	return recipe, nil
}

// Independent serialized recipe read: never retains encoder objects or units.
func replayGzipPage3650(recipe, plain []byte) ([]byte, error) {
	rd := &repWireReader{b: recipe}
	header := rd.take(int(rd.uv(uint64(maxGzHeader))))
	trailer := rd.take(8)
	skel := rd.take(int(rd.uv(16 << 20)))
	count := rd.uv(1 << 16)
	if rd.err != nil || count > uint64(len(recipe)) {
		return nil, errRepCorrupt
	}
	units := make([][]byte, int(count))
	for i := range units {
		units[i] = rd.take(int(rd.uv(16 << 20)))
	}
	if rd.err != nil || rd.pos != len(recipe) || len(trailer) != 8 {
		return nil, errRepCorrupt
	}
	if binary.LittleEndian.Uint32(trailer) != crc32.ChecksumIEEE(plain) || binary.LittleEndian.Uint32(trailer[4:]) != uint32(len(plain)) {
		return nil, errRepMismatch
	}
	gh, e := repDFGzipHeader(bytes.NewReader(header))
	if e != nil || !bytes.Equal(gh, header) {
		return nil, errRepCorrupt
	}
	var out bytes.Buffer
	out.Write(header)
	if e = repIRReconstructStream(&out, skel, func(i int) ([]byte, error) {
		if i < 0 || i >= len(units) {
			return nil, errRepCorrupt
		}
		return units[i], nil
	}, bytes.NewReader(plain), repIRStreamDecodeOptions{Workers: 1}); e != nil {
		return nil, e
	}
	out.Write(trailer)
	return out.Bytes(), nil
}

type pgComponent3669 struct {
	first, second [32]byte
	size          int
	gzip          bool
}
type pgFile3669 struct {
	sha        [32]byte
	size       int
	parts      []pgComponent3669
	descriptor [32]byte
	raw        []byte
}
type pgLane3669 struct {
	store   *Store
	root    string
	builder *packBuilder
	seen    map[[32]byte]bool
	files   []pgFile3669
}

func TestBacklogGzipPack3669(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3650/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct{ Name, Path, SHA string }
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	lanes := make([]pgLane3669, 2)
	for i := range lanes {
		q := &lanes[i]
		q.root = t.TempDir()
		q.store, e = OpenStore(q.root)
		must(e)
		q.builder, e = q.store.newPackBuilder(tierHot, newCompressor(true), 2048)
		must(e)
		defer q.builder.Abort()
		q.seen = map[[32]byte]bool{}
	}
	add := func(q *pgLane3669, p []byte) [32]byte {
		if len(p) > repDirectMax {
			t.Fatal("component cap")
		}
		id := sha256.Sum256(p)
		if !q.seen[id] {
			q.builder.Add(id, p)
			q.seen[id] = true
		}
		return id
	}
	price := newCompressor(true)
	cost := func(z []byte) int { p, _ := price.encodeIndependent(z); return len(p) }
	for _, p := range rows {
		raw, e := os.ReadFile(p.Path)
		must(e)
		sum := sha256.Sum256(raw)
		if fmt.Sprintf("%x", sum) != p.SHA {
			t.Fatal("source mismatch")
		}
		f, e := repPQOpen(bytes.NewReader(raw), int64(len(raw)), repStructuredParquetLimits())
		must(e)
		type part struct {
			start, end    int64
			plain, recipe []byte
		}
		var parts []part
		for gi := range f.RowGroups {
			for ci := range f.RowGroups[gi].Chunks {
				c := &f.RowGroups[gi].Chunks[ci]
				must(f.Pages(bytes.NewReader(raw), c, func(pg *repPQPage, h []byte) error {
					payload, e := repPQReadPayload(bytes.NewReader(raw), pg)
					if e != nil {
						return e
					}
					if pg.HasCRC && crc32.ChecksumIEEE(payload) != uint32(pg.CRC) {
						return fmt.Errorf("page checksum")
					}
					off := pg.PayloadOff()
					want := int64(pg.Uncomp)
					if pg.Type == repPQPageDataV2 {
						n := int(pg.DefLen) + int(pg.RepLen)
						if !pg.IsComp {
							return nil
						}
						if n < 0 || n > len(payload) {
							return fmt.Errorf("levels")
						}
						payload = payload[n:]
						off += int64(n)
						want -= int64(n)
					}
					plain, e := stdGzipPage3650(payload, want)
					if e != nil {
						return e
					}
					a, e := repGzipPage3650(payload, plain, false)
					if e != nil {
						return e
					}
					z, e := repGzipPage3650(payload, plain, true)
					if e != nil {
						return e
					}
					if cost(z) < cost(a) {
						a = z
					}
					out, e := replayGzipPage3650(a, plain)
					if e != nil || !bytes.Equal(out, payload) {
						return fmt.Errorf("gzip exact replay %v", e)
					}
					parts = append(parts, part{off, off + int64(len(payload)), plain, a})
					return nil
				}))
			}
		}
		sort.Slice(parts, func(i, j int) bool { return parts[i].start < parts[j].start })
		for i := range lanes {
			q := &lanes[i]
			rf := pgFile3669{sha: sum, size: len(raw), raw: raw}
			last := int64(0)
			framing := func(data []byte) {
				for len(data) > 0 {
					n := min(len(data), repDirectMax)
					rf.parts = append(rf.parts, pgComponent3669{first: add(q, data[:n]), size: n})
					data = data[n:]
				}
			}
			for _, p := range parts {
				if p.start < last || p.end > int64(len(raw)) {
					t.Fatal("noncontiguous page partition")
				}
				framing(raw[last:p.start])
				if i == 0 {
					framing(raw[p.start:p.end])
				} else {
					rf.parts = append(rf.parts, pgComponent3669{first: add(q, p.plain), second: add(q, p.recipe), size: int(p.end - p.start), gzip: true})
				}
				last = p.end
			}
			framing(raw[last:])
			desc := append([]byte("GPR1"), rf.sha[:]...)
			desc = binary.AppendUvarint(desc, uint64(rf.size))
			desc = binary.AppendUvarint(desc, uint64(len(rf.parts)))
			for _, r := range rf.parts {
				desc = binary.AppendUvarint(desc, uint64(r.size))
				if r.gzip {
					desc = append(desc, 1)
				} else {
					desc = append(desc, 0)
				}
				desc = append(desc, r.first[:]...)
				if r.gzip {
					desc = append(desc, r.second[:]...)
				}
			}
			rf.descriptor = add(q, desc)
			q.files = append(q.files, rf)
		}
	}
	for i := range lanes {
		q := &lanes[i]
		path, entries, e := q.builder.Finish()
		must(e)
		_, e = q.store.publishPack(tierHot, path, entries)
		must(e)
		must(q.store.Close())
		q.store, e = OpenStore(q.root)
		must(e)
		defer q.store.Close()
		var logical, allocated, readBytes int64
		must(filepath.WalkDir(q.root, func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() || !strings.HasSuffix(path, packFileSuffix) {
				return nil
			}
			st, e := d.Info()
			if e != nil {
				return e
			}
			logical += st.Size()
			if x, ok := st.Sys().(*syscall.Stat_t); ok {
				allocated += x.Blocks * 512
			} else {
				allocated += st.Size()
			}
			return nil
		}))
		get := func(id [32]byte) []byte {
			v, e := q.store.casRead(id)
			must(e)
			if sha256.Sum256(v) != id {
				t.Fatal("CAS proof")
			}
			readBytes += int64(len(v))
			return v
		}
		for _, rf := range q.files {
			d := get(rf.descriptor)
			if len(d) < 36 || string(d[:4]) != "GPR1" || !bytes.Equal(d[4:36], rf.sha[:]) {
				t.Fatal("descriptor")
			}
			d = d[36:]
			rsize, n := binary.Uvarint(d)
			if n <= 0 {
				t.Fatal("size")
			}
			d = d[n:]
			cnt, n := binary.Uvarint(d)
			if n <= 0 || rsize != uint64(rf.size) || cnt != uint64(len(rf.parts)) {
				t.Fatal("geometry")
			}
			d = d[n:]
			var out bytes.Buffer
			for k := uint64(0); k < cnt; k++ {
				size, n := binary.Uvarint(d)
				if n <= 0 || len(d) < n+33 {
					t.Fatal("record")
				}
				d = d[n:]
				mode := d[0]
				var id [32]byte
				copy(id[:], d[1:33])
				d = d[33:]
				v := get(id)
				if mode == 1 {
					if len(d) < 32 {
						t.Fatal("recipe identity")
					}
					copy(id[:], d[:32])
					d = d[32:]
					v, e = replayGzipPage3650(get(id), v)
					must(e)
				} else if mode != 0 {
					t.Fatal("mode")
				}
				if uint64(len(v)) != size {
					t.Fatal("part extent")
				}
				out.Write(v)
			}
			if len(d) != 0 || sha256.Sum256(out.Bytes()) != rf.sha || !bytes.Equal(out.Bytes(), rf.raw) {
				t.Fatal("complete native CAS replay")
			}
		}
		t.Logf("lane=%d actual pack logical=%d allocated=%d unique components=%d total verified CAS logical read bytes=%d complete files=%d", i, logical, allocated, len(q.seen), readBytes, len(q.files))
	}
}
