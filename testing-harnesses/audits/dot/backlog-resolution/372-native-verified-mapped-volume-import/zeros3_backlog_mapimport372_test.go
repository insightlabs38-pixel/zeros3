package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogMappedImport372Native(t *testing.T) {
	root := filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ext94")
	for _, tag := range []string{"A", "B"} {
		t.Run(tag, func(t *testing.T) {
			img, files, ext := en370Load(t, root, tag)
			tree := filepath.Join(root, "tree"+tag)
			want := sha256.Sum256(img)
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			en370Seed(t, s, tree, files)
			seed := en370Disk(t, dir)
			hints := make([]VolumeObjectExtent, len(ext))
			for i, x := range ext {
				hints[i] = VolumeObjectExtent{Bucket: "files", Key: x.file, ImageOffset: x.phys, ObjectOffset: x.off, Length: x.size}
			}
			start := time.Now()
			res, e := s.VolumeImportMapped(bytes.NewReader(img), int64(len(img)), VolumeGeometry{Block: 4096, Fanout: 64}, hints)
			wall := time.Since(start)
			if e != nil || res.Root == nil {
				t.Fatal(e)
			}
			after := en370Disk(t, dir)
			if res.MappedBytes < 50<<20 || res.MappedBytes+res.CopiedBytes != int64(len(img)) || res.ComparedBytes != res.MappedBytes {
				t.Fatal("native mapped stats", res)
			}
			sum, _, e := s.VolumeDigest(res.Root.Volume, res.Root.Gen)
			if e != nil || sum != want {
				t.Fatal("native exact image", e)
			}
			rd, e := s.VolumeOpenReader(res.Root.Volume, res.Root.Gen)
			if e != nil {
				t.Fatal(e)
			}
			b := make([]byte, 4096)
			for i := range 256 {
				off := int64(i * 791927 % (len(img) - 4096))
				n, e := rd.ReadAt(b, off)
				if n != len(b) || e != nil || !bytes.Equal(b, img[off:off+4096]) {
					t.Fatal("range", e)
				}
			}
			rd.Close()
			check, e := s.Verify(true)
			if e != nil || !check.OK() {
				t.Fatal(e, check.Issues)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			sum, _, e = s.VolumeDigest(res.Root.Volume, res.Root.Gen)
			if e != nil || sum != want {
				t.Fatal("reopen", e)
			}
			t.Logf("native image=%s mapped=%d copied=%d compared=%d rows=%d incremental_logical=%d incremental_physical=%d incremental_files=%d wall=%s exact=full+ranges+deep+reopen", tag, res.MappedBytes, res.CopiedBytes, res.ComparedBytes, res.MappedRows, after.logical-seed.logical, after.physical-seed.physical, after.files-seed.files, wall)
		})
	}
}

type map372FailReader struct {
	body  []byte
	limit int64
}

func (r map372FailReader) ReadAt(p []byte, off int64) (int, error) {
	if off >= r.limit {
		return 0, io.EOF
	}
	n := copy(p, r.body[off:min(off+int64(len(p)), r.limit)])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func TestBacklogMappedImport372Fallback(t *testing.T) {
	src, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	a := bytes.Clone(src[1<<20 : 2<<20])
	img := make([]byte, 3<<20)
	copy(img, a)
	copy(img[1<<20:], a)
	copy(img[2<<20:], a)
	// First range is exact, second includes changed bytes, third names no object.
	for n := 1 << 20; n < 2<<20; n += 4096 {
		img[n] ^= 0xff
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	release := s.beginOp()
	ing, e := s.ingestStream(bytes.NewReader(a), true, ingestOptions{size: int64(len(a))})
	if e != nil {
		release()
		t.Fatal(e)
	}
	_, e = s.commitIngested("b", "a", ing, "application/octet-stream", nil, putCondition{})
	release()
	if e != nil {
		t.Fatal(e)
	}
	hints := []VolumeObjectExtent{
		{Bucket: "b", Key: "a", ImageOffset: 1, ObjectOffset: 1, Length: 1<<20 - 2},
		{Bucket: "b", Key: "a", ImageOffset: 1 << 20, ObjectOffset: 0, Length: 1 << 20},
		{Bucket: "b", Key: "missing", ImageOffset: 2 << 20, ObjectOffset: 0, Length: 1 << 19},
		{Bucket: "b", Key: "a", ImageOffset: 2<<20 + 1<<19, ObjectOffset: 1 << 19, Length: 1 << 19},
	}
	for _, bs := range []int{4096, 16384} {
		res, e := s.VolumeImportMapped(bytes.NewReader(img), int64(len(img)), VolumeGeometry{Block: bs, Fanout: 64}, hints)
		if e != nil || res.Root == nil {
			t.Fatal(e)
		}
		if res.MappedBytes == 0 || res.ComparedBytes <= res.MappedBytes || res.CopiedBytes+res.MappedBytes != int64(len(img)) {
			t.Fatal("mismatch fallback unexercised", res)
		}
		sum, _, e := s.VolumeDigest(res.Root.Volume, res.Root.Gen)
		if e != nil || sum != sha256.Sum256(img) {
			t.Fatal("exact fallback", e)
		}
	}
	before, e := s.Volumes()
	if e != nil {
		t.Fatal(e)
	}
	bad := []VolumeObjectExtent{{Bucket: "b", Key: "a", ImageOffset: 0, Length: 8192}, {Bucket: "b", Key: "a", ImageOffset: 4096, Length: 4096}}
	if r, e := s.VolumeImportMapped(bytes.NewReader(img), int64(len(img)), VolumeGeometry{Block: 4096, Fanout: 64}, bad); r.Root != nil || !errors.Is(e, errVolumeRange) {
		t.Fatal("overlap not refused", e)
	}
	if r, e := s.VolumeImportMapped(map372FailReader{img, 1 << 20}, int64(len(img)), VolumeGeometry{Block: 4096, Fanout: 64}, hints); r.Root != nil || !errors.Is(e, io.ErrUnexpectedEOF) {
		t.Fatal("short image not refused", e)
	}
	after, e := s.Volumes()
	if e != nil || len(before) != len(after) {
		t.Fatal("partial volume published", e, before, after)
	}
	check, e := s.Verify(true)
	if e != nil || !check.OK() {
		t.Fatal(e, check.Issues)
	}
}
