package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
)

// Compare all bytes of an actual baseline staged pack with the engine under
// test. The baseline uses the unchanged selector plus the same pack writer.
// Both copies are independently fully checked.
func TestMA155StageArtifact(t *testing.T) {
	cs := cases155(t)
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, c := range cs[:3] {
		t.Run(c.name, func(t *testing.T) {
			read := func(sum [32]byte) ([]byte, error) { return c.data[sum], nil }
			incumbent := trialbase155(c.batch, read, nativeDictMaxBytes, nil)
			if incumbent == nil && c.name != "legacy-nil" {
				t.Fatal("fixture failed to exercise actual dictionary")
			}
			comp := newPackCompressor()
			comp.native, comp.blockLog, comp.blk = true, nativeBlockLog, incumbent
			b, err := store.newPackBuilder(tierCold, comp, len(c.batch))
			if err != nil {
				t.Fatal(err)
			}
			defer b.Abort()
			if incumbent != nil {
				b.addEncoded(incumbent.sha, len(incumbent.data), incumbent.stream, packCodecNativeDict)
			}
			for _, rec := range c.batch {
				b.Add(rec.sum, c.data[rec.sum])
			}
			if incumbent != nil {
				cp := append([]byte(nativeDictCopyMagic), incumbent.stream...)
				b.addEncoded(incumbent.copySHA, len(nativeDictCopyMagic)+len(incumbent.data), cp, packCodecNativeDict)
			}
			base, be, err := b.Finish()
			if err != nil {
				t.Fatal(err)
			}
			defer os.Remove(base)
			trial, te, err := store.stagePack(tierCold, c.batch, read, func(_ compactCandidate, e error) error { return e }, newPackCompressor())
			if err != nil {
				t.Fatal(err)
			}
			defer os.Remove(trial)
			u, err := os.ReadFile(base)
			if err != nil {
				t.Fatal(err)
			}
			v, err := os.ReadFile(trial)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(u, v) || len(be) != len(te) {
				t.Fatalf("actual baseline/candidate pack mismatch %d/%d", len(u), len(v))
			}
			for _, p := range []string{base, trial} {
				if _, _, err := verifyPackFile(p); err != nil {
					t.Fatal(err)
				}
			}
			n := 0
			for _, e := range te {
				if e.codec == packCodecNativeDict {
					n++
				}
			}
			fmt.Printf("MA155PACK %s %d %d %d %x\n", c.name, len(v), len(te), n, sha256.Sum256(v))
		})
	}
}
