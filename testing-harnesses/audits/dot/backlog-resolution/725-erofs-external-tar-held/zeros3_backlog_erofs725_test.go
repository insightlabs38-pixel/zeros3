package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type fat721File struct {
	Path, Source, SHA256 string
	Size, Off            int64
}
type fat721Meta struct {
	Off       int64
	SourceOff int64 `json:"source_off"`
	N         int64
	SHA256    string
}
type fat721Plan struct {
	Size        int64
	Metadata    []fat721Meta
	Files       []fat721File
	Directories []string
}

func fat721Hash(t *testing.T, p string) [32]byte {
	t.Helper()
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		t.Fatal(e)
	}
	return [32]byte(h.Sum(nil))
}
func fat721Alloc(t *testing.T, root string) int64 {
	t.Helper()
	var n int64
	e := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		if s, ok := i.Sys().(*syscall.Stat_t); ok {
			n += s.Blocks * 512
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return n
}
func fat721Native(t *testing.T, s *Store, pl fat721Plan, meta []byte, tree string, man map[string]*servedManifest) (*VolumeRoot, int64, int64) {
	t.Helper()
	defer s.beginOp()()
	w, e := s.volumeCreateWriter(pl.Size, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	for _, m := range pl.Metadata {
		if m.Off%4096 != 0 || m.N != 4096 || m.SourceOff < 0 || m.SourceOff+m.N > int64(len(meta)) || m.Off+m.N > pl.Size {
			t.Fatal("metadata geometry")
		}
		b := meta[m.SourceOff : m.SourceOff+m.N]
		if fmt.Sprintf("%x", sha256.Sum256(b)) != m.SHA256 {
			t.Fatal("metadata identity")
		}
		if n, e := w.WriteAt(b, m.Off); e != nil || int64(n) != m.N {
			t.Fatal(n, e)
		}
	}
	var shared, copied int64
	for _, f := range pl.Files {
		if f.Size == 0 {
			continue
		}
		body, e := os.ReadFile(filepath.Join(tree, f.Source))
		if e != nil || int64(len(body)) != f.Size || fmt.Sprintf("%x", sha256.Sum256(body)) != f.SHA256 {
			t.Fatal("original fixture", f.Path, e)
		}
		sm := man[f.Source]
		if sm == nil || sm.man.TotalLength != f.Size || f.Off%4096 != 0 || f.Off+f.Size > pl.Size {
			t.Fatal("source manifest/placement")
		}
		at := int64(0)
		copyGap := func(to int64) {
			for at < to {
				end := min(to, at+1<<20)
				b, e := s.readServedRange(sm, at, end)
				if e != nil || !bytes.Equal(b, body[at:end]) {
					t.Fatal("exact literal", f.Path, e)
				}
				if n, e := w.WriteAt(b, f.Off+at); e != nil || int64(n) != end-at {
					t.Fatal(n, e)
				}
				copied += end - at
				at = end
			}
		}
		for i := range sm.chunkCount() {
			lo, hi := sm.start(i), sm.start(i+1)
			a, b := (lo+4095)/4096, hi/4096
			if a >= b || !s.knownPresent(sm.sum(i), int(hi-lo)) {
				continue
			}
			copyGap(a * 4096)
			// Verify the exact slice being mapped through the normal source reader.
			p, e := s.readServedRange(sm, a*4096, b*4096)
			if e != nil || !bytes.Equal(p, body[a*4096:b*4096]) {
				t.Fatal("exact reused source", f.Path, e)
			}
			row := volRow{start: uint64(f.Off/4096 + a), n: uint64(b - a), kind: volData, sum: sm.sum(i), clen: uint32(hi - lo), off: uint32(a*4096 - lo), log: 12}
			w.mu.Lock()
			e = w.splice(row)
			w.mu.Unlock()
			if e != nil {
				t.Fatal(e)
			}
			shared += (b - a) * 4096
			at = b * 4096
		}
		copyGap(f.Size)
	}
	r, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	return r, shared, copied
}
func TestBacklogNativeEROFS725(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_725_ROOT")
	p := filepath.Join(root, "erofs725-study")
	for _, family := range []string{"A", "B"} {
		t.Run(family, func(t *testing.T) {
			work := filepath.Join(p, family)
			tree := filepath.Join(root, "ext94", "tree"+family)
			raw, e := os.ReadFile(filepath.Join(work, "plan.json"))
			if e != nil {
				t.Fatal(e)
			}
			var pl fat721Plan
			if e = json.Unmarshal(raw, &pl); e != nil {
				t.Fatal(e)
			}
			meta, e := os.ReadFile(filepath.Join(work, "metadata.bin"))
			if e != nil {
				t.Fatal(e)
			}
			dir := t.TempDir()
			s, e := OpenStore(filepath.Join(dir, "store"))
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("files"); e != nil {
				t.Fatal(e)
			}
			man := map[string]*servedManifest{}
			var logical int64
			for _, f := range pl.Files {
				logical += f.Size
				if f.Size == 0 || man[f.Source] != nil {
					continue
				}
				body, e := os.ReadFile(filepath.Join(tree, f.Source))
				if e != nil || int64(len(body)) != f.Size {
					t.Fatal(e)
				}
				if fmt.Sprintf("%x", sha256.Sum256(body)) != f.SHA256 {
					t.Fatal("original source SHA")
				}
				release := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: f.Size, overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("files", f.Source, ing, "application/octet-stream", nil, putCondition{})
				}
				release()
				if e != nil {
					t.Fatal(e)
				}
				_, sm, e := s.headServed("files", f.Source)
				if e != nil {
					t.Fatal(e)
				}
				man[f.Source] = sm
			}
			before := fat721Alloc(t, s.root)
			start := time.Now()
			r, shared, copied := fat721Native(t, s, pl, meta, tree, man)
			idx, e := os.ReadFile(filepath.Join(work, "index.erofs"))
			if e != nil {
				t.Fatal(e)
			}
			release := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(idx), true, ingestOptions{size: int64(len(idx)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("files", "erofs-metadata-index", ing, "application/octet-stream", nil, putCondition{})
			}
			release()
			if e != nil {
				t.Fatal(e)
			}
			_, ism, e := s.headServed("files", "erofs-metadata-index")
			if e != nil {
				t.Fatal(e)
			}
			loaded, e := s.readServedRange(ism, 0, int64(len(idx)))
			if e != nil || !bytes.Equal(loaded, idx) {
				t.Fatal("native index exact", e)
			}
			indexPath := filepath.Join(dir, "native-index.erofs")
			if e = os.WriteFile(indexPath, loaded, 0600); e != nil {
				t.Fatal(e)
			}
			elapsed := time.Since(start)
			after := fat721Alloc(t, s.root)
			if shared+copied != logical || shared < 45<<20 {
				t.Fatal("expected real original chunk reuse", shared, copied, logical)
			}
			// Oracle only: materialize the independently populated sparse expected image AFTER native commit.
			ref := filepath.Join(dir, "expected.tar")
			file, e := os.Create(ref)
			if e != nil {
				t.Fatal(e)
			}
			if e = file.Truncate(pl.Size); e != nil {
				t.Fatal(e)
			}
			for _, m := range pl.Metadata {
				if n, e := file.WriteAt(meta[m.SourceOff:m.SourceOff+m.N], m.Off); e != nil || int64(n) != m.N {
					t.Fatal(n, e)
				}
			}
			for _, f := range pl.Files {
				if f.Size == 0 {
					continue
				}
				b, e := os.ReadFile(filepath.Join(tree, f.Source))
				if e != nil {
					t.Fatal(e)
				}
				if n, e := file.WriteAt(b, f.Off); e != nil || int64(n) != f.Size {
					t.Fatal(n, e)
				}
			}
			if e = file.Close(); e != nil {
				t.Fatal(e)
			}
			sum, _, e := s.VolumeDigest(r.Volume, r.Gen)
			if e != nil || sum != fat721Hash(t, ref) {
				t.Fatal("flat native entire aligned tar volume", e)
			}
			// Delete only the independently generated oracle after its complete hash has been checked; the actual export is separate.
			if e = os.Remove(ref); e != nil {
				t.Fatal(e)
			}
			image := filepath.Join(dir, "native.tar")
			if _, _, e = s.VolumeExportRaw(r.Volume, r.Gen, image); e != nil {
				t.Fatal(e)
			}
			if fat721Hash(t, image) != sum {
				t.Fatal("native export exact")
			}
			c := exec.Command("python", filepath.Join(p, "check_erofs.py"), image, indexPath, filepath.Join(work, "plan.json"), filepath.Join(dir, "extracted"), family)
			out, e := c.CombinedOutput()
			t.Log(string(out))
			if e != nil {
				t.Fatal("independent EROFS parser", e)
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(v, e)
			}
			t.Logf("erofs725 family=%s files=%d dirs=%d logical_image=%d original=%d meta=%d index=%d shared=%d copied=%d native_disk_delta=%d wall=%s sha=%x", family, len(pl.Files), len(pl.Directories), pl.Size, logical, len(meta), len(idx), shared, copied, after-before, elapsed, sum)
		})
	}
}
