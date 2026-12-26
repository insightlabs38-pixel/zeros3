package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func row1732(b []byte, key string, r *snapRow) []byte {
	b = append(b, "{\"key\":"...)
	b = appendSnapJSONString(b, key)
	b = append(b, ",\"manifest_uuid\":\""...)
	b = nsAppendUUID(b, r.man[:])
	b = append(b, '"')
	b = append(b, ",\"manifest_sha256\":\""...)
	at := len(b)
	b = append(b, make([]byte, 64)...)
	hex.Encode(b[at:], r.sha[:])
	b = append(b, '"')
	b = append(b, ",\"size\":"...)
	b = strconv.AppendInt(b, r.size, 10)
	b = append(b, ",\"etag\":"...)
	b = appendSnapJSONString(b, r.etag)
	b = append(b, ",\"content_type\":"...)
	b = appendSnapJSONString(b, r.ctype)
	return append(b, '}')
}
func rowLen1732(key string, r *snapRow, scratch []byte) int {
	q := func(s string) int {
		if snapJSONPlain([]byte(s)) {
			return len(s) + 2
		}
		return len(appendSnapJSONString(scratch[:0], s))
	}
	var num [24]byte
	const fixed = len("{\"key\":") + len(",\"manifest_uuid\":") + len(",\"manifest_sha256\":") + len(",\"size\":") + len(",\"etag\":") + len(",\"content_type\":") + 1
	return fixed + q(key) + 38 + 66 + len(strconv.AppendInt(num[:0], r.size, 10)) + q(r.etag) + q(r.ctype)
}
func count1732(s *Store, c *snapCatalog) (int64, error) {
	h := c.head()
	h.Entries = []snapshotEntryV1{}
	head, e := appendSnapshotJSON(nil, h)
	if e != nil {
		return 0, e
	}
	n := int64(len(head))
	first := true
	scratch := make([]byte, 0, 512)
	e = s.snapRows(c, func(k string, r *snapRow) error {
		if !first {
			n++
		}
		first = false
		n += int64(rowLen1732(k, r, scratch))
		if n > maxSnapshotPayload {
			return fmt.Errorf("payload limit")
		}
		return nil
	})
	return n, e
}
func emit1732(s *Store, c *snapCatalog, w io.Writer) (int64, error) {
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
		scratch = row1732(scratch, k, r)
		return write(scratch)
	})
	if e != nil {
		return n, e
	}
	e = write([]byte("]}"))
	return n, e
}
func directBuffer1732(s *Store, c *snapCatalog) ([32]byte, int64, error) {
	h := c.head()
	h.Entries = []snapshotEntryV1{}
	head, e := appendSnapshotJSON(nil, h)
	if e != nil {
		return [32]byte{}, 0, e
	}
	capHint := min(int64(maxSnapshotPayload)+snapshotHeaderSize+4, c.objects*320+1024)
	frame := make([]byte, snapshotHeaderSize, int(capHint))
	frame = append(frame, head[:len(head)-2]...)
	first := true
	e = s.snapRows(c, func(k string, r *snapRow) error {
		if !first {
			frame = append(frame, ',')
		}
		first = false
		frame = row1732(frame, k, r)
		if len(frame)-snapshotHeaderSize > maxSnapshotPayload-2 {
			return fmt.Errorf("payload limit")
		}
		return nil
	})
	if e != nil {
		return [32]byte{}, 0, e
	}
	frame = append(frame, ']', '}')
	copy(frame[:4], snapshotMagic)
	binary.BigEndian.PutUint16(frame[4:6], snapshotFormatVersion)
	binary.BigEndian.PutUint32(frame[6:10], uint32(len(frame)-snapshotHeaderSize))
	frame = binary.BigEndian.AppendUint32(frame, crc32.Checksum(frame, castagnoliTable))
	return sha256.Sum256(frame), int64(len(frame)), nil
}

func digest1732(s *Store, c *snapCatalog, mode string) ([32]byte, int64, error) {
	if mode == "direct-buffer" || mode == "adaptive" && c.objects*320+1024 <= 4<<20 {
		return directBuffer1732(s, c)
	}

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
		n, e = emit1732(s, c, bw)
		if e == nil {
			e = bw.Flush()
		}
		if e == nil {
			_, e = file.Seek(0, io.SeekStart)
		}
	} else {
		n, e = count1732(s, c)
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
		got, e = emit1732(s, c, w)
	}
	if e != nil || got != n {
		return [32]byte{}, n, fmt.Errorf("payload changed %d/%d %v", got, n, e)
	}
	var tail [4]byte
	binary.BigEndian.PutUint32(tail[:], crc.Sum32())
	_, _ = sha.Write(tail[:])
	return [32]byte(sha.Sum(nil)), n + snapshotHeaderSize + 4, nil
}
func TestBacklogNativePortableSnapshotDigest1732(t *testing.T) {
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
	for _, count := range []int{512, 8192, 32768} {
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
		for _, mode := range []string{"stock", "two-pass", "direct-buffer", "adaptive"} {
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
					got, size, e = digest1732(s, c, mode)
					ok(e)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&m1)
				if got != want || size != int64(frameLen) {
					t.Fatal("portable digest", count, mode, got, want, size, frameLen)
				}
				t.Logf("digest1732 count=%d mode=%s sample=%d bytes=%d elapsed_ns=%d total_alloc=%d mallocs=%d", count, mode, run, size, elapsed.Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs)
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
