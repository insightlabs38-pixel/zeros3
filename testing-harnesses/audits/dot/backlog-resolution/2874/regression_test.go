package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

func parseRepDescStock2874(b []byte) (*repDesc, int, error) {
	size, n, err := repMinUvarint(b)
	if err != nil {
		return nil, 0, err
	}
	pos := n
	count, n, err := repMinUvarint(b[pos:])
	if err != nil {
		return nil, 0, err
	}
	pos += n
	if size > uint64(repMaxDescSize) || count > repMaxDescRefs || count > uint64(len(b)-pos)/33 {
		return nil, 0, fmt.Errorf("%w: size %d count %d", errRepDescriptor, size, count)
	}
	d := &repDesc{Size: int64(size), Refs: make([]repChunkRef, 0, count)}
	for i := uint64(0); i < count; i++ {
		if len(b)-pos < 33 {
			return nil, 0, fmt.Errorf("%w: truncated", errRepDescriptor)
		}
		var r repChunkRef
		copy(r.SHA[:], b[pos:])
		pos += 32
		l, n, err := repMinUvarint(b[pos:])
		if err != nil {
			return nil, 0, err
		}
		pos += n
		if l > repDirectMax {
			return nil, 0, fmt.Errorf("%w: chunk length %d", errRepDescriptor, l)
		}
		r.Len = uint32(l)
		d.Refs = append(d.Refs, r)
	}
	if err := d.validate(); err != nil {
		return nil, 0, err
	}
	if d.offs == nil {
		d.offs = d.computeOffsets()
	}
	return d, pos, nil
}

func unmarshalRepRootStock2874(b []byte) (*repRoot, error) {
	if len(b) < len(repRootMagic)+1+4 || len(b) > repMaxRootSize {
		return nil, fmt.Errorf("%w: root length %d", errRepDescriptor, len(b))
	}
	body, tail := b[:len(b)-4], b[len(b)-4:]
	if crc32.Checksum(body, castagnoliTable) != binary.LittleEndian.Uint32(tail) {
		return nil, fmt.Errorf("%w: root checksum", errRepDescriptor)
	}
	if string(body[:4]) != repRootMagic {
		return nil, fmt.Errorf("%w: root magic", errRepDescriptor)
	}
	if body[4] != repRootVersion {
		return nil, fmt.Errorf("%w: root version %d", errRepUnsupported, body[4])
	}
	pos := 5
	ulen, n, err := repMinUvarint(body[pos:])
	if err != nil {
		return nil, err
	}
	pos += n
	if ulen == 0 || ulen > repMaxUUIDLen || uint64(len(body)-pos) < ulen+32 {
		return nil, fmt.Errorf("%w: manifest identity", errRepDescriptor)
	}
	r := &repRoot{ManifestUUID: string(body[pos : pos+int(ulen)]), Descs: map[[32]byte]*repDesc{}}
	pos += int(ulen)
	copy(r.ObjSHA[:], body[pos:])
	pos += 32
	sz, n, err := repMinUvarint(body[pos:])
	if err != nil || sz > 1<<62 {
		return nil, fmt.Errorf("%w: object size", errRepDescriptor)
	}
	r.ObjSize = int64(sz)
	pos += n
	if len(body)-pos < 32 {
		return nil, fmt.Errorf("%w: truncated", errRepDescriptor)
	}
	copy(r.Rep[:], body[pos:])
	pos += 32
	nd, n, err := repMinUvarint(body[pos:])
	if err != nil {
		return nil, err
	}
	pos += n
	if nd > uint64(len(body)-pos)/36 {
		return nil, fmt.Errorf("%w: %d descriptors in %d bytes", errRepDescriptor, nd, len(body)-pos)
	}
	var prev [32]byte
	for i := uint64(0); i < nd; i++ {
		if len(body)-pos < 32 {
			return nil, fmt.Errorf("%w: truncated", errRepDescriptor)
		}
		var id [32]byte
		copy(id[:], body[pos:])
		pos += 32
		if i > 0 && bytes.Compare(id[:], prev[:]) <= 0 {
			return nil, fmt.Errorf("%w: descriptors not strictly ascending", errRepDescriptor)
		}
		prev = id
		d, used, err := parseRepDescStock2874(body[pos:])
		if err != nil {
			return nil, err
		}
		pos += used
		r.Descs[id] = d
	}
	if pos != len(body) {
		return nil, fmt.Errorf("%w: %d trailing bytes", errRepDescriptor, len(body)-pos)
	}
	return r, nil
}

