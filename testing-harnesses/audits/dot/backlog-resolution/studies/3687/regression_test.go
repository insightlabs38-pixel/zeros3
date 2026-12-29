package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeNixCanonicalCA3687(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3686/out/result.json")
	must(e)
	// Explicit snake-case field mapping.
	var x struct {
		Records []struct {
			Path, Narinfo, Nar string
			NarSHA             string `json:"nar_sha"`
			NarSize            int64  `json:"nar_size"`
			RawSize            *int64 `json:"raw_size"`
		}
		Negative []struct {
			Name, Nar, SHA string
			Size           int64
		} `json:"negative_official_dumps"`
	}
	must(json.Unmarshal(b, &x))
	if len(x.Records) != 5 || len(x.Negative) != 4 {
		t.Fatal("actual sources")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	makeRoot := func(raw []byte) *VolumeRoot {
		p := append(bytes.Repeat([]byte{0x35}, 13), raw...)
		p = append(p, []byte("suffix")...)
		r, e := s.VolumeImport(bytes.NewReader(p), int64(len(p)), VolumeGeometry{})
		must(e)
		return r
	}
	var flat, recursive NixNarInfo
	for _, p := range x.Records {
		meta, e := os.ReadFile(p.Narinfo)
		must(e)
		n, e := ParseNixNarInfo(meta)
		must(e)
		raw, e := os.ReadFile(p.Nar)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != p.NarSHA {
			t.Fatal("actual official NAR identity")
		}
		root := makeRoot(raw)
		proof, e := s.VerifyNixCanonicalVolumeCA(context.Background(), n, root.Volume, root.Gen, 13, int64(len(raw)))
		must(e)
		if proof.StorePath != n.StorePath || proof.CAKind != n.CAKind || proof.SourceVolume != root.Volume || proof.SourceGeneration != root.Gen || proof.Offset != 13 || proof.NARBytes != p.NarSize || proof.SourceCommitment != fmt.Sprintf("%x", root.commit) {
			t.Fatal("canonical bound receipt", proof)
		}
		if p.RawSize != nil {
			if proof.NARKind != "regular" || proof.RawBytes != *p.RawSize {
				t.Fatal("actual flat semantics", proof)
			}
		} else if proof.NARKind != "directory" {
			t.Fatal("actual recursive root")
		}
		switch n.CAKind {
		case "fixed":
			flat = n
		case "fixed:r":
			recursive = n
		}
		if _, e = s.VerifyNixCanonicalVolumeCA(context.Background(), n, root.Volume, root.Gen, 14, int64(len(raw))); e == nil {
			t.Fatal("wrong selected source offset")
		}
		if _, e = s.VerifyNixCanonicalVolumeCA(context.Background(), n, root.Volume, root.Gen, 13, int64(len(raw))-1); e == nil {
			t.Fatal("wrong selected size")
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, e = s.VerifyNixCanonicalVolumeCA(ctx, n, root.Volume, root.Gen, 13, int64(len(raw))); !errors.Is(e, context.Canceled) {
			t.Fatal("cancel", e)
		}
		t.Logf("actual canonical CA kind=%s root=%s NAR=%d raw=%d", proof.CAKind, proof.NARKind, proof.NARBytes, proof.RawBytes)
	}
	for _, p := range x.Negative {
		raw, e := os.ReadFile(p.Nar)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA {
			t.Fatal("actual official negative producer")
		}
		n := flat
		n.NarSize = int64(len(raw))
		n.NarHash = sha256.Sum256(raw)
		// Declared flat content-address path still verifies, even for identical
		// executable file body; canonical root/payload validation must reject it.
		must(n.VerifyNixContentAddressPath())
		root := makeRoot(raw)
		if _, e = s.VerifyNixCanonicalVolumeCA(context.Background(), n, root.Volume, root.Gen, 13, int64(len(raw))); e == nil {
			t.Fatal("noncanonical flat root accepted", p.Name)
		} else {
			t.Logf("actual official %s negative rejected: %v", p.Name, e)
		}
	}
	badRaw := []byte("not a canonical Nix archive")
	bad := recursive
	bad.NarSize = int64(len(badRaw))
	bad.NarHash = sha256.Sum256(badRaw)
	bad.CAHash = bad.NarHash
	bad.StorePath, e = bad.NixContentAddressPath()
	must(e)
	must(bad.VerifyNixContentAddressPath())
	root := makeRoot(badRaw)
	if _, e = s.VerifyNixCanonicalVolumeCA(context.Background(), bad, root.Volume, root.Gen, 13, int64(len(badRaw))); e == nil {
		t.Fatal("hash-consistent non-NAR accepted")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
