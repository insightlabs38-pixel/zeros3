//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1963OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma1963CPU(t *testing.T) int64 {
	var r syscall.Rusage
	ma1963OK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA1963ValidatedManifestExportReuse(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("MA1963_CORPUS"))
	ma1963OK(t, e)
	for _, lane := range []string{"small-metadata", "wide-manifests"} {
		t.Run(lane, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ma1963OK(t, e)
			defer s.Close()
			ma1963OK(t, s.CreateBucket("demo"))
			objects, size := 612, 272
			if lane == "wide-manifests" {
				objects, size = 23, 512<<10
			}
			snapshot := func() string {
				entries, e := s.captureSnapshotEntries("demo", "")
				ma1963OK(t, e)
				id := newUUIDv7()
				ma1963OK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Unix(18000, 0).UTC(), SourceBucket: "demo", Entries: entries}))
				return id
			}
			for i := range objects {
				offset := i * 57469 % (len(source) - size)
				body := bytes.Clone(source[offset : offset+size])
				binary.LittleEndian.PutUint64(body[:8], uint64(i))
				_, e := ma1963Put(s, "demo", fmt.Sprintf("obj-%05d", i), body, "application/octet-stream", nil)
				ma1963OK(t, e)
			}
			base := snapshot()
			for i := 0; i < objects; i += 4 {
				offset := i * 57469 % (len(source) - size)
				body := bytes.Clone(source[offset : offset+size])
				binary.LittleEndian.PutUint64(body[:8], uint64(43493+i))
				_, e := ma1963Put(s, "demo", fmt.Sprintf("obj-%05d", i), body, "application/octet-stream", nil)
				ma1963OK(t, e)
			}
			target := snapshot()
			for _, shape := range []string{"full", "delta", "changes-only"} {
				t.Run(shape, func(t *testing.T) {
					modes := []int{0, 1, 2, 3}
					write := func(w io.Writer, mode int) (BundleStats, error) {
						if shape == "full" {
							if mode == 0 {
								return s.exportBundle(target, w, false)
							}
							return s.ma1963Export(target, w, false, mode)
						}
						if mode == 0 {
							return s.exportDeltaMode(base, target, w, false, shape == "changes-only")
						}
						return s.ma1963Delta(base, target, w, false, shape == "changes-only", mode)
					}
					var ref BundleStats
					var refSHA [32]byte
					for _, mode := range modes {
						h := sha256.New()
						r, e := write(h, mode)
						ma1963OK(t, e)
						var sha [32]byte
						h.Sum(sha[:0])
						if mode == 0 {
							ref, refSHA = r, sha
						} else if !reflect.DeepEqual(ref, r) || refSHA != sha {
							t.Fatal("bundle verifiable bytes differ", mode)
						}
					}
					for rep := range 4 {
						for step := range modes {
							mode := modes[(rep+step)%len(modes)]
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							c := ma1963CPU(t)
							now := time.Now()
							got, e := write(io.Discard, mode)
							cpu := ma1963CPU(t) - c
							wall := time.Since(now)
							runtime.ReadMemStats(&b)
							ma1963OK(t, e)
							if !reflect.DeepEqual(got, ref) {
								t.Fatal("exports differ", mode)
							}
							t.Logf("MA1963 row lane=%s shape=%s mode=%d rep=%d objects=%d manifests=%d bytes=%d cpu_ns=%d wall_ns=%d alloc=%d", lane, shape, mode, rep, objects, got.Manifests, got.BundleBytes, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
						}
					}
				})
			}
		})
	}
}

func ma1963Put(s *Store, bucket, key string, body []byte, contentType string, metadata map[string]string) (*objectEntry, error) {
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
