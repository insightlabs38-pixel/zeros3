package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
	"unsafe"
)

func ma946Archive(t *testing.T, name string) []byte {
	t.Helper()
	raw, e := os.ReadFile("../../ma849/archives/curl-8_17_0.tar.gz")
	mustOK(t, e)
	gz, e := gzip.NewReader(bytes.NewReader(raw))
	mustOK(t, e)
	plain := make([]byte, 4<<20)
	_, e = io.ReadFull(gz, plain)
	mustOK(t, e)
	mustOK(t, gz.Close())
	var output bytes.Buffer
	z := zip.NewWriter(&output)
	add := func(name string, mode uint16, data []byte) {
		w, e := z.CreateHeader(&zip.FileHeader{Name: name, Method: mode})
		mustOK(t, e)
		_, e = w.Write(data)
		mustOK(t, e)
	}
	switch name {
	case "small-mixed":
		add("stored", zip.Store, raw[:24<<10])
		add("deflated", zip.Deflate, plain[:64<<10])
	case "entry-fanout":
		for i := 0; i < 128; i++ {
			data := plain[i*32768 : (i+1)*32768]
			mode := uint16(zip.Deflate)
			if i%9 == 0 {
				mode = zip.Store
			}
			add(fmt.Sprintf("entry/%03d", i), mode, data)
		}
	case "wide-deflate":
		add("large", zip.Deflate, plain)
		add("tail", zip.Store, raw[:33<<10])
	}
	mustOK(t, z.Close())
	return output.Bytes()
}

func TestMA946ZipCacheAccounting(t *testing.T) {
	for _, name := range []string{"small-mixed", "entry-fanout", "wide-deflate"} {
		t.Run(name, func(t *testing.T) {
			data := ma946Archive(t, name)
			l := newAuthLab(t)
			l.put("sample.zip", data)
			root, canon, e := l.s.repConstructCanon(l.man("sample.zip"), nil, 0, nil, false)
			mustOK(t, e)
			defer canon.close()
			for _, cap0 := range []int64{2 << 20, 8 << 20, repReadCacheBytes} {
				source := l.s.newRepSource(root.Descs, nil)
				cache := newRepReadCache(cap0)
				env := &repEnv{Src: source, Limits: repProdLimits, Cache: cache, Body: func(h [32]byte, n int64) (io.ReaderAt, error) {
					if h != canon.SHA || n != canon.Size {
						return nil, errRepMissing
					}
					return canon.File, nil
				}}
				c, e := env.open(root.Rep)
				mustOK(t, e)
				if c.Rep.Kind != repKindZip {
					t.Fatal("expected ZIP")
				}
				b, e := readTable(c, len(c.Rep.Members)-1, zipMaxTable)
				mustOK(t, e)
				segs, e := zipParse(c)
				mustOK(t, e)
				var headers, units int64
				var def, raw int
				for _, s := range segs {
					headers += int64(cap(s.units)) * int64(unsafe.Sizeof([]byte(nil)))
					for _, u := range s.units {
						units += int64(len(u))
					}
					if s.kind == zipSegDeflate {
						def++
					}
					if s.kind == zipSegRaw && len(s.raw) > 0 {
						raw++
					}
				}
				if def == 0 || raw == 0 {
					t.Fatal("table retention geometry not represented")
				}
				roster := int64(cap(segs)) * int64(unsafe.Sizeof(zipSeg{}))
				lb := roster + int64(cap(b)) + headers
				cost, ok := cache.derived[c.ID]
				if !ok && cap0 == repReadCacheBytes {
					t.Fatal("no typed cache in the default control")
				}
				var out bytes.Buffer
				n, d, e := env.reconstruct(root.Rep, &out)
				mustOK(t, e)
				if n != int64(len(data)) || d != sha256.Sum256(data) || !bytes.Equal(out.Bytes(), data) {
					t.Fatal("ZIP whole exact replay differs")
				}
				source.close()
				t.Logf("MA946 name=%s cap=%d admit=%v charge=%d reportedCache=%d tableSize=%d tableCapacity=%d roster=%d unitBytes=%d unitHeaders=%d retainedLB=%d deflated=%d", name, cap0, ok, cost.cost, cache.cost, len(b), cap(b), roster, units, headers, lb, def)
			}
		})
	}
}
