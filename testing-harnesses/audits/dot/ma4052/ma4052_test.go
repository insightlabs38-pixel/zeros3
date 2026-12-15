package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

var ma4052Masks bool

func TestMA4052SetMembershipParity(t *testing.T) {
	defer func() { ma4052Masks = false }()
	type rowOf struct {
		table int
		row   uint32
		ok    bool
	}
	type valOf struct {
		v  uint32
		ok bool
	}
	var rows = []uint32{0, 1, 17, 0xff, 0xffff, 0xfffffe, 0xffffff, 0x1000000, 0xffffffff}
	row := func(set uint8, v uint32) rowOf { a, b, c := repCLRowOf(set, v); return rowOf{a, b, c} }
	val := func(set uint8, table int, r uint32) valOf { a, b := repCLValOf(set, table, r); return valOf{a, b} }
	for set := range 256 {
		for table := -1; table <= 256; table++ {
			for _, r := range rows {
				packed := uint32(table)<<24 | r
				ma4052Masks = false
				wantRow, wantVal := row(uint8(set), packed), val(uint8(set), table, r)
				ma4052Masks = true
				if row(uint8(set), packed) != wantRow || val(uint8(set), table, r) != wantVal {
					t.Fatalf("table membership changed: set=%d table=%d row=%d", set, table, r)
				}
			}
		}
	}
	t.Log("MA4052 exact: every set, table and encoding-boundary grid")
}

func TestMA4052RoslynSetReplay(t *testing.T) {
	defer func() { ma4052Masks = false }()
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
	ma4052Masks = true
	_, a, b, e := ma4012Build(t, raw)
	mustOK(t, e)
	if !bytes.Equal(a, meta) || !slices.EqualFunc(b, cs, bytes.Equal) {
		t.Fatal("membership changed encoder components")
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
		for j := range 2 {
			m := (j + round) % 2
			ma4052Masks = m == 1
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
			t.Logf("MA4052 Roslyn round=%d arm=%d groups=%d ns=%d alloc=%d calls=%d", round, m, len(cs), ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
		}
	}
	t.Log("MA4052 exact: all encoded CLR components and all native MGS1 replays")
}
