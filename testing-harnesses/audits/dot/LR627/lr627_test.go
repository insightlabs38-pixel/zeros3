//go:build linux

package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"syscall"
	"testing"
	"time"
)

func lr627OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func lr627CPU(t *testing.T) int64 {
	var r syscall.Rusage
	lr627OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func lr627Put(s *Store, key string, data []byte) error {
	defer s.beginOp()()
	if e := s.HeadBucket("demo"); e != nil {
		return e
	}
	in, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
	if e != nil {
		return e
	}
	_, e = s.commitIngested("demo", key, in, "application/octet-stream", nil, putCondition{})
	return e
}
func TestLR627BoundedExactManifestFrames(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("LR627_CORPUS"))
	lr627OK(t, e)
	for _, shape := range []string{"copy-fanout", "copy-alternating", "tiny-distinct", "wide-distinct"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			lr627OK(t, e)
			defer s.Close()
			lr627OK(t, s.CreateBucket("demo"))
			if shape == "copy-fanout" || shape == "copy-alternating" {
				const size = 19 << 20
				var b []byte
				for len(b) < size {
					b = append(b, source[:min(size-len(b), len(source))]...)
				}
				lr627OK(t, lr627Put(s, "root", b))
				if shape == "copy-alternating" {
					for j := size / 3; j < size/3+(2<<20); j++ {
						b[j] ^= byte(41 + j%17)
					}
					lr627OK(t, lr627Put(s, "other", b))
				}
				for i := range 730 {
					key := "root"
					if shape == "copy-alternating" && i%2 == 1 {
						key = "other"
					}
					_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "demo", SrcKey: key, DstBucket: "demo", DstKey: fmt.Sprintf("copy-%05d", i)})
					lr627OK(t, e)
				}
			} else {
				objects := 640
				if shape == "wide-distinct" {
					objects = 48
				}
				for i := range objects {
					n := 160 + i%19*75
					if shape == "wide-distinct" {
						n = (512 << 10) + i*119
					}
					from := i * 94319 % (len(source) - n)
					b := bytes.Clone(source[from : from+n])
					binary.LittleEndian.PutUint64(b[:8], uint64(i))
					lr627OK(t, lr627Put(s, fmt.Sprintf("obj-%05d", i), b))
				}
			}
			entries, e := s.captureSnapshotEntries("demo", "")
			lr627OK(t, e)
			id := newUUIDv7()
			lr627OK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(18000, 0).UTC(), SourceBucket: "demo", Entries: entries}))
			var wire bytes.Buffer
			ex, e := s.exportBundle(id, &wire, true)
			lr627OK(t, e)
			got, e := readBundle(bytes.NewReader(wire.Bytes()), bundleSink{})
			lr627OK(t, e)
			if got.Manifests != ex.Manifests || got.BundleBytes != int64(wire.Len()) {
				t.Fatal("fixture was not the real verified archive")
			}
			data := wire.Bytes()
			hdr, e := parseBundleHeader(data[:bundleHeaderSize])
			lr627OK(t, e)
			off := bundleHeaderSize + int(hdr.descLen)
			ends := []int{off}
			for i := uint32(0); i < hdr.manifests; i++ {
				if off+bundleManifestHdr > len(data) {
					t.Fatal("unreadable ordinary manifest bounds")
				}
				size := int(binary.BigEndian.Uint32(data[off+68:]))
				off += bundleManifestHdr + size
				if off > len(data) {
					t.Fatal("unreadable ordinary manifest bytes")
				}
				ends = append(ends, off)
			}
			meta := ends[len(ends)-1] - ends[0]
			var fs syscall.Statfs_t
			lr627OK(t, syscall.Statfs(os.TempDir(), &fs))
			if fs.Type != 0xef53 {
				t.Fatal("physical archive control requires ext4-family filesystem", fs.Type)
			}
			stockFile, e := os.CreateTemp(t.TempDir(), "stock-zs3b-*")
			lr627OK(t, e)
			_, e = stockFile.Write(data)
			lr627OK(t, e)
			lr627OK(t, stockFile.Sync())
			lr627OK(t, stockFile.Close())
			stockAllocated := allocatedBytes(stockFile.Name())
			for _, policy := range []struct {
				limit, level int
				kind         string
			}{
				{512 << 10, 6, "meta512K-6"}, {0, 6, "outer6"},
			} {
				c := lr627CPU(t)
				var bins []lr627Block
				if policy.limit == 0 {
					bins = append(bins, lr627BuildBlock(t, data, policy.level, false))
				} else {
					for i := 0; i < len(ends)-1; {
						j := i + 1
						for j+1 < len(ends) && ends[j+1]-ends[i] <= policy.limit {
							j++
						}
						bins = append(bins, lr627BuildBlock(t, data[ends[i]:ends[j]], policy.level, true))
						i = j
					}
				}
				encodeCPU := lr627CPU(t) - c
				var model bytes.Buffer
				if policy.limit > 0 {
					var header [32]byte
					copy(header[:8], []byte("ZBMX1"))
					binary.LittleEndian.PutUint64(header[8:16], uint64(ends[0]))
					binary.LittleEndian.PutUint64(header[16:24], uint64(len(data)-ends[len(ends)-1]))
					binary.LittleEndian.PutUint32(header[24:28], uint32(len(bins)))
					model.Write(header[:])
					model.Write(data[:ends[0]])
				}
				var largest, used int
				for _, b := range bins {
					if b.deflated {
						used++
					}
					largest = max(largest, b.logical)
					if policy.limit > 0 {
						var hdr [8]byte // charge encoded and original length fields
						stored := uint32(len(b.stored))
						if b.deflated {
							stored |= 1 << 31
						}
						binary.LittleEndian.PutUint32(hdr[:4], stored)
						binary.LittleEndian.PutUint32(hdr[4:], uint32(b.logical))
						model.Write(hdr[:])
					}
					model.Write(b.stored)
				}
				if policy.limit > 0 {
					model.Write(data[ends[len(ends)-1]:])
				}
				file, e := os.CreateTemp(t.TempDir(), "model-*")
				lr627OK(t, e)
				_, e = file.Write(model.Bytes())
				lr627OK(t, e)
				lr627OK(t, file.Sync())
				lr627OK(t, file.Close())
				encoded, e := os.ReadFile(file.Name())
				lr627OK(t, e)
				c = lr627CPU(t)
				restored := lr627Restore(t, encoded, policy.limit == 0, len(data))
				decodeCPU := lr627CPU(t) - c
				if !bytes.Equal(restored, data) {
					t.Fatal("archive did not reconstruct byte-for-byte")
				}
				verified, e := readBundle(bytes.NewReader(restored), bundleSink{})
				lr627OK(t, e)
				if verified.BundleBytes != int64(len(data)) || verified.Manifests != ex.Manifests {
					t.Fatal("ordinary complete verifier differed")
				}
				t.Logf("LR627 row shape=%s mode=%s archive=%d stock_allocated=%d metadata=%d stored=%d allocated=%d blocks=%d used=%d largest=%d encode_cpu_ns=%d decode_cpu_ns=%d", shape, policy.kind, len(data), stockAllocated, meta, model.Len(), allocatedBytes(file.Name()), len(bins), used, largest, encodeCPU, decodeCPU)
			}
		})
	}
}

