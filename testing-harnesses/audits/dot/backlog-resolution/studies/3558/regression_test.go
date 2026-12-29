package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeNixTransport3558(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var panel struct {
		Rows []struct {
			Codec   string
			Objects []struct {
				Raw string `json:"raw_narinfo"`
			}
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3550/out/result.json")
	must(e)
	must(json.Unmarshal(b, &panel))
	base := "/workspace/scratch/59970b1bf780/zs-nar3543"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	g := VolumeGeometry{volDefaultBlock, volDefaultFanout}
	ctx := context.Background()
	count, unsupported := 0, 0
	for _, q := range panel.Rows {
		for _, x := range q.Objects {
			n, e := ParseNixNarInfo([]byte(x.Raw))
			must(e)
			p := filepath.Join(base, "binary-"+q.Codec+"-a", n.URL)
			wire, e := os.ReadFile(p)
			must(e)
			outer := append([]byte("selected-prefix"), wire...)
			outer = append(outer, []byte("selected-suffix")...)
			src, e := s.VolumeImport(bytes.NewReader(outer), int64(len(outer)), g)
			must(e)
			before, e := s.Volumes()
			must(e)
			call := func(z NixNarInfo, source *VolumeRoot, off, length int64) (NixTransportImportResult, error) {
				return s.VolumeImportNixTransport(ctx, source.Volume, source.Gen, off, length, z, g)
			}
			if q.Codec == "xz" || q.Codec == "zstd" {
				if _, e := call(n, src, 15, int64(len(wire))); e == nil {
					t.Fatal("unqualified codec accepted", q.Codec)
				}
				after, e := s.Volumes()
				must(e)
				if len(after) != len(before) {
					t.Fatal("unsupported codec published")
				}
				unsupported++
				continue
			}
			if q.Codec == "gzip" {
				bad := n
				bad.NarHash[0] ^= 1
				if _, e := call(bad, src, 15, int64(len(wire))); e == nil {
					t.Fatal("wrong NAR digest accepted")
				}
				after, e := s.Volumes()
				must(e)
				if len(after) != len(before) {
					t.Fatal("wrong NAR digest published")
				}
				bad = n
				bad.NarSize--
				if _, e := call(bad, src, 15, int64(len(wire))); e == nil {
					t.Fatal("short declared NAR accepted")
				}
				after, e = s.Volumes()
				must(e)
				if len(after) != len(before) {
					t.Fatal("wrong NAR size published")
				}
				junk := append(bytes.Clone(wire), 0x7e)
				j, e := s.VolumeImport(bytes.NewReader(junk), int64(len(junk)), g)
				must(e)
				bad = n
				bad.FileSize = int64(len(junk))
				bad.FileHash = sha256.Sum256(junk)
				before2, e := s.Volumes()
				must(e)
				if _, e := call(bad, j, 0, int64(len(junk))); e == nil {
					t.Fatal("compressed trailing byte accepted")
				}
				after, e = s.Volumes()
				must(e)
				if len(after) != len(before2) {
					t.Fatal("trailing compressed data published")
				}
			}
			out, e := call(n, src, 15, int64(len(wire)))
			must(e)
			if out.WireSHA256 != n.FileHash || out.NARSHA256 != n.NarHash || out.NARBytes != n.NarSize || out.WireBytes != n.FileSize || out.Generation != 1 {
				t.Fatal("transport receipt", out)
			}
			must(s.VolumeDelete(src.Volume))
			r, e := s.VolumeOpenReader(out.Volume, out.Generation)
			must(e)
			must(n.VerifyNAR(ctx, r, r.Size()))
			must(r.Close())
			count++
			t.Logf("actual %s transport=%d NAR=%d named=%d copied=%d zero-skipped=%d exact after source retirement", q.Codec, out.WireBytes, out.NARBytes, out.NamedBytes, out.CopiedBytes, out.ZeroBytes)
		}
	}
	if count != 6 || unsupported != 4 {
		t.Fatal(count, unsupported)
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
