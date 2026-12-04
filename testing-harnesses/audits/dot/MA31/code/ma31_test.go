package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type ma31Reads struct {
	io.ReaderAt
	calls, requested int
}

func (r *ma31Reads) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	r.requested += len(p)
	return r.ReaderAt.ReadAt(p, off)
}
func ma31Fixture(t testing.TB, name string) []byte {
	t.Helper()
	base := os.Getenv("MA31_FIXTURES")
	if base == "" {
		t.Fatal("MA31_FIXTURES required")
	}
	p, e := os.ReadFile(filepath.Join(base, name))
	if e != nil {
		t.Fatal(e)
	}
	return p
}

func ma31Merkle(t testing.TB, tag byte, kind string) []byte {
	t.Helper()
	if kind == "tree" {
		nodes := bytes.Split(ma31Fixture(t, "tree.z"), []byte{0})
		b := &repMerkleBuilder{ids: map[string][]byte{}, hash: merkleHashes[tag].sum}
		keys := make([]uint64, 0, len(nodes))
		values := make(map[uint64][]byte, len(nodes))
		for _, n := range nodes {
			if len(n) == 0 {
				continue
			}
			d := sha256.Sum256(n)
			k := binary.BigEndian.Uint64(d[:])
			if _, has := values[k]; has {
				t.Fatal("unexpected fixture collision")
			}
			values[k] = n
			keys = append(keys, k)
		}
		id := b.build(keys, 64, func(k uint64) []byte { return values[k] })
		var o bytes.Buffer
		if e := merkleSnapshot(repTestMStore{b}, id, &o); e != nil {
			t.Fatal(e)
		}
		return o.Bytes()
	}
	n := 4096
	if kind == "wide" {
		n = 32768
	}
	return repTestMerkleSnapshot(tag, repTestKeys(n, 10317), nil)
}

func ma31Manifest(raw []byte) manifestV1 {
	d := sha256.Sum256(raw)
	return manifestV1{ManifestUUID: "00000000-0000-7000-8000-000000000031", TotalLength: int64(len(raw)), ObjectSHA256: fmt.Sprintf("%x", d)}
}
func ma31Pack(t testing.TB, s *Store, raw []byte, seek bool) (*repRoot, *repEnv, *storeRepSource, map[[32]byte][]byte) {
	t.Helper()
	mem := map[[32]byte][]byte{}
	root, _, e := s.repConstructMem(ma31Manifest(raw), bytes.NewReader(raw), nil, 0, seek, mem)
	if e != nil {
		t.Fatal(e)
	}
	src := s.newRepSource(root.Descs, nil)
	src.mem = mem
	return root, &repEnv{Src: src, Limits: repProdLimits}, src, mem
}

func ma31Tar(t testing.TB, pad bool) []byte {
	t.Helper()
	child := ma31Merkle(t, 3, "tree")
	second := ma31Merkle(t, 1, "small")
	noise := make([]byte, 512<<10)
	rand.New(rand.NewSource(33127)).Read(noise)
	raw := repTestTar(t, map[string][]byte{"snapshot.1": child, "snapshot.2": second, "opaque": noise}, []string{"snapshot.1", "snapshot.2", "opaque"})
	if pad {
		if len(child)%512 == 0 {
			t.Fatal("fixture must have padding")
		}
		raw[512+len(child)] = 1
	}
	// Verify fixture semantics with the toolchain's independent TAR path.
	r := tar.NewReader(bytes.NewReader(raw))
	for i := 0; i < 3; i++ {
		if _, e := r.Next(); e != nil {
			t.Fatal(e)
		}
	}
	return raw
}

func ma31WideELF() []byte {
	const n = 8193
	raw := make([]byte, 64*(n+1))
	copy(raw, "\x7fELF\x02\x01\x01")
	bo := binary.LittleEndian
	bo.PutUint64(raw[40:], 64)
	bo.PutUint16(raw[58:], 64)
	bo.PutUint16(raw[60:], n)
	for i := 1; i < n; i++ {
		p := raw[64*(i+1):]
		bo.PutUint32(p[4:], 1)
		if i%7 == 0 {
			bo.PutUint32(p[4:], 8)
		}
		bo.PutUint64(p[24:], uint64(i*61))
		bo.PutUint64(p[32:], 15)
	}
	return raw
}

