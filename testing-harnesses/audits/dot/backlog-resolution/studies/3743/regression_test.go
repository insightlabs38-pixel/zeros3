package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogSparseFillNative3743(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3654/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Path   string
		WireSHA      string `json:"wire_sha"`
		ExpectedSHA  string `json:"expected_full_sha"`
		FullCRC      bool   `json:"full_crc"`
		LegacyPath   string `json:"legacy_path"`
		LegacySHA    string `json:"legacy_sha"`
		ExternalFull bool   `json:"external_full"`
		Logical      int64
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/3743/out/producer.json")
	if e != nil {
		t.Fatal(e)
	}
	var more []struct {
		Name, Path   string
		WireSHA      string `json:"wire_sha"`
		ExpectedSHA  string `json:"expected_full_sha"`
		FullCRC      bool   `json:"full_crc"`
		LegacyPath   string `json:"legacy_path"`
		LegacySHA    string `json:"legacy_sha"`
		ExternalFull bool   `json:"external_full"`
		Logical      int64
	}
	if e = json.Unmarshal(b, &more); e != nil || len(more) != 1 {
		t.Fatal(e)
	}
	rows = append(rows, more...)
	for _, p := range rows {
		types := []VolumeGeometry{{Block: 4096}, {Block: 65536}}
		if p.ExternalFull {
			types = append(types, VolumeGeometry{Block: 256 << 10}, VolumeGeometry{Block: 4096, Fanout: 1024}, VolumeGeometry{Block: 65536, Fanout: 16})
		}
		for _, geo := range types {
			bs := geo.Block
			t.Run(fmt.Sprintf("%s-%d-fan%d", p.Name, bs, geo.Fanout), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				wire, e := os.ReadFile(p.Path)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(wire)) != p.WireSHA {
					t.Fatal("actual wire source")
				}
				oracle, e := OpenAndroidSparse(bytes.NewReader(wire), int64(len(wire)), 0, int64(len(wire)))
				must(e)
				if oracle.fullCRC != p.FullCRC {
					t.Fatal("producer-declared CRC presence", oracle.fullCRC, p.FullCRC)
				}
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				if p.LegacyPath != "" {
					legacy, e := os.ReadFile(p.LegacyPath)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(legacy)) != p.LegacySHA {
						t.Fatal("authentic legacy producer identity")
					}
					if _, e = OpenAndroidSparse(bytes.NewReader(legacy), int64(len(legacy)), 0, int64(len(legacy))); e == nil {
						t.Fatal("non-full legacy producer CRC must not pass")
					}
					invalid, e := s.VolumeImport(bytes.NewReader(legacy), int64(len(legacy)), VolumeGeometry{})
					must(e)
					before, e := s.Volumes()
					must(e)
					if _, e = s.VolumeImportAndroidSparse(context.Background(), invalid.Volume, invalid.Gen, 0, int64(len(legacy)), geo, p.ExpectedSHA); e == nil {
						t.Fatal("legacy full checksum mismatch accepted")
					}
					after, e := s.Volumes()
					must(e)
					if len(after) != len(before) {
						t.Fatal("invalid CRC root visible")
					}
					must(s.VolumeDelete(invalid.Volume))
				}
				src, e := s.VolumeImport(bytes.NewReader(wire), int64(len(wire)), VolumeGeometry{})
				must(e)
				before, e := s.Volumes()
				must(e)
				cancelled, cancel := context.WithCancel(context.Background())
				cancel()
				if _, e = s.VolumeImportAndroidSparse(cancelled, src.Volume, src.Gen, 0, int64(len(wire)), geo, ""); !errors.Is(e, context.Canceled) {
					t.Fatal("cancellation", e)
				}
				after, e := s.Volumes()
				must(e)
				if len(after) != len(before) {
					t.Fatal("cancelled root visible")
				}
				if p.ExternalFull {
					if _, e = s.VolumeImportAndroidSparse(context.Background(), src.Volume, src.Gen, 0, int64(len(wire)), geo, fmt.Sprintf("%064x", 0)); e == nil {
						t.Fatal("wrong expanded SHA accepted")
					}
					after, e = s.Volumes()
					must(e)
					if len(after) != len(before) {
						t.Fatal("wrong SHA root visible")
					}
				}
				measure := func(stock bool) (AndroidSparseImportResult, uint64, time.Duration) {
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					now := time.Now()
					var r AndroidSparseImportResult
					var e error
					if stock {
						r, e = s.VolumeImportAndroidSparseStock3676(context.Background(), src.Volume, src.Gen, 0, int64(len(wire)), geo, p.ExpectedSHA)
					} else {
						r, e = s.VolumeImportAndroidSparse(context.Background(), src.Volume, src.Gen, 0, int64(len(wire)), geo, p.ExpectedSHA)
					}
					must(e)
					d := time.Since(now)
					runtime.ReadMemStats(&z)
					return r, z.TotalAlloc - a.TotalAlloc, d
				}
				out, a, at := measure(false)
				if out.LogicalBytes != p.Logical || out.RawBytes+out.FillBytes+out.ZeroBytes != p.Logical || out.SHA256 != p.ExpectedSHA || out.SourceVolume != src.Volume || out.SourceGeneration != src.Gen || out.FullCRC != p.FullCRC {
					t.Fatal("direct receipt differs", out)
				}
				if p.ExternalFull {
					base, c, ct := measure(true)
					if base.SHA256 != out.SHA256 || base.RawBytes != out.RawBytes || base.FillBytes != out.FillBytes || base.ZeroBytes != out.ZeroBytes || base.NamedBytes != out.NamedBytes || base.CopiedBytes != out.CopiedBytes || base.FullCRC != out.FullCRC {
						t.Fatal("stock result differs", base, out)
					}
					t.Logf("actual medium stock/new allocation %d/%d wall %v/%v full exact SHA", c, a, ct, at)
				} else {
					t.Logf("actual giant committed without expanded SHA logical bytes=%d allocated=%d wall=%v CRC=%v", p.Logical, a, at, out.FullCRC)
				}
				must(s.VolumeDelete(src.Volume))
				rd, e := s.VolumeOpenReader(out.Volume, out.Generation)
				must(e)
				defer rd.Close()
				if p.ExternalFull {
					h := sha256.New()
					_, e = io.Copy(h, io.NewSectionReader(rd, 0, p.Logical))
					must(e)
					if fmt.Sprintf("%x", h.Sum(nil)) != p.ExpectedSHA {
						t.Fatal("retired source full SHA")
					}
				}
				for _, sp := range oracle.spans {
					if !p.ExternalFull && sp.kind == 0xcac2 && sp.start%(64<<30) != 0 && sp.start > 64<<30 {
						continue
					}
					for _, at := range []int64{max(0, sp.start-9), sp.start, max(sp.start, sp.end-9)} {
						if at >= p.Logical {
							continue
						}
						n := min(int64(8193), p.Logical-at)
						got, want := make([]byte, n), make([]byte, n)
						g, e := rd.ReadAt(got, at)
						if e != nil && e != io.EOF {
							t.Fatal(e)
						}
						h, e := oracle.ReadAt(want, at)
						if e != nil && e != io.EOF {
							t.Fatal(e)
						}
						if g != len(got) || h != len(want) || !bytes.Equal(got, want) {
							t.Fatal("native source boundary", at)
						}
					}
				}
				// Independently check all semantic coalesced boundaries, including both nonzero fills.
				for _, sp := range androidSparseCoalesceFill(oracle.spans) {
					for _, at := range []int64{sp.start, sp.end - 1} {
						got, want := make([]byte, 1), make([]byte, 1)
						_, e = rd.ReadAt(got, at)
						must(e)
						_, e = oracle.ReadAt(want, at)
						must(e)
						if !bytes.Equal(got, want) {
							t.Fatal("coalesced source boundary")
						}
					}
				}
				must(rd.Close())
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal("native physical deep", v)
				}
			})
		}
	}
}