func (src *storeRepSource) readAtStock2874(id [32]byte, p []byte, off int64) (int, error) {
	src.mu.Lock()
	defer src.mu.Unlock()
	if len(p) == 0 {
		return 0, nil
	}
	if off < 0 {
		return 0, fmt.Errorf("representation: negative offset %d", off)
	}
	if id == repEmptySHA {
		return 0, io.EOF
	}
	d := src.desc(id)
	if d == nil {
		data, err := src.chunk(id, -1)
		if err != nil {
			return 0, err
		}
		if off >= int64(len(data)) {
			return 0, io.EOF
		}
		n := copy(p, data[off:])
		if n < len(p) {
			return n, io.EOF
		}
		return n, nil
	}
	if off >= d.Size {
		return 0, io.EOF
	}
	offs := d.offsets()
	i := sort.Search(len(d.Refs), func(k int) bool { return offs[k+1] > off })
	// Read ahead as far as the sequential run so far reaches: a scan coalesces whole pack runs, a random read
	// fetches the chunks it covers.
	span := int64(len(p))
	if id == src.seqID && off == src.seqEnd {
		span = max(span, src.seqRun)
	} else {
		src.seqRun = 0
	}
	src.seqID, src.seqRun = id, src.seqRun+int64(len(p))
	n := 0
	defer func() { src.seqEnd = off + int64(n) }()
	for ; n < len(p) && i < len(d.Refs); i++ {
		ref := d.Refs[i]
		if _, cached := src.pre[ref.SHA]; !cached && !(src.lastD != nil && src.last == ref.SHA) {
			// Fetch ahead along the descriptor: one coalesced read for several chunks.
			var sums [][32]byte
			var lens []int64
			for k := i; k < len(d.Refs) && k < i+packRunMaxRecords && offs[k] < off+int64(n)+span; k++ {
				sums, lens = append(sums, d.Refs[k].SHA), append(lens, int64(d.Refs[k].Len))
			}
			src.prefetchSums(sums, lens)
		}
		data, err := src.chunk(ref.SHA, int64(ref.Len))
		if err != nil {
			return n, err
		}
		from := int64(0)
		if off+int64(n) > offs[i] {
			from = off + int64(n) - offs[i]
		}
		n += copy(p[n:], data[from:])
	}
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func TestBacklogNativeShortDescriptorOffsets2874(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("archive"))
	for _, members := range []int{32, 128} {
		var buf bytes.Buffer
		tw := tar.NewWriter(&buf)
		for j := 0; j < members; j++ {
			size := 384 << 10
			if j%8 == 0 {
				size = 4 << 20
			}
			off := j * 99507 % (len(raw) - size)
			must(tw.WriteHeader(&tar.Header{Name: fmt.Sprintf("source-%03d.go", j), Size: int64(size), Mode: 0644, Format: tar.FormatUSTAR}))
			_, e = tw.Write(raw[off : off+size])
			must(e)
		}
		must(tw.Close())
		data := buf.Bytes()
		n, e := s.PutObject("archive", fmt.Sprint(members), data, "application/x-tar", nil)
		must(e)
		m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
		must(e)
		r, floor, e := s.repConstructAt(m, nil, nil, 0, true)
		must(e)
		must(s.publishRepRootAt(r, floor))
		frame, e := r.marshal()
		must(e)
		old, e := unmarshalRepRootStock2874(frame)
		must(e)
		got, e := unmarshalRepRoot(frame)
		must(e)
		b, e := got.marshal()
		must(e)
		if !bytes.Equal(b, frame) {
			t.Fatal("exact rep root wire")
		}
		short, long, removed := 0, 0, 0
		for id, d := range got.Descs {
			want := old.Descs[id]
			if !slices.Equal(d.Refs, want.Refs) || !slices.Equal(d.offsets(), want.offs) {
				t.Fatal("exact refs/offsets")
			}
			if len(d.Refs) <= 8 {
				short++
				removed += 8 * len(want.offs)
				if d.offs != nil {
					t.Fatal("short offsets retained")
				}
			} else {
				long++
				if !slices.Equal(d.offs, want.offs) {
					t.Fatal("long offset index changed")
				}
			}
		}
		if short == 0 || long == 0 {
			t.Fatal("actual short/long native controls", short, long)
		}
		t.Logf("actual native root members=%d short=%d long=%d removed offset array bytes lower bound=%d", members, short, long, removed)
		for rep := 0; rep < 3; rep++ {
			for j := 0; j < 2; j++ {
				arm := (rep + j) % 2
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				at := time.Now()
				var last *repRoot
				for k := 0; k < 128; k++ {
					if arm == 0 {
						last, e = unmarshalRepRootStock2874(frame)
					} else {
						last, e = unmarshalRepRoot(frame)
					}
					must(e)
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&m1)
				runtime.KeepAlive(last)
				t.Logf("actual native root parse arm=%d rep=%d alloc=%d malloc=%d wall=%s", arm, rep, m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs, wall)
			}
		}
		osrc, nsrc := s.newRepSource(old.Descs, nil), s.newRepSource(got.Descs, nil)
		type q struct {
			id   [32]byte
			off  int64
			want []byte
		}
		var qs []q
		for id, d := range got.Descs {
			for _, off := range []int64{0, 12345, d.Size - 4096} {
				bb := make([]byte, 4096)
				nn, e := osrc.readAtStock2874(id, bb, off)
				must(e)
				if nn != len(bb) {
					t.Fatal("stock exact bytes")
				}
				cc := make([]byte, 4096)
				nn, e = nsrc.ReadAt(id, cc, off)
				must(e)
				if nn != len(cc) || !bytes.Equal(bb, cc) {
					t.Fatal("native exact short/long range")
				}
				qs = append(qs, q{id, off, bb})
			}
		}
		osrc.close()
		nsrc.close()
		for rep := 0; rep < 3; rep++ {
			for j := 0; j < 2; j++ {
				arm := (rep + j) % 2
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				at := time.Now()
				desc := old.Descs
				if arm == 1 {
					desc = got.Descs
				}
				src := s.newRepSource(desc, nil)
				buf := make([]byte, 4096)
				for k := 0; k < 4; k++ {
					for _, q := range qs {
						var nn int
						if arm == 0 {
							nn, e = src.readAtStock2874(q.id, buf, q.off)
						} else {
							nn, e = src.ReadAt(q.id, buf, q.off)
						}
						must(e)
						if nn != len(buf) || !bytes.Equal(buf, q.want) {
							t.Fatal("exact repeated ranges")
						}
					}
				}
				src.close()
				wall := time.Since(at)
				runtime.ReadMemStats(&m1)
				t.Logf("paired actual native source arm=%d rep=%d requests=%d allocation=%d wall=%s", arm, rep, 4*len(qs), m1.TotalAlloc-m0.TotalAlloc, wall)
			}
		}
		src := s.newRepSource(got.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		nn, sum, e := env.reconstruct(got.Rep, io.Discard)
		must(e)
		src.close()
		if nn != int64(len(data)) || sum != sha256.Sum256(data) {
			t.Fatal("exact whole native root")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