func TestMA31RepresentationParity(t *testing.T) {
	l := newRepLab(t, repModeOff)
	build := func(label string, raw []byte, seek bool, wantKind repKind, derived int) {
		t.Helper()
		rt, env, src, mem := ma31Pack(t, l.s, raw, seek)
		defer src.close()
		var o bytes.Buffer
		n, sum, e := env.reconstruct(rt.Rep, &o)
		if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) || !bytes.Equal(o.Bytes(), raw) {
			t.Fatalf("%s exact length or bytes: %d %x %v", label, n, sum, e)
		}
		reach, e := env.reachable(rt.Rep)
		if e != nil {
			t.Fatal(e)
		}
		c, e := env.open(rt.Rep)
		if e != nil || c.Rep.Kind != wantKind {
			t.Fatalf("%s wrong kind: %v", label, e)
		}
		got := 0
		for _, m := range c.Rep.Members {
			if m.Role == repDerived {
				got++
			}
		}
		if derived >= 0 && got != derived {
			t.Fatalf("%s derived %d want %d", label, got, derived)
		}
		h := sha256.New()
		for _, rawID := range reach.Order {
			h.Write(rawID[:])
		}
		t.Logf("MA31EXACT %s len=%d object=%x recipe=%x reachable=%d ordering=%x components=%d virtual=%d derived=%d", label, n, sum, rt.Rep, len(reach.Order), h.Sum(nil), len(mem), len(rt.Descs), got)
	}
	for _, tag := range []byte{1, 2, 3, 4} {
		build(fmt.Sprintf("Merkle%d", tag), ma31Merkle(t, tag, "tree"), false, repKindMerkle, 0)
	}
	build("Tar", ma31Tar(t, false), false, repKindConcat, 2)
	build("TarNonzeroPadding", ma31Tar(t, true), false, repKindConcat, 1)
	for _, name := range []string{"source.zst", "engine.zst"} {
		build(name, ma31Fixture(t, name), true, repKindZstd, 1)
	}
}

