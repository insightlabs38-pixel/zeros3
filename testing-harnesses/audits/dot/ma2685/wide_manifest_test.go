package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"slices"
	"testing"
)

func ma2685Fixture(t testing.TB, mode string, count, per int) ([]byte, []bundleManifestRef, int) {
	t.Helper()
	type framed struct {
		ref  bundleManifestRef
		data []byte
	}
	blocks := make([][]byte, 29)
	refs := make([]chunkRef, len(blocks))
	for i := range blocks {
		blocks[i] = genRandomBytes(int64(268500+i), 4096+(i%7)*113)
		h := sha256.Sum256(blocks[i])
		refs[i] = chunkRef{SHA256: hex.EncodeToString(h[:]), Length: int64(len(blocks[i]))}
	}
	makeM := func(k int) manifestV1 {
		h := sha256.New()
		rows := make([]chunkRef, 0, per)
		total := int64(0)
		for j := range per {
			i := (j*17 + k) % len(blocks)
			rows = append(rows, refs[i])
			h.Write(blocks[i])
			total += refs[i].Length
		}
		return manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion,
			HashAlgorithm: "sha256", ManifestUUID: newUUIDv7(), TotalLength: total, Chunks: rows,
			ObjectSHA256: hex.EncodeToString(h.Sum(nil)), ContentType: "application/octet-stream"}
	}
	all := make([]framed, 0, count)
	for k := range count {
		m := makeM(k)
		var b []byte
		var e error
		switch mode {
		case "json":
			b, e = json.Marshal(m)
		case "binary":
			b, e = encodeBinaryManifest(m)
		case "compact":
			b, e = encodeCompactManifest(m)
		default:
			t.Fatal("unexpected manifest fixture mode")
		}
		if e != nil {
			t.Fatal(e)
		}
		all = append(all, framed{bundleManifestRef{uuid: m.ManifestUUID, sha: sha256.Sum256(b)}, b})
	}
	slices.SortFunc(all, func(a, b framed) int {
		if a.ref.uuid < b.ref.uuid {
			return -1
		}
		if a.ref.uuid > b.ref.uuid {
			return 1
		}
		return 0
	})
	var stream bytes.Buffer
	want := make([]bundleManifestRef, 0, len(all))
	for _, m := range all {
		var rec [bundleManifestHdr]byte
		copy(rec[:36], m.ref.uuid)
		copy(rec[36:68], m.ref.sha[:])
		binary.BigEndian.PutUint32(rec[68:], uint32(len(m.data)))
		stream.Write(rec[:])
		stream.Write(m.data)
		want = append(want, m.ref)
	}
	return stream.Bytes(), want, count * per
}
func TestMA2685WideManifestProjectionKeepsExactOrder(t *testing.T) {
	for _, mode := range []string{"json", "binary", "compact"} {
		t.Run(mode, func(t *testing.T) {
			data, refs, occ := ma2685Fixture(t, mode, 4, 4096)
			var a, b [][32]byte
			old, e := ma2683Stock(bytes.NewReader(data), refs, func(_ string, _ []byte, d [32]byte) error { a = append(a, d); return nil })
			mustOK(t, e)
			got, e := readBundleManifests(bytes.NewReader(data), refs, func(_ string, _ []byte, d [32]byte) error { b = append(b, d); return nil })
			mustOK(t, e)
			if len(got) != occ || !reflect.DeepEqual(old, got) || !slices.Equal(a, b) {
				t.Fatal("manifest ordering or validated digest changed")
			}
			t.Logf("MA2685 mode=%s manifests=%d digest_occurrences=%d exact=true", mode, len(refs), occ)
		})
	}
}
func BenchmarkMA2685WideManifests(b *testing.B) {
	for _, mode := range []string{"json", "binary", "compact"} {
		data, refs, count := ma2685Fixture(b, mode, 6, 4096)
		for _, a := range []struct {
			name string
			fn   func(io.Reader, []bundleManifestRef, func(string, []byte, [32]byte) error) ([]bundleChunkDesc, error)
		}{
			{"stock", ma2683Stock}, {"one-pass", readBundleManifests},
		} {
			b.Run(mode+"/"+a.name, func(b *testing.B) {
				b.SetBytes(int64(len(data)))
				b.ReportAllocs()
				b.ReportMetric(float64(count), "occurrences")
				for i := 0; i < b.N; i++ {
					x, e := a.fn(bytes.NewReader(data), refs, func(string, []byte, [32]byte) error { return nil })
					if e != nil || len(x) != count {
						b.Fatal(fmt.Sprint(len(x)), e)
					}
					ma2683Sink = x
				}
			})
		}
	}
}
