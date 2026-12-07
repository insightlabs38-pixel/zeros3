package main

import (
	"bytes"
	"fmt"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"testing"
)

func TestMA472HeadParity(t *testing.T) {
	src := make([]byte, 8192)
	rand.New(rand.NewSource(472)).Read(src)
	for i := 128; i < len(src); i += 97 {
		copy(src[i:], src[21:53])
	}
	for _, span := range []int64{int64(len(src)), 16} {
		for _, base := range []int64{0, 1<<32 - 201} {
			view := repZSblockView{buf: src, base: base, start: base, end: base + int64(len(src))}
			dense := repZSnewMatchModel(4 << 20)
			other := repZSnewMatchModelSpan(4<<20, span)
			field := reflect.ValueOf(other).Elem().FieldByName("sparseHead")
			if (field.IsValid() && field.Len() > 0) != (os.Getenv("MA472_CANDIDATE") == "1") {
				t.Fatal("did not test expected head geometry")
			}
			for p := base + 32; p+10 < view.end; p += 3 {
				read := func(m *repZSmatchModel) []int64 {
					m.advance(&view, p)
					var got []int64
					m.walk(&view, p, func(start int64) bool { got = append(got, start); return false })
					return got
				}
				if !slices.Equal(read(other), read(dense)) {
					t.Fatalf("hash chain diverged at %d from %d", p, base)
				}
			}
			if span == 16 && os.Getenv("MA472_CANDIDATE") == "1" && field.Len() != 0 {
				t.Fatal("small-head fallback was not triggered")
			}

		}
	}
}

func TestMA472NativeHead(t *testing.T) {
	for _, f := range []string{"lua", "nginx", "zlib", "curl"} {
		for _, level := range []int{3, 9} {
			name := fmt.Sprintf("%s-%d.zst", f, level)
			t.Run(name, func(t *testing.T) {
				data, e := os.ReadFile(filepath.Join(os.Getenv("MA455_INPUT"), name))
				mustOK(t, e)
				a := newAuthLab(t)
				a.put(name, data)
				root, _ := reachRoot(t, a, name)
				z, ok := seekOf(t, a.s, root).(*zsSeek)
				if !ok {
					t.Fatal("no zstd seeker")
				}
				var starts []int64
				for i, sg := range z.segs {
					if sg.block < 0 {
						continue
					}
					f, h := &z.s.Frames[sg.frame], z.hdrs[sg.frame]
					if !f.Blocks[sg.block].Model || h.window > repZSmodelMaxWindow {
						continue
					}
					off := sg.off + 1
					n := min(int64(len(data))-off, 4096)
					last := sort.Search(len(z.segs), func(j int) bool { return z.segs[j].off >= off+n })
					lo := z.windowStart(f, h, sg, i, last, z.segs[z.first[sg.frame]].plain)
					end := sg.plain
					for j := i; j < last && z.segs[j].frame == sg.frame; j++ {
						x := z.segs[j]
						if x.block >= 0 {
							end = x.plain + int64(f.Blocks[x.block].DecLen)
						}
					}
					span := end - lo
					hb := uint(10)
					for int64(1)<<hb < h.window && hb < 22 {
						hb++
					}
					eligible := span > 0 && span < h.window && 8*max(16, 1<<bits.Len64(uint64(2*span-1))) <= 2<<hb
					if eligible != (os.Getenv("MA472_DENSE_CONTROL") == "1") {
						starts = append(starts, off)
						if len(starts) == 6 {
							break
						}
					}
				}
				if len(starts) == 0 {
					t.Fatal("no eligible modeled positions")
				}
				goRead := func() error {
					for _, off := range starts {
						n := min(int64(len(data))-off, 4096)
						b, e := seekRead(t, a.s, root, off, n)
						if e != nil || !bytes.Equal(b, data[off:off+n]) {
							return fmt.Errorf("native range %d+%d: %v", off, n, e)
						}
					}
					return nil
				}
				mustOK(t, goRead())
				v := testing.Benchmark(func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						if e := goRead(); e != nil {
							b.Fatal(e)
						}
					}
				})
				t.Logf("MA472 %s sampled=%d ns=%d alloc_B=%d alloc_n=%d", name, len(starts), v.NsPerOp(), v.AllocedBytesPerOp(), v.AllocsPerOp())
			})
		}
	}
}
