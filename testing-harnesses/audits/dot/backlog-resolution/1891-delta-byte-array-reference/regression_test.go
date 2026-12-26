package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogDeltaByteArray1891(t *testing.T) {
	root := "/tmp/zs-resume/studies/1891/data"
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, SHA256         string
		LogicalSHA256        string `json:"logical_sha256"`
		Rows, Present, Bytes int
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	lim := repStructuredParquetLimits()
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(root, r.Name+".parquet"))
			if e != nil || len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
				t.Fatal("source identity")
			}
			src := bytes.NewReader(b)
			f, e := repPQOpen(src, int64(len(b)), lim)
			if e != nil {
				t.Fatal(e)
			}
			a := repPQNewAnalyzer(src, f, lim)
			h := sha256.New()
			var pages, total, present, oldBytes, headerBytes, canonical int
			var cpuWall time.Duration
			var alloc uint64
			for ri := range f.RowGroups {
				for ci := range f.RowGroups[ri].Chunks {
					c := &f.RowGroups[ri].Chunks[ci]
					spec := a.spec(c.Col)
					e = f.Pages(src, c, func(p *repPQPage, _ []byte) error {
						if p.Enc != repPQEncDeltaBA {
							return fmt.Errorf("unexpected encoding %d", p.Enc)
						}
						levels, values, cr, e := a.readPage(c, p, spec)
						if e != nil {
							return e
						}
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						t0 := time.Now()
						pc, lay, e := refPQdecodePage1891(p, spec, nil, levels, values, lim)
						cpuWall += time.Since(t0)
						runtime.ReadMemStats(&after)
						alloc += after.TotalAlloc - before.TotalAlloc
						if e != nil {
							return e
						}
						v, ok := refEncodeDeltaBA1891(&pc.vals, lay.Delta)
						if !ok || !bytes.Equal(v, values) {
							return fmt.Errorf("exact original delta value section")
						}
						lay.LvlExpl = spec.MaxDef > 0
						levelWire, ok := repPQencodeLevels(p, spec, pc.defs, lay)
						if !ok || !bytes.Equal(levelWire, levels) {
							return fmt.Errorf("exact levels")
						}
						cp := a.comp(c.Codec)
						var payload []byte
						if p.Type == repPQPageDataV2 {
							q, e := cp.Replay(cr, v)
							if e != nil {
								return e
							}
							payload = append(append([]byte(nil), levelWire...), q...)
						} else {
							payload, e = cp.Replay(cr, append(append([]byte(nil), levelWire...), v...))
							if e != nil {
								return e
							}
						}
						orig, e := repPQReadPayload(src, p)
						if e != nil || !bytes.Equal(payload, orig) {
							return fmt.Errorf("original compressed payload identity %v", e)
						}
						vi := 0
						for i := 0; i < pc.n; i++ {
							if spec.MaxDef > 0 && !spec.present(pc.defs[i]) {
								h.Write([]byte{0})
								continue
							}
							h.Write([]byte{1})
							h.Write(pc.vals.at(vi))
							vi++
						}
						if vi != pc.present {
							return fmt.Errorf("present mismatch")
						}
						pages++
						total += pc.n
						present += pc.present
						oldBytes += len(values)
						headerBytes += len(lay.Delta)
						canonical += len(pc.vals.buf)
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			if total != r.Rows || present != r.Present || fmt.Sprintf("%x", h.Sum(nil)) != r.LogicalSHA256 {
				t.Fatalf("independent Arrow logical identity rows=%d present=%d digest=%x", total, present, h.Sum(nil))
			}
			t.Logf("actual pages=%d rows=%d present=%d compressed source=%d original_value_bytes=%d exact_length_streams=%d canonical_value_bytes=%d decode_wall=%s alloc=%d", pages, total, present, len(b), oldBytes, headerBytes, canonical, cpuWall, alloc)
		})
	}
}
