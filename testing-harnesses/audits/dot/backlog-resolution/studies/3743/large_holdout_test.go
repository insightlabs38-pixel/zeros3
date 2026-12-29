package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeAndroidSparseImport3548(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Name, Source  string
		Logical, Wire int64
		RawSHA        string `json:"raw_sha"`
		CRC           bool
	}
	var rows []row
	b, e := os.ReadFile("/tmp/zs-resume/studies/3535/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	base := "/workspace/scratch/59970b1bf780/zs-android-sparse3535"
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	ctx := context.Background()
	g := VolumeGeometry{volDefaultBlock, volDefaultFanout}
	for _, x := range rows {
		name := x.Name + "-a.simg"
		if x.CRC {
			name = x.Name + "-strict-fixture.simg"
			bad, e := s.VolumeImportFile(filepath.Join(base, x.Name+"-a.simg"), g)
			must(e)
			before, e := s.Volumes()
			must(e)
			if _, e = s.VolumeImportAndroidSparse(ctx, bad.Volume, bad.Gen, 0, 0, g, ""); e == nil {
				t.Fatal("invalid producer CRC published")
			}
			after, e := s.Volumes()
			must(e)
			if len(after) != len(before) {
				t.Fatal("invalid CRC publication")
			}
		}
		src, e := s.VolumeImportFile(filepath.Join(base, name), g)
		must(e)
		before, e := s.Volumes()
		must(e)
		if x.Name == "mixed-hole" {
			if _, e = s.VolumeImportAndroidSparse(ctx, src.Volume, src.Gen, 0, 0, g, fmt.Sprintf("%064x", 0)); e == nil {
				t.Fatal("wrong expected SHA accepted")
			}
			after, e := s.Volumes()
			must(e)
			if len(after) != len(before) {
				t.Fatal("wrong SHA published")
			}
		}
		out, e := s.VolumeImportAndroidSparse(ctx, src.Volume, src.Gen, 0, 0, g, x.RawSHA)
		must(e)
		if out.SourceVolume != src.Volume || out.SourceGeneration != src.Gen || out.Generation != 1 || out.LogicalBytes != x.Logical || out.RawBytes+out.FillBytes+out.ZeroBytes != x.Logical || out.SHA256 != x.RawSHA || out.FullCRC != x.CRC {
			t.Fatal("projection receipt", out)
		}
		must(s.VolumeDelete(src.Volume))
		v, e := s.VolumeOpenReader(out.Volume, out.Generation)
		must(e)
		h := sha256.New()
		n, e := io.CopyBuffer(h, io.NewSectionReader(v, 0, v.Size()), make([]byte, 64<<10))
		must(e)
		if n != x.Logical || fmt.Sprintf("%x", h.Sum(nil)) != x.RawSHA {
			t.Fatal("source-retired projected data", x.Name)
		}
		var allocated int64
		must(v.Extents(func(z VolumeExtent) error { allocated += z.Len; return nil }))
		if x.Name == "sparse64-crc" && (allocated > 65536 || out.ZeroBytes < 63<<20) {
			t.Fatal("actual sparse extent inflated", allocated, out)
		}
		must(v.Close())
		t.Logf("actual %s logical=%d raw=%d fill=%d zero=%d named=%d copied=%d allocated=%d exact after source retirement", x.Name, x.Logical, out.RawBytes, out.FillBytes, out.ZeroBytes, out.NamedBytes, out.CopiedBytes, allocated)
	}
	huge := make([]byte, 56)
	binary.LittleEndian.PutUint32(huge, 0xed26ff3a)
	binary.LittleEndian.PutUint16(huge[4:], 1)
	binary.LittleEndian.PutUint16(huge[8:], 28)
	binary.LittleEndian.PutUint16(huge[10:], 12)
	binary.LittleEndian.PutUint32(huge[12:], 4096)
	binary.LittleEndian.PutUint32(huge[16:], 1<<30)
	binary.LittleEndian.PutUint32(huge[20:], 2)
	binary.LittleEndian.PutUint16(huge[28:], 0xcac3)
	binary.LittleEndian.PutUint32(huge[32:], 1<<30)
	binary.LittleEndian.PutUint32(huge[36:], 12)
	binary.LittleEndian.PutUint16(huge[40:], 0xcac4)
	binary.LittleEndian.PutUint32(huge[48:], 16)
	binary.LittleEndian.PutUint32(huge[52:], 0xefb5af2e)
	src, e := s.VolumeImport(bytes.NewReader(huge), int64(len(huge)), g)
	must(e)
	out, e := s.VolumeImportAndroidSparse(ctx, src.Volume, src.Gen, 0, 0, g, "")
	must(e)
	if out.LogicalBytes != 4<<40 || out.ZeroBytes != 4<<40 || !out.FullCRC || out.NamedBytes != 0 || out.CopiedBytes != 0 || out.SHA256 != "" {
		t.Fatal("4TiB sparse native publication receipt", out)
	}
	must(s.VolumeDelete(src.Volume))
	r, e := s.VolumeOpenReader(out.Volume, out.Generation)
	must(e)
	q := make([]byte, 8192)
	n, e := r.ReadAt(q, r.Size()-int64(len(q)))
	must(e)
	if n != len(q) || !volIsZero(q) {
		t.Fatal("4TiB selected zeros")
	}
	must(r.Extents(func(VolumeExtent) error { return fmt.Errorf("4TiB zero image has allocated extent") }))
	must(r.Close())
	c, cancel := context.WithCancel(ctx)
	cancel()
	before, e := s.Volumes()
	must(e)
	if _, e = s.VolumeImportAndroidSparse(c, out.Volume, out.Generation, 0, 0, g, ""); e != context.Canceled {
		t.Fatal("cancelled import", e)
	}
	after, e := s.Volumes()
	must(e)
	if len(before) != len(after) {
		t.Fatal("cancelled publication")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
