package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	parquet "github.com/parquet-go/parquet-go"
	"os"
	"path/filepath"
)

func indexes(where string, patterns []string) {
	fno := 0
	for _, g := range patterns {
		paths, e := filepath.Glob(g)
		check(e)
		for _, path := range paths {
			b, e := os.ReadFile(path)
			check(e)
			f, e := parquet.OpenFile(bytes.NewReader(b), int64(len(b)))
			check(e)
			for gi, grp := range f.Metadata().RowGroups {
				for ci, c := range grp.Columns {
					for _, x := range []struct {
						name string
						off  int64
						size int32
					}{
						{"offset", c.OffsetIndexOffset, c.OffsetIndexLength}, {"column", c.ColumnIndexOffset, c.ColumnIndexLength},
					} {
						if x.off == 0 || x.size == 0 {
							continue
						}
						if x.off < 0 || x.size < 0 || x.off+int64(x.size) > int64(len(b)) {
							panic("index span")
						}
						ch := b[x.off : x.off+int64(x.size)]
						k := fmt.Sprintf("%02d-%02d-%04d-%s.bin", fno, gi, ci, x.name)
						check(os.WriteFile(filepath.Join(where, k), ch, 0644))
						fmt.Printf("%s\t%s\t%d\t%d\t%x\n", filepath.Base(path), k, x.off, x.size, sha256.Sum256(ch))
					}
				}
			}
			fno++
		}
	}
}
