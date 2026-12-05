package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type ma39Sink struct {
	plain []byte
	units [][]byte
	count int
	keep  bool
}

func (s *ma39Sink) Plain(p []byte) error {
	if s.keep {
		s.plain = append(s.plain, p...)
	}
	return nil
}
func (s *ma39Sink) Unit(i int, p []byte) error {
	if i != s.count {
		return fmt.Errorf("unit %d expected %d", i, s.count)
	}
	s.count++
	if s.keep {
		s.units = append(s.units, slices.Clone(p))
	}
	return nil
}
func ma39Read(t testing.TB, name string) []byte {
	t.Helper()
	p := os.Getenv("MA39_FIXTURES")
	if p == "" {
		t.Skip("set MA39_FIXTURES")
	}
	data, e := os.ReadFile(filepath.Join(p, name))
	if e != nil {
		t.Fatal(e)
	}
	return data
}
func ma39Encode(t testing.TB, raw []byte, cfg repIRStreamConfig, keep bool) (*repIRStreamStats, *ma39Sink, []byte) {
	t.Helper()
	h, e := gzipHeaderLen(raw)
	if e != nil {
		t.Fatal(e)
	}
	r := bytes.NewReader(raw[h:])
	sink := &ma39Sink{keep: keep}
	st, tail, e := repIREncodeStream(r, cfg, sink)
	if e != nil {
		t.Fatal(e)
	}
	rem, e := io.ReadAll(r)
	if e != nil || !bytes.Equal(append(tail, rem...), raw[len(raw)-8:]) {
		t.Fatalf("gzip trailer: %v", e)
	}
	return st, sink, raw[h : len(raw)-8]
}
func TestMA39GzipExact(t *testing.T) {
	for _, name := range []string{"lua", "nginx"} {
		raw := ma39Read(t, name+".tar.gz")
		reader, e := gzip.NewReader(bytes.NewReader(raw))
		if e != nil {
			t.Fatal(e)
		}
		plain, e := io.ReadAll(reader)
		reader.Close()
		if e != nil {
			t.Fatal(e)
		}
		for _, explicit := range []bool{false, true} {
			cfg := repIRStreamConfig{Workers: 1, Target: 16 << 10, Profile: 7, ExplicitDynamic: explicit}
			a, s, wire := ma39Encode(t, raw, cfg, true)
			cfg.Workers = 3
			b, u, _ := ma39Encode(t, raw, cfg, true)
			if !bytes.Equal(s.plain, plain) || !bytes.Equal(u.plain, plain) || !slices.EqualFunc(s.units, u.units, bytes.Equal) || !bytes.Equal(a.Skeleton, b.Skeleton) || !bytes.Equal(a.RangeIndexData, b.RangeIndexData) {
				t.Fatalf("native worker parity %s", name)
			}
			idx, e := a.Index()
			if e != nil {
				t.Fatal(e)
			}
			for _, workers := range []int{1, 3} {
				var out bytes.Buffer
				e = repIRReconstructStream(&out, a.Skeleton, func(i int) ([]byte, error) { return s.units[i], nil }, bytes.NewReader(plain), repIRStreamDecodeOptions{Workers: workers, UnitBits: idx.UnitBits})
				if e != nil || !bytes.Equal(out.Bytes(), wire) {
					t.Fatalf("native exact gzip %s/%d: %v", name, workers, e)
				}
			}
			checkpoints := sha256.New()
			for _, x := range s.units {
				fmt.Fprintf(checkpoints, "%x\n", sha256.Sum256(x))
			}
			t.Logf("MA39GZIP %s explicit=%t n=%d raw=%x skeleton=%x units=%x seek=%x", name, explicit, a.Units, sha256.Sum256(raw), sha256.Sum256(a.Skeleton), checkpoints.Sum(nil), sha256.Sum256(a.RangeIndexData))
		}
	}
}

