package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func row1722(b []byte, e snapshotEntryV1) []byte {
	b = append(b, "{\"key\":"...)
	b = appendSnapJSONString(b, e.Key)
	b = append(b, ",\"manifest_uuid\":"...)
	b = appendSnapJSONString(b, e.ManifestUUID)
	b = append(b, ",\"manifest_sha256\":"...)
	b = appendSnapJSONString(b, e.ManifestSHA256)
	b = append(b, ",\"size\":"...)
	b = strconv.AppendInt(b, e.Size, 10)
	b = append(b, ",\"etag\":"...)
	b = appendSnapJSONString(b, e.ETag)
	b = append(b, ",\"content_type\":"...)
	b = appendSnapJSONString(b, e.ContentType)
	return append(b, '}')
}
func emit1722(s *Store, c *snapCatalog, w io.Writer) (int64, error) {
	h := c.head()
	h.Entries = []snapshotEntryV1{}
	b, e := appendSnapshotJSON(nil, h)
	if e != nil {
		return 0, e
	}
	if !bytes.HasSuffix(b, []byte("[]}")) {
		return 0, fmt.Errorf("head")
	}
	var n int64
	write := func(b []byte) error {
		n += int64(len(b))
		if n > maxSnapshotPayload {
			return fmt.Errorf("payload limit")
		}
		if w != nil {
			x, e := w.Write(b)
			if e == nil && x != len(b) {
				e = io.ErrShortWrite
			}
			return e
		}
		return nil
	}
	if e = write(b[:len(b)-2]); e != nil {
		return n, e
	}
	scratch := make([]byte, 0, 512)
	first := true
	e = s.snapRows(c, func(k string, r *snapRow) error {
		scratch = scratch[:0]
		if !first {
			scratch = append(scratch, ',')
		}
		first = false
		scratch = row1722(scratch, r.entry(k))
		return write(scratch)
	})
	if e != nil {
		return n, e
	}
	e = write([]byte("]}"))
	return n, e
}
func digest1722(s *Store, c *snapCatalog, mode string) ([32]byte, int64, error) {
	var n int64
	var e error
	var file *os.File
	if mode == "spool" {
		file, e = os.CreateTemp("", "zs-capture-digest-*")
		if e != nil {
			return [32]byte{}, 0, e
		}
		defer os.Remove(file.Name())
		defer file.Close()
		bw := bufio.NewWriterSize(file, 64<<10)
		n, e = emit1722(s, c, bw)
		if e == nil {
			e = bw.Flush()
		}
		if e == nil {
			_, e = file.Seek(0, io.SeekStart)
		}
	} else {
		n, e = emit1722(s, c, nil)
	}
	if e != nil {
		return [32]byte{}, n, e
	}
	var header [snapshotHeaderSize]byte
	copy(header[:], snapshotMagic)
	binary.BigEndian.PutUint16(header[4:6], snapshotFormatVersion)
	binary.BigEndian.PutUint32(header[6:10], uint32(n))
	sha := sha256.New()
	crc := crc32.New(castagnoliTable)
	w := io.MultiWriter(sha, crc)
	_, _ = w.Write(header[:])
	var got int64
	if file != nil {
		got, e = io.Copy(w, file)
	} else {
		got, e = emit1722(s, c, w)
	}
	if e != nil || got != n {
		return [32]byte{}, n, fmt.Errorf("payload changed %d/%d %v", got, n, e)
	}
	var tail [4]byte
	binary.BigEndian.PutUint32(tail[:], crc.Sum32())
	_, _ = sha.Write(tail[:])
	return [32]byte(sha.Sum(nil)), n + snapshotHeaderSize + 4, nil
}
func TestBacklogNativePortableSnapshotDigest1722(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	s.writeSnapCatalogs = true
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, count := range []int{512, 8192} {
		bucket := fmt.Sprintf("fixture-%d", count)
		ok(s.CreateBucket(bucket))
		for i := range count {
			key := fmt.Sprintf("dir/key-%05d", i)
			if i%31 == 0 {
				key += "<unicode-λ-&-\""
			}
			off := (i % 512) * 4096
			_, e = s.PutObject(bucket, key, src[off:off+4096], "application/octet-stream", nil)
			ok(e)
		}
		v, e := s.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "objects", Kind: "snapshot", Bucket: bucket}}}, nil)
		ok(e)
		id := v.Members[0].ID
		c, e := s.snapCatalogAt(id)
		ok(e)
		if c == nil {
			t.Fatal("catalog")
		}
		_, frame, e := s.readSnapshotFrame(id)
		ok(e)
		want := sha256.Sum256(frame)
		frameLen := len(frame)
		frame = nil
		for _, mode := range []string{"stock", "two-pass", "spool"} {
			for run := range 3 {
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := time.Now()
				var got [32]byte
				var size int64
				if mode == "stock" {
					_, b, e := s.readSnapshotFrame(id)
					ok(e)
					got = sha256.Sum256(b)
					size = int64(len(b))
				} else {
					got, size, e = digest1722(s, c, mode)
					ok(e)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&m1)
				if got != want || size != int64(frameLen) {
					t.Fatal("portable digest", count, mode, got, want, size, frameLen)
				}
				t.Logf("digest1722 count=%d mode=%s sample=%d bytes=%d elapsed_ns=%d total_alloc=%d mallocs=%d", count, mode, run, size, elapsed.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs)
			}
		}
		ok(s.ViewEnd(v.View, nil))
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
