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
	"testing"
	"time"
)

func storedPrefix2222(sk *repIRSkeleton, plainAt func(int64, int64) ([]byte, error), a, b int64, need *repIRRangeNeeds) ([]byte, bool, error) {
	var end int64
	for _, m := range sk.Blocks {
		if m.Kind != repDFStored {
			break
		}
		if m.StoredLen < 0 || m.StoredLen > 65535 || !m.AutoPad && m.PadLen != 5 {
			return nil, false, nil
		}
		end += 5 + int64(m.StoredLen)
	}
	if end == 0 || b > end || end > int64(sk.StreamLen) {
		return nil, false, nil
	}
	out := make([]byte, 0, b-a)
	var wire, plain int64
	appendSpan := func(from int64, data []byte) {
		lo, hi := max(a, from), min(b, from+int64(len(data)))
		if lo < hi {
			out = append(out, data[lo-from:hi-from]...)
		}
	}
	for _, m := range sk.Blocks {
		if m.Kind != repDFStored {
			break
		}
		var h [5]byte
		if m.Final {
			h[0] = 1
		}
		if !m.AutoPad {
			h[0] |= m.PadBits << 3
		}
		n := uint16(m.StoredLen)
		binary.LittleEndian.PutUint16(h[1:3], n)
		binary.LittleEndian.PutUint16(h[3:5], ^n)
		appendSpan(wire, h[:])
		wire += 5
		lo, hi := max(a, wire), min(b, wire+int64(n))
		if lo < hi {
			data, err := plainAt(plain+lo-wire, plain+hi-wire)
			if err != nil {
				return nil, true, err
			}
			if int64(len(data)) != hi-lo {
				return nil, true, repIRcorrupt("stored range plaintext fetch returned %d bytes", len(data))
			}
			out = append(out, data...)
			need.PlainBytes += hi - lo
		}
		wire += int64(n)
		plain += int64(n)
		if wire >= b {
			break
		}
	}
	if int64(len(out)) != b-a {
		return nil, true, repIRcorrupt("stored range coverage")
	}
	need.OutBytes = len(out)
	return out, true, nil
}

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

func TestBacklogStoredPrefixMixed2222(t *testing.T) {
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
			old, on, e := repIRMaterializeRange(st.Skeleton, ix, 1, unit, at, q[0], q[1])
			stockT += time.Since(start)
			must(e)
			start = time.Now()
			var nn repIRRangeNeeds
			v, ok, e := storedPrefix2222(sk, at, q[0], q[1], &nn)
			must(e)
			if !ok {
				v, nn, e = repIRMaterializeRange(st.Skeleton, ix, 1, unit, at, q[0], q[1])
				must(e)
			} else {
				fast++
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