func TestMA39ZstdExact(t *testing.T) {
	for _, name := range []string{"lua", "nginx"} {
		raw := ma39Read(t, name+".tar.zst")
		want := ma39Read(t, name+".tar")
		var plain, units, out bytes.Buffer
		res, e := repZSParse(bytes.NewReader(raw), &plain, &units, repZSOptions{CheckpointEvery: 2})
		if e != nil || !bytes.Equal(plain.Bytes(), want) {
			t.Fatalf("independent plaintext %s: %v", name, e)
		}
		_, e = repZSReplay(&out, res.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(want), repZSDefaultLimits())
		if e != nil || !bytes.Equal(out.Bytes(), raw) {
			t.Fatalf("exact Zstd %s: %v", name, e)
		}
		t.Logf("MA39ZSTD %s raw=%x tar=%x skel=%x units=%x checkpoints=%d", name, sha256.Sum256(raw), sha256.Sum256(want), sha256.Sum256(res.Raw), sha256.Sum256(units.Bytes()), len(res.Checkpoints))
	}
}

func TestMA39OverlapOracle(t *testing.T) {
	for _, off := range []int{1, 2, 3, 4, 7, 8, 15, 16, 31, 32, 63, 64, 255, 512} {
		for _, length := range []int{3, 8, 16, 31, 99, 258, 2048} {
			seed := make([]byte, off+32)
			for i := range seed {
				seed[i] = byte(91*i + 23)
			}
			want := slices.Clone(seed)
			for i := 0; i < length; i++ {
				want = append(want, want[len(want)-off])
			}
			for _, extra := range []int{0, length} {
				h := repZShistory{buf: append(make([]byte, 0, len(seed)+extra), seed...), window: 1 << 20}
				rep := [3]uint32{1, 4, 8}
				if e := h.exec([]repZSseqRec{{ml: uint32(length), of: uint32(off + 3)}}, nil, &rep, 128<<10); e != nil || !bytes.Equal(h.buf, want) {
					t.Fatalf("distance %d length %d capacity spare %d: %v", off, length, extra, e)
				}
			}
		}
	}
}

func BenchmarkMA39Gzip(b *testing.B) {
	raw := ma39Read(b, "lua.tar.gz")
	for _, workers := range []int{1, 3} {
		for _, explicit := range []bool{false, true} {
			b.Run(fmt.Sprintf("encode-w%d-explicit-%t", workers, explicit), func(b *testing.B) {
				b.ReportAllocs()
				cfg := repIRStreamConfig{Workers: workers, Target: 16 << 10, Profile: 7, ExplicitDynamic: explicit}
				for b.Loop() {
					ma39Encode(b, raw, cfg, false)
				}
			})
		}
	}
	st, s, _ := ma39Encode(b, raw, repIRStreamConfig{Workers: 1, Profile: 7}, true)
	idx, e := st.Index()
	if e != nil {
		b.Fatal(e)
	}
	for _, workers := range []int{1, 3} {
		b.Run(fmt.Sprintf("decode-w%d", workers), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				e := repIRReconstructStream(io.Discard, st.Skeleton, func(i int) ([]byte, error) { return s.units[i], nil }, bytes.NewReader(s.plain), repIRStreamDecodeOptions{Workers: workers, UnitBits: idx.UnitBits})
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
func BenchmarkMA39Zstd(b *testing.B) {
	for _, name := range []string{"lua", "nginx"} {
		raw := ma39Read(b, name+".tar.zst")
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(raw)))
			for b.Loop() {
				if _, e := repZSParse(bytes.NewReader(raw), io.Discard, io.Discard, repZSOptions{}); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
func BenchmarkMA39Overlap(b *testing.B) {
	for _, d := range []int{1, 3, 32, 512} {
		b.Run(fmt.Sprintf("off-%d", d), func(b *testing.B) {
			h := repZShistory{buf: make([]byte, 512, 512+8192), window: 1 << 20}
			seq := []repZSseqRec{{ml: 8192, of: uint32(d + 3)}}
			b.ReportAllocs()
			for b.Loop() {
				h.buf = h.buf[:512]
				rep := [3]uint32{1, 4, 8}
				if e := h.exec(seq, nil, &rep, 128<<10); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
