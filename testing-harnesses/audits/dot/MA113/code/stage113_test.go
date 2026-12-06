package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

var ma113Stage []repCLlent

func BenchmarkMA113LayoutStages(b *testing.B) {
	for _, path := range ma113Files(b) {
		data, e := os.ReadFile(path)
		if e != nil {
			b.Fatal(e)
		}
		f, e := repCLParse(bytes.NewReader(data), int64(len(data)), repCLLimits{})
		if e != nil {
			b.Fatal(e)
		}
		n, e := repCLtableSlotCount(f)
		if e != nil {
			b.Fatal(e)
		}
		slots, e := repCLcompactTableSlots(f, data, make([]repCLSlot, 0, n))
		if e != nil {
			b.Fatal(e)
		}
		c, e := repCLnewCtxDecode(f, data, 3)
		if e != nil {
			b.Fatal(e)
		}
		var sample []repCLlent
		for i, s := range slots {
			if s.Sp == repCLSpLayout {
				sample = append(sample, repCLlent{s.Off, 0, i})
			} else if s.Self >= 0 && s.Sp == repCLSpRow {
				sample = append(sample, repCLlent{s.Off, 1, i})
			}
		}
		tableEnd := len(sample)
		for i, e := range c.Blobs {
			sample = append(sample, repCLlent{f.Blob.Off + int64(e.Off), 2, i})
		}
		sample = append(sample, repCLlent{f.Str.Off, 3, 0})
		for _, mode := range []string{"stable", "ordered"} {
			b.Run(mode+"/"+filepath.Base(path), func(b *testing.B) {
				dst := make([]repCLlent, len(sample))
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					copy(dst, sample)
					if mode == "stable" {
						repCLsortLents(dst)
					} else {
						repCLsortLayoutSections(dst, tableEnd)
					}
					ma113Stage = dst
				}
			})
		}
	}
}