type lr627Block struct {
	stored   []byte
	logical  int
	deflated bool
}

func lr627BuildBlock(t *testing.T, raw []byte, level int, conditional bool) lr627Block {
	var b bytes.Buffer
	w, e := zlib.NewWriterLevel(&b, level)
	lr627OK(t, e)
	_, e = w.Write(raw)
	lr627OK(t, e)
	lr627OK(t, w.Close())
	if conditional && b.Len()+max(16, len(raw)/20) >= len(raw) {
		return lr627Block{raw, len(raw), false}
	}
	return lr627Block{b.Bytes(), len(raw), true}
}

// This is deliberately a private research framing, not a ZeroS3
// wire format or a replacement for the ordinary bundle verifier.
func lr627Restore(t *testing.T, b []byte, outer bool, total int) []byte {
	t.Helper()
	var out bytes.Buffer
	inflate := func(stored []byte, n int) {
		r, e := zlib.NewReader(bytes.NewReader(stored))
		lr627OK(t, e)
		got, e := io.Copy(&out, io.LimitReader(r, int64(n)+1))
		lr627OK(t, e)
		lr627OK(t, r.Close())
		if got != int64(n) {
			t.Fatal("unexpected reconstructed block size")
		}
	}
	if outer {
		inflate(b, total)
		return out.Bytes()
	}
	if len(b) < 32 || string(b[:5]) != "ZBMX1" {
		t.Fatal("experimental header changed")
	}
	prefix := binary.LittleEndian.Uint64(b[8:16])
	tail := binary.LittleEndian.Uint64(b[16:24])
	nb := binary.LittleEndian.Uint32(b[24:28])
	if prefix > uint64(len(b)-32) || tail > uint64(len(b)-32)-prefix || nb > uint32((len(b)-32)/8) {
		t.Fatal("framed fixture bounds changed")
	}
	p, end := 32+int(prefix), len(b)-int(tail)
	out.Write(b[32:p])
	for i := uint32(0); i < nb; i++ {
		if p > end-8 {
			t.Fatal("block header outside framed bytes")
		}
		tag := binary.LittleEndian.Uint32(b[p:])
		n := int(binary.LittleEndian.Uint32(b[p+4:]))
		used := int(tag & ((1 << 31) - 1))
		p += 8
		if n < 1 || n > total-out.Len() || used < 1 || used > end-p {
			t.Fatal("block outside framed bytes")
		}
		if tag>>31 != 0 {
			inflate(b[p:p+used], n)
		} else {
			if used != n {
				t.Fatal("raw block size changed")
			}
			out.Write(b[p : p+used])
		}
		p += used
	}
	if p != end {
		t.Fatal("framing did not consume all blocks")
	}
	out.Write(b[end:])
	if out.Len() != total {
		t.Fatal("framed archive size changed")
	}
	return out.Bytes()
}
