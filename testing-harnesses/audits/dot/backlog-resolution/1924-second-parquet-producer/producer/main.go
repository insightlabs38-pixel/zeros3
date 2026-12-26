package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	parquet "github.com/parquet-go/parquet-go"
	"github.com/parquet-go/parquet-go/compress/snappy"
	"github.com/parquet-go/parquet-go/compress/zstd"
	"os"
	"path/filepath"
	"reflect"
	"sort"
)

type row struct {
	Text    string `parquet:"text,delta"`
	Extra   string `parquet:"extra,delta"`
	Ordinal int64  `parquet:"ordinal,delta"`
}
type receipt struct {
	Name, SHA256, SourceSHA             string
	Version, Page, Rows, Bytes, Present int
	Codec                               string
}

func main() {
	src, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	out := os.Args[2]
	if e = os.MkdirAll(out, 0755); e != nil {
		panic(e)
	}
	lines := bytes.Split(src, []byte{10})[12000:24000]
	var rs []receipt
	for _, ver := range []int{1, 2} {
		for _, page := range []int{16384, 65536} {
			for _, codec := range []string{"snappy", "zstd"} {
				rows := make([]row, len(lines))
				present := 0
				for i, l := range lines {
					x := string(l)
					if i%13 == 0 {
						x = ""
					}
					if i%29 == 0 {
						x = "controlled ☀\x00 prefix " + fmt.Sprint(i%7)
					}
					if i%11 == 0 {
						x = ""
					}
					present++
					rows[i] = row{x, string(lines[(i*37)%len(lines)]), int64(i)}
				}
				if ver == 1 {
					sort.SliceStable(rows, func(i, j int) bool { return rows[i].Text < rows[j].Text })
				}
				name := fmt.Sprintf("go-v%d-%s-p%d", ver, codec, page)
				p := filepath.Join(out, name+".parquet")
				opts := []parquet.WriterOption{parquet.DataPageVersion(ver), parquet.PageBufferSize(page), parquet.MaxRowsPerRowGroup(4096)}
				if codec == "snappy" {
					opts = append(opts, parquet.Compression(&snappy.Codec{}))
				} else {
					opts = append(opts, parquet.Compression(&zstd.Codec{}))
				}
				if e = parquet.WriteFile(p, rows, opts...); e != nil {
					panic(e)
				}
				got, e := parquet.ReadFile[row](p)
				if e != nil || !reflect.DeepEqual(got, rows) {
					panic(fmt.Sprintf("independent producer read mismatch %v", e))
				}
				b, e := os.ReadFile(p)
				if e != nil {
					panic(e)
				}
				rs = append(rs, receipt{name, fmt.Sprintf("%x", sha256.Sum256(b)), fmt.Sprintf("%x", sha256.Sum256(src)), ver, page, len(rows), len(b), present, codec})
			}
		}
	}
	b, e := json.MarshalIndent(rs, "", "  ")
	if e != nil {
		panic(e)
	}
	if e = os.WriteFile(filepath.Join(out, "manifest.json"), append(b, '\n'), 0644); e != nil {
		panic(e)
	}
}
