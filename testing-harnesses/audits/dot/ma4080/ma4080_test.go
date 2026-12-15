package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMA4080ClassIndexWire(t *testing.T) {
	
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
				
				base := repIXNewClassIndex(h, id, k0)
				for m := range 2 {
					
					hh, ii := slices.Clone(h), slices.Clone(id)
					alt := repIXBuildClassIndex(hh, ii, k0, m&1 != 0)
					if alt.unique && m&1!=0 && (&alt.members[0]!=&hh[0] || &alt.pi.ids[0]!=&ii[0]) {
                  t.Fatal("unique owned input was copied")
                }
                if m&1 == 0 {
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
			t.Logf("MA4080 exact: class %s identities and ordinals", shape)
		})
	}
}

func TestMA4080RoslynOwnershipReplay(t *testing.T) {
	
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
	c := repCall{Rep:r,W:&out,env:env}
    mustOK(t,repMCstreamDecode(&c))
    if !bytes.Equal(out.Bytes(),raw)||c.work.steps.Load()!=int64(len(cs))||c.work.bytes.Load()!=2*int64(len(body))+int64(len(raw)){
        t.Fatal("changed standalone CLR output or verified work")
    }
    t.Log("MA4080 exact: pinned Roslyn MGS1 replay and work")
}
