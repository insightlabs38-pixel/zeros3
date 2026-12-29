package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestBacklogNativeAllocatedHostImport3931(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("actual Linux FIEMAP reference")
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	const size = 16 << 20
	for _, block := range []int{4096, 64 << 10} {
		for _, warm := range []bool{false, true} {
			t.Run(fmt.Sprintf("block-%d-warm-%t", block, warm), func(t *testing.T) {
				must := func(e error) {
					t.Helper()
					if e != nil {
						t.Fatal(e)
					}
				}
				p := filepath.Join(t.TempDir(), "source.img")
				f, e := os.OpenFile(p, os.O_CREATE|os.O_RDWR|os.O_EXCL, 0600)
				must(e)
				must(f.Truncate(size))
				first, second, third := int64(1<<20), int64(3<<20), int64(5<<20)
				unit := int64(1 << 18)
				if block == 64<<10 {
					first += 4096
					second += 4096
					third += 4096
					unit = 4096
				}
				_, e = hostCall(hostCalls.fallocate, f.Fd(), 0, first, unit)
				must(e)
				n, e := f.WriteAt(make([]byte, unit), second)
				must(e)
				if int64(n) != unit {
					t.Fatal("zero write")
				}
				n, e = f.WriteAt(source[:unit], third)
				must(e)
				if int64(n) != unit {
					t.Fatal("data write")
				}
				must(f.Sync())
				if warm {
					v := make([]byte, unit)
					n, e = f.ReadAt(v, first)
					must(e)
					if int64(n) != unit || !allZero(v) {
						t.Fatal("unwritten read")
					}
				}
				fi, e := f.Stat()
				must(e)
				var host []VolumeExtent
				must(hostVolumeAllocatedRanges(f, size, func(a, z int64, unwritten bool) error {
					host = append(host, VolumeExtent{Off: a, Len: z - a, Zero: unwritten})
					return nil
				}))
				must(f.Close())
				if len(host) != 3 || !host[0].Zero {
					t.Fatal("actual Linux extent receipt", host)
				}
				expected := make([]byte, size)
				copy(expected[third:third+unit], source[:unit])
				sum := sha256.Sum256(expected)
				var want []VolumeExtent
				for j, off := range []int64{first, second, third} {
					a := off / int64(block) * int64(block)
					end := (off + unit + int64(block) - 1) / int64(block) * int64(block)
					want = append(want, VolumeExtent{Off: a, Len: end - a, Zero: j < 2})
				}
				root, e := s.VolumeImportFileAllocated(p, VolumeGeometry{Block: block, Fanout: 64}, &sum)
				must(e)
				optional, e := s.VolumeImportFileAllocated(p, VolumeGeometry{Block: block, Fanout: 64}, nil)
				must(e)
				// A wrong independently trusted digest must leave no published volume.
				before, e := s.Volumes()
				must(e)
				wrong := sum
				wrong[0] ^= 1
				if _, e = s.VolumeImportFileAllocated(p, VolumeGeometry{Block: block, Fanout: 64}, &wrong); e == nil {
					t.Fatal("wrong digest")
				}
				after, e := s.Volumes()
				must(e)
				if len(after) != len(before) {
					t.Fatal("failed import published")
				}
				must(os.Remove(p))
				for _, root := range []*VolumeRoot{root, optional} {
					r, e := s.VolumeOpenReader(root.Volume, root.Gen)
					must(e)
					var actual []VolumeExtent
					must(r.Extents(func(x VolumeExtent) error { actual = append(actual, x); return nil }))
					if !reflect.DeepEqual(actual, want) {
						t.Fatal("native logical allocated extents", actual, want)
					}
					h := sha256.New()
					n, e := io.Copy(h, io.NewSectionReader(r, 0, size))
					must(e)
					if n != size || [32]byte(h.Sum(nil)) != sum {
						t.Fatal("source retired exact")
					}
					must(r.Close())
				}
				t.Logf("actual block=%d warm=%t host=%+v witness=%d native=%+v logical=%d", block, warm, host, fi.Size(), want, size)
			})
		}
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
