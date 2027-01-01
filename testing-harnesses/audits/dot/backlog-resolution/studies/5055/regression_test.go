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

func keep5055(mode string, row int) bool {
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
func TestParquetAdaptiveCodec5055(t *testing.T) {
	in, out := os.Getenv("ZS_SELECT5039"), os.Getenv("ZS_SELECT5055")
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
			}{{"adaptive", 0}} {
				m, e := pqReadMeta(int64(len(src)), read, 0)
				if e != nil {
					t.Fatal(e)
				}
				m.swap = map[int]*pqSwap{}
				var expectedRows int64
				for g, d := range orig.RowGroups {
					var n int64
					for row := range int(d.NumRows) {
						if keep5055(mode, row) {
							n++
						}
					}
					if n == 0 {
						t.Fatal("empty group control")
					}
					expectedRows += n
					m.swap[g] = &pqSwap{rows: n, keep: func(row int) bool { return keep5055(mode, row) }, file: orig, r: r}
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
				stock, er := os.ReadFile(filepath.Join(os.Getenv("ZS_SELECT5040"), strings.TrimSuffix(x.File, ".parquet")+"-"+mode+"-none.parquet"))
				if er != nil {
					t.Fatal(er)
				}
				if mode == "tiny" && !bytes.Equal(stock, b.Bytes()) {
					t.Fatal("tiny output not stock exact")
				}
				if mode != "tiny" && len(b.Bytes()) > len(stock) {
					t.Fatal("adaptive full file expanded", len(b.Bytes()), len(stock))
				}
				if newf.NumRows != expectedRows || len(newf.Columns) != len(orig.Columns) || len(newf.RowGroups) != len(orig.RowGroups) {
					t.Fatal("projection counts")
				}
				for g, d := range orig.RowGroups {
					for i := range orig.Columns {
						if nc := newf.RowGroups[g].Chunks[i].Codec; nc != repPQCodecNone && nc != repPQCodecSnappy {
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
							if !keep5055(mode, row) {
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

func TestParquetAdaptiveMultiPage5055(t *testing.T) {
	f, e := os.Open(filepath.Join(os.Getenv("ZS_PARQUET5035"), "plain.parquet"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	p, e := repPQOpen(f, st.Size(), repStructuredParquetLimits())
	if e != nil {
		t.Fatal(e)
	}
	c, e := pqDecodeFlat(f, p, &p.RowGroups[0].Chunks[0])
	if e != nil || len(c.vals.buf) < 2<<20 {
		t.Fatal("actual multipage source", e)
	}
	md := &tcFields{}
	md.set(1, tcI32, int64(repPQTByteArr))
	md.set(3, tcListType, &tcList{t: tcBinary, items: []any{[]byte("file_path")}})
	for _, n := range []int{1, c.rows} {
		keep := func(row int) bool { return row < n }
		stock, sm, e := pqFlatChunkStock5055(c, keep, md)
		if e != nil {
			t.Fatal(e)
		}
		now, nm, e := pqFlatChunk(c, keep, md)
		if e != nil || !bytes.Equal(stock, now) || !bytes.Equal(tcAppendFields(nil, sm), tcAppendFields(nil, nm)) {
			t.Fatal("tiny/multipage stock exact", n, len(stock), len(now), e)
		}
		t.Logf("actual multi-page control n=%d exact_bytes=%d", n, len(now))
	}
}
