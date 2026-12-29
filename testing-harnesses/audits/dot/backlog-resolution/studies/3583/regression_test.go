package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
)

type backlogAndroidShort3583 struct{}

func (backlogAndroidShort3583) Write(p []byte) (int, error) { return len(p) / 2, nil }
func TestBacklogNativeAndroidSparseWrite3583(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Name, Source                   string
		Block                          uint32
		Logical, Wire, Raw, Fill, Zero int64
		WireSHA                        string `json:"wire_sha"`
		RawSHA                         string `json:"raw_sha"`
		CRC                            uint32
		CRCIncluded                    bool `json:"crc_included"`
		Runs                           uint32
	}
	var rows []row
	b, e := os.ReadFile("/tmp/zs-resume/studies/3582/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	ctx := context.Background()
	g := VolumeGeometry{volDefaultBlock, volDefaultFanout}
	for _, x := range rows {
		root, e := s.VolumeImportFile(x.Source, g)
		must(e)
		r, e := s.VolumeOpenReader(root.Volume, root.Gen)
		must(e)
		var out bytes.Buffer
		z, e := r.WriteAndroidSparse(ctx, &out, x.Block, x.CRCIncluded)
		must(e)
		checkCount := x.Runs
		if x.CRCIncluded {
			checkCount++
		}
		if z.LogicalBytes != x.Logical || z.WireBytes != x.Wire || z.RawBytes != x.Raw || z.FillBytes != x.Fill || z.ZeroBytes != x.Zero || z.Chunks != checkCount || z.FullCRC != x.CRCIncluded || (x.CRCIncluded && z.CRC32 != x.CRC) || fmt.Sprintf("%x", sha256.Sum256(out.Bytes())) != x.WireSHA {
			t.Fatal("exact independent writer", x.Name, z, x)
		}
		var other bytes.Buffer
		fallback, e := r.writeAndroidSparse(ctx, &other, x.Block, x.CRCIncluded, 1)
		must(e)
		if !bytes.Equal(out.Bytes(), other.Bytes()) || !fallback.Rescanned {
			t.Fatal("bounded plan fallback", x.Name, fallback)
		}
		if _, e = r.WriteAndroidSparse(ctx, backlogAndroidShort3583{}, x.Block, x.CRCIncluded); e != io.ErrShortWrite {
			t.Fatal("short sink", e)
		}
		if x.Name == "mixed-fill" {
			var dest bytes.Buffer
			cancel, c := context.WithCancel(ctx)
			c()
			if _, e = r.WriteAndroidSparse(cancel, &dest, x.Block, true); e != context.Canceled || dest.Len() != 0 {
				t.Fatal("preflight cancellation", e, dest.Len())
			}
		}
		must(r.Close())
		v, e := OpenAndroidSparse(bytes.NewReader(out.Bytes()), int64(out.Len()), 0, 0)
		must(e)
		h := sha256.New()
		n, e := io.CopyBuffer(h, io.NewSectionReader(v, 0, v.Size()), make([]byte, 64<<10))
		must(e)
		must(v.Close())
		if n != x.Logical || fmt.Sprintf("%x", h.Sum(nil)) != x.RawSHA {
			t.Fatal("roundtrip expanded bytes")
		}
		t.Logf("actual %s wire=%d logical=%d raw=%d fill=%d zero=%d source read=%d fallback read=%d", x.Name, z.WireBytes, z.LogicalBytes, z.RawBytes, z.FillBytes, z.ZeroBytes, z.SourceReadBytes, fallback.SourceReadBytes)
	}
	huge, e := s.VolumeCreate(4<<40, g)
	must(e)
	r, e := s.VolumeOpenReader(huge.Volume, huge.Gen)
	must(e)
	var out bytes.Buffer
	z, e := r.WriteAndroidSparse(ctx, &out, 4096, true)
	must(e)
	must(r.Close())
	if z.WireBytes != 56 || z.ZeroBytes != 4<<40 || z.SourceReadBytes != 0 || z.CRC32 != 0xefb5af2e {
		t.Fatal("4TiB sparse export", z)
	}
	v, e := OpenAndroidSparse(bytes.NewReader(out.Bytes()), int64(out.Len()), 0, 0)
	must(e)
	defer v.Close()
	if v.Size() != 4<<40 || !v.Info().FullCRC {
		t.Fatal("huge sparse roundtrip")
	}
}
