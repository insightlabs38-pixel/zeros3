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

func ma34Held(tb testing.TB) []ma33Archive {
	tb.Helper()
	root := os.Getenv("MA34_HOLDOUT")
	if root == "" {
		tb.Fatal("set MA34_HOLDOUT to original verified gzip releases")
	}
	var list []ma33Archive
	for _, v := range []struct{ name, file string }{{"diffutils", "diffutils-3.12.tar.gz"}, {"libarchive", "libarchive-3.8.11.tar.gz"}} {
		raw, e := os.ReadFile(filepath.Join(root, v.file))
		if e != nil {
			tb.Fatal(e)
		}
		list = append(list, ma33Archive{name: v.name, gz: raw})
	}
	return list
}

func TestMA34HeldTape(t *testing.T) {
	for _, a := range ma34Held(t) {
		for _, target := range []int{1024, 16 << 10} {
			if a.name == "libarchive" && target == 1024 {
				continue
			}
			for _, explicit := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", a.name, target, explicit), func(t *testing.T) {
					cfg := repIRStreamConfig{Target: target, Profile: 7, Workers: 2, ExplicitDynamic: explicit}
					st, sink, expected := ma34Encode(t, a, cfg)
					z, e := gzip.NewReader(bytes.NewReader(a.gz))
					if e != nil {
						t.Fatal(e)
					}
					want, e := io.ReadAll(z)
					z.Close()
					if e != nil || !bytes.Equal(want, sink.plain) {
						t.Fatalf("ordinary inflater mismatch %v", e)
					}
					idx, e := st.Index()
					if e != nil {
						t.Fatal(e)
					}
					var out bytes.Buffer
					e = repIRReconstructStream(&out, st.Skeleton, func(i int) ([]byte, error) { return sink.units[i], nil }, bytes.NewReader(sink.plain), repIRStreamDecodeOptions{Workers: 2, UnitBits: idx.UnitBits})
					if e != nil || !bytes.Equal(out.Bytes(), expected) {
						t.Fatalf("held-out raw replay/seek index mismatch %v", e)
					}
					p, u := sink.digests()
					t.Logf("MA34HELD family=%s target=%d explicit=%t file=%x plain=%s unit=%s skeleton=%x seek=%x bytes=%d",
						a.name, target, explicit, sha256.Sum256(a.gz), p, u, sha256.Sum256(st.Skeleton), sha256.Sum256(st.RangeIndexData), st.UnitBytes)
				})
			}
		}
	}
}

func BenchmarkMA34HeldEncode(b *testing.B) {
	for _, a := range ma34Held(b) {
		for _, target := range []int{1024, 16 << 10} {
			if a.name == "libarchive" && target == 1024 {
				continue
			}
			h, e := gzipHeaderLen(a.gz)
			if e != nil {
				b.Fatal(e)
			}
			plainCount := int(binary.LittleEndian.Uint32(a.gz[len(a.gz)-4:]))
			b.Run(fmt.Sprintf("%s/%d", a.name, target), func(b *testing.B) {
				cfg := repIRStreamConfig{Workers: 1, Target: target, Profile: 7}
				b.SetBytes(int64(plainCount))
				b.ReportAllocs()
				start := ma33CPU()
				defer ma33ReportCPU(b, start)
				for b.Loop() {
					r := bytes.NewReader(a.gz[h:])
					s := &ma33CountSink{}
					st, _, e := repIREncodeStream(r, cfg, s)
					if e != nil || st.PlainLen != int64(plainCount) || s.plain != plainCount || s.n != st.Units || int64(s.units) != st.UnitBytes {
						b.Fatalf("native codec output drift %v", e)
					}
				}
			})
		}
	}
}

func BenchmarkMA34HeldReplay(b *testing.B) {
	for _, a := range ma34Held(b) {
		if a.name != "diffutils" {
			continue
		}
		b.Run(a.name, func(b *testing.B) {
			st, sink, _ := ma34Encode(b, a, repIRStreamConfig{Workers: 1, Target: 16 << 10, Profile: 7})
			idx, e := st.Index()
			if e != nil {
				b.Fatal(e)
			}
			b.SetBytes(int64(len(a.gz)))
			b.ReportAllocs()
			start := ma33CPU()
			defer ma33ReportCPU(b, start)
			for b.Loop() {
				e = repIRReconstructStream(io.Discard, st.Skeleton, func(i int) ([]byte, error) { return sink.units[i], nil }, bytes.NewReader(sink.plain), repIRStreamDecodeOptions{Workers: 1, UnitBits: idx.UnitBits})
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
