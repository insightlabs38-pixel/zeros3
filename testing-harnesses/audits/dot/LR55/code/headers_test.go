package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type lr55Hdr struct {
	off        int64
	raw        []byte
	group, col int
}

func TestLR55Headers(t *testing.T) {
	dst := os.Getenv("LR55_OUT")
	dirs := []struct {
		dir   string
		names []string
	}{
		{"LR52_ASSETS", []string{"arrow-24w-4096rg-1idx-snappy.parquet", "arrow-256w-256rg-1idx-snappy.parquet", "arrow-1024w-256rg-0idx-snappy.parquet", "arrow-1024w-256rg-1idx-snappy.parquet", "dd_none.parquet", "dd_snappy.parquet", "dd_zstd.parquet", "nyc-green-2025-01.parquet", "nyc-yellow-2024-02.parquet", "pa_delta.parquet", "pa_nested.parquet", "pa_gzip.parquet", "pa_brotli_q11.parquet", "pa_zstd_v1.parquet"}},
		{"MA92_ASSETS", []string{"alp_extended.zstd.parquet", "bss-1.0-NONE.parquet", "bss-2.0-SNAPPY.parquet", "bss-2.0-LZ4.parquet", "plain-2.0-LZ4.parquet", "dict-2.0-SNAPPY.parquet", "rle-2.0-SNAPPY.parquet"}},
		{"MA91_ASSETS", []string{"go-long-header-none.parquet", "go-long-header-snappy.parquet", "go-long-header-mixed.parquet"}},
		{"MA93_ASSETS", []string{"arrow-32x4097-64page-snappy.parquet", "stream-py-flush-q9.parquet"}},
		{"LR53_ASSETS", []string{"archive-delta-snappy.parquet", "sqlite-delta-none.parquet"}},
	}
	for _, x := range dirs {
		for _, name := range x.names {
			path := filepath.Join(os.Getenv(x.dir), name)
			f, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			st, e := f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			obj, e := repPQOpen(f, st.Size(), repPQLimits{})
			if e != nil {
				t.Fatal(name, e)
			}
			var a []lr55Hdr
			for _, g := range obj.RowGroups {
				for _, cc := range g.Chunks {
					c := cc
					if e := obj.Pages(f, &c, func(p *repPQPage, h []byte) error {
						a = append(a, lr55Hdr{p.Off, bytes.Clone(h), c.RG, c.Col})
						return nil
					}); e != nil {
						t.Fatal(name, c.Col, e)
					}
				}
			}
			slices.SortFunc(a, func(u, v lr55Hdr) int {
				if u.off < v.off {
					return -1
				}
				if u.off > v.off {
					return 1
				}
				return 0
			})
			if len(a) == 0 {
				t.Fatal(name, "no pages")
			}
			var out []byte
			var footprint int
			out = binary.LittleEndian.AppendUint32(out, uint32(len(a)))
			seq := sha256.New()
			meta := sha256.New()
			var end int64 = -1
			for i, x := range a {
				if x.off < end {
					t.Fatal("duplicate physical header", name, x.off)
				}
				end = x.off + int64(len(x.raw))
				q := make([]byte, len(x.raw))
				n, e := f.ReadAt(q, x.off)
				if n != len(q) || e != nil || !bytes.Equal(q, x.raw) {
					t.Fatal("not original header", name, i, e)
				}
				out = binary.LittleEndian.AppendUint32(out, uint32(len(q)))
				out = append(out, q...)
				seq.Write(q)
				footprint += len(q)
				fmt.Fprintf(meta, "%d,%d,%d,%d;", x.off, len(q), x.group, x.col)
			}
			if e := os.WriteFile(filepath.Join(dst, name+".hseq"), out, 0600); e != nil {
				t.Fatal(e)
			}
			file := sha256.New()
			if _, e := io.Copy(file, f); e != nil {
				t.Fatal(e)
			}
			if e := f.Close(); e != nil {
				t.Fatal(e)
			}
			fmt.Printf("corpus\t%s\t%d\t%d\t%d\t%x\t%x\t%x\n", name, st.Size(), len(a), footprint, file.Sum(nil), seq.Sum(nil), meta.Sum(nil))
		}
	}
}
