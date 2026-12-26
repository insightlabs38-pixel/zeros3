package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeSparseGPT1681(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "store"))
	ok(e)
	defer s.Close()
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	a := source[:128<<10]
	b := source[1<<20 : (1<<20)+(128<<10)]
	sa, sb := sha256.Sum256(a), sha256.Sum256(b)
	ok(s.CreateBucket("reference"))
	ea, e := s.PutObject("reference", "early", a, "", nil)
	ok(e)
	eb, e := s.PutObject("reference", "late", b, "", nil)
	ok(e)
	const size int64 = 3 << 40
	const early int64 = 1 << 20
	const late int64 = size - (2 << 20)
	typ := "0fc63daf-8483-4772-8e79-3d69d8477de4"
	for _, sector := range []int64{512, 4096} {
		plan := imageGPTPlan{Version: 1, Size: size, Sector: sector, Partitions: []imageGPTPartition{
			{Start: early, Length: int64(len(a)), Type: typ, Name: "early", Source: &ComposeSource{Bucket: "reference", Key: "early", ETag: ea.etag}},
			{Start: late, Length: int64(len(b)), Type: typ, Name: "late", Source: &ComposeSource{Bucket: "reference", Key: "late", ETag: eb.etag}},
		}}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		start := time.Now()
		res, e := s.ImageComposeGPT(ctx, plan)
		cancel()
		ok(e)
		if res.Size != size || res.Volume == "" {
			t.Fatal("large logical native identity")
		}
		composeTime := time.Since(start)
		rd, e := s.VolumeOpenReader(res.Volume, res.Generation)
		ok(e)
		var extents []VolumeExtent
		var allocated int64
		ok(rd.Extents(func(x VolumeExtent) error {
			if x.Off < 0 || x.Len <= 0 || x.Off > size || x.Len > size-x.Off || x.Len > 1<<20 || allocated+x.Len > 1<<20 {
				return fmt.Errorf("unexpected physical extent %+v", x)
			}
			allocated += x.Len
			extents = append(extents, x)
			return nil
		}))
		// Only a regular sparse fixture, never a device. Guard physical allocation
		// before writing the bounded actual native extents.
		path := filepath.Join(dir, fmt.Sprintf("huge-%d.raw", sector))
		f, e := os.Create(path)
		ok(e)
		ok(f.Truncate(size))
		fi, e := f.Stat()
		ok(e)
		if st, yes := fi.Sys().(*syscall.Stat_t); !yes || st.Blocks*512 > 1<<20 {
			t.Fatal("not a sparse scratch file")
		}
		for _, x := range extents {
			p := make([]byte, x.Len)
			_, e = rd.ReadAt(p, x.Off)
			ok(e)
			_, e = f.WriteAt(p, x.Off)
			ok(e)
		}
		fi, e = f.Stat()
		ok(e)
		actual := fi.Sys().(*syscall.Stat_t).Blocks * 512
		if actual > 2<<20 {
			t.Fatal("unexpected physical allocation", actual)
		}
		ok(f.Close())
		for _, off := range []int64{early, late} {
			p := make([]byte, 128<<10)
			_, e = rd.ReadAt(p, off)
			ok(e)
			want := a
			if off == late {
				want = b
			}
			if !bytes.Equal(p, want) {
				t.Fatal("native exact partition bytes")
			}
		}
		hole := make([]byte, 4096)
		_, e = rd.ReadAt(hole, size/2)
		ok(e)
		if !bytes.Equal(hole, make([]byte, len(hole))) {
			t.Fatal("sparse gap")
		}
		ok(rd.Close())
		cmd := exec.Command("python3", "/tmp/zs-resume/studies/1681/verify_sparse.py", path, fmt.Sprint(sector), hex.EncodeToString(sa[:]), hex.EncodeToString(sb[:]))
		out, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatalf("independent GPT %s %v", out, e)
		}
		t.Logf("huge1681 python %s", out)
		if tool := os.Getenv("ZEROS3_1681_SFDISK"); tool != "" {
			c, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			cmd := exec.CommandContext(c, tool, "--verify", "--sector-size", fmt.Sprint(sector), path)
			out, e = cmd.CombinedOutput()
			cancel()
			if e != nil {
				t.Fatalf("sfdisk sparse verify %s %v", out, e)
			}
			t.Logf("huge1681 sfdisk %s", out)
		}
		t.Logf("huge1681 sector=%d logical=%d extents=%d native_alloc=%d sparse_file_alloc=%d reused=%d copied=%d composition_ms=%.3f", sector, size, len(extents), allocated, actual, res.Reused, res.Copied, float64(composeTime.Microseconds())/1000)
		ok(os.Remove(path))
	}
	deep, e := s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
