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

func lr624OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func lr624CPU(t *testing.T) int64 {
	var r syscall.Rusage
	lr624OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func lr624Put(s *Store, key string, data []byte) error {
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
func TestLR624ExactBundleManifestStorageOpportunity(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("LR624_CORPUS"))
	lr624OK(t, e)
	for _, shape := range []string{"copy-fanout", "tiny-distinct", "wide-distinct"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			lr624OK(t, e)
			defer s.Close()
			lr624OK(t, s.CreateBucket("demo"))
			if shape == "copy-fanout" {
				const size = 19 << 20
				var b []byte
				for len(b) < size {
					b = append(b, source[:min(size-len(b), len(source))]...)
				}
				lr624OK(t, lr624Put(s, "root", b))
				for i := range 730 {
					_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "demo", SrcKey: "root", DstBucket: "demo", DstKey: fmt.Sprintf("copy-%05d", i)})
					lr624OK(t, e)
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
					lr624OK(t, lr624Put(s, fmt.Sprintf("obj-%05d", i), b))
				}
			}
			entries, e := s.captureSnapshotEntries("demo", "")
			lr624OK(t, e)
			id := newUUIDv7()
			lr624OK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(18000, 0).UTC(), SourceBucket: "demo", Entries: entries}))
			var wire bytes.Buffer
			ex, e := s.exportBundle(id, &wire, true)
			lr624OK(t, e)
			got, e := readBundle(bytes.NewReader(wire.Bytes()), bundleSink{})
			lr624OK(t, e)
			if got.Manifests != ex.Manifests || got.BundleBytes != int64(wire.Len()) {
				t.Fatal("fixture was not the real verified archive")
			}
			data := wire.Bytes()
			hdr, e := parseBundleHeader(data[:bundleHeaderSize])
			lr624OK(t, e)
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
			for _, policy := range []struct {
				group, level int
				kind         string
			}{
				{1, 1, "one"}, {32, 1, "group32"}, {128, 1, "group128"}, {int(hdr.manifests), 1, "all1"}, {int(hdr.manifests), 6, "all6"},
			} {
				var packed bytes.Buffer
				zw, e := zlib.NewWriterLevel(&packed, policy.level)
				lr624OK(t, e)
				total, groups, encodeCPU, decodeCPU := 0, 0, int64(0), int64(0)
				for i := 0; i < len(ends)-1; i += policy.group {
					raw := data[ends[i]:ends[min(i+policy.group, len(ends)-1)]]
					packed.Reset()
					zw.Reset(&packed)
					c := lr624CPU(t)
					_, e = zw.Write(raw)
					lr624OK(t, e)
					lr624OK(t, zw.Close())
					encodeCPU += lr624CPU(t) - c
					groups++
					total += packed.Len() + 8 // stored and logical size per block
					c = lr624CPU(t)
					zr, e := zlib.NewReader(bytes.NewReader(packed.Bytes()))
					lr624OK(t, e)
					exact, e := io.ReadAll(io.LimitReader(zr, int64(len(raw))+1))
					lr624OK(t, e)
					lr624OK(t, zr.Close())
					decodeCPU += lr624CPU(t) - c
					if !bytes.Equal(exact, raw) {
						t.Fatal("manifest bytes did not reconstruct")
					}
				}
				t.Logf("LR624 row shape=%s mode=%s manifests=%d archive=%d metadata=%d stored_metadata=%d modeled_archive=%d groups=%d encode_cpu_ns=%d decode_cpu_ns=%d", shape, policy.kind, hdr.manifests, len(data), meta, total, len(data)-meta+total+32, groups, encodeCPU, decodeCPU)
			}
			var outer bytes.Buffer
			z, e := zlib.NewWriterLevel(&outer, 1)
			lr624OK(t, e)
			_, e = z.Write(data)
			lr624OK(t, e)
			lr624OK(t, z.Close())
			zr, e := zlib.NewReader(bytes.NewReader(outer.Bytes()))
			lr624OK(t, e)
			exact, e := io.ReadAll(zr)
			lr624OK(t, e)
			lr624OK(t, zr.Close())
			if !bytes.Equal(exact, data) {
				t.Fatal("outer wrapper changed archive bytes")
			}
			t.Logf("LR624 outer shape=%s bytes=%d compressed=%d", shape, len(data), outer.Len())
		})
	}
}
