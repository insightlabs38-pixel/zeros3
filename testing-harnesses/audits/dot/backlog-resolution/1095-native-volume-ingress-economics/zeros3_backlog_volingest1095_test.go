package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogVolIngest1095(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1095_ROOT")
	root := filepath.Join(w, "ext94/exact-image-cache")
	type fixture struct {
		name string
		size int64
		geom int
		sha  string
	}
	fixtures := []fixture{{"imageA", 96 << 20, 4096, "4a776fc04c94d49afdbd211d4812a02dc6ad2f3c993e5e3f0adc22bf57791896"}, {"imageA", 96 << 20, 65536, "4a776fc04c94d49afdbd211d4812a02dc6ad2f3c993e5e3f0adc22bf57791896"}, {"imageB", 96 << 20, 4096, "9ebd05b26b2c45c15b38a242930f82958255c654f7b7c721ba79267bc001f858"}, {"compressed-control", 8 << 20, 4096, ""}}
	old := directPackCompress
	defer func() { directPackCompress = old }()
	measure := func(dir string) int64 {
		var n int64
		if e := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				f, e := d.Info()
				if e != nil {
					return e
				}
				n += f.Size()
			}
			return nil
		}); e != nil {
			t.Fatal(e)
		}
		return n
	}
	for _, f := range fixtures {
		for _, compress := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s-%d-%t", f.name, f.geom, compress), func(t *testing.T) {
				directPackCompress = compress
				var src io.Reader
				var closers []io.Closer
				var expectedSHA = f.sha
				if f.name == "compressed-control" {
					file, e := os.Open("/tmp/zs-oci1057-corpus/a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7.gz")
					if e != nil {
						t.Fatal(e)
					}
					defer file.Close()
					h := sha256.New()
					if n, e := io.Copy(h, io.NewSectionReader(file, 0, f.size)); e != nil || n != f.size {
						t.Fatal(e, n)
					}
					expectedSHA = fmt.Sprintf("%x", h.Sum(nil))
					src = io.NewSectionReader(file, 0, f.size)
				} else {
					file, e := os.Open(filepath.Join(root, f.name+".ext4.gz"))
					if e != nil {
						t.Fatal(e)
					}
					gz, e := gzip.NewReader(file)
					if e != nil {
						t.Fatal(e)
					}
					closers = append(closers, gz, file)
					src = gz
				}
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() {
					if s != nil {
						s.Close()
					}
				}()
				h := sha256.New()
				tee := io.TeeReader(src, h)
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				r, e := s.VolumeImport(tee, f.size, VolumeGeometry{Block: f.geom})
				if e != nil {
					t.Fatal(e)
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&b)
				var end [1]byte
				n, e := tee.Read(end[:])
				if n != 0 || e != io.EOF || fmt.Sprintf("%x", h.Sum(nil)) != expectedSHA {
					t.Fatal("input", n, e)
				}
				for _, c := range closers {
					c.Close()
				}
				// Independent source range oracle outside measured native ingest time.
				var oracle io.Reader
				var oc []io.Closer
				if f.name == "compressed-control" {
					file, e := os.Open("/tmp/zs-oci1057-corpus/a77ffc89b04d40ee726adf82bcd567d10582fca827895f83b20bda61043c4ae7.gz")
					if e != nil {
						t.Fatal(e)
					}
					oc = append(oc, file)
					oracle = io.NewSectionReader(file, 0, f.size)
				} else {
					file, e := os.Open(filepath.Join(root, f.name+".ext4.gz"))
					if e != nil {
						t.Fatal(e)
					}
					gz, e := gzip.NewReader(file)
					if e != nil {
						t.Fatal(e)
					}
					oc = append(oc, gz, file)
					oracle = gz
				}
				var wantRanges [24][]byte
				pos := int64(0)
				for j := range wantRanges {
					off := int64(j) * (f.size - 4096) / 23
					if _, e := io.CopyN(io.Discard, oracle, off-pos); e != nil {
						t.Fatal(e)
					}
					wantRanges[j] = make([]byte, 4096)
					if _, e := io.ReadFull(oracle, wantRanges[j]); e != nil {
						t.Fatal(e)
					}
					pos = off + 4096
				}
				for _, c := range oc {
					c.Close()
				}

				s.Close()
				s = nil
				if _, e = compactStore(dir, defaultCompactOptions()); e != nil {
					t.Fatal(e)
				}
				settled := measure(dir)
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				verify := func() (time.Duration, int64) {
					at := time.Now()
					sum, rr, e := s.VolumeDigest(r.Volume, r.Gen)
					wall := time.Since(at)
					if e != nil || rr.Commitment() != r.Commitment() || fmt.Sprintf("%x", sum) != expectedSHA {
						t.Fatal("full digest", e)
					}
					reader, e := s.VolumeOpenReader(r.Volume, r.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer reader.Close()
					b := make([]byte, 4096)
					var elapsed int64
					for j := 0; j < 24; j++ {
						off := int64(j) * (f.size - 4096) / 23
						at = time.Now()
						n, e := reader.ReadAt(b, off)
						elapsed += time.Since(at).Nanoseconds()
						if e != nil || n != len(b) || !bytes.Equal(b, wantRanges[j]) {
							t.Fatal("selected", n, e)
						}
					}
					return wall, elapsed
				}
				full, ranges := verify()
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("deep", v, e)
				}
				t.Logf("volingest1095 fixture=%s geom=%d compress=%t settled=%d stage_ns=%d stage_alloc=%d full_read_ns=%d range_24_ns=%d", f.name, f.geom, compress, settled, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, full.Nanoseconds(), ranges)
				if !compress {
					s.Close()
					s = nil
					at = time.Now()
					rp, e := repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, KeepUnchanged: true, MinBenefit: .01})
					if e != nil {
						t.Fatal(e)
					}
					repackTime := time.Since(at)
					physical := measure(dir)
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					full, ranges = verify()
					v, e = s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("repack deep", v, e)
					}
					t.Logf("volingest1095 repack fixture=%s geom=%d settled=%d repack_ns=%d read_bytes=%d written_bytes=%d full_read_ns=%d range_24_ns=%d", f.name, f.geom, physical, repackTime.Nanoseconds(), rp.BytesRead, rp.BytesWritten, full.Nanoseconds(), ranges)
				}
			})
		}
	}
}
