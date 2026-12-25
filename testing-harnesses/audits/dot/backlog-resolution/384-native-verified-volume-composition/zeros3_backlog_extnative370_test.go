package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type en370Extent struct {
	file            string
	off, phys, size int64
}
type en370File struct {
	name string
	size int64
	sum  [32]byte
}

func en370Int(t *testing.T, s string) int64 {
	v, e := strconv.ParseInt(s, 10, 64)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func en370Lines(t *testing.T, path string, fn func([]string)) {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fn(strings.Split(sc.Text(), "\t"))
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
}
func en370Load(t *testing.T, root, tag string) ([]byte, []en370File, []en370Extent) {
	t.Helper()
	f, e := os.Open(filepath.Join(root, "exact-image-cache", "image"+tag+".ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	img, e := io.ReadAll(io.LimitReader(g, 97<<20))
	if e != nil || len(img) != 96<<20 {
		t.Fatal("image size", len(img), e)
	}
	expect := map[string]string{"A": "4a776fc04c94d49afdbd211d4812a02dc6ad2f3c993e5e3f0adc22bf57791896", "B": "9ebd05b26b2c45c15b38a242930f82958255c654f7b7c721ba79267bc001f858"}
	if fmt.Sprintf("%x", sha256.Sum256(img)) != expect[tag] {
		t.Fatal("fixture identity")
	}
	var files []en370File
	en370Lines(t, filepath.Join(root, "files"+tag+".tsv"), func(z []string) {
		if len(z) != 3 {
			t.Fatal(z)
		}
		sum, e := hex.DecodeString(z[1])
		if e != nil || len(sum) != 32 {
			t.Fatal("file SHA", e)
		}
		files = append(files, en370File{z[2], en370Int(t, z[0]), [32]byte(sum)})
	})
	var ext []en370Extent
	en370Lines(t, filepath.Join(root, "extents"+tag+".tsv"), func(z []string) {
		if len(z) != 4 {
			t.Fatal(z)
		}
		ext = append(ext, en370Extent{z[0], en370Int(t, z[1]), en370Int(t, z[2]), en370Int(t, z[3])})
	})
	slices.SortFunc(ext, func(a, b en370Extent) int {
		if a.phys < b.phys {
			return -1
		}
		if a.phys > b.phys {
			return 1
		}
		return 0
	})
	last := int64(0)
	for _, x := range ext {
		if x.phys < last || x.off < 0 || x.size <= 0 || x.phys+x.size > int64(len(img)) || x.phys%4096 != x.off%4096 {
			t.Fatal("bad geometry", x)
		}
		last = x.phys + x.size
	}
	return img, files, ext
}

type en370Usage struct{ logical, physical, files int64 }

func en370Disk(t *testing.T, root string) en370Usage {
	t.Helper()
	var u en370Usage
	e := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		if st, ok := i.Sys().(*syscall.Stat_t); ok {
			u.physical += st.Blocks * 512
		}
		if i.Mode().IsRegular() {
			u.logical += i.Size()
			u.files++
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return u
}
func en370Seed(t *testing.T, s *Store, root string, files []en370File) map[string]*servedManifest {
	t.Helper()
	if e := s.CreateBucket("files"); e != nil {
		t.Fatal(e)
	}
	out := map[string]*servedManifest{}
	for _, f := range files {
		b, e := os.ReadFile(filepath.Join(root, f.name))
		if e != nil || int64(len(b)) != f.size || sha256.Sum256(b) != f.sum {
			t.Fatal("file identity", f.name, e)
		}
		release := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
		if e != nil {
			release()
			t.Fatal(e)
		}
		ent, e := s.commitIngested("files", f.name, ing, "application/octet-stream", nil, putCondition{})
		if e != nil {
			release()
			t.Fatal(e)
		}
		m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		if e != nil {
			release()
			t.Fatal(e)
		}
		sm, e := newServedManifest(m, ent.manifestSHA256)
		release()
		if e != nil {
			t.Fatal(e)
		}
		out[f.name] = sm
	}
	return out
}
func en370Mapped(t *testing.T, s *Store, img []byte, root string, ext []en370Extent, man map[string]*servedManifest) (*VolumeRoot, int64, int) {
	t.Helper()
	release := s.beginOp()
	defer release()
	w, e := s.volumeCreateWriter(int64(len(img)), VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	var rows []volRow
	var mapped int64
	// Independent raw file-versus-image comparison for every extent; only complete
	// block intervals inside a verified existing native object chunk are reused.
	var prior string
	var body []byte
	for _, x := range ext {
		if prior != x.file {
			body, e = os.ReadFile(filepath.Join(root, x.file))
			if e != nil {
				t.Fatal(e)
			}
			prior = x.file
		}
		if x.off+x.size > int64(len(body)) || !bytes.Equal(body[x.off:x.off+x.size], img[x.phys:x.phys+x.size]) {
			t.Fatal("extent identity", x)
		}
		sm := man[x.file]
		if sm == nil {
			t.Fatal("missing file manifest", x.file)
		}
		for i := range sm.chunkCount() {
			lo, hi := sm.start(i), sm.start(i+1)
			a, b := max(lo, x.off), min(hi, x.off+x.size)
			if a >= b {
				continue
			}
			p0, p1 := x.phys+a-x.off, x.phys+b-x.off
			b0, b1 := (p0+4095)/4096, p1/4096
			if b0 >= b1 || !s.knownPresent(sm.sum(i), int(hi-lo)) {
				continue
			}
			src := b0*4096 - x.phys + x.off - lo
			r := volRow{start: uint64(b0), n: uint64(b1 - b0), kind: volData, sum: sm.sum(i), clen: uint32(hi - lo), off: uint32(src), log: 12}
			if src < 0 || src+(b1-b0)*4096 > hi-lo {
				t.Fatal("row source bounds")
			}
			rows = append(rows, r)
			mapped += (b1 - b0) * 4096
		}
	}
	// Write exact complement, including arbitrary filesystem metadata, tail padding
	// and all boundary blocks. No assumption about unallocated bytes being zero.
	at := int64(0)
	copyGap := func(to int64) {
		if to < at {
			t.Fatal("overlapping rows")
		}
		for at < to {
			n := min(int64(1<<20), to-at)
			if k, e := w.WriteAt(img[at:at+n], at); e != nil || int64(k) != n {
				t.Fatal("complement", e)
			}
			at += n
		}
	}
	for _, r := range rows {
		copyGap(int64(r.start) * 4096)
		w.mu.Lock()
		e = w.splice(r)
		w.mu.Unlock()
		if e != nil {
			t.Fatal(e)
		}
		at = int64(r.end()) * 4096
	}
	copyGap(int64(len(img)))
	v, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	return v, mapped, len(rows)
}
func TestBacklogExtNative370(t *testing.T) {
	root := filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ext94")
	for _, tag := range []string{"A", "B"} {
		t.Run(tag, func(t *testing.T) {
			img, files, ext := en370Load(t, root, tag)
			tree := filepath.Join(root, "tree"+tag)
			want := sha256.Sum256(img)
			for _, mode := range []string{"fixed-volume", "whole-image-object-volume", "file-aware-volume"} {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				man := en370Seed(t, s, tree, files)
				seed := en370Disk(t, dir)
				start := time.Now()
				var v *VolumeRoot
				var shared int64
				var rows int
				switch mode {
				case "file-aware-volume":
					v, shared, rows = en370Mapped(t, s, img, tree, ext, man)
				case "whole-image-object-volume":
					release := s.beginOp()
					ing, err := s.ingestStream(bytes.NewReader(img), true, ingestOptions{size: int64(len(img))})
					if err != nil {
						release()
						t.Fatal(err)
					}
					_, err = s.commitIngested("files", "whole-image", ing, "application/octet-stream", nil, putCondition{})
					release()
					if err != nil {
						t.Fatal(err)
					}
					v, e = s.VolumeImportObject("files", "whole-image", VolumeGeometry{Block: 4096, Fanout: 64})
					if e != nil {
						t.Fatal(e)
					}
				default:
					v, e = s.VolumeImport(bytes.NewReader(img), int64(len(img)), VolumeGeometry{Block: 4096, Fanout: 64})
					if e != nil {
						t.Fatal(e)
					}
				}
				wall := time.Since(start)
				after := en370Disk(t, dir)
				sum, _, e := s.VolumeDigest(v.Volume, v.Gen)
				if e != nil || sum != want {
					t.Fatal("exact native full image", e, sum, want)
				}
				rd, e := s.VolumeOpenReader(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				rng := rand.New(rand.NewPCG(370, 2))
				b := make([]byte, 4096)
				for range 256 {
					off := rng.Int64N(int64(len(img) - len(b)))
					n, e := rd.ReadAt(b, off)
					if e != nil || n != len(b) || !bytes.Equal(b, img[off:off+int64(n)]) {
						t.Fatal("range bytes", off, n, e)
					}
				}
				rd.Close()
				vr, e := s.Verify(true)
				if e != nil || !vr.OK() {
					t.Fatal("native deep", e, vr.Issues)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				sum, _, e = s.VolumeDigest(v.Volume, v.Gen)
				if e != nil || sum != want {
					t.Fatal("reopen exact", e)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				t.Logf("image=%s mode=%s file_objects=%d extent_count=%d mapped_bytes=%d map_rows=%d seed_logical=%d seed_physical=%d native_incremental_logical=%d native_incremental_physical=%d native_incremental_files=%d import_wall=%s full+256 ranges+deep+reopen=exact", tag, mode, len(files), len(ext), shared, rows, seed.logical, seed.physical, after.logical-seed.logical, after.physical-seed.physical, after.files-seed.files, wall)
				if e = os.RemoveAll(dir); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
