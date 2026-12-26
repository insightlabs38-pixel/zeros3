package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogZip64Forced1573(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_1573_FIXTURES"), "forced-small-wide.zip"))
	if e != nil {
		t.Fatal(e)
	}
	want := [32]byte{0xfd, 0x89, 0x22, 0x3b, 0xb0, 0x84, 0x6c, 0x64, 0x9f, 0x2e, 0xf5, 0xed, 0x67, 0x86, 0x2e, 0x6e, 0x7a, 0xd5, 0x97, 0xa5, 0xa7, 0xad, 0x95, 0x67, 0x92, 0x23, 0x14, 0x05, 0x65, 0x20, 0x0d, 0x5d}
	// Independent Python-generated manifest identity also verified in test.
	if sha256.Sum256(raw) != want {
		t.Fatal("fixture hash")
	}
	compareZip641567(t, bytes.NewReader(raw), int64(len(raw)), "forced-small-wide")
	z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil || len(z.File) != 2 {
		t.Fatal("independent Go reader", e)
	}
	sums := []string{"607ada9ef4b3ab0cc221be3c6d030ccc63864b423fa9868a4763873929d7e4c4", "f7466c89c389f192ff67bb62cf334346ce6c00136f4c90cd0e41dc5b2f5fb04c"}
	for i, f := range z.File {
		rd, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		n, e := io.Copy(h, rd)
		rd.Close()
		if e != nil || n != int64(f.UncompressedSize64) || fmt.Sprintf("%x", h.Sum(nil)) != sums[i] {
			t.Fatal("independent complete member", i, e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.PutObject("b", "original", raw, "application/zip", nil); e != nil {
		t.Fatal(e)
	}
	_, m, e := s.HeadObject("b", "original")
	if e != nil {
		t.Fatal(e)
	}
	canon := &repCanon{}
	st := time.Now()
	root, _, e := s.repConstructOpt(m, nil, nil, 0, true, nil, canon, false)
	if e != nil || canon.File == nil {
		t.Fatal("actual native forced ZIP64 construction", e)
	}
	rebuilt, e := s.canonInflate(m, canon.SHA, canon.Size, canon.zip)
	if e != nil {
		t.Fatal("canonical replay", e)
	}
	rebuilt.close()
	src := s.newRepSource(root.Descs, nil)
	env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
		if id != canon.SHA || size != canon.Size {
			return nil, fmt.Errorf("wrong exact identity")
		}
		return canon.File, nil
	}}
	c, e := env.open(root.Rep)
	if e != nil || c.Rep.Kind != repKindZip {
		t.Fatal("native ZIP root", e)
	}
	segs, e := zipParse(c)
	if e != nil {
		t.Fatal(e)
	}
	stored, deflated := 0, 0
	for _, sg := range segs {
		if sg.kind == zipSegStored {
			stored++
		}
		if sg.kind == zipSegDeflate {
			deflated++
		}
	}
	if stored != 1 || deflated != 1 {
		t.Fatal("actual mixed exact native segments", stored, deflated)
	}
	n, sum, e := env.reconstruct(root.Rep, io.Discard)
	if e != nil || n != int64(len(raw)) || sum != want {
		t.Fatal("full mixed ZIP64 original", e)
	}
	t.Logf("zip1573 original=%d canonical=%d stored=%d deflated=%d root=%x wall_ns=%d", len(raw), canon.Size, stored, deflated, root.Rep, time.Since(st).Nanoseconds())
	src.close()
	canon.close()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	_, p, e := s.GetObject("b", "original")
	if e != nil || !bytes.Equal(p, raw) {
		t.Fatal("reopen exact original", e)
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep", e, v.Issues)
	}
	s.Close()
}
