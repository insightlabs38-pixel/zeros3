package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

var ma4012Cumulative bool

func ma4012Build(t *testing.T, b []byte) (repKind, []byte, [][]byte, error) {
	t.Helper()
	ra := bytes.NewReader(b)
	var comps [][]byte
	emit := func(p []byte) error { comps = append(comps, bytes.Clone(p)); return nil }
	switch k, _ := repCandidate(ra, int64(len(b))); k {
	case repKindDEX:
		f, e := repDXParse(ra, int64(len(b)), repDXLimits{MaxFile: 32 << 20})
		if e != nil {
			return k, nil, nil, e
		}
		r, e := repDXEncodeAt(f, ra, repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repDXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: emit})
		if e != nil {
			return k, nil, nil, e
		}
		return k, r.Meta, comps, nil
	case repKindCLR:
		f, e := repCLParse(ra, int64(len(b)), repCLLimits{})
		if e != nil {
			return k, nil, nil, e
		}
		r, e := repCLEncodeAt(f, ra, repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: repMCUnitCutAt4096, Emit: emit})
		if e != nil {
			return k, nil, nil, e
		}
		return k, r.Meta, comps, nil
	default:
		return k, nil, nil, errRepUnsupported
	}
}

func repMCUnitCutAt4096(r io.ReaderAt, s []repIXSec) ([]int, error) {
	return repMCUnitCutAt(r, s, 4096)
}

func TestMA4012ManagedTableReplay(t *testing.T) {
	defer func() { ma4012Cumulative = false }()
	f := df111Fixtures(t)
	large, e := os.ReadFile(filepath.Join(os.Getenv("MA4012_DATA"), "roslyn-4.13.0.dll"))
	mustOK(t, e)
	sum := sha256.Sum256(large)
	if hex.EncodeToString(sum[:]) != "f821a111a5bb6404a1000884bd52bcf911a47f3449ae3a793bdc8f632451f04d" {
		t.Fatal("Roslyn holdout SHA changed")
	}
	f["roslyn-4.13.0.dll"] = large
	for _, name := range slices.Sorted(maps.Keys(f)) {
		t.Run(name, func(t *testing.T) {
			want := f[name]
			kind, meta, cs, e := ma4012Build(t, want)
			if e != nil && name == "roslyn-4.13.0.dll" {
				t.Logf("MA4012 stock-only holdout rejection: %v", e)
				return
			}
			mustOK(t, e)
			tbl := binary.AppendUvarint(nil, uint64(len(meta)))
			tbl = append(tbl, meta...)
			tbl = binary.AppendUvarint(tbl, uint64(len(cs)))
			var maxGroup int
			for _, p := range cs {
				tbl = binary.AppendUvarint(tbl, uint64(len(p)))
				maxGroup = max(maxGroup, len(p))
			}
			body := bytes.Join(cs, nil)
			bodySHA := sha256.Sum256(body)
			src := newRepMem()
			id := src.put(tbl)
			path := filepath.Join(t.TempDir(), "canonical-body")
			mustOK(t, os.WriteFile(path, body, 0600))
			bf, e := os.Open(path)
			mustOK(t, e)
			defer bf.Close()
			rep := &repObject{Kind: kind, Recipe: binary.AppendUvarint([]byte(repMCstreamMagic), 1), Size: int64(len(want)), Members: []repMember{
				{Role: repStored, SHA: id, Size: int64(len(tbl))}, {Role: repBody, SHA: bodySHA, Size: int64(len(body))},
			}}
			env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
				if id != bodySHA || size != int64(len(body)) {
					return nil, errRepMismatch
				}
				return bf, nil
			}}
			n := 5
			if testRace {
				n = 1
			}
			for round := range n {
				for k := range 2 {
					m := (k + round) % 2
					ma4012Cumulative = m == 1
					var out bytes.Buffer
					out.Grow(len(want))
					call := repCall{Rep: rep, W: &out, env: env}
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					now := time.Now()
					err := repMCstreamDecode(&call)
					ns := time.Since(now).Nanoseconds()
					runtime.ReadMemStats(&b)
					mustOK(t, err)
					if !bytes.Equal(out.Bytes(), want) || call.work.steps.Load() != int64(len(cs)) || call.work.bytes.Load() != 2*int64(len(body))+int64(len(want)) {
						t.Fatal("managed output or shared work accounting changed")
					}
					t.Logf("MA4012 replay name=%s groups=%d body=%d max_group=%d round=%d arm=%d ns=%d alloc=%d calls=%d", name, len(cs), len(body), maxGroup, round, m, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			t.Logf("MA4012 exact: %s", name)
		})
	}
}

func TestMA4012ManagedTableMaxRows(t *testing.T) {
	defer func() { ma4012Cumulative = false }()
	rows := 1 << 16
	table := binary.AppendUvarint(nil, 1)
	table = append(table, 55)
	table = binary.AppendUvarint(table, uint64(rows))
	var total int64
	for i := range rows {
		n := 1 + i%79
		total += int64(n)
		table = binary.AppendUvarint(table, uint64(n))
	}
	src := newRepMem()
	r := &repObject{Kind: repKindCLR, Size: total, Recipe: binary.AppendUvarint([]byte(repMCstreamMagic), 1), Members: []repMember{
		{Role: repStored, SHA: src.put(table), Size: int64(len(table))}, {Role: repBody, Size: total},
	}}
	env := &repEnv{Src: src, Limits: repProdLimits}
	ma4012Cumulative = false
	meta, lens, _, e := repMCstreamTable(&repCall{Rep: r, env: env})
	mustOK(t, e)
	ma4012Cumulative = true
	m, ends, _, e := repMCstreamTable(&repCall{Rep: r, env: env})
	mustOK(t, e)
	if !bytes.Equal(meta, m) || len(ends) != rows || len(lens) != rows {
		t.Fatal("component table differs")
	}
	var sum int64
	for i, n := range lens {
		sum += n
		if ends[i] != sum {
			t.Fatal("cumulative offset changed")
		}
	}
	if sum != total {
		t.Fatal("body size accounting changed")
	}
	t.Logf("MA4012 exact: %d max-row offsets equal; second int64 array charged %d bytes on stock", rows, (rows+1)*8)
}
