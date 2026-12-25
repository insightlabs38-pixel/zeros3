package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type car92Source struct {
	s            *Store
	sizes        map[[32]byte]int64
	large        map[[32]byte][]byte
	h            packHandles
	calls, bytes int64
}

func (s *car92Source) Size(id [32]byte) (int64, error) {
	if n, ok := s.sizes[id]; ok {
		return n, nil
	}
	return 0, fmt.Errorf("missing test component %x", id[:6])
}
func (s *car92Source) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	s.calls++
	b, ok := s.large[id]
	if !ok {
		var e error
		b, e = s.s.casReadH(id, nil, &s.h)
		if e != nil {
			return 0, e
		}
	}
	if off < 0 || off > int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	s.bytes += int64(n)
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func car92CID(data []byte, kind int) []byte {
	switch kind {
	case 1:
		d := sha512.Sum512(data)
		return append([]byte{1, 0x55, carMhSHA2_512, 64}, d[:]...)
	case 2:
		return append([]byte{1, 0x55, carMhIdentity, byte(len(data))}, data...)
	default:
		d := sha256.Sum256(data)
		return append([]byte{1, 0x55, carMhSHA2_256, 32}, d[:]...)
	}
}
func car92Archive(t *testing.T, root string, n int) ([]byte, []carIndexRec, map[[32]byte][]byte, []int64) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(files)
	if len(files) < 3 {
		t.Fatal("source corpus")
	}
	material := make([][]byte, 3)
	for i := range material {
		b, e := os.ReadFile(files[i])
		if e != nil {
			t.Fatal(e)
		}
		material[i] = b
	}
	first := material[0][:128]
	cid := car92CID(first, 0)
	hdr := []byte{0xa2, 0x65, 'r', 'o', 'o', 't', 's', 0x81, 0xd8, 0x2a, 0x58, byte(len(cid) + 1), 0}
	hdr = append(hdr, cid...)
	hdr = append(hdr, 0x67, 'v', 'e', 'r', 's', 'i', 'o', 'n', 1)
	output := append(binary.AppendUvarint(nil, uint64(len(hdr))), hdr...)
	payload := map[[32]byte][]byte{}
	var recs []carIndexRec
	var offsets []int64
	// Construct valid CAR sections out of real source fragments. Repeated
	// sections capture archive sharing; mixed multihash CIDs exercise exact metadata.
	for i := 0; i < n; i++ {
		ordinal := i % 8192
		b := material[ordinal%len(material)]
		size := []int{128, 4096, 16384, 65536, 262144}[ordinal%5]
		kind := 0
		if i%13 == 0 {
			kind = 1
		}
		if i%31 == 0 {
			kind = 2
			size = 11
		}
		off := (ordinal*7919 + ordinal*ordinal*37) % (len(b) - size)
		data := bytes.Clone(b[off : off+size])
		if i == 0 {
			data = first
			kind = 0
		}
		id := sha256.Sum256(data)
		payload[id] = data
		cid := car92CID(data, kind)
		c, _, e := parseCARCID(cid)
		if e != nil {
			t.Fatal(e)
		}
		at := int64(len(output))
		offsets = append(offsets, at)
		if kind != 2 {
			recs = append(recs, carIndexRec{mh: c.HashCode, digest: bytes.Clone(c.Digest), offset: uint64(at)})
		}
		output = binary.AppendUvarint(output, uint64(len(cid)+len(data)))
		output = append(output, cid...)
		output = append(output, data...)
	}
	return output, recs, payload, offsets
}
func car92Physical(t *testing.T, s *car92Source, data map[[32]byte][]byte) {
	t.Helper()
	var ids [][32]byte
	for id, b := range data {
		if prior, ok := s.sizes[id]; ok {
			if prior != int64(len(b)) {
				t.Fatal("identity length")
			}
			continue
		}
		s.sizes[id] = int64(len(b))
		if len(b) > maxPackedChunkBytes {
			s.large[id] = b
			continue
		}
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	for i := 0; i < len(ids); i += 512 {
		batch := ids[i:min(i+512, len(ids))]
		b, e := s.s.newPackBuilder(tierHot, nil, len(batch))
		if e != nil {
			t.Fatal(e)
		}
		for _, id := range batch {
			b.Add(id, data[id])
		}
		path, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.s.publishPack(tierHot, path, entries); e != nil {
			t.Fatal(e)
		}
	}
}
func car92Rep(t *testing.T, s *car92Source, archive []byte, exact bool) ([32]byte, *carRep) {
	t.Helper()
	rep, e := buildCAR(bytes.NewReader(archive), int64(len(archive)))
	if e != nil {
		t.Fatal(e)
	}
	if exact {
		if rep.indexMode != carIndexDerived {
			t.Fatal("expected derivable actual index", rep.indexMode)
		}
		rep.indexBytes = bytes.Clone(rep.indexBytesOrRebuilt())
		rep.indexMode = carIndexExact
	}
	head, table, tail := rep.marshalParts()
	out := &repObject{Kind: repKindCAR, Size: int64(len(archive))}
	var data = map[[32]byte][]byte{}
	chunker := newCDCChunker(bytes.NewReader(table))
	defer chunker.release()
	for {
		b, e := chunker.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		p := bytes.Clone(b)
		id := sha256.Sum256(p)
		data[id] = p
		out.Members = append(out.Members, repMember{Role: repStored, SHA: id, Size: int64(len(p))})
	}
	out.Recipe = append(append(binary.AppendUvarint(nil, uint64(len(head))), head...), tail...)
	wire, e := out.marshal()
	if e != nil {
		t.Fatal(e)
	}
	id := sha256.Sum256(wire)
	data[id] = wire
	car92Physical(t, s, data)
	return id, rep
}

func stockCARReadRange808(c *repCall, off, n int64, w io.Writer) error {
	rep, err := carOf(c)
	if err != nil {
		return err
	}
	var pre []byte
	if rep.v2 {
		hdr := rep.v2Header()
		pre = append(append(append(pre, carV2Pragma...), hdr[:]...), rep.padBefore...)
	}
	head := append(pre, binary.AppendUvarint(nil, uint64(len(rep.header)))...)
	head = append(head, rep.header...)
	pos := int64(0)
	end := off + n
	emit := func(b []byte) error {
		e := pos + int64(len(b))
		if e > off && pos < end {
			if _, err := w.Write(b[max(off, pos)-pos : min(end, e)-pos]); err != nil {
				return err
			}
		}
		pos = e
		return nil
	}
	if err := emit(head); err != nil {
		return err
	}
	var buf []byte
	for i := range rep.refs {
		r := &rep.refs[i]
		secLen := rep.sectionLen(r)
		if pos+secLen <= off || pos >= end {
			pos += secLen
			if pos >= end {
				break
			}
			continue
		}
		d, err := rep.block(c, r)
		if err != nil {
			return err
		}
		buf = binary.AppendUvarint(buf[:0], uint64(rep.cidLen(r))+uint64(len(d)))
		buf = append(rep.appendCID(buf, r), d...)
		if err := emit(buf); err != nil {
			return err
		}
		if pos >= end {
			break
		}
	}
	if pos < end {
		if err := emit(rep.padAfter); err != nil {
			return err
		}
		if rep.v2 && pos < end {
			if err := emit(rep.indexBytesOrRebuilt()); err != nil {
				return err
			}
		}
	}
	if end > pos {
		return repCorrupt("CAR range [%d,+%d) beyond archive of %d bytes", off, n, pos)
	}
	return nil
}

type carWriter808 struct {
	bytes.Buffer
	calls int
	stop  int
}

func (w *carWriter808) Write(b []byte) (int, error) {
	w.calls++
	if w.stop > 0 && w.calls == w.stop {
		return 0, fmt.Errorf("local writer stopped")
	}
	return w.Buffer.Write(b)
}
func TestBacklogCARRanges808(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_808_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	source := &car92Source{s: s, sizes: map[[32]byte]int64{}, large: map[[32]byte][]byte{}}
	defer source.h.close()
	v1, index, payload, offsets := car92Archive(t, root, 128)
	car92Physical(t, source, payload)
	idx := buildCARIndex(carIdxMultihash, index)
	pad1, pad2 := bytes.Repeat([]byte{0x23}, 31), bytes.Repeat([]byte{0x65}, 17)
	hdr := carDeriveHeader(make([]byte, 16), len(pad1), int64(len(v1)), len(pad2), true)
	v2 := append(append(append(append(append([]byte(nil), carV2Pragma...), hdr[:]...), pad1...), v1...), pad2...)
	v2 = append(v2, idx...)
	for _, v := range []struct {
		name  string
		want  []byte
		outer int64
		exact bool
	}{{"v1", v1, 0, false}, {"v2-derived", v2, int64(carV2Fixed + len(pad1)), false}, {"v2-exact", v2, int64(carV2Fixed + len(pad1)), true}} {
		t.Run(v.name, func(t *testing.T) {
			id, rep := car92Rep(t, source, v.want, v.exact)
			env := &repEnv{Src: source, Limits: repProdLimits, Cache: newRepReadCache(32 << 20)}
			var whole bytes.Buffer
			count, sum, e := env.reconstruct(id, &whole)
			if e != nil || count != int64(len(v.want)) || sum != sha256.Sum256(v.want) || !bytes.Equal(whole.Bytes(), v.want) {
				t.Fatal("native whole", e)
			}
			c, e := env.open(id)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = carOf(c); e != nil {
				t.Fatal(e)
			}
			for _, i := range []int{0, 1, 2, 3, 4, 13, 31, 32, 63, 97, 126, 127} {
				r := &rep.refs[i]
				start := v.outer + offsets[i]
				pre := rep.sectionLen(r) - r.length
				body := start + pre
				sectionEnd := start + rep.sectionLen(r)
				for _, sp := range [][2]int64{{start, 1}, {start + pre - 1, 1}, {start + pre - 1, min(64, r.length+1)}, {body, 1}, {body, min(64, r.length)}, {body + r.length/2, min(4096, r.length-r.length/2)}, {body, r.length}, {sectionEnd - 1, min(32, int64(len(v.want))-sectionEnd+1)}} {
					off, n := sp[0], sp[1]
					if n <= 0 {
						continue
					}
					var stock, native carWriter808
					beforeCalls, beforeBytes := source.calls, source.bytes
					if e = stockCARReadRange808(c, off, n, &stock); e != nil {
						t.Fatal(e)
					}
					cc, cb := source.calls-beforeCalls, source.bytes-beforeBytes
					beforeCalls, beforeBytes = source.calls, source.bytes
					if e = carReadRange(c, off, n, &native); e != nil || !bytes.Equal(stock.Bytes(), native.Bytes()) || !bytes.Equal(native.Bytes(), v.want[off:off+n]) || stock.calls != native.calls || cc != source.calls-beforeCalls || cb != source.bytes-beforeBytes {
						t.Fatal("native exact range/read/write counts", v.name, i, off, n, e)
					}
					a, b := &carWriter808{stop: 1}, &carWriter808{stop: 1}
					e0 := stockCARReadRange808(c, off, n, a)
					e1 := carReadRange(c, off, n, b)
					if e0 == nil || e1 == nil || e0.Error() != e1.Error() || a.calls != b.calls {
						t.Fatal("writer failure semantics")
					}
				}
			}
			// Exact boundary through wrapper/index and CAR header.
			for _, off := range []int64{0, v.outer, int64(len(v.want)) - 128} {
				n := min(int64(128), int64(len(v.want))-off)
				var got bytes.Buffer
				if e = carReadRange(c, off, n, &got); e != nil || !bytes.Equal(got.Bytes(), v.want[off:off+n]) {
					t.Fatal("wrapper range", e)
				}
			}
			if os.Getenv("ZEROS3_808_RACE_SMALL") != "" {
				return
			}
			// Use one actual block from every size band, all verified reads identical.
			for _, i := range []int{1, 2, 3, 4, 5} {
				r := &rep.refs[i]
				body := v.outer + offsets[i] + rep.sectionLen(r) - r.length
				for _, n := range []int64{1, min(64, r.length), min(4096, r.length), r.length} {
					for repn := 0; repn < 4; repn++ {
						for j := 0; j < 2; j++ {
							mode := (repn + j) % 2
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start := time.Now()
							calls, read := source.calls, source.bytes
							for k := 0; k < 32; k++ {
								off := body + (r.length-n)/2
								var e error
								if mode == 0 {
									e = stockCARReadRange808(c, off, n, io.Discard)
								} else {
									e = carReadRange(c, off, n, io.Discard)
								}
								if e != nil {
									t.Fatal(e)
								}
							}
							elapsed := time.Since(start)
							runtime.ReadMemStats(&b)
							t.Logf("carranges808 mode=%d rep=%d kind=%s block=%d n=%d alloc=%d allocs=%d calls=%d read=%d wall=%s", mode, repn, v.name, r.length, n, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, source.calls-calls, source.bytes-read, elapsed)
						}
					}
				}
			}
		})
	}
}
