package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type seekSink2222 struct {
	h     hash.Hash
	n     int
	units [][]byte
}

func (s *seekSink2222) Plain(p []byte) error { s.h.Write(p); s.n += len(p); return nil }
func (s *seekSink2222) Unit(i int, p []byte) error {
	s.units = append(s.units, bytes.Clone(p))
	return nil
}

func TestBacklogNativeMixedStoredPrefix2244(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	data, e := os.ReadFile("/tmp/zs-resume/studies/2170/sdists/zarr-3.5.0.tar.gz")
	must(e)
	comp := func(b []byte, l int) []byte {
		var out bytes.Buffer
		w, e := flate.NewWriter(&out, l)
		must(e)
		_, e = w.Write(b)
		must(e)
		must(w.Close())
		return out.Bytes()
	}
	for _, name := range []string{"/tmp/zs-base223/zeros3.go", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go"} {
		src, e := os.ReadFile(name)
		must(e)
		src = src[:min(len(src), 1<<20)]
		stored := comp(data, flate.NoCompression)
		var end int
		for i := 0; i < len(stored); {
			if i+2 == len(stored) && bytes.Equal(stored[i:], []byte{3, 0}) {
				stored = stored[:i]
				end = i
				break
			}
			if i+5 > len(stored) || stored[i]&6 != 0 {
				t.Fatal("stored geometry")
			}
			n := int(binary.LittleEndian.Uint16(stored[i+1 : i+3]))
			if stored[i]&1 != 0 {
				stored[i] &^= 1
				end = i + 5 + n
				break
			}
			i += 5 + n
		}
		if end != len(stored) {
			t.Fatal("stored final")
		}
		raw := append(bytes.Clone(stored), comp(src, 6)...)
		want := append(bytes.Clone(data), src...)
		r := flate.NewReader(bytes.NewReader(raw))
		got, e := io.ReadAll(r)
		must(e)
		must(r.Close())
		if !bytes.Equal(got, want) {
			t.Fatal("external mixed decode")
		}
		sink := &seekSink2222{h: sha256.New()}
		st, _, e := repIREncodeStream(bytes.NewReader(raw), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Mode: "balanced", RestartHeaders: true, Exact: true, Workers: 1}, sink)
		must(e)
		ix, e := st.Index()
		must(e)
		sk, e := repIRParseSkeleton(st.Skeleton, 1<<40)
		must(e)
		if len(sk.Units) == 0 {
			t.Fatal("not mixed")
		}
		var spans [][2]int64
		for j := 0; j < 12; j++ {
			a := int64(j) * int64(end-4096) / 11
			spans = append(spans, [2]int64{a, a + 4096})
		}
		spans = append(spans, [2]int64{0, 5}, [2]int64{int64(end - 2), int64(end + 2)}, [2]int64{int64(end), int64(end + 4096)}, [2]int64{int64(len(raw) - 4096), int64(len(raw))})
		at := func(a, b int64) ([]byte, error) {
			if a < 0 || b < a || b > int64(len(want)) {
				return nil, fmt.Errorf("fetch")
			}
			return want[a:b], nil
		}
		unit := func(i int) ([]byte, error) { return sink.units[i], nil }
		var stockBytes, newBytes int64
		var stockT, newT time.Duration
		var fast int
		for _, q := range spans {
			start := time.Now()
			old, on, e := stockMixedRange2244(st.Skeleton, ix, 1, unit, at, q[0], q[1])
			stockT += time.Since(start)
			must(e)
			start = time.Now()
			v, nn, e := repIRMaterializeRange(st.Skeleton, ix, 1, unit, at, q[0], q[1])
			must(e)
			ok := q[1] <= int64(end)
			if ok {
				fast++
				if nn.PlainBytes > q[1]-q[0] || int64(nn.OutBytes) != q[1]-q[0] {
					t.Fatal("prefix range amplification", q, nn)
				}
			} else if nn != on {
				t.Fatal("coded fallback changed", q, on, nn)
			}
			newT += time.Since(start)
			if !bytes.Equal(v, old) || !bytes.Equal(v, raw[q[0]:q[1]]) {
				t.Fatal("mixed range identity", q, ok)
			}
			if ok != (q[1] <= int64(end)) {
				t.Fatal("mixed select decision", q, ok, end)
			}
			stockBytes += on.PlainBytes
			newBytes += nn.PlainBytes
		}
		t.Logf("actual mixed source=%s prefix=%d raw=%d codedunits=%d fast=%d/%d logical=%d->%d time=%s->%s", name, end, len(raw), len(sk.Units), fast, len(spans), stockBytes, newBytes, stockT, newT)
	}
}

type seekSink2221 struct {
	h     hash.Hash
	n     int
	units [][]byte
}

