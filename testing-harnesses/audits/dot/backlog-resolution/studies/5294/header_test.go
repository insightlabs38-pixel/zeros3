package main

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type cdfPage5294 struct {
	r                 io.ReaderAt
	limit, page, base int64
	cache             []byte
}

func (r *cdfPage5294) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 || off > r.limit || int64(len(p)) > r.limit-off {
		return 0, io.EOF
	}
	done := 0
	for len(p) > 0 {
		if r.cache == nil || off < r.base || off >= r.base+int64(len(r.cache)) {
			r.base = off / r.page * r.page
			n := min(r.page, r.limit-r.base)
			r.cache = make([]byte, int(n))
			k, e := r.r.ReadAt(r.cache, r.base)
			if k != len(r.cache) || e != nil {
				return done, io.ErrUnexpectedEOF
			}
		}
		k := copy(p, r.cache[off-r.base:])
		done += k
		off += int64(k)
		p = p[k:]
	}
	return done, nil
}
func TestCDFHeaderPage5294(t *testing.T) {
	root := os.Getenv("ZS_CDF_ROOT5293")
	a, e := os.Open(filepath.Join(root, "studies/5292/out/oracle.json.gz"))
	must5293(t, e)
	defer a.Close()
	z, e := gzip.NewReader(a)
	must5293(t, e)
	defer z.Close()
	var files []oracleFile5293
	must5293(t, json.NewDecoder(z).Decode(&files))
	totals := map[int64][2]int64{}
	for _, w := range files {
		path := filepath.Join("/tmp/zs-netcdf5292-originals", w.File)
		if _, e := os.Stat(path); os.IsNotExist(e) {
			path = filepath.Join("/tmp/zs-netcdf5292-produced", w.File)
		}
		f, e := os.Open(path)
		must5293(t, e)
		st, e := f.Stat()
		must5293(t, e)
		cap := min(int64(16<<20), st.Size())
		r := &counted5293{r: f}
		m, e := ParseClassicCDF(r, st.Size(), cap)
		must5293(t, e)
		totals[0] = [2]int64{totals[0][0] + r.calls, totals[0][1] + r.bytes}
		for _, page := range []int64{256, 1024, 4096, 16384, 65536} {
			rr := &counted5293{r: f}
			buf := cdfPage5294{r: rr, limit: cap, page: page}
			got, e := ParseClassicCDF(&buf, st.Size(), cap)
			must5293(t, e)
			if !reflect.DeepEqual(m, got) {
				t.Fatal("header semantics", w.File, page)
			}
			totals[page] = [2]int64{totals[page][0] + rr.calls, totals[page][1] + rr.bytes}
			t.Logf("%s page=%d read_calls=%d bytes=%d baseline_calls=%d bytes=%d", w.File, page, rr.calls, rr.bytes, r.calls, r.bytes)
		}
		must5293(t, f.Close())
	}
	for _, page := range []int64{0, 256, 1024, 4096, 16384, 65536} {
		t.Logf("TOTAL page=%d calls=%d bytes=%d", page, totals[page][0], totals[page][1])
	}
}
