package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type checkpoint58 struct {
	i            int
	off, records int64
}

func checkpoints58(r *repSSRecipe, stride int) []checkpoint58 {
	l := make([]checkpoint58, 0, 1+len(r.Blocks)/stride)
	var off, records int64
	for i, x := range r.Blocks {
		if i%stride == 0 {
			l = append(l, checkpoint58{i, off, records})
		}
		off += int64(x.CSize) + repSStrailerLen
		records += int64(x.Entries)
	}
	l = append(l, checkpoint58{len(r.Blocks), off, records})
	return l
}
func locate58(r *repSSRecipe, c []checkpoint58, off int64) (int, int64, int64) {
	k := sort.Search(len(c), func(i int) bool { return c[i].off > off }) - 1
	x := c[max(0, k)]
	for x.i < len(r.Blocks) {
		b := r.Blocks[x.i]
		size := int64(b.CSize) + repSStrailerLen
		if size > off-x.off {
			break
		}
		x.i++
		x.off += size
		x.records += int64(b.Entries)
	}
	return x.i, x.off, x.records
}
func lr58Put(t *testing.T, p string, b []byte) {
	t.Helper()
	if e := os.WriteFile(p, b, 0644); e != nil {
		t.Fatal(e)
	}
}
func TestLR58Extract(t *testing.T) {
	for _, p := range ma99Paths(t) {
		d := ma99GoRead(t, p)
		f := filepath.Base(p)
		for _, form := range []repSSForm{repSSFormBlocks, repSSFormUKV, repSSFormFull} {
			x := ma99SS(t, d, form)
			s := filepath.Join(os.Getenv("LR58_CORPUS"), fmt.Sprintf("%s-%d", f, form))
			if e := os.MkdirAll(s, 0755); e != nil {
				t.Fatal(e)
			}
			var b []byte
			b = binary.LittleEndian.AppendUint64(b, uint64(len(d)))
			b = binary.LittleEndian.AppendUint64(b, uint64(x.pr.TailLen))
			b = binary.LittleEndian.AppendUint64(b, uint64(len(x.pr.Blocks)))
			for _, v := range x.pr.Blocks {
				b = binary.LittleEndian.AppendUint64(b, uint64(v.CSize+repSStrailerLen))
				b = binary.LittleEndian.AppendUint64(b, uint64(v.Entries))
			}
			lr58Put(t, filepath.Join(s, "blocks.bin"), b)
			lr58Put(t, filepath.Join(s, "recipe.bin"), x.recipe)
			t.Logf("layout %s form=%d blocks=%d groups=%d sourcesize=%d source=%x recipe=%x projection=%x", f, form, len(x.pr.Blocks), len(x.pr.Groups), len(x.recipe), sha256.Sum256(d), sha256.Sum256(x.recipe), sha256.Sum256(b))
		}
	}
}
func lr58Decl(o *repObject) map[[32]byte]int64 {
	m := make(map[[32]byte]int64, len(o.Members))
	for _, v := range o.Members {
		if v.Role == repStored {
			m[v.SHA] = v.Size
		}
	}
	return m
}
func TestLR58WarmNative(t *testing.T) {
	for _, p := range ma99Paths(t) {
		d := ma99GoRead(t, p)
		x := ma99SS(t, d, repSSFormUKV)
		x.src.track = true
		r := x.pr
		for _, stride := range []int{1, 16, 64, 256, 1024} {
			c := checkpoints58(r, stride)
			h := sha256.New()
			for _, lo := range []int{0, 7, 4093, len(d) / 3, len(d) / 2, len(d) - 4093, len(d) - 33, len(d)} {
				n := min(4096, len(d)-lo)
				x.src.read, x.src.stat = nil, nil
				base, st, e := repSCReadSSTRange(x.c(nil), int64(lo), int64(n))
				if e != nil || !bytes.Equal(base, d[lo:lo+n]) {
					t.Fatal(p, "native", e)
				}
				got := bytes.Buffer{}
				rd := fmt.Sprint(x.src.read)
				x.src.read, x.src.stat = nil, nil
				cc := x.c(nil)
				cc.declared = lr58Decl(x.obj)
				b, e := lr58SSTRange(&got, r, func(id repSSID) ([]byte, error) { return cc.structuredGet(id) }, int64(lo), int64(n), repStructuredSSTLimits().norm(), func(v int64) (int, int64, int64) { return locate58(r, c, v) })
				if e != nil || b != st || !bytes.Equal(got.Bytes(), base) || fmt.Sprint(x.src.read) != rd {
					t.Fatal(p, stride, lo, b, st, e)
				}
				h.Write(base)
			}
			t.Logf("warm %s stride=%d entries=%d exact=%x", filepath.Base(p), stride, len(c), h.Sum(nil))
		}
	}
}

var s58 int

func BenchmarkLR58WarmNative(b *testing.B) {
	for _, p := range ma99Paths(b) {
		d := ma99GoRead(b, p)
		x := ma99SS(b, d, repSSFormUKV)
		if len(x.pr.Blocks) < 400 {
			continue
		}
		for _, n := range []int{0, len(d) / 2, len(d) - 4096} {
			for _, stride := range []int{-1, 0, 1, 16, 64, 256, 1024, -2, -3} {
				c := []checkpoint58(nil)
				var shared map[[32]byte]int64
				if stride > 0 {
					c = checkpoints58(x.pr, stride)
				}
				if stride <= -2 {
					shared = lr58Decl(x.obj)
				}
				if stride == -3 {
					c = checkpoints58(x.pr, 64)
				}
				name := filepath.Base(p)
				b.Run(fmt.Sprintf("%s/%d/%d", name, n, stride), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						call := x.c(nil)
						if shared != nil {
							call.declared = shared
						}
						if stride == -1 {
							p, _, e := repSCReadSSTRange(call, int64(n), 4096)
							if e != nil {
								b.Fatal(e)
							}
							s58 += len(p)
							continue
						}
						var out bytes.Buffer
						var loc func(int64) (int, int64, int64)
						if len(c) > 0 {
							loc = func(v int64) (int, int64, int64) { return locate58(x.pr, c, v) }
						}
						_, e := lr58SSTRange(&out, x.pr, func(id repSSID) ([]byte, error) { return call.structuredGet(id) }, int64(n), 4096, repStructuredSSTLimits().norm(), loc)
						if e != nil || out.Len() != 4096 {
							b.Fatal(e)
						}
						s58 += out.Len()
					}
				})
			}
		}
	}
}
