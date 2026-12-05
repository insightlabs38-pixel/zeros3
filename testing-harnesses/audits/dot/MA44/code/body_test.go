package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func ma44Key(i int) [32]byte {
	var q [8]byte
	binary.LittleEndian.PutUint64(q[:], uint64(i))
	return sha256.Sum256(q[:])
}
func ma44Record(shape string, n int) *authRecord {
	r := &authRecord{SHA: ma44Key(-1), Form: authFormPin, Gen: 471255, Sketch: []uint64{4, 12, 20261205}}
	if shape == "rep" {
		r.Form = authFormRep
		r.Size = 654329
		r.Depth = 0
		r.Root = &repRoot{ObjSHA: r.SHA, ObjSize: r.Size, ManifestUUID: "ma44-scratch-proof", Rep: ma44Key(-2), Descs: map[[32]byte]*repDesc{}}
		return r
	}
	for i := range n {
		l := int64(1 + (i*7199)%131072)
		r.Pieces = append(r.Pieces, authPiece{ma44Key(i), l})
		r.Size += l
	}
	if shape == "delta" {
		r.Form = authFormDelta
		r.Depth = 2
		r.Size = 1234567
		r.Bases = []xdBaseRef{{ma44Key(-3), 1239998}, {ma44Key(-4), 1003408}}
	}
	return r
}
func ma44Dict() (*authDeltaBody, []xdDictSeg, []byte) {
	source := make([]byte, 64<<10)
	for i := range source {
		source[i] = byte(i*47 + i/255)
	}
	var segs []xdDictSeg
	var expected []byte
	for i := range 16 {
		at := int64(i*4096 + 17)
		segs = append(segs, xdDictSeg{0, at, 1024})
		expected = append(expected, source[at:at+1024]...)
	}
	return &authDeltaBody{c: &authCtx{}, rec: &authRecord{}, bases: []authBody{bytes.NewReader(source)}}, segs, expected
}

type ma44Case struct {
	name string
	r    *authRecord
}

func ma44Cases() []ma44Case {
	return []ma44Case{
		{"pin-1", ma44Record("pin", 1)}, {"pin-16", ma44Record("pin", 16)},
		{"pin-128", ma44Record("pin", 128)}, {"pin-512", ma44Record("pin", 512)},
		{"pin-8192", ma44Record("pin", 8192)}, {"delta-64", ma44Record("delta", 64)}, {"rep", ma44Record("rep", 0)},
	}
}
func TestMA44Exact(t *testing.T) {
	for _, c := range ma44Cases() {
		wire, e := c.r.marshal()
		if e != nil {
			t.Fatal(e)
		}
		out, e := unmarshalAuthRecord(wire)
		if e != nil || !reflect.DeepEqual(out, c.r) {
			t.Fatalf("%s exact: %v", c.name, e)
		}
		back, e := out.marshal()
		if e != nil || !bytes.Equal(wire, back) {
			t.Fatalf("%s re-encode: %v", c.name, e)
		}
		rep := *c.r
		rep.Gen++
		if authSameRecord(c.r, &rep) || !authSameRecord(c.r, out) {
			t.Fatal("generation or exact comparator")
		}
		t.Logf("MA44 %s bytes=%d wire=%x", c.name, len(wire), sha256.Sum256(wire))
	}
	s := &Store{root: "/scratch/path///sub/../store"}
	for i := range 1000 {
		id := ma44Key(i)
		want := filepath.Join(s.root, "bodies", hex.EncodeToString(id[:1]), hex.EncodeToString(id[:])+".body")
		if got := s.authPath(id); got != want {
			t.Fatalf("path %q vs %q", got, want)
		}
	}
	d, segs, want := ma44Dict()
	out, e := d.dict(segs)
	if e != nil || !bytes.Equal(out, want) || d.c.st.dictBytes.Load() != int64(len(want)) {
		t.Fatalf("dict exact: %v", e)
	}
	t.Logf("MA44 dictionary %d wire=%x", len(out), sha256.Sum256(out))
}
func ma44Legacy(t testing.TB, n int) *Store {
	t.Helper()
	s := &Store{root: t.TempDir()}
	for i := range n {
		p := s.authPath(ma44Key(i))
		if e := os.MkdirAll(filepath.Dir(p), 0o755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte{0x17}, 0o600); e != nil {
			t.Fatal(e)
		}
	}
	bad := filepath.Join(s.authDir(), "00", "not-a-hash.body")
	if e := os.MkdirAll(filepath.Dir(bad), 0o755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(bad, []byte{0x16}, 0o600); e != nil {
		t.Fatal(e)
	}
	return s
}
func TestMA44Enumerate(t *testing.T) {
	s := ma44Legacy(t, 1024)
	a, e := s.authLegacyFiles()
	if e != nil || len(a) != 1024 {
		t.Fatalf("legacy %d %v", len(a), e)
	}
	b, e := s.authFiles()
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("canonical listing %v", e)
	}
	h := sha256.New()
	for _, x := range b {
		h.Write(x[:])
	}
	t.Logf("MA44 inventory %d wire=%x", len(b), h.Sum(nil))
}

func BenchmarkMA44(b *testing.B) {
	for _, c := range ma44Cases() {
		wire, e := c.r.marshal()
		if e != nil {
			b.Fatal(e)
		}
		b.Run(c.name+"/marshal", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, e := c.r.marshal(); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(c.name+"/parse", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, e := unmarshalAuthRecord(wire); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
	s := &Store{root: "/tmp/ma44-workload/store"}
	d, segs, _ := ma44Dict()
	c := ma44Record("pin", 8192)
	v := *c
	v.Gen++
	b.Run("path", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if s.authPath(c.SHA) == "" {
				b.Fatal("empty")
			}
		}
	})
	b.Run("different-generation", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if authSameRecord(c, &v) {
				b.Fatal("equal")
			}
		}
	})
	b.Run("dictionary", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, e := d.dict(segs); e != nil {
				b.Fatal(e)
			}
		}
	})
	for _, n := range []int{128, 4096} {
		b.Run(fmt.Sprintf("list-%d", n), func(b *testing.B) {
			ss := ma44Legacy(b, n)
			b.ReportAllocs()
			for b.Loop() {
				if q, e := ss.authFiles(); e != nil || len(q) != n {
					b.Fatalf("list %d %v", len(q), e)
				}
			}
		})
	}
}
