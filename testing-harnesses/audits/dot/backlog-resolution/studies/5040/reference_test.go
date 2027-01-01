package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func keep5040(mode string, row int) bool {
	switch mode {
	case "scatter":
		return row%100 != 0
	case "sparse":
		return row%10 == 0
	case "tiny":
		return row == 0
	}
	panic(mode)
}
func TestParquetRewrittenCodec5040(t *testing.T) {
	in, out := os.Getenv("ZS_SELECT5039"), os.Getenv("ZS_SELECT5040")
	f, e := os.Open(os.Getenv("ZS_SELECT5039_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type fixture struct {
		Kind, Family, Codec, File, Sha string
		Rows                           int64
	}
	var files []fixture
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var d fixture
		if e = json.Unmarshal(sc.Bytes(), &d); e != nil {
			t.Fatal(e)
		}
		if d.Kind == "native_fixture" {
			files = append(files, d)
		}
	}
	if sc.Err() != nil || len(files) != 8 {
		t.Fatal(sc.Err(), len(files))
	}
	defer func() { pqFlatCodec5040 = 0 }()
	for _, x := range files {
		src, e := os.ReadFile(filepath.Join(in, x.File))
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(src)
		if hex.EncodeToString(h[:]) != x.Sha {
			t.Fatal("source pin", x.File)
		}
		r := bytes.NewReader(src)
		orig, e := repPQOpen(r, int64(len(src)), repStructuredParquetLimits())
		if e != nil {
			t.Fatal(e)
		}
		if orig.NumRows != x.Rows {
			t.Fatal(x)
		}
		read := func(off, n int64) ([]byte, error) {
			if off < 0 || n < 0 || off > int64(len(src)) || n > int64(len(src))-off {
				return nil, errPQDamaged
			}
			return src[off : off+n], nil
		}
		for _, mode := range []string{"scatter", "sparse", "tiny"} {
			for _, codec := range []struct {
				name string
				code int64
			}{{"none", repPQCodecNone}, {"snappy", repPQCodecSnappy}, {"gzip", repPQCodecGzip}, {"zstd", repPQCodecZstd}} {
				pqFlatCodec5040 = codec.code
				m, e := pqReadMeta(int64(len(src)), read, 0)
				if e != nil {
					t.Fatal(e)
				}
				m.swap = map[int]*pqSwap{}
				var expectedRows int64
				for g, d := range orig.RowGroups {
					var n int64
					for row := range int(d.NumRows) {
						if keep5040(mode, row) {
							n++
						}
					}
					if n == 0 {
						t.Fatal("empty group control")
					}
					expectedRows += n
					m.swap[g] = &pqSwap{rows: n, keep: func(row int) bool { return keep5040(mode, row) }, file: orig, r: r}
				}
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := time.Now()
				ranges, total, e := m.project(read, nil, nil)
				if e != nil {
					t.Fatal(x.File, mode, codec.name, e)
				}
				var b bytes.Buffer
				for _, q := range ranges {
					if q.Source != nil {
						if q.Length == nil {
							t.Fatal("missing extent")
						}
						data, e := read(q.Offset, *q.Length)
						if e != nil {
							t.Fatal(e)
						}
						b.Write(data)
					} else {
						b.Write(q.Data)
					}
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&m1)
				if int64(b.Len()) != total {
					t.Fatal(total, b.Len())
				}
				dst := bytes.NewReader(b.Bytes())
				newf, e := repPQOpen(dst, total, repStructuredParquetLimits())
				if e != nil {
					t.Fatal(e)
				}
				if newf.NumRows != expectedRows || len(newf.Columns) != len(orig.Columns) || len(newf.RowGroups) != len(orig.RowGroups) {
					t.Fatal("projection counts")
				}
				for g, d := range orig.RowGroups {
					for i := range orig.Columns {
						if newf.RowGroups[g].Chunks[i].Codec != int(codec.code) {
							t.Fatal("wrong codec")
						}
						a, e := pqDecodeFlat(r, orig, &d.Chunks[i])
						if e != nil {
							t.Fatal(e)
						}
						z, e := pqDecodeFlat(dst, newf, &newf.RowGroups[g].Chunks[i])
						if e != nil {
							t.Fatal(e)
						}
						at, bt, n := 0, 0, 0
						for row := range a.rows {
							v := a.value(row, &at)
							if !keep5040(mode, row) {
								continue
							}
							w := z.value(n, &bt)
							if !bytes.Equal(v, w) || (v == nil) != (w == nil) {
								t.Fatal(x.File, mode, codec.name, g, i, row)
							}
							n++
						}
						if n != z.rows {
							t.Fatal("column rows")
						}
					}
				}
				name := fmt.Sprintf("%s-%s-%s.parquet", strings.TrimSuffix(x.File, ".parquet"), mode, codec.name)
				if e = os.WriteFile(filepath.Join(out, name), b.Bytes(), 0600); e != nil {
					t.Fatal(e)
				}
				t.Logf("source=%s mode=%s codec=%s file=%s rows=%d bytes=%d wire_sha=%x total_alloc=%d wall_ms=%.3f exact=true", x.File, mode, codec.name, name, expectedRows, total, sha256.Sum256(b.Bytes()), m1.TotalAlloc-m0.TotalAlloc, float64(elapsed.Microseconds())/1000)
			}
		}
	}
}
