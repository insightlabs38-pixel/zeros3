package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestBacklogVolumeAllocatedCLIHelper3941(t *testing.T) {
	if os.Getenv("ZS_VA3941") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runVolume(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(2)
}
func TestBacklogNativeVolumeAllocatedCLI3941(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux FIEMAP")
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	p := filepath.Join(t.TempDir(), "source.img")
	dir := t.TempDir()
	f, e := os.OpenFile(p, os.O_CREATE|os.O_RDWR|os.O_EXCL, 0600)
	must(e)
	const size = 8 << 20
	const block = 64 << 10
	const unit = 4096
	must(f.Truncate(size))
	_, e = hostCall(hostCalls.fallocate, f.Fd(), 0, int64(1<<20)+unit, int64(unit))
	must(e)
	n, e := f.WriteAt(source[:unit], int64(3<<20)+unit)
	must(e)
	if n != unit {
		t.Fatal("short")
	}
	must(f.Sync())
	must(f.Close())
	expected := make([]byte, size)
	copy(expected[(3<<20)+unit:], source[:unit])
	sum := sha256.Sum256(expected)
	call := func(a ...string) ([]byte, []byte, error) {
		c := exec.Command(os.Args[0], append([]string{"-test.run=^TestBacklogVolumeAllocatedCLIHelper3941$", "--"}, a...)...)
		c.Env = append(os.Environ(), "ZS_VA3941=1")
		c.Dir = t.TempDir()
		var log bytes.Buffer
		c.Stderr = &log
		v, e := c.Output()
		return v, log.Bytes(), e
	}
	args := []string{"import", "-store", dir, "-block", "65536", "-allocated-host", "-expected-sha256", hex.EncodeToString(sum[:]), p}
	out, _, e := call(args...)
	must(e)
	var receipt struct {
		Volume      string
		Generation  uint64
		Size, Block int64
	}
	must(json.Unmarshal(out, &receipt))
	if receipt.Size != size || receipt.Block != block || receipt.Volume == "" || receipt.Generation == 0 {
		t.Fatal("receipt", receipt)
	}
	wrong := sum
	wrong[0] ^= 1
	bad := append([]string{}, args...)
	bad[len(bad)-2] = hex.EncodeToString(wrong[:])
	if o, _, e := call(bad...); e == nil || len(o) != 0 {
		t.Fatal("wrong digest published")
	}
	bad[len(bad)-2] = ""
	if o, _, e := call(bad...); e == nil || len(o) != 0 {
		t.Fatal("empty digest accepted")
	}
	for _, bad := range [][]string{{"import", "-store", dir, "-expected-sha256", hex.EncodeToString(sum[:]), p}, {"import", "-store", dir, "-allocated-host", "-"}, {"import", "-endpoint", "http://localhost:1", "-allocated-host", p}, {"list", "-store", dir, "-allocated-host"}} {
		if v, _, e := call(bad...); e == nil || len(v) != 0 {
			t.Fatal("incorrect mode", bad)
		}
	}
	out, _, e = call("import", "-store", dir, "-block", "65536", p)
	must(e)
	var plain struct {
		Volume     string
		Generation uint64
	}
	must(json.Unmarshal(out, &plain))
	must(os.Remove(p))
	s, e := OpenStore(dir)
	must(e)
	defer s.Close()
	roots, e := s.Volumes()
	must(e)
	if len(roots) != 2 {
		t.Fatal("failed mode produced volume", roots)
	}
	for j, v := range []struct {
		Volume     string
		Generation uint64
	}{{receipt.Volume, receipt.Generation}, {plain.Volume, plain.Generation}} {
		r, e := s.VolumeOpenReader(v.Volume, v.Generation)
		must(e)
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(r, 0, size))
		must(e)
		if n != size || [32]byte(h.Sum(nil)) != sum {
			t.Fatal("retired content")
		}
		if j == 0 {
			var extents []VolumeExtent
			must(r.Extents(func(x VolumeExtent) error { extents = append(extents, x); return nil }))
			want := []VolumeExtent{{Off: 1 << 20, Len: block, Zero: true}, {Off: 3 << 20, Len: block, Zero: false}}
			if !reflect.DeepEqual(extents, want) {
				t.Fatal("exact native allocation", extents, want)
			}
		}
		must(r.Close())
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	t.Log("actual local allocated CLI and ordinary import exact after source retirement, four mode and two digest rejections, two published volumes")
}