func (s *seekSink2221) Plain(p []byte) error { s.h.Write(p); s.n += len(p); return nil }
func (s *seekSink2221) Unit(i int, p []byte) error {
	s.units = append(s.units, bytes.Clone(p))
	return nil
}
func TestBacklogNativePureStoredPrefix2244(t *testing.T) {
	for _, c := range []struct {
		p      string
		level  int
		mutate bool
	}{
		{"/tmp/zs-base223/zeros3.go", flate.NoCompression, false},
		{"/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go", flate.NoCompression, true},
		{"/tmp/zs-resume/studies/2170/sdists/zarr-3.5.0.tar.gz", flate.DefaultCompression, false},
		{"/tmp/zs-base223/zeros3.go", flate.DefaultCompression, false},
	} {
		t.Run(fmt.Sprintf("%s-%d-%t", filepath.Base(c.p), c.level, c.mutate), func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			data, e := os.ReadFile(c.p)
			must(e)
			data = data[:min(len(data), 1<<20)]
			var b bytes.Buffer
			w, e := flate.NewWriter(&b, c.level)
			must(e)
			_, e = w.Write(data)
			must(e)
			must(w.Close())
			raw := b.Bytes()
			if c.mutate {
				for off := 0; off+5 <= len(raw); {
					if raw[off]&6 != 0 {
						t.Fatal("not stored")
					}
					raw[off] |= 0xa8
					n := int(raw[off+1]) + int(raw[off+2])<<8
					off += 5 + n
				}
			}
			sink := &seekSink2221{h: sha256.New()}
			st, _, e := repIREncodeStream(bytes.NewReader(raw), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Mode: "balanced", RestartHeaders: true, Exact: true, Workers: 1}, sink)
			must(e)
			ix, e := st.Index()
			must(e)
			sk, e := repIRParseSkeleton(st.Skeleton, 1<<40)
			must(e)
			pure := len(sk.Units) == 0
			var geometry int64
			var types [4]int
			for _, m := range sk.Blocks {
				types[m.Kind]++
				if m.Kind == repDFStored {
					geometry += 5 + int64(m.StoredLen)
				}
			}
			t.Logf("geometry blocks=%v units=%d offsets=%d tail=%d stream=%d stored=%d first=%+v last=%+v", types, len(sk.Units), len(ix.UnitBits), sk.TailPadLen, sk.StreamLen, geometry, sk.Blocks[0], sk.Blocks[len(sk.Blocks)-1])

			ranges := [][2]int64{{0, 0}, {0, 1}, {0, 5}, {3, 9}, {int64(len(raw) - 7), int64(len(raw))}, {int64(len(raw)), int64(len(raw))}}
			for i := 0; i < 12; i++ {
				lo := int64(i) * int64(len(raw)-4096) / 11
				ranges = append(ranges, [2]int64{lo, lo + 4096})
			}
			if pure {
				var off int64
				for _, m := range sk.Blocks {
					ranges = append(ranges, [2]int64{max(0, off-2), min(int64(len(raw)), off+8)})
					off += 5 + int64(m.StoredLen)
				}
			}
			var oldN, newN, oldOut, newOut int64
			var oldT, newT time.Duration
			at := func(a, z int64) ([]byte, error) {
				if a < 0 || z < a || z > int64(len(data)) {
					return nil, fmt.Errorf("fetch")
				}
				return data[a:z], nil
			}
			unit := func(i int) ([]byte, error) {
				if i < 0 || i >= len(sink.units) {
					return nil, fmt.Errorf("unit")
				}
				return sink.units[i], nil
			}
			for _, r := range ranges {
				start := time.Now()
				a, an, e := stockMixedRange2244(st.Skeleton, ix, 1, unit, at, r[0], r[1])
				oldT += time.Since(start)
				must(e)
				start = time.Now()
				b, bn, e := repIRMaterializeRange(st.Skeleton, ix, 1, unit, at, r[0], r[1])
				newT += time.Since(start)
				must(e)
				if !bytes.Equal(a, raw[r[0]:r[1]]) || !bytes.Equal(a, b) {
					t.Fatal("range identity", r)
				}
				if an != bn {
					t.Fatal("coded control changed", r, an, bn)
				}
				if pure && (bn.PlainBytes > r[1]-r[0] || int64(bn.OutBytes) != r[1]-r[0]) {
					t.Fatal("stored range fetched excess", r, bn)
				}
				oldN += an.PlainBytes
				newN += bn.PlainBytes
				oldOut += int64(an.OutBytes)
				newOut += int64(bn.OutBytes)
			}
			if pure {
				noRead := func(a, b int64) ([]byte, error) { return nil, fmt.Errorf("unexpected plaintext read") }
				if got, n, e := repIRMaterializeRange(st.Skeleton, ix, 1, unit, noRead, 0, 5); e != nil || !bytes.Equal(got, raw[:5]) || n.PlainBytes != 0 {
					t.Fatal("header-only path", got, n, e)
				}
				short := func(a, b int64) ([]byte, error) { return nil, nil }
				if _, _, e := repIRMaterializeRange(st.Skeleton, ix, 1, unit, short, 5, 6); e == nil {
					t.Fatal("short plaintext accepted")
				}
			}

			t.Logf("actual level=%d stored-only=%t raw=%d ranges=%d plain=%d->%d emitted=%d->%d wall=%s->%s", c.level, pure, len(raw), len(ranges), oldN, newN, oldOut, newOut, oldT, newT)
		})
	}
}
