package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Exercise the stored CDC source rather than treating an in-memory ReaderAt as
// a proxy for manifest resets and pack-read coalescing.
func TestMA31PhysicalManifest(t *testing.T) {
	for _, tag := range []byte{1, 3} {
		t.Run(fmt.Sprintf("SHA%d", tag), func(t *testing.T) {
			l := newRepLab(t, repModeOff)
			p := ma31Merkle(t, tag, "wide")
			l.put("snapshot", p)
			_, man := l.manifest("snapshot")
			mr := l.s.newManifestReaderAt(man)
			mem := map[[32]byte][]byte{}
			rt, _, e := l.s.repConstructMem(man, mr, nil, 0, false, mem)
			mr.close()
			if e != nil {
				t.Fatal(e)
			}
			// The trace is a control with an instrumented wrapper. The
			// first build keeps the production ReaderAt dynamic type.
			mr = l.s.newManifestReaderAt(man)
			r := &ma31Reads{ReaderAt: mr}
			traced, _, traceErr := l.s.repConstructMem(man, r, nil, 0, false, map[[32]byte][]byte{})
			mr.close()
			if traceErr != nil || rt.Rep != traced.Rep {
				t.Fatalf("counting changed recipe: %v", traceErr)
			}
			src := l.s.newRepSource(rt.Descs, nil)
			src.mem = mem
			defer src.close()
			n, sum, e := (&repEnv{Src: src, Limits: repProdLimits}).reconstruct(rt.Rep, io.Discard)
			if e != nil || n != int64(len(p)) || sum != sha256.Sum256(p) {
				t.Fatalf("native physical source mismatch: %d %x %v", n, sum, e)
			}
			t.Logf("MA31PHYSICAL tag=%d len=%d sha=%x recipe=%x total_calls=%d total_requested=%d", tag, n, sum, rt.Rep, r.calls, r.requested)
		})
	}
}

func BenchmarkMA31ManifestScan(b *testing.B) {
	for _, tag := range []byte{1, 3} {
		b.Run(fmt.Sprintf("SHA%d", tag), func(b *testing.B) {
			l := newRepLab(b, repModeOff)
			p := ma31Merkle(b, tag, "wide")
			l.put("snapshot", p)
			_, man := l.manifest("snapshot")
			want, e := scanMerkle(bytes.NewReader(p), int64(len(p)))
			if e != nil {
				b.Fatal(e)
			}
			b.SetBytes(int64(len(p)))
			b.ReportAllocs()
			for b.Loop() {
				mr := l.s.newManifestReaderAt(man)
				m, e := scanMerkle(mr, int64(len(p)))
				mr.close()
				if e != nil || m.tag != tag || m.root != want.root || len(m.nodes) != len(want.nodes) {
					b.Fatalf("native exact scope: %v", e)
				}
			}
		})
	}
}

func BenchmarkMA31ManifestBuild(b *testing.B) {
	for _, tag := range []byte{1, 3} {
		b.Run(fmt.Sprintf("SHA%d", tag), func(b *testing.B) {
			l := newRepLab(b, repModeOff)
			p := ma31Merkle(b, tag, "wide")
			l.put("snapshot", p)
			_, man := l.manifest("snapshot")
			b.SetBytes(int64(len(p)))
			b.ReportAllocs()
			for b.Loop() {
				r := l.s.newManifestReaderAt(man)
				root, _, e := l.s.repConstructMem(man, r, nil, 0, false, map[[32]byte][]byte{})
				r.close()
				if e != nil || root.ObjSize != int64(len(p)) {
					b.Fatalf("native proof: %v", e)
				}
			}
		})
	}
}

func TestMA31StoredSharedGraph(t *testing.T) {
	l := newRepLab(t, repModeOff)
	for _, tag := range []byte{1, 3, 4} {
		m := &repMerkleBuilder{ids: map[string][]byte{}, hash: merkleHashes[tag].sum}
		b := func(mark byte, left, right string) string {
			p := []byte{2, mark, 128, 1}
			for _, id := range []string{left, right} {
				p = binary.AppendUvarint(p, uint64(len(id)))
				p = append(p, id...)
			}
			return m.add(p)
		}
		x := m.add([]byte{1, 0, 10})
		y := m.add([]byte{1, 0, 20})
		z := m.add([]byte{1, 0, 30})
		lo, hi := b(0, x, y), b(1, x, z)
		key := b(2, lo, hi)
		var buf bytes.Buffer
		if e := merkleSnapshot(repTestMStore{m}, key, &buf); e != nil {
			t.Fatal(e)
		}
		root, e, src, _ := ma31Pack(t, l.s, buf.Bytes(), false)
		got := bytes.Buffer{}
		n, sum, err := e.reconstruct(root.Rep, &got)
		src.close()
		if err != nil || n != int64(buf.Len()) || !bytes.Equal(buf.Bytes(), got.Bytes()) || sum != sha256.Sum256(buf.Bytes()) {
			t.Fatalf("shared graph tag %d was not exact: %d %x %v", tag, n, sum, err)
		}
	}
}

func BenchmarkMA31NativeELFBuild(b *testing.B) {
	b.Setenv("ZEROS3_EXPERIMENTAL_ELF", "1")
	for _, n := range []string{"git.elf", "zstd.elf"} {
		b.Run(n, func(b *testing.B) {
			l := newRepLab(b, repModeOff)
			p := ma31Fixture(b, n)
			f, e := os.Open(filepath.Join(os.Getenv("MA31_FIXTURES"), n))
			if e != nil {
				b.Fatal(e)
			}
			defer f.Close()
			m := ma31Manifest(p)
			b.SetBytes(int64(len(p)))
			b.ReportAllocs()
			for b.Loop() {
				rt, _, e := l.s.repConstructMem(m, f, nil, 0, false, map[[32]byte][]byte{})
				if e != nil || rt.ObjSize != int64(len(p)) {
					b.Fatalf("exact ELF build: %v", e)
				}
			}
		})
	}
}
