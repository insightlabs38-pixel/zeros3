package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type avroFixture2312 struct {
	Name, Codec, File, SHA string
	Bytes, Records         int
	SourceSHA              string `json:"source_sha"`
}

func TestBacklogNativeAvroDecodeOnly2312(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2312"
	data, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	must(e)
	var meta struct{ Fixtures []avroFixture2312 }
	must(json.Unmarshal(data, &meta))
	cases := map[string]map[string]avroFixture2312{}
	for _, f := range meta.Fixtures {
		if cases[f.Name] == nil {
			cases[f.Name] = map[string]avroFixture2312{}
		}
		cases[f.Name][f.Codec] = f
	}
	for name, fs := range cases {
		t.Run(name, func(t *testing.T) {
			var oldRows [][]byte
			for _, codec := range []string{"null", "zstandard"} {
				f := fs[codec]
				p, e := os.ReadFile(filepath.Join(dir, "fixtures", f.File))
				must(e)
				if len(p) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(p)) != f.SHA {
					t.Fatal("real external producer fixture")
				}
				av, e := bergAvroOpen(p)
				must(e)
				if av.codec != codec {
					t.Fatal("codec", av.codec)
				}
				var rows [][]byte
				h := sha256.New()
				must(av.each(nil, func(r *bergAvroRecord) error {
					id, ok := r.long(1, "id")
					if !ok || id != int64(len(rows)) {
						return fmt.Errorf("row identity")
					}
					n, ok := r.text(2, "name")
					if !ok || n != name {
						return fmt.Errorf("row name")
					}
					_, raw, _ := r.value(3, "payload")
					l, k := binary.Varint(raw)
					if k <= 0 || l < 0 || int64(len(raw)-k) != l {
						return fmt.Errorf("payload parse")
					}
					h.Write(raw[k:])
					rows = append(rows, bytes.Clone(r.join()))
					return nil
				}))
				if len(rows) != f.Records || fmt.Sprintf("%x", h.Sum(nil)) != f.SourceSHA {
					t.Fatal("actual exact decoded external rows", len(rows), f.SourceSHA)
				}
				if codec == "null" {
					oldRows = rows
					continue
				}
				if len(oldRows) != len(rows) {
					t.Fatal("null control rows")
				}
				for i := range rows {
					if !bytes.Equal(rows[i], oldRows[i]) {
						t.Fatal("exact encoded row differs", i)
					}
				}
				var blocks [][]byte
				for b := av.blocks; len(b) > 0; {
					_, n := binary.Varint(b)
					if n <= 0 {
						t.Fatal("external block count")
					}
					b = b[n:]
					sz, k := binary.Varint(b)
					if k <= 0 || sz < 0 || int64(len(b)-k-16) < sz {
						t.Fatal("external block size")
					}
					blocks = append(blocks, b[k:k+int(sz)])
					b = b[k+int(sz)+16:]
				}
				var want [][32]byte
				for _, b := range blocks {
					out, e := stockBergAvroDecode2312(codec, b)
					must(e)
					want = append(want, sha256.Sum256(out))
				}
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 2; j++ {
						arm := (rep + j) % 2
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start := time.Now()
						for i, b := range blocks {
							var decoded []byte
							if arm == 0 {
								decoded, e = stockBergAvroDecode2312(codec, b)
							} else {
								decoded, e = bergAvroDecode(codec, b)
							}
							must(e)
							if sha256.Sum256(decoded) != want[i] {
								t.Fatal("exact external compressed block", i)
							}
						}
						wall := time.Since(start)
						runtime.ReadMemStats(&after)
						t.Logf("actual blocks=%d arm=%d rep=%d compressed=%d alloc=%d wall=%s", len(blocks), arm, rep, len(p), after.TotalAlloc-before.TotalAlloc, wall)
					}
				}
				// Ordinary truncated input keeps the incumbent refusal and error, not an
				// alternate partial output. Whole Avro truncation cannot produce a record.
				b := blocks[0]
				if len(b) > 4 {
					_, oldErr := stockBergAvroDecode2312(codec, b[:len(b)-1])
					_, newErr := bergAvroDecode(codec, b[:len(b)-1])
					if oldErr == nil || newErr == nil || oldErr.Error() != newErr.Error() {
						t.Fatal("exact truncated-block fallback", oldErr, newErr)
					}
				}
				truncated, e := bergAvroOpen(p[:len(p)-1])
				if e == nil {
					e = truncated.each(nil, func(*bergAvroRecord) error { return nil })
				}
				if e == nil {
					t.Fatal("truncated external container accepted")
				}
			}
		})
	}
}
