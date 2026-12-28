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

func parseRepDescSlab2866(b []byte, arena *descSlab2866) (*repDesc, int, error) {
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
	d := &repDesc{Size: int64(size), Refs: arena.refsFor(int(count))}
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
	d.offs = arena.offsetsFor(len(d.Refs) + 1)
	for i, r := range d.Refs {
		d.offs[i+1] = d.offs[i] + int64(r.Len)
	}
	if err := d.validate(); err != nil {
		return nil, 0, err
	}
	return d, pos, nil
}

func unmarshalRepRootSlab2866(b []byte, block int) (*repRoot, error) {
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
	arena := &descSlab2866{block: block}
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
		d, used, err := parseRepDescSlab2866(body[pos:], arena)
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

// Bounded private slabs are never pooled or reused across root owners.
// Exact cap on every exported segment prevents accidental append aliasing.
type descSlab2866 struct {
	block   int
	refs    []repChunkRef
	offsets []int64
}

func (a *descSlab2866) refsFor(n int) []repChunkRef {
	if n > a.block {
		return make([]repChunkRef, 0, n)
	}
	if len(a.refs) < n {
		a.refs = make([]repChunkRef, a.block)
	}
	r := a.refs[:0:n]
	a.refs = a.refs[n:]
	return r
}
func (a *descSlab2866) offsetsFor(n int) []int64 {
	if n > a.block {
		return make([]int64, n)
	}
	if len(a.offsets) < n {
		a.offsets = make([]int64, a.block)
	}
	r := a.offsets[:n:n]
	a.offsets = a.offsets[n:]
	return r
}
func TestBacklogNativeRootDescSlabs2866(t *testing.T) {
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
	for _, members := range []int{8, 64, 192} {
		size := max(384<<10, repDirectMax+1024)
		var buf bytes.Buffer
		tw := tar.NewWriter(&buf)
		for j := 0; j < members; j++ {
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
		stock, e := unmarshalRepRoot(frame)
		must(e)
		ids := make([][32]byte, 0, len(stock.Descs))
		for id := range stock.Descs {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
		parse := func(block int) (*repRoot, error) {
			if block == 0 {
				return unmarshalRepRoot(frame)
			}
			return unmarshalRepRootSlab2866(frame, block)
		}
		for _, block := range []int{16, 64, 256} {
			got, e := parse(block)
			must(e)
			b, e := got.marshal()
			must(e)
			if !bytes.Equal(b, frame) {
				t.Fatal("exact wire")
			}
			for _, id := range ids {
				d, w := got.Descs[id], stock.Descs[id]
				if d.Size != w.Size || !slices.Equal(d.Refs, w.Refs) || !slices.Equal(d.offsets(), w.offsets()) || cap(d.Refs) != len(d.Refs) || cap(d.offs) != len(d.offs) {
					t.Fatal("exact native descriptor", block)
				}
			}
			src := s.newRepSource(got.Descs, nil)
			env := &repEnv{Src: src, Limits: repProdLimits}
			nn, hash, e := env.reconstruct(got.Rep, io.Discard)
			must(e)
			src.close()
			if nn != int64(len(data)) || hash != sha256.Sum256(data) {
				t.Fatal("exact native body")
			}
			for _, cut := range []int{0, 1, len(frame) / 2, len(frame) - 1} {
				a, ae := unmarshalRepRoot(frame[:cut])
				b, be := unmarshalRepRootSlab2866(frame[:cut], block)
				if a != nil || b != nil || (ae == nil) != (be == nil) {
					t.Fatal("ordinary truncated control")
				}
			}
		}
		measure := func() uint64 {
			runtime.GC()
			runtime.GC()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			return m.HeapAlloc
		}
		for rep := 0; rep < 3; rep++ {
			for j := 0; j < 4; j++ {
				block := []int{0, 16, 64, 256}[(rep+j)%4]
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				at := time.Now()
				var last *repRoot
				for i := 0; i < 128; i++ {
					last, e = parse(block)
					must(e)
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&m1)
				runtime.KeepAlive(last)
				t.Logf("actual root members=%d desc=%d wire=%d block=%d repeat=%d parse alloc=%d malloc=%d wall=%s", members, len(ids), len(frame), block, rep, m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs, elapsed)
			}
		}
		for _, block := range []int{0, 16, 64, 256} {
			for _, single := range []bool{false, true} {
				before := measure()
				var holdRoots []*repRoot
				var holdDesc []*repDesc
				for i := 0; i < 128; i++ {
					v, e := parse(block)
					must(e)
					if single {
						holdDesc = append(holdDesc, v.Descs[ids[i%len(ids)]])
					} else {
						holdRoots = append(holdRoots, v)
					}
				}
				after := measure()
				runtime.KeepAlive(holdDesc)
				runtime.KeepAlive(holdRoots)
				t.Logf("actual retention members=%d block=%d single=%v copies=128 heap delta=%d", members, block, single, int64(after)-int64(before))
			}
		}
		runtime.KeepAlive(data)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