func TestMA31ELFReadPartition(t *testing.T) {
	for _, name := range []string{"git.elf", "zstd.elf", "wide"} {
		var raw []byte
		if name == "wide" {
			raw = ma31WideELF()
		} else {
			raw = ma31Fixture(t, name)
		}
		mem := &ma31Reads{ReaderAt: bytes.NewReader(raw)}
		b, e := elfSectionBoundaries(mem, int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		for _, edge := range b {
			h.Write(binary.LittleEndian.AppendUint64(nil, uint64(edge)))
		}
		t.Logf("MA31EXACT ELF-%s boundaries=%d digest=%x", name, len(b), h.Sum(nil))
		t.Logf("MA31IO ELF-%s calls=%d bytes=%d", name, mem.calls, mem.requested)
		d := bytes.Clone(raw)
		d = d[:len(d)-1]
		_, e = elfSectionBoundaries(bytes.NewReader(d), int64(len(d)))
		t.Logf("MA31EXACT ELF-%s shorter=%v", name, e)
	}
}

// An archive ReaderAt may reject a large request (e.g. an adapter's request
// granularity) although the original individual reads are supported.
type ma31CoarseRefusal struct {
	io.ReaderAt
	cap int
}

func (r ma31CoarseRefusal) ReadAt(p []byte, off int64) (int, error) {
	if len(p) > r.cap {
		return 0, fmt.Errorf("fixture rejects a read of %d bytes", len(p))
	}
	return r.ReaderAt.ReadAt(p, off)
}

func TestMA31MerkleScanInput(t *testing.T) {
	for _, tag := range []byte{1, 3} {
		raw := ma31Merkle(t, tag, "wide")
		r := &ma31Reads{ReaderAt: bytes.NewReader(raw)}
		m, e := scanMerkle(r, int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("MA31IO Merkle%d nodes=%d calls=%d requested=%d", tag, len(m.nodes), r.calls, r.requested)
		maxRead := 0
		for _, n := range m.nodes {
			maxRead = max(n.ln, maxRead)
		}
		cap := max(1024, maxRead)
		mr, e := scanMerkle(ma31CoarseRefusal{bytes.NewReader(raw), cap}, int64(len(raw)))
		if e != nil || !reflect.DeepEqual(m.nodes, mr.nodes) {
			t.Fatalf("exact reads failed after a large-read refusal: %v", e)
		}
		t.Logf("MA31EXACT Merkle%d first=%x last=%x nodes=%d", tag, m.nodes[0].sha, m.nodes[len(m.nodes)-1].sha, len(m.nodes))
	}
	raw := ma31WideELF()
	a, e := elfSectionBoundaries(bytes.NewReader(raw), int64(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	b, e := elfSectionBoundaries(ma31CoarseRefusal{bytes.NewReader(raw), 64}, int64(len(raw)))
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("ELF per-entry fallback produced a different partition: %v", e)
	}
}

func TestMA31SharedNodeWalk(t *testing.T) {
	data := []byte{1, 0, 1}
	id := string(merkleHashes[3].sum(data))
	branch := []byte{2, 0, 0x80, 1}
	for range 2 {
		branch = binary.AppendUvarint(branch, uint64(len(id)))
		branch = append(branch, id...)
	}
	r := string(merkleHashes[3].sum(branch))
	s := repTestMStore{&repMerkleBuilder{ids: map[string][]byte{r: branch, id: data}}}
	var log []string
	if e := merkleWalk(s, r, func(k string, _ []byte) error { log = append(log, k); return nil }); e != nil || !reflect.DeepEqual(log, []string{r, id}) {
		t.Fatalf("walk did not visit shared node once: %v %q", e, log)
	}
}
func BenchmarkMA31Merkle(b *testing.B) {
	l := newRepLab(b, repModeOff)
	for _, kind := range []string{"tree", "small", "wide"} {
		for _, tag := range []byte{1, 3} {
			p := ma31Merkle(b, tag, kind)
			prefix := fmt.Sprintf("%sSHA%d", kind, tag)
			b.Run(prefix+"/ScanMem", func(b *testing.B) {
				b.SetBytes(int64(len(p)))
				b.ReportAllocs()
				r := bytes.NewReader(p)
				for b.Loop() {
					m, e := scanMerkle(r, int64(len(p)))
					if e != nil || m.tag != tag {
						b.Fatal(e)
					}
				}
			})
			if kind == "wide" {
				continue
			}
			b.Run(prefix+"/ScanFile", func(b *testing.B) {
				path := filepath.Join(b.TempDir(), "snapshot.bin")
				if e := os.WriteFile(path, p, 0600); e != nil {
					b.Fatal(e)
				}
				f, e := os.Open(path)
				if e != nil {
					b.Fatal(e)
				}
				defer f.Close()
				b.SetBytes(int64(len(p)))
				b.ReportAllocs()
				for b.Loop() {
					m, e := scanMerkle(f, int64(len(p)))
					if e != nil || m.tag != tag {
						b.Fatal(e)
					}
				}
			})
			r, e, src, _ := ma31Pack(b, l.s, p, false)
			b.Run(prefix+"/Reconstruct", func(b *testing.B) {
				b.SetBytes(int64(len(p)))
				b.ReportAllocs()
				want := sha256.Sum256(p)
				for b.Loop() {
					n, h, err := e.reconstruct(r.Rep, io.Discard)
					if err != nil || n != int64(len(p)) || h != want {
						b.Fatal(err)
					}
				}
			})
			b.Run(prefix+"/Reach", func(b *testing.B) {
				b.SetBytes(int64(len(p)))
				b.ReportAllocs()
				for b.Loop() {
					res, err := e.reachable(r.Rep)
					if err != nil || len(res.Order) < 1 {
						b.Fatal(err)
					}
				}
			})
			src.close()
			b.Run(prefix+"/BuildProof", func(b *testing.B) {
				b.SetBytes(int64(len(p)))
				b.ReportAllocs()
				m := ma31Manifest(p)
				r := bytes.NewReader(p)
				for b.Loop() {
					if _, _, err := l.s.repConstructMem(m, r, nil, 0, false, map[[32]byte][]byte{}); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
func BenchmarkMA31Containers(b *testing.B) {
	l := newRepLab(b, repModeOff)
	for _, label := range []string{"Tar", "source.zst", "engine.zst"} {
		var p []byte
		if label == "Tar" {
			p = ma31Tar(b, false)
		} else {
			p = ma31Fixture(b, label)
		}
		b.Run(label, func(b *testing.B) {
			b.SetBytes(int64(len(p)))
			b.ReportAllocs()
			m := ma31Manifest(p)
			r := bytes.NewReader(p)
			for b.Loop() {
				if _, _, e := l.s.repConstructMem(m, r, nil, 0, true, map[[32]byte][]byte{}); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
func BenchmarkMA31ELF(b *testing.B) {
	for _, name := range []string{"git.elf", "zstd.elf", "wide"} {
		var p []byte
		if name == "wide" {
			p = ma31WideELF()
		} else {
			p = ma31Fixture(b, name)
		}
		b.Run(name+"Mem", func(b *testing.B) {
			r := bytes.NewReader(p)
			b.ReportAllocs()
			for b.Loop() {
				if _, e := elfSectionBoundaries(r, int64(len(p))); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(name+"File", func(b *testing.B) {
			path := filepath.Join(b.TempDir(), "input")
			if e := os.WriteFile(path, p, 0600); e != nil {
				b.Fatal(e)
			}
			f, e := os.Open(path)
			if e != nil {
				b.Fatal(e)
			}
			defer f.Close()
			b.ReportAllocs()
			for b.Loop() {
				if _, e := elfSectionBoundaries(f, int64(len(p))); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

func FuzzMA31ValidELFPartition(f *testing.F) {
	f.Add(uint16(1), uint32(19), byte(1))
	f.Add(uint16(141), uint32(512), byte(12))
	f.Add(uint16(65), uint32(0), byte(6))
	f.Fuzz(func(t *testing.T, count uint16, seed uint32, shape byte) {
		n := int(count)%257 + 2
		data := make([]byte, 64*(n+1)+8192)
		copy(data, "\x7fELF\x02\x01\x01")
		bo := binary.LittleEndian
		bo.PutUint64(data[40:], 64)
		bo.PutUint16(data[58:], 64)
		bo.PutUint16(data[60:], uint16(n))
		want := map[int64]bool{0: true, int64(len(data)): true}
		for i := 1; i < n; i++ {
			p := data[64*(i+1):]
			if (i+int(shape))%7 == 0 {
				bo.PutUint32(p[4:], 8)
				continue
			}
			bo.PutUint32(p[4:], 1)
			begin := uint64((uint64(seed) + uint64(i*i*31)) % uint64(len(data)-128))
			length := uint64((i + int(shape)) % 64)
			bo.PutUint64(p[24:], begin)
			bo.PutUint64(p[32:], length)
			if length > 0 {
				want[int64(begin)] = true
				want[int64(begin+length)] = true
			}
		}
		got, e := elfSectionBoundaries(bytes.NewReader(data), int64(len(data)))
		if e != nil || len(got) != len(want) {
			t.Fatalf("valid ELF geometry failed: %v %d != %d", e, len(got), len(want))
		}
		for i, x := range got {
			if !want[x] || i > 0 && got[i-1] >= x {
				t.Fatalf("incorrect partition at %d = %d", i, x)
			}
		}
	})
}
