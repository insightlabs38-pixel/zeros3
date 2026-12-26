package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogReferenceDeltaFixed1926(t *testing.T) {
	dir := "/tmp/zs-resume/studies/1926/data"
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, SHA256                string
		LogicalSHA256               string `json:"logical_sha256"`
		Width, Rows, Present, Bytes int
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	lim := repStructuredParquetLimits()
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(dir, r.Name+".parquet"))
			if e != nil || len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
				t.Fatal("actual fixed source identity")
			}
			src := bytes.NewReader(b)
			f, e := repPQOpen(src, int64(len(b)), lim)
			if e != nil {
				t.Fatal(e)
			}
			a := repPQNewAnalyzer(src, f, lim)
			h := sha256.New()
			var pages, total, present, oldBytes, canonBytes, layoutBytes int
			var pOrig, pNew int64
			for ri := range f.RowGroups {
				for ci := range f.RowGroups[ri].Chunks {
					c := &f.RowGroups[ri].Chunks[ci]
					spec := a.spec(c.Col)
					if spec.Phys != repPQTFixedLen || spec.TypeLen != r.Width {
						t.Fatal("actual fixed schema")
					}
					e = f.Pages(src, c, func(p *repPQPage, _ []byte) error {
						if p.Enc != repPQEncDeltaBA {
							return fmt.Errorf("not delta byte array")
						}
						levels, values, crec, e := a.readPage(c, p, spec)
						if e != nil {
							return e
						}
						probe := *p
						probe.Enc = repPQEncPlain
						// The actual encoded count is the first length-stream's value count; nullable pages have fewer values than NumValues.
						// Use a checked independent level decode with a fixed zero-width-independent PLAIN body of expected count.
						// Obtain present count from V2 NumNulls, otherwise use the existing level parser through its native PLAIN geometry.
						count := int(p.NumValues)
						if spec.MaxDef > 0 {
							if p.Type == repPQPageDataV2 {
								count -= int(p.NumNulls)
							} else {
								if len(levels) < 4 {
									return fmt.Errorf("level prefix")
								}
								dv, _, _, used, e := repPQhybridDecode(levels[4:], spec.levelBW(), int(p.NumValues))
								if e != nil || used != len(levels)-4 {
									return fmt.Errorf("level input %v", e)
								}
								count = 0
								for _, v := range dv {
									if int(v) == spec.MaxDef {
										count++
									}
								}
							}
						}
						logical, layout, e := refDeltaBA1926(values, count, lim)
						if e != nil {
							return e
						}
						canon := make([]byte, 0, count*r.Width)
						for i := 0; i < logical.n; i++ {
							v := logical.at(i)
							if len(v) != r.Width+4 || int(binary.LittleEndian.Uint32(v)) != r.Width {
								return fmt.Errorf("fixed length mismatch")
							}
							canon = append(canon, v[4:]...)
						}
						pc, lay, e := repPQdecodePage(&probe, spec, nil, levels, canon, lim)
						if e != nil {
							return e
						}
						if pc.present != count {
							return fmt.Errorf("present mismatch")
						}
						variable := repPQnewRecs(repPQcolSpec{Phys: repPQTByteArr})
						for i := 0; i < pc.vals.n; i++ {
							v := pc.vals.at(i)
							record := binary.LittleEndian.AppendUint32(nil, uint32(len(v)))
							variable.add(append(record, v...))
						}
						replay, yes := refEncodeDeltaBA1926(&variable, layout)
						if !yes || !bytes.Equal(replay, values) {
							return fmt.Errorf("exact fixed value wire")
						}
						lay.LvlExpl = spec.MaxDef > 0
						lb, yes := repPQencodeLevels(p, spec, pc.defs, lay)
						if !yes || !bytes.Equal(lb, levels) {
							return fmt.Errorf("exact levels")
						}
						cp := a.comp(c.Codec)
						var payload []byte
						if p.Type == repPQPageDataV2 {
							z, e := cp.Replay(crec, replay)
							if e != nil {
								return e
							}
							payload = append(append([]byte(nil), lb...), z...)
						} else {
							payload, e = cp.Replay(crec, append(append([]byte(nil), lb...), replay...))
							if e != nil {
								return e
							}
						}
						original, e := repPQReadPayload(src, p)
						if e != nil || !bytes.Equal(original, payload) {
							return fmt.Errorf("exact physical payload")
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
						if vi != count {
							return fmt.Errorf("logical count")
						}
						pages++
						total += pc.n
						present += count
						oldBytes += len(values)
						canonBytes += len(canon)
						layoutBytes += len(layout)
						pOrig += packPriceLen(values)
						pNew += packPriceLen(canon) + packPriceLen(layout)
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			if total != r.Rows || present != r.Present || fmt.Sprintf("%x", h.Sum(nil)) != r.LogicalSHA256 {
				t.Fatal("independent producer logical SHA", total, present)
			}
			t.Logf("file=%s width=%d rows=%d present=%d pages=%d originalValues=%d canonicalFixed=%d exactLayout=%d estimatedOriginal=%d estimatedCanonLayout=%d", r.Name, r.Width, total, present, pages, oldBytes, canonBytes, layoutBytes, pOrig, pNew)
		})
	}
}
