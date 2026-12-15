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

var ma4082Mode int

func TestMA4082RoslynSignatureReplay(t *testing.T) {
	defer func() { ma4082Mode = 0 }()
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
	for m:=1;m<=3;m++{
        ma4082Mode=m
        _,a,b,e:=ma4012Build(t,raw)
        mustOK(t,e)
        if !bytes.Equal(a,meta)||!slices.EqualFunc(b,cs,bytes.Equal){
            t.Fatal("signature slot path changed encoder components",m)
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
			ma4082Mode = m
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
			t.Logf("MA4082 Roslyn round=%d arm=%d groups=%d ns=%d alloc=%d calls=%d", round, m, len(cs), ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
		}
	}
	t.Log("MA4082 exact: all encoded CLR components and all native MGS1 replays")
}
