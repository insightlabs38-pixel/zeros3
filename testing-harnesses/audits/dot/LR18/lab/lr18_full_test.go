package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func lr18GenerateBody(size int, seed uint64) []byte {
	b := make([]byte, size)
	x := seed + 47
	for i := range b {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		b[i] = byte(x)
		if i%113 < 50 {
			b[i] = byte(i % 97)
		}
	}
	return b
}
func lr18SeedWire(t *testing.T, root, label string, binary bool) {
	t.Helper()
	dir := filepath.Join(root, label+"-store")
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = binary
	if binary {
		if e = s.ensureFeature(manifestBinFeature); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.CreateBucket("data"); e != nil {
		t.Fatal(e)
	}
	for i := range 2 {
		body := lr18GenerateBody(24<<20, uint64(i+1811))
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.commitIngested("data", fmt.Sprintf("source/%02d", i), ing, "application/octet-stream", nil, putCondition{}); e != nil {
			t.Fatal(e)
		}
	}
	for i := range 320 {
		req := CopyObjectRequest{SrcBucket: "data", SrcKey: fmt.Sprintf("source/%02d", i%2), DstBucket: "data", DstKey: fmt.Sprintf("objects/set-%03d/archive-%05d", i%13, i)}
		if _, _, e = s.CopyObject(req); e != nil {
			t.Fatal(e)
		}
	}
	entries, e := s.captureSnapshotEntries("data", "")
	if e != nil {
		t.Fatal(e)
	}
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: "10000000-0000-7000-8000-000000000050", CreatedAt: time.Unix(1770000000, 0).UTC(), SourceBucket: "data", Entries: entries}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	out := filepath.Join(root, label+"-wire")
	if _, e = s.exportBundleToPath(d.SnapshotID, out, false); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	var onDisk, logical int64
	var files int
	e = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, e := entry.Info()
		if e != nil {
			return e
		}
		files++
		logical += info.Size()
		if raw, ok := info.Sys().(*syscall.Stat_t); ok {
			onDisk += raw.Blocks * 512
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	fmt.Printf("STORE %s %d %d %d\n", label, logical, onDisk, files)
}
func TestLR18MakeWires(t *testing.T) {
	root := os.Getenv("LR18_NATIVE_WIRES")
	if root == "" || os.Getenv("LR18_GENERATE") != "yes" {
		t.Skip("explicit fresh output path required")
	}
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal(e)
	}
	lr18SeedWire(t, root, "writer-json", false)
	lr18SeedWire(t, root, "writer-binary", true)
}
func lr18FullPath(a string) string {
	if a == "writer-json" || a == "writer-binary" {
		return filepath.Join(os.Getenv("LR18_NATIVE_WIRES"), a+"-wire")
	}
	return filepath.Join(os.Getenv("LR18_WIRES"), a+"-full-false")
}

var lr18FullCases = []string{"catalog", "wide", "writer-json", "writer-binary"}

func TestLR18FullProof(t *testing.T) {
	if os.Getenv("LR18_WIRES") == "" || os.Getenv("LR18_NATIVE_WIRES") == "" {
		t.Skip("use fixed native wire artifacts")
	}
	for _, a := range lr18FullCases {
		t.Run(a, func(t *testing.T) {
			f, e := os.Open(lr18FullPath(a))
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			h := sha256.New()
			count, bin := 0, 0
			var meta int64
			st, e := readBundle(io.TeeReader(f, h), bundleSink{manifest: func(_ string, data []byte) error {
				count++
				meta += int64(len(data))
				if bytes.HasPrefix(data, []byte(manifestBinMagic)) {
					bin++
				}
				return nil
			}})
			if e != nil {
				t.Fatal(e)
			}
			if a == "writer-binary" && bin != count || a == "writer-json" && bin != 0 {
				t.Fatal("fixture format not as intended")
			}
			stats, e := json.Marshal(st)
			if e != nil {
				t.Fatal(e)
			}
			fmt.Printf("LR18WIRE %s %x %x %d %d %d %d %d\n", a, h.Sum(nil), sha256.Sum256(stats), st.BundleBytes, st.ChunkOccurrences, bin, count, meta)
		})
	}
}
func BenchmarkLR18Full(b *testing.B) {
	if os.Getenv("LR18_WIRES") == "" || os.Getenv("LR18_NATIVE_WIRES") == "" {
		b.Skip("use fixed native wire artifacts")
	}
	for _, a := range lr18FullCases {
		b.Run(a, func(b *testing.B) {
			f, e := os.Open(lr18FullPath(a))
			if e != nil {
				b.Fatal(e)
			}
			defer f.Close()
			info, e := f.Stat()
			if e != nil {
				b.Fatal(e)
			}
			b.ReportAllocs()
			b.SetBytes(info.Size())
			for b.Loop() {
				if _, e = f.Seek(0, io.SeekStart); e != nil {
					b.Fatal(e)
				}
				if _, e = readBundle(f, bundleSink{}); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
