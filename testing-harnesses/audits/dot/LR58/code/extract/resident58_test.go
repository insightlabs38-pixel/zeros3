package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

func TestLR58Resident(t *testing.T) {
	for _, p := range ma99Paths(t) {
		if strings.Contains(p, "sqlite-zstd") {
			continue
		}
		d := ma99GoRead(t, p)
		x := ma99SS(t, d, repSSFormUKV)
		r := x.pr
		typed := int(unsafe.Sizeof(*r)) + cap(r.Blocks)*int(unsafe.Sizeof(repSSBlockRec{})) + 8*cap(r.Trailers) + 4*cap(r.Groups) + 32*cap(r.Digests)
		for _, b := range r.Blocks {
			if b.Explicit != nil {
				typed += int(unsafe.Sizeof(*b.Explicit)) + 4*(cap(b.Explicit.Restarts)+cap(b.Explicit.Shared))
			}
		}
		head := cap(x.recipe)
		decl := len(lr58Decl(x.obj)) * 40 // explicit key and value bytes; excludes Go map overhead
		member := cap(x.obj.Members) * int(unsafe.Sizeof(repMember{}))
		idx := cap(checkpoints58(r, 64)) * int(unsafe.Sizeof(checkpoint58{}))
		t.Logf("resident\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d", filepath.Base(p), len(r.Blocks), head, typed, decl, member, idx, head+typed+decl+member+idx)
	}
}

func BenchmarkLR58ShadowRead(b *testing.B) {
	temp := b.TempDir()
	for _, p := range ma99Paths(b) {
		if !strings.Contains(p, "tiny-snappy") && !strings.Contains(p, "wide-none") {
			continue
		}
		d := ma99GoRead(b, p)
		x := ma99SS(b, d, repSSFormUKV)
		for _, at := range []int{0, len(d) / 2, len(d) - 4096} {
			b.Run(fmt.Sprintf("%s/%d/native", filepath.Base(p), at), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					v, _, e := repSCReadSSTRange(x.c(nil), int64(at), 4096)
					if e != nil || len(v) != 4096 {
						b.Fatal(e)
					}
					s58 += len(v)
				}
			})
		}
		for _, g := range []int{64, 256, 1024} {
			for _, local := range []bool{false, true} {
				for _, packed := range []bool{false, true} {
					if packed && !local {
						continue
					}
					doc, s := lr58ShadowBuild(x, g, local, true, packed)
					path := filepath.Join(temp, "sst-shadow.bin")
					if e := os.WriteFile(path, doc, 0644); e != nil {
						b.Fatal(e)
					}
					f, e := os.Open(path)
					if e != nil {
						b.Fatal(e)
					}
					for _, at := range []int{0, len(d) / 2, len(d) - 4096} {
						b.Run(fmt.Sprintf("%s/%d/side-%d-%t-%t", filepath.Base(p), at, g, local, packed), func(b *testing.B) {
							b.ReportAllocs()
							for b.Loop() {
								r := &lr58Read{r: f}
								o, e := lr58ShadowOpen(r, s)
								if e != nil {
									b.Fatal(e)
								}
								var out bytes.Buffer
								_, e = o.read(&out, x.c(nil), int64(at), 4096)
								if e != nil || out.Len() != 4096 {
									b.Fatal(e)
								}
								s58 += out.Len()
							}
						})
					}
					if e = f.Close(); e != nil {
						b.Fatal(e)
					}
				}
			}
		}
	}
}
