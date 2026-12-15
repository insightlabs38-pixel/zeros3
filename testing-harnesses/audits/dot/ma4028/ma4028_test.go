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
	"runtime/pprof"
	"testing"
)

func TestMA4028ManagedReplayProfile(t *testing.T) {
	fixture, arm := os.Getenv("MA4028_FIXTURE"), os.Getenv("MA4028_ARM")
	if arm != "setup" && arm != "decode" {
		t.Fatalf("unknown arm %q", arm)
	}
	var raw []byte
	switch fixture {
	case "clr":
		var e error
		raw, e = os.ReadFile(filepath.Join(os.Getenv("MA4012_DATA"), "roslyn-4.13.0.dll"))
		mustOK(t, e)
		d := sha256.Sum256(raw)
		if hex.EncodeToString(d[:]) != "f821a111a5bb6404a1000884bd52bcf911a47f3449ae3a793bdc8f632451f04d" {
			t.Fatal("wrong pinned CLR holdout")
		}
	case "dex":
		raw = df111Fixtures(t)["fixture-api28.dex"]
	default:
		t.Fatalf("unknown fixture %q", fixture)
	}
	kind, meta, cs, e := ma4012Build(t, raw)
	mustOK(t, e)
	p := binary.AppendUvarint(nil, uint64(len(meta)))
	p = append(p, meta...)
	p = binary.AppendUvarint(p, uint64(len(cs)))
	for _, x := range cs {
		p = binary.AppendUvarint(p, uint64(len(x)))
	}
	body := bytes.Join(cs, nil)
	digest := sha256.Sum256(body)
	where := filepath.Join(t.TempDir(), "canonical-body")
	mustOK(t, os.WriteFile(where, body, 0600))
	f, e := os.Open(where)
	mustOK(t, e)
	defer f.Close()
	src := newRepMem()
	r := &repObject{Kind: kind, Size: int64(len(raw)), Recipe: binary.AppendUvarint([]byte(repMCstreamMagic), 1), Members: []repMember{
		{Role: repStored, SHA: src.put(p), Size: int64(len(p))}, {Role: repBody, SHA: digest, Size: int64(len(body))},
	}}
	env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, n int64) (io.ReaderAt, error) {
		if id != digest || n != int64(len(body)) {
			return nil, errRepMismatch
		}
		return f, nil
	}}
	var out bytes.Buffer
	out.Grow(len(raw))
	call := repCall{Rep: r, W: &out, env: env}
	runtime.GC()
	if arm == "setup" {
		t.Logf("MA4028 exact: %s setup %d bytes, %d groups", fixture, len(body), len(cs))
		return
	}

	cpu, e := os.Create(os.Getenv("MA4028_PROFILE_CPU"))
	mustOK(t, e)
	mustOK(t, pprof.StartCPUProfile(cpu))
	defer func() { pprof.StopCPUProfile(); mustOK(t, cpu.Close()) }()
	runs := 1
	if fixture == "dex" {
		runs = 64
	}
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	for range runs {
		out.Reset()
		call.work = nil
		mustOK(t, repMCstreamDecode(&call))
		if !bytes.Equal(out.Bytes(), raw) || call.work.steps.Load() != int64(len(cs)) || call.work.bytes.Load() != 2*int64(len(body))+int64(len(raw)) {
			t.Fatal("profiled body or work accounting changed")
		}
	}
	runtime.ReadMemStats(&b)
	t.Logf("MA4028 exact: %s replay runs=%d output=%d body=%d groups=%d alloc=%d calls=%d gc=%d", fixture, runs, len(raw), len(body), len(cs), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, b.NumGC-a.NumGC)

}
