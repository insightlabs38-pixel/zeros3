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

func ma4066LegacyRow(set uint8, v uint32) (int, uint32, bool) {
	if v == 0 {
		return -1, 0, true
	}
	if set < repCLNumTables {
		return int(set), v, true
	}
	if set >= repCLSetCoded0 && set < repCLSetCoded0+repCLNumCoded || set == repCLSetEmbType {
		fam := int(set) - repCLSetCoded0
		if set == repCLSetEmbType {
			fam = repCLCTypeDefOrRef
		}
		t, r, ok := repCLDecodeCoded(fam, v)
		if !ok || r == 0 || set == repCLSetEmbType && t == repCLTTypeSpec {
			return -1, 0, false
		}
		return t, r, true
	}
	t, r := int(v>>24), v&0xffffff
	if r != 0 {
		for _, x := range repCLSetTables(set) {
			if x == t {
				return t, r, true
			}
		}
	}
	return -1, 0, false
}

func ma4066LegacyVal(set uint8, table int, row uint32) (uint32, bool) {
	if row == 0 {
		return 0, true
	}
	if set < repCLNumTables {
		if int(set) != table {
			return 0, false
		}
		return row, true
	}
	if set >= repCLSetCoded0 && set < repCLSetCoded0+repCLNumCoded || set == repCLSetEmbType {
		fam := int(set) - repCLSetCoded0
		if set == repCLSetEmbType {
			fam = repCLCTypeDefOrRef
		}
		return repCLEncodeCoded(fam, table, row)
	}
	for _, x := range repCLSetTables(set) {
		if x == table && row <= 0xffffff {
			return uint32(table)<<24 | row, true
		}
	}
	return 0, false
}

func TestMA4066SetMembershipParity(t *testing.T) {
	var rows = []uint32{0, 1, 17, 0xff, 0xffff, 0xfffffe, 0xffffff, 0x1000000, 0xffffffff}
	for k := range 256 {
		s := uint8(k)
		for table := -1; table <= 256; table++ {
			for _, r := range rows {
				packed := uint32(table)<<24 | r
				wt, wr, wb := ma4066LegacyRow(s, packed)
				gv, gb := repCLValOf(s, table, r)
				wv, wvb := ma4066LegacyVal(s, table, r)
				gt, gr, grb := repCLRowOf(s, packed)
				if gt != wt || gr != wr || grb != wb || gv != wv || gb != wvb {
					t.Fatalf("table membership changed: set %d table %d row %d", s, table, r)
				}
			}
		}
	}
	t.Log("MA4066 exact: every set, table and boundary grid")
}

func TestMA4066RoslynSetReplay(t *testing.T) {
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
	call := repCall{Rep: r, W: &out, env: env}
	mustOK(t, repMCstreamDecode(&call))
	if !bytes.Equal(out.Bytes(), raw) || call.work.steps.Load() != int64(len(cs)) || call.work.bytes.Load() != 2*int64(len(body))+int64(len(raw)) {
		t.Fatal("CLR output or bounded replay accounting changed")
	}
	t.Log("MA4066 exact: all encoded CLR components and all native MGS1 replays")
}
