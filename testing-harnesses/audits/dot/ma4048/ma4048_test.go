package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

var ma4048Mode int

func TestMA4048ClassIndexWire(t *testing.T) {
	defer func() { ma4048Mode = 0 }()
	for _, shape := range []string{"distinct", "repeat-id", "repeat-handle", "deep-prefix"} {
		t.Run(shape, func(t *testing.T) {
			const n = 3072
			h := make([]int, n)
			id := make([]repIXIdentity, n)
			for i := range id {
				h[i] = (i * 4091) % 8191
				id[i] = sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i)))
				if shape == "deep-prefix" {
					clear(id[i][:11])
				}
				if i > 0 && i%7 == 0 {
					if shape == "repeat-id" {
						id[i] = id[i-1]
					}
					if shape == "repeat-handle" {
						h[i] = h[i-1]
					}
				}
			}
			for k0 := 1; k0 <= 4; k0++ {
				ma4048Mode = 0
				base := repIXNewClassIndex(h, id, k0)
				for m := range 4 {
					ma4048Mode = m
					hh, ii := slices.Clone(h), slices.Clone(id)
					alt := ma4048ClassIndex(hh, ii, k0, m&2 != 0)
					if m&2 == 0 {
						clear(hh)
						clear(ii)
					}
					if base.Collisions() != alt.Collisions() || base.Duplicates() != alt.Duplicates() {
						t.Fatal("class cardinality changed")
					}
					for _, v := range h {
						a, e := base.Put(nil, v)
						mustOK(t, e)
						b, e := alt.Put(nil, v)
						mustOK(t, e)
						if !bytes.Equal(a, b) {
							t.Fatalf("handle %d changed code for arm %d at k0=%d", v, m, k0)
						}
						got, rest, e := alt.Get(append(b, 71, 72))
						mustOK(t, e)
						if got != v || !bytes.Equal(rest, []byte{71, 72}) {
							t.Fatal("decoded handle or remainder changed")
						}
					}
				}
			}
			t.Logf("MA4048 exact: class %s identities and ordinals", shape)
		})
	}
}

func TestMA4048RoslynClassReplay(t *testing.T) {
	defer func() { ma4048Mode = 0 }()
	raw, e := os.ReadFile(filepath.Join(os.Getenv("MA4012_DATA"), "roslyn-4.13.0.dll"))
	mustOK(t, e)
	checksum := sha256.Sum256(raw)
	if hex.EncodeToString(checksum[:]) != "f821a111a5bb6404a1000884bd52bcf911a47f3449ae3a793bdc8f632451f04d" {
		t.Fatal("wrong pinned assembly")
	}
	kind, meta, cs, e := ma4012Build(t, raw)
	mustOK(t, e)
	if kind != repKindCLR || len(cs) < 1000 {
		t.Fatal("real CLR control did not get real components")
	}
	for m := 1; m < 4; m++ {
		ma4048Mode = m
		_, a, b, e := ma4012Build(t, raw)
		mustOK(t, e)
		if !bytes.Equal(a, meta) || !slices.EqualFunc(b, cs, bytes.Equal) {
			t.Fatalf("encoded components changed for arm %d", m)
		}
	}
	p := binary.AppendUvarint(nil, uint64(len(meta)))
	p = append(p, meta...)
	p = binary.AppendUvarint(p, uint64(len(cs)))
	for _, x := range cs {
		p = binary.AppendUvarint(p, uint64(len(x)))
	}
	body := bytes.Join(cs, nil)
	digest := sha256.Sum256(body)
	src := newRepMem()
	r := &repObject{Kind: kind, Size: int64(len(raw)), Recipe: binary.AppendUvarint([]byte(repMCstreamMagic), 1), Members: []repMember{
		{Role: repStored, SHA: src.put(p), Size: int64(len(p))}, {Role: repBody, SHA: digest, Size: int64(len(body))},
	}}
	env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, n int64) (io.ReaderAt, error) {
		if id != digest || n != int64(len(body)) {
			return nil, errRepMismatch
		}
		return bytes.NewReader(body), nil
	}}
	var out bytes.Buffer
	out.Grow(len(raw))
	n := 5
	if testRace {
		n = 1
	}
	for round := range n {
		for j := range 4 {
			m := (j + round) % 4
			ma4048Mode = m
			out.Reset()
			c := repCall{Rep: r, W: &out, env: env}
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			t0 := time.Now()
			e := repMCstreamDecode(&c)
			ns := time.Since(t0).Nanoseconds()
			runtime.ReadMemStats(&b)
			mustOK(t, e)
			if !bytes.Equal(out.Bytes(), raw) || c.work.steps.Load() != int64(len(cs)) || c.work.bytes.Load() != 2*int64(len(body))+int64(len(raw)) {
				t.Fatalf("CLR bytes or verified work changed in arm %d", m)
			}
			t.Logf("MA4048 Roslyn round=%d arm=%d groups=%d ns=%d alloc=%d calls=%d", round, m, len(cs), ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
		}
	}
	t.Log("MA4048 exact: all encoded CLR components and all native MGS1 replays")
}
