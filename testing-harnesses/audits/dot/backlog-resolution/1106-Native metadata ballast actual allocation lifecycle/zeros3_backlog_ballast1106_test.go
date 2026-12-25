package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type ballastBytes1106 struct{ logical, physical, files int64 }

func inventory1106(root string) (all ballastBytes1106, err error) {
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		fi, e := d.Info()
		if e != nil {
			return e
		}
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("stat missing")
		}
		all.logical += fi.Size()
		all.physical += st.Blocks * 512
		all.files++
		return nil
	})
	return
}
func TestBacklogBallast1106(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1106_ROOT")
	body, e := os.Open(filepath.Join(w, "ext94/exact-image-cache/imageA.ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	defer body.Close()
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	data := make([]byte, 65536)
	expected := make([][32]byte, 339)
	for i := range expected {
		if _, e = io.ReadFull(body, data); e != nil {
			t.Fatal(e)
		}
		expected[i] = sha256.Sum256(data)
		if _, e = s.PutObject("b", fmt.Sprintf("%04d", i), data, "", nil); e != nil {
			t.Fatal(e)
		}
	}
	survivor := append([]byte{}, data...)
	s.space.ballast = true
	avail := int64(1 << 30)
	s.space.statfs = func(string) (int64, int64, error) { return avail, 1 << 40, nil }
	at := time.Now()
	s.keepBallast()
	create := time.Since(at)
	p := filepath.Join(root, spaceBallastName)
	fi, e := os.Stat(p)
	if e != nil || fi.Size() != spaceBallastBytes {
		t.Fatal("reserve creation", fi, e)
	}
	physical := fi.Sys().(*syscall.Stat_t).Blocks * 512
	if physical < spaceBallastBytes {
		t.Fatal("reserve is not allocated", physical)
	}
	// Explicit simulated advisory statfs threshold; no real low-space induction.
	avail = spaceBallastBytes - 1
	at = time.Now()
	s.relieveSpace()
	release := time.Since(at)
	if _, e = os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("reserve not released", e)
	}
	s.keepBallast()
	if _, e = os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("reserve recreated prematurely", e)
	}
	before, e := inventory1106(root)
	if e != nil {
		t.Fatal(e)
	}
	prev := before
	for i := 0; i < 338; i++ {
		if e = s.DeleteObject("b", fmt.Sprintf("%04d", i)); e != nil {
			t.Fatal(e)
		}
		if i == 63 || i == 127 || i == 255 || i == 337 {
			after, e := inventory1106(root)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("ballast1106 deletes=%d cumulative_logical_delta=%d cumulative_allocated_delta=%d batch_allocated_delta=%d files_delta=%d", i+1, after.logical-before.logical, after.physical-before.physical, after.physical-prev.physical, after.files-before.files)
			prev = after
		}
	}
	at = time.Now()
	s.sealSegments()
	seal := time.Since(at)
	afterSeal, e := inventory1106(root)
	if e != nil {
		t.Fatal(e)
	}
	avail = 4 * spaceBallastBytes
	s.keepBallast()
	fi, e = os.Stat(p)
	if e != nil || fi.Size() != spaceBallastBytes {
		t.Fatal("reserve recreation", fi, e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for i := 0; i < 338; i++ {
		rows, cur, e := s.ListVersions("b", fmt.Sprintf("%04d", i))
		if e != nil || cur != nil || len(rows) == 0 {
			t.Fatalf("deleted history %d: %v %v %v", i, len(rows), cur, e)
		}
	}
	_, b, e := s.GetObject("b", "0338")
	if e != nil || !bytes.Equal(b, survivor) || sha256.Sum256(b) != expected[338] {
		t.Fatal("survivor", e)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", v, e)
	}
	t.Logf("ballast1106 reserve_logical=%d reserve_allocated=%d create_ns=%d release_ns=%d seal_ns=%d seal_allocated_delta=%d total_delete_seal_allocated_delta=%d", spaceBallastBytes, physical, create.Nanoseconds(), release.Nanoseconds(), seal.Nanoseconds(), afterSeal.physical-prev.physical, afterSeal.physical-before.physical)
}
