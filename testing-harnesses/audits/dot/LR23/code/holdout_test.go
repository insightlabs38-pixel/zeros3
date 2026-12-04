package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func lr23Held(t testing.TB) []ma33Archive {
	dir := os.Getenv("LR23_HOLDOUT")
	if dir == "" {
		t.Fatal("set LR23_HOLDOUT to pinned original release gzip files")
	}
	var out []ma33Archive
	for _, f := range []struct{ name, file string }{{"grep", "grep-3.12.tar.gz"}, {"tar", "tar-1.35.tar.gz"}} {
		b, e := os.ReadFile(filepath.Join(dir, f.file))
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, ma33Archive{name: f.name, gz: b})
	}
	return out
}
func lr23Prepare(t testing.TB, a ma33Archive, p uint8) (*repIRStreamStats, *ma33IR, []byte) {
	t.Helper()
	h, e := gzipHeaderLen(a.gz)
	if e != nil {
		t.Fatal(e)
	}
	r := bytes.NewReader(a.gz[h:])
	sink := &ma33IR{}
	st, rest, e := repIREncodeStream(r, repIRStreamConfig{Workers: 1, Profile: p}, sink)
	if e != nil {
		t.Fatal(e)
	}
	rem, e := io.ReadAll(r)
	if e != nil || !bytes.Equal(append(rest, rem...), a.gz[len(a.gz)-8:]) {
		t.Fatalf("original trailer changed: %v", e)
	}
	return st, sink, a.gz[h : len(a.gz)-8]
}
func TestLR23HoldoutTape(t *testing.T) {
	for _, a := range lr23Held(t) {
		for _, p := range []uint8{0, 7} {
			t.Run(fmt.Sprintf("%s/p%d", a.name, p), func(t *testing.T) {
				st, sink, expected := lr23Prepare(t, a, p)
				ix, e := st.Index()
				if e != nil {
					t.Fatal(e)
				}
				var out bytes.Buffer
				if e = repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) { return sink.units[i], nil }, bytes.NewReader(sink.plain), repIRStreamDecodeOptions{Workers: 1, UnitBits: ix.UnitBits}); e != nil || !bytes.Equal(out.Bytes(), expected) {
					t.Fatalf("exact wire/seek invalid: %v", e)
				}
				z, e := gzip.NewReader(bytes.NewReader(a.gz))
				if e != nil {
					t.Fatal(e)
				}
				plain, e := io.ReadAll(z)
				z.Close()
				if e != nil || !bytes.Equal(plain, sink.plain) {
					t.Fatalf("stdlib gzip parity %v", e)
				}
				q, u := sink.digests()
				t.Logf("LR23HOLD family=%s profile=%d wire=%x plain=%s units=%s skel=%x idx=%x packB=%d",
					a.name, p, sha256.Sum256(a.gz), q, u, sha256.Sum256(st.Skeleton), sha256.Sum256(st.RangeIndexData), st.UnitBytes)
			})
		}
	}
}
func BenchmarkLR23HoldoutEncode(b *testing.B) {
	for _, a := range lr23Held(b) {
		h, e := gzipHeaderLen(a.gz)
		if e != nil {
			b.Fatal(e)
		}
		plain := int(binary.LittleEndian.Uint32(a.gz[len(a.gz)-4:]))
		for _, p := range []uint8{0, 7} {
			b.Run(fmt.Sprintf("%s/p%d", a.name, p), func(b *testing.B) {
				b.SetBytes(int64(plain))
				b.ReportAllocs()
				start := ma33CPU()
				defer ma33ReportCPU(b, start)
				for b.Loop() {
					s := &ma33CountSink{}
					r := bytes.NewReader(a.gz[h:])
					st, _, e := repIREncodeStream(r, repIRStreamConfig{Workers: 1, Profile: p}, s)
					if e != nil || int(st.PlainLen) != plain || s.plain != plain || s.n != st.Units || int64(s.units) != st.UnitBytes {
						b.Fatalf("native encoder drift %v", e)
					}
				}
			})
		}
	}
}
func BenchmarkLR23HoldoutReplay(b *testing.B) {
	for _, a := range lr23Held(b) {
		b.Run(a.name, func(b *testing.B) {
			st, sink, _ := lr23Prepare(b, a, 0)
			ix, e := st.Index()
			if e != nil {
				b.Fatal(e)
			}
			b.SetBytes(int64(len(a.gz)))
			b.ReportAllocs()
			start := ma33CPU()
			defer ma33ReportCPU(b, start)
			for b.Loop() {
				e = repIRReconstructStream(io.Discard, st.Skeleton, func(i int) ([]byte, error) { return sink.units[i], nil }, bytes.NewReader(sink.plain), repIRStreamDecodeOptions{Workers: 1, UnitBits: ix.UnitBits})
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
