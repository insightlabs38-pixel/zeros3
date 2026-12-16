package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestMA4108RoslynLayoutReplay(t *testing.T) {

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
	c := repCall{Rep: r, W: &out, env: env}
	mustOK(t, repMCstreamDecode(&c))
	if !bytes.Equal(out.Bytes(), raw) || c.work.steps.Load() != int64(len(cs)) || c.work.bytes.Load() != 2*int64(len(body))+int64(len(raw)) {
		t.Fatal("changed standalone CLR output or verified work")
	}
	t.Log("MA4108 exact: pinned Roslyn MGS1 replay and work")
}

func TestMA4108RoslynBodyGeometry(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("MA4012_DATA"), "roslyn-4.13.0.dll"))
	mustOK(t, e)
	digest := sha256.Sum256(raw)
	if hex.EncodeToString(digest[:]) != "f821a111a5bb6404a1000884bd52bcf911a47f3449ae3a793bdc8f632451f04d" {
		t.Fatal("wrong pinned fixture")
	}
	f, e := repCLParse(bytes.NewReader(raw), int64(len(raw)), repCLLimits{})
	mustOK(t, e)
	src := &repCLclrSource{r: bytes.NewReader(raw), size: int64(len(raw)), lo: -1}
	bodies, e := repCLcompactFindBodiesAt(f, src, true)
	mustOK(t, e)
	seen := map[int64]bool{}
	opaque, shared, totalTokens := 0, 0, 0
	for _, b := range bodies {
		if b.Opaque {
			opaque++
			continue
		}
		if seen[b.Body.Off] {
			shared++
			continue
		}
		seen[b.Body.Off] = true
		totalTokens += len(b.Body.Toks)
	}
	if len(seen) == 0 || len(bodies) != len(seen)+opaque+shared {
		t.Fatal("unexpected body inventory")
	}
	t.Logf("MA4108 exact: real source inventory methods=%d unique=%d opaque=%d duplicate=%d unique_tokens=%d", len(bodies), len(seen), opaque, shared, totalTokens)
}
