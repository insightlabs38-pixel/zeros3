package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeNixConcatenatedTransport3817(t *testing.T) {
	var rows []struct {
		Source, Profile, Path string
		Raw, Wire             int64
		RawSHA                string `json:"raw_sha"`
		WireSHA               string `json:"wire_sha"`
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3817/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, x := range rows {
		t.Run(x.Source+"/"+x.Profile, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			wire, e := os.ReadFile(x.Path)
			must(e)
			nh, e := hex.DecodeString(x.RawSHA)
			must(e)
			if len(nh) != 32 {
				t.Fatal("expected SHA")
			}
			n := NixNarInfo{Compression: "xz", FileSize: x.Wire, NarSize: x.Raw, FileHash: sha256.Sum256(wire)}
			copy(n.NarHash[:], nh)
			if n.FileSize != int64(len(wire)) || fmt.Sprintf("%x", n.FileHash) != x.WireSHA {
				t.Fatal("wire identity")
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			ctx := context.Background()
			g := VolumeGeometry{volDefaultBlock, volDefaultFanout}
			outer := append([]byte("prefix"), wire...)
			outer = append(outer, []byte("suffix")...)
			src, e := s.VolumeImport(bytes.NewReader(outer), int64(len(outer)), g)
			must(e)
			before, e := s.Volumes()
			must(e)
			bad := n
			bad.NarHash[0] ^= 1
			if _, e = s.VolumeImportNixTransport(ctx, src.Volume, src.Gen, 6, x.Wire, bad, g); e == nil {
				t.Fatal("incorrect expanded identity")
			}
			after, e := s.Volumes()
			must(e)
			if len(after) != len(before) {
				t.Fatal("incorrect identity published")
			}
			bad = n
			bad.FileHash[0] ^= 1
			if _, e = s.VolumeImportNixTransport(ctx, src.Volume, src.Gen, 6, x.Wire, bad, g); e == nil {
				t.Fatal("incorrect wire identity")
			}
			after, e = s.Volumes()
			must(e)
			if len(after) != len(before) {
				t.Fatal("incorrect wire published")
			}
			out, e := s.VolumeImportNixTransport(ctx, src.Volume, src.Gen, 6, x.Wire, n, g)
			must(e)
			if out.NARSHA256 != n.NarHash || out.WireSHA256 != n.FileHash || out.NARBytes != n.NarSize || out.WireBytes != n.FileSize || out.CopiedBytes+out.ZeroBytes != n.NarSize {
				t.Fatal("exact transport receipt", out)
			}
			if x.Source == "holdout-4MiB" && out.ZeroBytes < 60<<20 {
				t.Fatal("sparse native output", out)
			}
			must(s.VolumeDelete(src.Volume))
			r, e := s.VolumeOpenReader(out.Volume, out.Generation)
			must(e)
			must(n.VerifyNAR(ctx, r, r.Size()))
			must(r.Close())
			q, e := s.Verify(true)
			must(e)
			if !q.OK() {
				t.Fatal(q.Issues)
			}
			t.Logf("source=%s profile=%s wire=%d raw=%d copied=%d zero=%d", x.Source, x.Profile, out.WireBytes, out.NARBytes, out.CopiedBytes, out.ZeroBytes)
		})
	}
}
