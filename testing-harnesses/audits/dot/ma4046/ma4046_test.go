package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"runtime"
	"slices"
	"testing"
	"time"
)

var ma4046SmallWindow bool

type ma4046Read struct {
	off int64
	n   int
}
type ma4046Source struct {
	r     *bytes.Reader
	calls []ma4046Read
}

func (s *ma4046Source) ReadAt(b []byte, off int64) (int, error) {
	s.calls = append(s.calls, ma4046Read{off, len(b)})
	return s.r.ReadAt(b, off)
}
func TestMA4046DEXWindowGeometry(t *testing.T) {
	defer func() { ma4046SmallWindow = false }()
	for _, size := range []int{4095, 14772, repDXwinSize + 12345} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			raw := make([]byte, size)
			for i := range raw {
				raw[i] = byte(i ^ (i >> 13))
			}
			var baseline []ma4046Read
			for m := range 2 {
				ma4046SmallWindow = m == 1
				r := &ma4046Source{r: bytes.NewReader(raw)}
				rd := repDXrd{r: r, size: int64(size)}
				for _, q := range [][2]int{{0, 12}, {871, 19}, {size - 159, 18}, {size - 16, 16}, {12, 2}, {size, 0}} {
					got, e := rd.get(int64(q[0]), q[1])
					mustOK(t, e)
					if !bytes.Equal(got, raw[q[0]:q[0]+q[1]]) {
						t.Fatal("local DEX range changed")
					}
				}
				if m == 0 {
					baseline = r.calls
				} else if !slices.Equal(baseline, r.calls) {
					t.Fatalf("physical requests changed: %v vs %v", baseline, r.calls)
				}
				capWant := repDXwinSize
				if m == 1 {
					capWant = min(size, capWant)
				}
				if cap(rd.buf) != capWant {
					t.Fatalf("read window capacity %d want %d", cap(rd.buf), capWant)
				}
			}
			t.Logf("MA4046 exact: %d bytes, same cold/near-end requests %v", size, baseline)
		})
	}
}

func TestMA4046DEXStreamReplay(t *testing.T) {
	defer func() { ma4046SmallWindow = false }()
	samples := df111Fixtures(t)
	for _, name := range []string{"fixture-api24.dex", "fixture-api28.dex"} {
		t.Run(name, func(t *testing.T) {
			raw := samples[name]
			ma4046SmallWindow = false
			meta, cs := df111Components(t, raw)
			var v bytes.Buffer
			table := binary.AppendUvarint(nil, uint64(len(meta)))
			table = append(table, meta...)
			table = binary.AppendUvarint(table, uint64(len(cs)))
			for _, b := range cs {
				table = binary.AppendUvarint(table, uint64(len(b)))
			}
			body := bytes.Join(cs, nil)
			digest := sha256.Sum256(body)
			src := newRepMem()
			rep := &repObject{Kind: repKindDEX, Size: int64(len(raw)), Recipe: binary.AppendUvarint([]byte(repMCstreamMagic), 1), Members: []repMember{
				{Role: repStored, SHA: src.put(table), Size: int64(len(table))}, {Role: repBody, SHA: digest, Size: int64(len(body))},
			}}
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, n int64) (io.ReaderAt, error) {
				if id != digest || n != int64(len(body)) {
					return nil, errRepMismatch
				}
				return bytes.NewReader(body), nil
			}}
			v.Grow(len(raw))
			rounds, repeats := 7, 10
			if testRace {
				rounds, repeats = 1, 1
			}
			for j := range rounds {
				for k := range 2 {
					m := (j + k) % 2
					ma4046SmallWindow = m == 1
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					for range repeats {
						v.Reset()
						call := repCall{Rep: rep, W: &v, env: env}
						mustOK(t, repMCstreamDecode(&call))
						if !bytes.Equal(v.Bytes(), raw) || call.work.steps.Load() != int64(len(cs)) || call.work.bytes.Load() != 2*int64(len(body))+int64(len(raw)) {
							t.Fatal("exact DEX file or aggregate work changed")
						}
					}
					ns := time.Since(t0).Nanoseconds()
					runtime.ReadMemStats(&b)
					t.Logf("MA4046 replay name=%s size=%d groups=%d round=%d arm=%d count=%d ns=%d alloc=%d calls=%d", name, len(raw), len(cs), j, m, repeats, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			t.Logf("MA4046 exact: %s authentic MGS1 replay", name)
		})
	}
}
