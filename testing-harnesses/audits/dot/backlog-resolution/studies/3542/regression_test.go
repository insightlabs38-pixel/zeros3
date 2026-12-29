package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeSIFNested3542(t *testing.T) {
	type file struct {
		Path   string
		Bytes  int64
		SHA256 string
	}
	type row struct {
		Profile         string
		ID              uint32
		Offset          int64
		PartitionBytes  int64  `json:"partition_bytes"`
		PartitionSHA256 string `json:"partition_sha256"`
		Filesystem      string
		Files           []file
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []row
	b, e := os.ReadFile("/tmp/zs-resume/studies/3533/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	base := "/workspace/scratch/59970b1bf780/zs-sif3530"
	var logical int64
	count := 0
	for _, r := range rows {
		p := filepath.Join(base, r.Profile+"-a.sif")
		vr, e := s.VolumeImportFile(p, VolumeGeometry{volDefaultBlock, volDefaultFanout})
		must(e)
		v, e := s.VolumeOpenSIF(vr.Volume, vr.Gen, 0, 0)
		must(e)
		part, e := v.OpenPartition(r.ID)
		must(e)
		if part.Descriptor().Offset != r.Offset || part.Size() != r.PartitionBytes {
			t.Fatal("selected partition geometry")
		}
		var open func(string) (io.ReaderAt, int64, error)
		var close func() error
		switch r.Filesystem {
		case "SquashFS":
			if part.Descriptor().FSType != 1 {
				t.Fatal("wrong declared filesystem")
			}
			sv, e := OpenSquashFS(part, part.Size(), 0, 0)
			must(e)
			close = sv.Close
			open = func(name string) (io.ReaderAt, int64, error) {
				n, e := sv.Lookup(name)
				if e != nil {
					return nil, 0, e
				}
				f, e := sv.OpenFile(name)
				return f, n.Size, e
			}
		case "explicit raw EROFS":
			if part.Descriptor().FSType != 4 {
				t.Fatal("wrong declared raw partition")
			}
			ev, e := OpenEROFS(part, part.Size(), 0, 0)
			must(e)
			close = ev.Close
			open = func(name string) (io.ReaderAt, int64, error) {
				n, e := ev.Lookup(name)
				if e != nil {
					return nil, 0, e
				}
				f, e := ev.OpenFile(name)
				return f, n.Size, e
			}
		default:
			t.Fatal("unknown reference binding")
		}
		for _, q := range r.Files {
			f, n, e := open("/" + q.Path)
			must(e)
			if n != q.Bytes {
				t.Fatal(q.Path, n, q.Bytes)
			}
			h := sha256.New()
			k, e := io.CopyBuffer(h, io.NewSectionReader(f, 0, n), make([]byte, 64<<10))
			must(e)
			if k != n || fmt.Sprintf("%x", h.Sum(nil)) != q.SHA256 {
				t.Fatal("nested digest", r.Profile, r.ID, q.Path)
			}
			count++
			logical += k
		}
		// The bounded selected view refuses access beyond its own length even
		// when the enclosing container contains further live or historical bytes.
		var p1 [1]byte
		if n, e := part.ReadAt(p1[:], part.Size()); n != 0 || e != io.EOF {
			t.Fatal("partition crossed", n, e)
		}
		if r.Profile == "deleted" {
			if _, e := v.OpenPartition(2); !os.IsNotExist(e) {
				t.Fatal("deleted slot returned", e)
			}
		}
		must(close())
		must(v.Close())
	}
	if count != 32 || logical != 149967258 {
		t.Fatal(count, logical)
	}
	t.Logf("actual native selected nested partitions=%d files=%d logical=%d; explicit raw EROFS, no staged partition", len(rows), count, logical)
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
