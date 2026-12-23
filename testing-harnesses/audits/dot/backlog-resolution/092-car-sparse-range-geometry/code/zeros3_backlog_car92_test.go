package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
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
func car92CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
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
		size := 64 + ordinal%449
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
func car92Check(t *testing.T, s *car92Source, id [32]byte, want []byte, offsets []int64, outer int64, cache bool, kind string) {
	t.Helper()
	env := &repEnv{Src: s, Limits: repProdLimits}
	if cache {
		env.Cache = newRepReadCache(128 << 20)
	}
	c, e := env.open(id)
	if e != nil {
		t.Fatal(e)
	}
	// Full independent verified native reconstruction, even for large exact-index recipes.
	if cache {
		var out bytes.Buffer
		n, sum, e := env.reconstruct(id, &out)
		if e != nil || n != int64(len(want)) || sum != sha256.Sum256(want) || !bytes.Equal(out.Bytes(), want) {
			t.Fatal("whole native proof", e)
		}
	}
	rng := rand.New(rand.NewPCG(0x92, uint64(len(offsets))))
	positions := []int64{0, 1, outer, outer + 1, max(0, int64(len(want))-1024)}
	for _, i := range []int{0, 1, 127, 128, 129, 1023, 1024, 1025, len(offsets) - 1} {
		if i < len(offsets) {
			at := outer + offsets[i]
			positions = append(positions, at-1, at, at+1)
		}
	}
	for range 384 {
		// Cover the full archive, with range tails into derived or exact indices.
		positions = append(positions, int64(rng.Uint64N(uint64(len(want)))))
	}
	if !cache {
		sample := slices.Clone(positions[:min(len(positions), 10)])
		for i := 0; i < 8; i++ {
			sample = append(sample, positions[(i+1)*(len(positions)-1)/8])
		}
		positions = sample
	}
	// Native cache warm/cold modes; don't count the independent whole proof above.
	at, cpu := time.Now(), car92CPU()
	beforeCalls, beforeBytes := s.calls, s.bytes
	for i, off := range positions {
		if off < 0 || off >= int64(len(want)) {
			continue
		}
		n := min(int64(1+(i*7919)%4096), int64(len(want))-off)
		var result bytes.Buffer
		if !cache {
			c, e = env.open(id)
			if e != nil {
				t.Fatal(e)
			}
		}
		if e = carReadRange(c, off, n, &result); e != nil || !bytes.Equal(result.Bytes(), want[off:off+n]) {
			t.Fatal("exact range", kind, cache, off, n, e)
		}
	}
	elapsed, used := time.Since(at), car92CPU()-cpu
	var cacheCost int64
	if cache {
		cacheCost = env.Cache.cost
	}
	t.Logf("geometry=%s refs=%d cached=%t ranges=%d archive=%d native_calls=%d logical_fetched=%d cache_cost=%d elapsed=%s cpu=%s", kind, len(offsets), cache, len(positions), len(want), s.calls-beforeCalls, s.bytes-beforeBytes, cacheCost, elapsed, used)
}
func TestBacklogCAR92(t *testing.T) {
	root := os.Getenv("ZEROS3_CAR92_ROOT")
	for _, n := range []int{128, 8192, 32768} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			source := &car92Source{s: s, sizes: map[[32]byte]int64{}, large: map[[32]byte][]byte{}}
			defer source.h.close()
			v1, index, payload, offsets := car92Archive(t, root, n)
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
			}{
				{"v1", v1, 0, false},
				{"v2-derived", v2, int64(carV2Fixed + len(pad1)), false},
				{"v2-exact-index", v2, int64(carV2Fixed + len(pad1)), true},
			} {
				t.Run(v.name, func(t *testing.T) {
					id, rep := car92Rep(t, source, v.want, v.exact)
					if len(rep.refs) != n {
						t.Fatal("fixture reference count")
					}
					for _, cache := range []bool{false, true, true, false} {
						car92Check(t, source, id, v.want, offsets, v.outer, cache, v.name)
					}
					env := &repEnv{Src: source, Limits: repProdLimits, Cache: newRepReadCache(16 << 10)}
					c, e := env.open(id)
					if e != nil {
						t.Fatal(e)
					}
					off := max(int64(0), int64(len(v.want))-131)
					var out bytes.Buffer
					if e = carReadRange(c, off, int64(len(v.want))-off, &out); e != nil || !bytes.Equal(out.Bytes(), v.want[off:]) {
						t.Fatal("tiny-cache fallback", e)
					}
					if n >= 8192 && env.Cache.getDerived(id) != nil {
						t.Fatal("oversized derived entry unexpectedly admitted")
					}
					if n == 8192 {
						shared := newRepReadCache(128 << 20)
						var wg sync.WaitGroup
						for worker := 0; worker < 8; worker++ {
							wg.Add(1)
							go func(worker int) {
								defer wg.Done()
								local := &car92Source{s: source.s, sizes: source.sizes, large: source.large}
								defer local.h.close()
								env := &repEnv{Src: local, Limits: repProdLimits, Cache: shared}
								call, e := env.open(id)
								if e != nil {
									t.Error(e)
									return
								}
								for j := 0; j < 20; j++ {
									off := int64(len(v.want)) - int64(1+(worker*7919+j*12345)%min(len(v.want), 1<<20))
									n := min(int64(4096), int64(len(v.want))-off)
									var out bytes.Buffer
									if e = carReadRange(call, off, n, &out); e != nil || !bytes.Equal(out.Bytes(), v.want[off:off+n]) {
										t.Errorf("concurrent exact range: %v", e)
										return
									}
								}
							}(worker)
						}
						wg.Wait()
					}

				})
			}
		})
	}
}
