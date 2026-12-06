package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMA171NativeOneParseErrors(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	id := newUUIDv7()
	p := filepath.Join(dir, "manifests", id+".json")
	valid := manifestV1{
		ManifestUUID: id, ManifestFormatVersion: manifestFormatVersion,
		CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256",
		TotalLength: 5000,
		Chunks:      []chunkRef{{SHA256: hex.EncodeToString(make([]byte, 32)), Length: 5000}},
	}
	for _, kind := range []string{"valid", "wrong-proof", "wrong-uuid", "unsupported", "length", "sum", "hex", "truncated"} {
		t.Run(kind, func(t *testing.T) {
			m := valid
			m.Chunks = slices.Clone(m.Chunks)
			switch kind {
			case "wrong-uuid":
				m.ManifestUUID = newUUIDv7()
			case "unsupported":
				m.CDCFormatVersion += 3
			case "length":
				m.Chunks[0].Length = 0
			case "sum":
				m.TotalLength++
			case "hex":
				m.Chunks[0].SHA256 = "x"
			}
			b, e := json.Marshal(m)
			if e != nil {
				t.Fatal(e)
			}
			if kind == "truncated" {
				b = b[:len(b)/2]
			}
			want := sha256.Sum256(b)
			if kind == "truncated" || kind == "wrong-proof" {
				want[31] ^= 1
			}
			if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(p, b, 0600); e != nil {
				t.Fatal(e)
			}
			var before string
			for pass := range 2 {
				testBundleParse171 = pass == 1
				raw, _, err := s.readBundleManifest(bundleManifestRef{uuid: id, sha: want})
				if kind == "valid" {
					if err != nil || !bytes.Equal(raw, b) {
						t.Fatal(err)
					}
					continue
				}
				if err == nil {
					t.Fatal("invalid fixture accepted")
				}
				category := errBundleCorrupt
				if kind == "truncated" {
					category = errManifestUnavailable
				}
				if !errors.Is(err, category) {
					t.Fatal(err)
				}
				if pass == 0 {
					before = err.Error()
				} else if before != err.Error() {
					t.Fatal(before, err)
				}
			}
		})
	}
	testBundleParse171 = false
}

func TestMA171FoldDriftAndRawBound(t *testing.T) {
	var stock []bundleChunkDesc
	var fold bundleInventory171
	for i := range 21000 {
		pos := i
		if i < 9000 {
			pos = i % 99
		}
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], uint64(pos))
		d := bundleChunkDesc{sha: sha256.Sum256(b[:]), length: 4096}
		fold.accept(d)
		if i == 8000 && (fold.distinct == nil || len(fold.rows) != 0) {
			t.Fatal("repeat prefix did not fold")
		}
		stock = append(stock, d)
	}
	if !fold.tried || fold.distinct != nil {
		t.Fatal("unique drift did not switch back")
	}
	want, e := planBundleChunks(stock)
	if e != nil {
		t.Fatal(e)
	}
	got, e := fold.finish()
	if e != nil || !slices.Equal(want, got) {
		t.Fatal(e, len(want), len(got))
	}
	one := bundleChunkDesc{length: 4096}
	fold = bundleInventory171{}
	for range bundleFoldProbe171 {
		fold.accept(one)
	}
	two := one
	two.length++
	fold.accept(two)
	if _, e = fold.finish(); !errors.Is(e, errBundleCorrupt) {
		t.Fatal(e)
	}
	fold.occurrences = maxBundleChunkOccurrences
	if e = fold.addManifest(manifestV1{Chunks: make([]chunkRef, 1)}); !errors.Is(e, errBundleCorrupt) {
		t.Fatal(e)
	}
}
