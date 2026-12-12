//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type ma1961Traffic struct {
	io.Reader
	calls, bytes int64
}

func (r *ma1961Traffic) Read(p []byte) (int, error) {
	n, e := r.Reader.Read(p)
	r.calls++
	r.bytes += int64(n)
	return n, e
}
func ma1961OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1961CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1961OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1961VerifiedOrdinaryBundleWorkspace(t *testing.T) {
	corpus, e := os.ReadFile(os.Getenv("MA1961_CORPUS"))
	ma1961OK(t, e)
	for _, shape := range []string{"tiny-raw", "wide-raw", "mixed-compressed"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ma1961OK(t, e)
			defer s.Close()
			ma1961OK(t, s.CreateBucket("demo"))
			rows := 864
			if shape != "tiny-raw" {
				rows = 128
			}
			for i := range rows {
				size := 96 + i%17*31
				if shape != "tiny-raw" {
					size = (60 << 10) + i%13*101
				}
				from := (i * 94319) % (len(corpus) - size)
				obj := bytes.Clone(corpus[from : from+size])
				binary.LittleEndian.PutUint64(obj[:8], uint64(i))
				if shape == "mixed-compressed" && i%2 == 0 {
					for k := 8; k < len(obj); k++ {
						obj[k] = byte(65 + (k/64+i)%5)
					}
				}
				_, e = ma1961Put(s, "demo", fmt.Sprintf("obj-%05d", i), obj, "application/octet-stream", nil)
				ma1961OK(t, e)
			}
			entries, e := s.captureSnapshotEntries("demo", "")
			ma1961OK(t, e)
			id := newUUIDv7()
			ma1961OK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(18000, 0).UTC(), SourceBucket: "demo", Entries: entries}))
			file := filepath.Join(t.TempDir(), "valid.zs3b")
			export, e := s.exportBundleToPath(id, file, shape == "mixed-compressed")
			ma1961OK(t, e)
			if shape == "mixed-compressed" && export.CompressedRecords == 0 {
				t.Fatal("missing compressed control")
			}
			modes := []int{0, 1, 2, 3, 7}
			var ref BundleStats
			var digest [32]byte
			for _, mode := range modes {
				f, e := os.Open(file)
				ma1961OK(t, e)
				h := sha256.New()
				sink := bundleSink{chunk: func(sum [32]byte, b []byte) error {
					h.Write(sum[:])
					h.Write(b)
					return nil
				}}
				var receipt BundleStats
				if mode == 0 {
					receipt, e = readBundle(f, sink)
				} else {
					receipt, e = ma1961ReadBundle(f, sink, mode)
				}
				f.Close()
				ma1961OK(t, e)
				var d [32]byte
				h.Sum(d[:0])
				if mode == 0 {
					ref, digest = receipt, d
				} else if !reflect.DeepEqual(receipt, ref) || d != digest {
					t.Fatal("bundle receipt or observed payload changed", mode)
				}
			}
			for rep := range 5 {
				for step := range modes {
					mode := modes[(rep+step)%len(modes)]
					f, e := os.Open(file)
					ma1961OK(t, e)
					count := &ma1961Traffic{Reader: f}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma1961CPU(t)
					now := time.Now()
					var got BundleStats
					if mode == 0 {
						got, e = readBundle(count, bundleSink{})
					} else {
						got, e = ma1961ReadBundle(count, bundleSink{}, mode)
					}
					cpu := ma1961CPU(t) - c
					wall := time.Since(now)
					runtime.ReadMemStats(&b)
					f.Close()
					ma1961OK(t, e)
					if !reflect.DeepEqual(got, ref) {
						t.Fatal("bundle verification result changed", mode)
					}
					t.Logf("MA1961 row shape=%s mode=%d rep=%d objects=%d chunks=%d raw=%d deflate=%d bytes=%d source_calls=%d cpu_ns=%d wall_ns=%d alloc=%d", shape, mode, rep, rows, got.UniqueChunks, got.RawRecords, got.CompressedRecords, count.bytes, count.calls, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}

func ma1961Put(s *Store, bucket, key string, body []byte, contentType string, metadata map[string]string) (*objectEntry, error) {
	defer s.beginOp()()
	if err := s.HeadBucket(bucket); err != nil {
		return nil, err
	}
	ing, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if err != nil {
		return nil, err
	}
	return s.commitIngested(bucket, key, ing, contentType, metadata, putCondition{})
}
