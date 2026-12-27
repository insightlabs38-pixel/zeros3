package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"testing"
	"time"
)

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
func TestBacklogStoredOnlyRange2221(t *testing.T) {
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
				a, an, e := stockStoredRange2221(st.Skeleton, ix, 1, unit, at, r[0], r[1])
				oldT += time.Since(start)
				must(e)
				start = time.Now()
				b, bn, e := repIRMaterializeRange(st.Skeleton, ix, 1, unit, at, r[0], r[1])
				newT += time.Since(start)
				must(e)
				if !bytes.Equal(a, raw[r[0]:r[1]]) || !bytes.Equal(a, b) {
					t.Fatal("range identity", r)
				}
				if !pure && an != bn {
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
