package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
)

var ma29RootWire []byte
var ma29RootSink *repRoot

func ma29Root(n, refs int) *repRoot {
	r := &repRoot{ManifestUUID: "00000000-0000-0040-8000-000000000029", ObjSHA: sha256.Sum256([]byte("original")), Rep: sha256.Sum256([]byte("recipe")), ObjSize: 1 << 26, Descs: make(map[[32]byte]*repDesc)}
	for i := 0; i < n; i++ {
		key := sha256.Sum256(binary.AppendUvarint([]byte("logical"), uint64(i)))
		d := &repDesc{Size: repDirectMax + int64(refs-1), Refs: make([]repChunkRef, refs)}
		for j := 0; j < refs; j++ {
			n := uint32(1)
			if j == 0 {
				n = repDirectMax
			}
			d.Refs[j] = repChunkRef{SHA: sha256.Sum256(binary.AppendUvarint(key[:], uint64(j))), Len: n}
		}
		r.Descs[key] = d
	}
	return r
}

func ma29SetupRoot(tb testing.TB, r *repRoot) (*Store, []byte) {
	tb.Helper()
	s := &Store{root: tb.TempDir()}
	if e := os.MkdirAll(s.repRootsDir(), 0755); e != nil {
		tb.Fatal(e)
	}
	wire, e := r.marshal()
	if e != nil {
		tb.Fatal(e)
	}
	if e = os.WriteFile(s.repRootPath(r.ManifestUUID), wire, 0600); e != nil {
		tb.Fatal(e)
	}
	return s, wire
}
func TestMA29RootCodec(t *testing.T) {
	for _, g := range [][2]int{{0, 2}, {1, 2}, {12, 5}, {512, 12}, {5000, 2}} {
		r := ma29Root(g[0], g[1])
		s, b := ma29SetupRoot(t, r)
		p, e := s.loadRepRoot(r.ManifestUUID)
		if e != nil {
			t.Fatal(e)
		}
		c, e := p.marshal()
		if e != nil || !bytes.Equal(b, c) {
			t.Fatal(g, e)
		}
		for k, d := range p.Descs {
			offs := d.offsets()
			if offs[len(offs)-1] != r.Descs[k].Size || len(offs) != g[1]+1 {
				t.Fatal(g, d)
			}
		}
		t.Logf("%dx%d %d %x", g[0], g[1], len(b), sha256.Sum256(b))
	}
}
func BenchmarkMA29Root(b *testing.B) {
	for _, g := range [][2]int{{0, 2}, {1, 2}, {12, 5}, {512, 12}, {5000, 2}} {
		r := ma29Root(g[0], g[1])
		s, wire := ma29SetupRoot(b, r)
		name := fmt.Sprintf("%dx%d", g[0], g[1])
		b.Run("Cold/"+name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(wire)))
			for b.Loop() {
				var e error
				ma29RootSink, e = s.loadRepRoot(r.ManifestUUID)
				if e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run("Decode/"+name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(wire)))
			for b.Loop() {
				var e error
				ma29RootSink, e = unmarshalRepRoot(wire)
				if e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run("Encode/"+name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(wire)))
			for b.Loop() {
				var e error
				ma29RootWire, e = r.marshal()
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
