package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
	"testing"
)

type ma4060Read struct {
	off int64
	n   int
}
type ma4060Source struct {
	r     *bytes.Reader
	calls []ma4060Read
}

func (s *ma4060Source) ReadAt(b []byte, off int64) (int, error) {
	s.calls = append(s.calls, ma4060Read{off, len(b)})
	return s.r.ReadAt(b, off)
}
func TestMA4060DEXWindowContract(t *testing.T) {
	for _, size := range []int{4095, 14772, repDXwinSize + 12345} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			raw := make([]byte, size)
			for i := range raw {
				raw[i] = byte(i ^ (i >> 13))
			}
			r := &ma4060Source{r: bytes.NewReader(raw)}
			rd := repDXrd{r: r, size: int64(size)}
			for _, q := range [][2]int{{0, 12}, {871, 19}, {size - 159, 18}, {size - 16, 16}, {12, 2}, {size, 0}} {
				got, e := rd.get(int64(q[0]), q[1])
				mustOK(t, e)
				if !bytes.Equal(got, raw[q[0]:q[0]+q[1]]) {
					t.Fatal("local DEX range changed")
				}
			}
			want := []ma4060Read{{0, min(size, repDXwinSize)}}
			if size > repDXwinSize {
				want = append(want, ma4060Read{int64(size - 159), 159}, ma4060Read{12, repDXwinSize})
			}
			if !slices.Equal(want, r.calls) || cap(rd.buf) != min(size, repDXwinSize) {
				t.Fatalf("read window sequence or size differs: %v; cap=%d", r.calls, cap(rd.buf))
			}
			t.Logf("MA4060 exact: %d bytes, same cold/near-end requests %v", size, want)
		})
	}
}

func TestMA4060DEXStreamReplay(t *testing.T) {
	samples := df111Fixtures(t)
	for _, name := range []string{"fixture-api24.dex", "fixture-api28.dex"} {
		t.Run(name, func(t *testing.T) {
			raw := samples[name]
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
			call := repCall{Rep: rep, W: &v, env: env}
			mustOK(t, repMCstreamDecode(&call))
			if !bytes.Equal(v.Bytes(), raw) || call.work.steps.Load() != int64(len(cs)) || call.work.bytes.Load() != 2*int64(len(body))+int64(len(raw)) {
				t.Fatal("exact DEX file or aggregate work changed")
			}
			t.Logf("MA4060 exact: %s authentic MGS1 replay", name)
		})
	}
}
