package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"reflect"
	"testing"
)

func TestMA338SharedParserExact(t *testing.T) {
	for _, n := range []int{0, 7, 16383, 16384, 16385} {
		original := ma338Manifest(n)
		wire, e := encodeBinaryManifest(original)
		if e != nil {
			t.Fatal(e)
		}
		full, e := decodeBinaryManifest(wire)
		if e != nil || !reflect.DeepEqual(full, original) {
			t.Fatal(n, e, "full decode")
		}
		mark, raw, e := decodeBinaryManifestRows(wire, false)
		if e != nil || len(raw) != n*manifestBinChunk || mark.Chunks != nil {
			t.Fatal(n, e, "mark decode")
		}
		var compact servedManifest
		served, e := decodeBinaryManifestFields262(wire, false, &compact)
		if e != nil || !reflect.DeepEqual(mark, served) || compact.chunkCount() != n {
			t.Fatal(n, e, "serving decode")
		}
		total := int64(0)
		for i, row := range original.Chunks {
			total += row.Length
			off := i * manifestBinChunk
			sum := compact.sum(i)
			if !bytes.Equal(raw[off:off+32], sum[:]) || hex.EncodeToString(sum[:]) != row.SHA256 || compact.length(i) != row.Length {
				t.Fatal(n, i, "serving or mark differed")
			}
			if compact.rel != nil && compact.rel.end(i) != total {
				t.Fatal(n, i, "relative offset differed")
			}
		}
		if n > 0 {
			bad := bytes.Clone(wire)
			start := len(wire) - sha256.Size - len(raw)
			binary.LittleEndian.PutUint32(bad[start+32:], 0)
			hash := manifestChunkListID(bad[start : len(bad)-sha256.Size])
			copy(bad[len(bad)-sha256.Size:], hash[:])
			_, r, me := decodeBinaryManifestRows(bad, false)
			_, se := decodeBinaryManifestFields262(bad, false, &servedManifest{})
			_, fe := decodeBinaryManifest(bad)
			if me == nil || se == nil || fe == nil || r != nil || me.Error() != se.Error() || me.Error() != fe.Error() {
				t.Fatal(n, me, se, fe)
			}
		}
	}
}
