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
	"time"
)

func TestBacklogReferenceDeltaInteger1925(t *testing.T) {
	dir := "/tmp/zs-resume/studies/1925/data"
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	type fixture struct {
		Name, SHA256                string
		LogicalSHA256               string `json:"logical_sha256"`
		Width, Rows, Present, Bytes int
		Dir                         string `json:"-"`
	}
	var rows []fixture
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	for i := range rows {
		rows[i].Dir = dir
	}
	otherDir := "/tmp/zs-resume/studies/1924/data"
	otherRaw, e := os.ReadFile(filepath.Join(otherDir, "ordinal-receipts.json"))
	if e != nil {
		t.Fatal(e)
	}
	var other []fixture
	if e = json.Unmarshal(otherRaw, &other); e != nil {
		t.Fatal(e)
	}
	if len(other) != 8 {
		t.Fatal("second producer integer cases")
	}
	for i := range other {
		other[i].Dir = otherDir
	}
	rows = append(rows, other...)
	lim := repStructuredParquetLimits()
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(r.Dir, r.Name+".parquet"))
			if e != nil || len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
				t.Fatal("actual source")
			}
			src := bytes.NewReader(b)
			f, e := repPQOpen(src, int64(len(b)), lim)
			if e != nil {
				t.Fatal(e)
			}
			a := repPQNewAnalyzer(src, f, lim)
			h := sha256.New()
			var pages, total, present, oldBytes, canonical, layoutBytes int
			var originalPrice, referencePrice int64
			var elapsed time.Duration
			for ri := range f.RowGroups {
				for ci := range f.RowGroups[ri].Chunks {
					c := &f.RowGroups[ri].Chunks[ci]
					spec := a.spec(c.Col)
					if r.Width == 4 && spec.Phys != repPQTInt32 || r.Width == 8 && spec.Phys != repPQTInt64 {
						continue
					}
					e = f.Pages(src, c, func(p *repPQPage, _ []byte) error {
						if p.Enc != repPQEncDeltaBin {
							return fmt.Errorf("unexpected physical encoding %d", p.Enc)
						}
						levels, values, crec, e := a.readPage(c, p, spec)
						if e != nil {
							return e
						}
						st := time.Now()
						canon, layout, e := decodeIntRef1925(values, r.Width, lim.MaxPage)
						if e != nil {
							return e
						}
						v, e := encodeIntRef1925(canon, layout, r.Width)
						elapsed += time.Since(st)
						if e != nil || !bytes.Equal(v, values) {
							return fmt.Errorf("exact integer value wire %v", e)
						}
						plain := *p
						plain.Enc = repPQEncPlain
						pc, lay, e := repPQdecodePage(&plain, spec, nil, levels, canon, lim)
						if e != nil {
							return e
						}
						lay.LvlExpl = spec.MaxDef > 0
						lb, ok := repPQencodeLevels(p, spec, pc.defs, lay)
						if !ok || !bytes.Equal(lb, levels) {
							return fmt.Errorf("native exact level replay")
						}
						cp := a.comp(c.Codec)
						var payload []byte
						if p.Type == repPQPageDataV2 {
							z, e := cp.Replay(crec, v)
							if e != nil {
								return e
							}
							payload = append(append([]byte(nil), lb...), z...)
						} else {
							payload, e = cp.Replay(crec, append(append([]byte(nil), lb...), v...))
							if e != nil {
								return e
							}
						}
						orig, e := repPQReadPayload(src, p)
						if e != nil || !bytes.Equal(orig, payload) {
							return fmt.Errorf("physical compressed payload mismatch %v", e)
						}
						vi := 0
						for i := 0; i < pc.n; i++ {
							if spec.MaxDef > 0 && !spec.present(pc.defs[i]) {
								h.Write([]byte{0})
								continue
							}
							h.Write([]byte{1})
							value := pc.vals.at(vi)
							if len(value) != r.Width {
								return fmt.Errorf("canonical width")
							}
							h.Write(value)
							vi++
						}
						if vi != pc.present {
							return fmt.Errorf("present count")
						}
						pages++
						total += pc.n
						present += pc.present
						oldBytes += len(values)
						canonical += len(canon)
						layoutBytes += len(layout)
						originalPrice += packPriceLen(values)
						referencePrice += packPriceLen(canon) + packPriceLen(layout)
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			if total != r.Rows || present != r.Present || fmt.Sprintf("%x", h.Sum(nil)) != r.LogicalSHA256 {
				t.Fatal("independent Arrow logical values", total, present)
			}
			t.Logf("file=%s width=%d pages=%d rows=%d present=%d originalValues=%d exactLayout=%d canonicalBytes=%d estimatedOriginalPagePrice=%d estimatedCanonicalPlusLayout=%d decoderReplayWall=%v", r.Name, r.Width, pages, total, present, oldBytes, layoutBytes, canonical, originalPrice, referencePrice, elapsed)
		})
	}
	b := binary.AppendUvarint(nil, 128)
	b = binary.AppendUvarint(b, 4)
	b = binary.AppendUvarint(b, 2)
	b = binary.AppendVarint(b, 5)
	b = binary.AppendVarint(b, -1)
	b = append(b, 3, 255, 200, 17)
	b = append(b, 0xab, 0x17, 0x33, 0x20, 0xaa, 0x8f, 0x67, 0x55, 0xee, 0xf0, 0xc7, 0x99)
	canonical, layout, e := decodeIntRef1925(b, 4, 4096)
	if e != nil || !bytes.Equal(canonical, []byte{5, 0, 0, 0, 7, 0, 0, 0}) {
		t.Fatal("declared arbitrary padding and unused widths", e, canonical)
	}
	replay, e := encodeIntRef1925(canonical, layout, 4)
	if e != nil || !bytes.Equal(replay, b) {
		t.Fatal("exact arbitrary padding preservation", e)
	}
	t.Log("controlled legal arbitrary unused width and padding bytes exact")
}
