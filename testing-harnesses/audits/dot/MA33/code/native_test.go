package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
	"testing"
)

type ma33IR struct {
	plain []byte
	units [][]byte
}

func (s *ma33IR) Plain(p []byte) error { s.plain = append(s.plain, p...); return nil }
func (s *ma33IR) Unit(i int, data []byte) error {
	if i != len(s.units) {
		return fmt.Errorf("native unit sequence %d != %d", i, len(s.units))
	}
	s.units = append(s.units, slices.Clone(data))
	return nil
}
func (s *ma33IR) digests() (string, string) {
	a := sha256.Sum256(s.plain)
	h := sha256.New()
	var b [8]byte
	for _, d := range s.units {
		binary.LittleEndian.PutUint64(b[:], uint64(len(d)))
		h.Write(b[:])
		h.Write(d)
	}
	return fmt.Sprintf("%x", a), fmt.Sprintf("%x", h.Sum(nil))
}
func TestMA33NativeIR(t *testing.T) {
	cfg := repIRStreamConfig{Workers: 1, Target: 16 << 10, Profile: 0}
	for _, a := range ma33Archives(t) {
		if a.name != "lua" && a.name != "multi" && a.name != "stored" && a.name != "nginx" {
			continue
		}
		t.Run(a.name, func(t *testing.T) {
			start, e := gzipHeaderLen(a.gz)
			if e != nil {
				t.Fatal(e)
			}
			native := &ma33IR{}
			st, rest, e := repIREncodeStream(bytes.NewReader(a.gz[start:]), cfg, native)
			if e != nil || !bytes.Equal(rest, a.gz[len(a.gz)-8:]) {
				t.Fatalf("native encode/carried trailer: %v", e)
			}
			idx, e := st.Index()
			if e != nil {
				t.Fatal(e)
			}
			r, e := gzip.NewReader(bytes.NewReader(a.gz))
			if e != nil {
				t.Fatal(e)
			}
			expected, e := io.ReadAll(r)
			r.Close()
			if e != nil || !bytes.Equal(native.plain, expected) {
				t.Fatalf("native plaintext %v", e)
			}
			var out bytes.Buffer
			e = repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) { return native.units[i], nil }, bytes.NewReader(native.plain), repIRStreamDecodeOptions{Workers: 1, UnitBits: idx.UnitBits})
			if e != nil || !bytes.Equal(out.Bytes(), a.gz[start:len(a.gz)-8]) {
				t.Fatalf("native exact reconstruction and range-index parity: %v", e)
			}
			pl, units := native.digests()
			t.Logf("MA33NATIVE %s skel=%x index=%x plain=%s units=%s unitB=%d blocks=%d count=%d", a.name,
				sha256.Sum256(st.Skeleton), sha256.Sum256(st.RangeIndexData), pl, units, st.UnitBytes, st.Blocks, st.Units)
		})
	}
}

type ma33CountSink struct{ plain, units, n int }

func (s *ma33CountSink) Plain(p []byte) error       { s.plain += len(p); return nil }
func (s *ma33CountSink) Unit(_ int, p []byte) error { s.units += len(p); s.n++; return nil }
func BenchmarkMA33NativeEncode(b *testing.B) {
	cfg := repIRStreamConfig{Workers: 1, Target: 16 << 10, Profile: 0}
	for _, a := range ma33Archives(b) {
		if a.name != "lua" && a.name != "multi" && a.name != "nginx" {
			continue
		}
		b.Run(a.name, func(b *testing.B) {
			start, e := gzipHeaderLen(a.gz)
			if e != nil {
				b.Fatal(e)
			}
			n := int(binary.LittleEndian.Uint32(a.gz[len(a.gz)-4:]))
			b.SetBytes(int64(n))
			b.ReportAllocs()
			startCPU := ma33CPU()
			defer ma33ReportCPU(b, startCPU)
			for b.Loop() {
				sink := &ma33CountSink{}
				st, rest, e := repIREncodeStream(bytes.NewReader(a.gz[start:]), cfg, sink)
				if e != nil || int(st.PlainLen) != n || sink.plain != n || sink.n != st.Units || int64(sink.units) != st.UnitBytes || !bytes.Equal(rest, a.gz[len(a.gz)-8:]) {
					b.Fatalf("encode path changed: %v", e)
				}
				ma33N += st.PlainLen
			}
		})
	}
}
