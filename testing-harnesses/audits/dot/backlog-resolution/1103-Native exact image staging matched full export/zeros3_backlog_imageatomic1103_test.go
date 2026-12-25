package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

const size1103 = 96 << 20

func TestBacklogImageOverlay1103(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1103_ROOT")
	expected := map[string]string{}
	hashfile, e := os.ReadFile(filepath.Join(w, "ext94/exact-image-cache/verified-source-sha256.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for _, line := range bytes.Split(hashfile, []byte("\n")) {
		var h, fn string
		if _, e = fmt.Sscan(string(line), &h, &fn); e == nil {
			expected[filepath.Base(fn)] = h
		}
	}
	image := func(name string) (*os.File, *gzip.Reader) {
		f, e := os.Open(filepath.Join(w, "ext94/exact-image-cache", name+".ext4.gz"))
		if e != nil {
			t.Fatal(e)
		}
		gz, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		return f, gz
	}
	check := func(name string, h []byte) {
		if fmt.Sprintf("%x", h) != expected[name+".ext4"] {
			t.Fatalf("original %s digest %x expected %s", name, h, expected[name+".ext4"])
		}
	}
	for _, geom := range []int{4096} {
		t.Run(fmt.Sprint(geom), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(filepath.Join(dir, "store"))
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			f, gz := image("imageA")
			h := sha256.New()
			base, e := s.VolumeImport(io.TeeReader(gz, h), size1103, VolumeGeometry{Block: geom})
			if e != nil {
				t.Fatal(e)
			}
			var end [1]byte
			if n, e := gz.Read(end[:]); n != 0 || e != io.EOF {
				t.Fatal("image end", n, e)
			}
			gz.Close()
			f.Close()
			check("imageA", h.Sum(nil))
			out := filepath.Join(dir, "overlay.ext4")
			at := time.Now()
			_, written, e := s.VolumeExportRaw(base.Volume, base.Gen, out)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("imageoverlay1103 geom=%d base_export_bytes=%d base_export_ns=%d", geom, written, time.Since(at).Nanoseconds())
			if e != nil {
				t.Fatal(e)
			}
			for _, name := range []string{"a1", "a2", "a3", "imageB"} {
				old, e := s.VolumeOpenReader(base.Volume, base.Gen)
				if e != nil {
					t.Fatal(e)
				}
				writer, e := s.VolumeOpenWriter(base.Volume, base.Gen)
				if e != nil {
					t.Fatal(e)
				}
				f, gz := image(name)
				h := sha256.New()
				a, b := make([]byte, 1<<20), make([]byte, 1<<20)
				changes := 0
				for off := int64(0); off < size1103; off += int64(len(a)) {
					if n, e := old.ReadAt(a, off); e != nil || n != len(a) {
						t.Fatal("native prior", n, e)
					}
					if _, e = io.ReadFull(gz, b); e != nil {
						t.Fatal(e)
					}
					h.Write(b)
					for j := 0; j < len(a); j += geom {
						if !bytes.Equal(a[j:j+geom], b[j:j+geom]) {
							n, e := writer.WriteAt(b[j:j+geom], off+int64(j))
							if e != nil || n != geom {
								t.Fatal("target stage", n, e)
							}
							changes++
						}
					}
				}
				if n, e := gz.Read(end[:]); n != 0 || e != io.EOF {
					t.Fatal("target image end", n, e)
				}
				gz.Close()
				f.Close()
				check(name, h.Sum(nil))
				target, e := writer.Commit()
				if e != nil {
					t.Fatal(e)
				}
				writer.Close()
				now, e := s.VolumeOpenReader(target.Volume, target.Gen)
				if e != nil {
					t.Fatal(e)
				}
				at = time.Now()
				spans, nwin, eligible, e := diff678Overlay(now, old)
				fast := time.Since(at)
				if e != nil {
					t.Fatal(e)
				}
				at = time.Now()
				stock, sw, e := diff678Stock(now, old)
				slow := time.Since(at)
				if e != nil || !reflect.DeepEqual(spans, stock) {
					t.Fatal("native map ranges differ", e, len(spans), len(stock))
				}
				// Compare native full sparse export and exact checked staged update.
				full := filepath.Join(dir, "full.raw")
				at = time.Now()
				_, fullBytes, e := s.VolumeExportRaw(target.Volume, target.Gen, full)
				if e != nil {
					t.Fatal(e)
				}
				fullTime := time.Since(at)
				at = time.Now()
				ff, e := os.Open(full)
				if e != nil {
					t.Fatal(e)
				}
				h = sha256.New()
				if _, e = io.Copy(h, ff); e != nil {
					t.Fatal(e)
				}
				ff.Close()
				check(name, h.Sum(nil))
				fullVerify := time.Since(at)
				if e = os.Remove(full); e != nil {
					t.Fatal(e)
				}
				stage := filepath.Join(dir, "stage.raw")
				previous, e := os.Open(out)
				if e != nil {
					t.Fatal(e)
				}
				at = time.Now()
				cmd := exec.Command("cp", "--reflink=always", "--sparse=always", "--", out, stage)
				cloneMode := "reflink"
				if e = cmd.Run(); e != nil {
					cloneMode = "sparse-copy"
					os.Remove(stage)
					cmd = exec.Command("cp", "--reflink=never", "--sparse=always", "--", out, stage)
					if b, e := cmd.CombinedOutput(); e != nil {
						t.Fatalf("stage clone %s %v", b, e)
					}
				}
				cloneTime := time.Since(at)
				raw, e := os.OpenFile(stage, os.O_RDWR, 0600)
				if e != nil {
					t.Fatal(e)
				}
				at = time.Now()
				var updated int64
				for _, r := range spans {
					lo, hi := int64(r.lo)*int64(geom), min(int64(r.hi)*int64(geom), int64(size1103))
					for lo < hi {
						n := int(min(hi-lo, int64(len(a))))
						if got, e := now.ReadAt(a[:n], lo); e != nil || got != n {
							t.Fatal("incremental read", got, e)
						}
						if got, e := raw.WriteAt(a[:n], lo); e != nil || got != n {
							t.Fatal("incremental stage", got, e)
						}
						updated += int64(n)
						lo += int64(n)
					}
				}
				if e = raw.Sync(); e != nil {
					t.Fatal(e)
				}
				apply := time.Since(at)
				now.Close()
				old.Close()
				at = time.Now()
				h = sha256.New()
				if _, e = io.Copy(h, io.NewSectionReader(raw, 0, size1103)); e != nil {
					t.Fatal(e)
				}
				check(name, h.Sum(nil))
				verify := time.Since(at)
				if e = raw.Close(); e != nil {
					t.Fatal(e)
				}
				at = time.Now()
				if e = os.Rename(stage, out); e != nil {
					t.Fatal(e)
				}
				if e = syncDir(dir); e != nil {
					t.Fatal(e)
				}
				pubTime := time.Since(at)
				// Existing readers retain exact previous generation despite pathname replacement.
				oldDigest := sha256.New()
				if _, e = io.Copy(oldDigest, previous); e != nil {
					t.Fatal(e)
				}
				previous.Close()
				oldName := "imageA"
				switch name {
				case "a2":
					oldName = "a1"
				case "a3":
					oldName = "a2"
				case "imageB":
					oldName = "a3"
				}
				check(oldName, oldDigest.Sum(nil))
				published, e := os.Open(out)
				if e != nil {
					t.Fatal(e)
				}
				publishedDigest := sha256.New()
				if _, e = io.Copy(publishedDigest, published); e != nil {
					t.Fatal(e)
				}
				published.Close()
				check(name, publishedDigest.Sum(nil))
				t.Logf("imageatomic1103 target=%s clone_mode=%s full_bytes=%d full_ns=%d full_sha_ns=%d clone_ns=%d sparse_apply_ns=%d sparse_sha_ns=%d publish_ns=%d", name, cloneMode, fullBytes, fullTime.Nanoseconds(), fullVerify.Nanoseconds(), cloneTime.Nanoseconds(), apply.Nanoseconds(), verify.Nanoseconds(), pubTime.Nanoseconds())
				dg, r, e := s.VolumeDigest(target.Volume, target.Gen)
				if e != nil || r.Commitment() != target.Commitment() {
					t.Fatal("native digest", e)
				}
				check(name, dg[:])
				tool := filepath.Join(w, "ext94/tool")
				cmd = exec.Command(filepath.Join(tool, "usr/sbin/e2fsck"), "-fn", out)
				cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+filepath.Join(tool, "usr/lib/x86_64-linux-gnu"))
				fsck, e := cmd.CombinedOutput()
				if e != nil {
					t.Fatalf("independent fsck %s %v", fsck, e)
				}
				t.Logf("imageoverlay1103 geom=%d target=%s changed_blocks=%d ranges=%d full_windows=%d range_windows=%d eligible=%t update_bytes=%d diff_ns=%d full_diff_ns=%d apply_sync_ns=%d full_hash_ns=%d fsck=%q", geom, name, changes, len(spans), sw, nwin, eligible, updated, fast.Nanoseconds(), slow.Nanoseconds(), apply.Nanoseconds(), verify.Nanoseconds(), bytes.TrimSpace(fsck))
				base = target
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", v, e)
			}
		})
	}
}
