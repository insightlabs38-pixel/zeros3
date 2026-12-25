package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

type brblock642 struct {
	start, size, quality, win int
	hint                      uint32
	last, stored              bool
	prev1, prev2              byte
	cmd                       []hcBrotliz3_command
}

var brCapture642 bool
var brBlocks642 []brblock642

func captureBr642(e *hcBrotliz3_encoder, n int, last bool) {
	if brCapture642 {
		brBlocks642 = append(brBlocks642, brblock642{e.lastFlush, n, e.quality, e.lgwin, e.hint, last, e.stored, e.prev1, e.prev2, slices.Clone(e.cmds)})
	}
}
func brRecipe642(c []hcBrotliz3_command) (raw, packed []byte, err error) {
	raw = binary.AppendUvarint(nil, uint64(len(c)))
	for _, x := range c {
		for _, v := range []uint32{x.insertLen, x.copyLen, x.distExtra, uint32(x.cmdPrefix), uint32(x.distPrefix)} {
			raw = binary.AppendUvarint(raw, uint64(v))
		}
	}
	var out bytes.Buffer
	w, e := flate.NewWriter(&out, flate.BestSpeed)
	if e != nil {
		return nil, nil, e
	}
	if _, e = w.Write(raw); e != nil {
		return nil, nil, e
	}
	if e = w.Close(); e != nil {
		return nil, nil, e
	}
	return raw, out.Bytes(), nil
}

// Decode only this test's own emitted reference representation; not a production parser.
func brCommands642(p []byte, count int) ([]hcBrotliz3_command, error) {
	r := flate.NewReader(bytes.NewReader(p))
	b, e := io.ReadAll(r)
	ce := r.Close()
	if e != nil || ce != nil {
		return nil, fmt.Errorf("reference inflate: %v %v", e, ce)
	}
	at := 0
	pull := func() (uint64, bool) {
		x, n := binary.Uvarint(b[at:])
		if n <= 0 {
			return 0, false
		}
		at += n
		return x, true
	}
	n, ok := pull()
	if !ok || n != uint64(count) {
		return nil, fmt.Errorf("reference count")
	}
	out := make([]hcBrotliz3_command, count)
	for i := range out {
		var v [5]uint64
		for j := range v {
			var ok bool
			v[j], ok = pull()
			if !ok || v[j] > 0xffffffff {
				return nil, fmt.Errorf("reference command")
			}
		}
		if v[3] > 65535 || v[4] > 65535 {
			return nil, fmt.Errorf("reference prefix")
		}
		out[i] = hcBrotliz3_command{uint32(v[0]), uint32(v[1]), uint32(v[2]), uint16(v[3]), uint16(v[4])}
	}
	if at != len(b) {
		return nil, fmt.Errorf("reference tail")
	}
	return out, nil
}
func brReplay642(block brblock642, body, recipe []byte) ([]byte, error) {
	cmds, e := brCommands642(recipe, len(block.cmd))
	if e != nil {
		return nil, e
	}
	if block.start != 0 || block.size != len(body) || !block.last || block.stored {
		return nil, fmt.Errorf("reference only supports one final compressed block")
	}
	enc := hcBrotliz3_newEncoder(hcBrotliz3Params{Quality: block.quality, LgWin: block.win, SizeHint: block.hint})
	lin := make([]byte, 2+len(body)+16)
	lin[0], lin[1] = block.prev2, block.prev1
	copy(lin[2:], body)
	n, ctx := hcBrotliz3_decideLiteralContexts(lin, 2, len(body), block.quality, int(block.hint))
	mb := hcBrotliz3_buildMetaBlockGreedy(lin, 2, block.prev1, block.prev2, n, ctx, cmds)
	enc.w.storeMetaBlock(lin, 2, len(body), block.prev1, block.prev2, true, cmds, mb)
	if enc.w.nacc != 0 {
		return nil, fmt.Errorf("reference unaligned")
	}
	return enc.w.buf, nil
}
func TestBacklogBrotliCommands642(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_642_PQ")
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	lim := repStructuredParquetLimits()
	lim.Hard = true
	for _, name := range []string{"small-brotli", "large-brotli", "mixed"} {
		t.Run(name, func(t *testing.T) {
			body, e := os.ReadFile(filepath.Join(root, name+".parquet"))
			if e != nil {
				t.Fatal(e)
			}
			f, e := repPQOpen(bytes.NewReader(body), int64(len(body)), lim)
			if e != nil {
				t.Fatal(e)
			}
			comps := map[repPQID][]byte{}
			raw, _, st, e := repPQEncode(bytes.NewReader(body), int64(len(body)), repPQOptions{Limits: lim, Target: 64 << 10}, func(_ string, id repPQID, b []byte) error {
				if old, ok := comps[id]; ok && !bytes.Equal(old, b) {
					return fmt.Errorf("component conflict")
				}
				comps[id] = bytes.Clone(b)
				return nil
			})
			if e != nil {
				t.Fatal("native complete encoding", e)
			}
			get := func(id repPQID) ([]byte, error) {
				b, ok := comps[id]
				if !ok || sha256.Sum256(b) != [32]byte(id) {
					return nil, fmt.Errorf("exact component identity")
				}
				return b, nil
			}
			var out bytes.Buffer
			if e = repPQDecode(&out, raw, get, lim); e != nil || !bytes.Equal(out.Bytes(), body) {
				t.Fatal("native complete original file replay", e)
			}
			var pages, eligible int
			var original, decoded, sideRaw, sidePacked int64
			var sumStock, sumCand time.Duration
			var allocStock, allocCand uint64
			for _, rg := range f.RowGroups {
				for _, c := range rg.Chunks {
					if c.Codec != repPQCodecBrotli {
						continue
					}
					comp := repPQNewCompressor(c.Codec, lim)
					e = f.Pages(bytes.NewReader(body), &c, func(pg *repPQPage, hdr []byte) error {
						payload, e := repPQReadPayload(bytes.NewReader(body), pg)
						if e != nil {
							return e
						}
						want := int64(pg.Uncomp)
						if pg.Type == repPQPageDataV2 {
							if !pg.IsComp {
								return nil
							}
							lv := int64(pg.DefLen) + int64(pg.RepLen)
							payload = payload[lv:]
							want -= lv
						}
						if len(payload) == 0 || want <= 0 {
							return nil
						}
						pages++
						plain, rec, e := comp.Analyze(payload, want)
						if e != nil {
							t.Logf("page not native predictor bytes=%d reason=%v", len(payload), e)
							return nil
						}
						if rec.ID < repPQCompBrotli5 || rec.ID > repPQCompBrotli5+4 {
							return nil
						}
						q := int(rec.ID-repPQCompBrotli5) + 5
						brBlocks642 = nil
						brCapture642 = true
						stock, e := hcBrotliz3Encode(plain, q, 22)
						brCapture642 = false
						if e != nil || !bytes.Equal(stock, payload) {
							return fmt.Errorf("actual exact predictor: %v", e)
						}
						if len(brBlocks642) != 1 || brBlocks642[0].stored || !brBlocks642[0].last {
							return nil
						}
						block := brBlocks642[0]
						brBlocks642 = nil
						unz, z, e := brRecipe642(block.cmd)
						if e != nil {
							return e
						}
						copycmd, e := brCommands642(z, len(block.cmd))
						if e != nil || !slices.Equal(copycmd, block.cmd) {
							return fmt.Errorf("exact command list: %v", e)
						}
						candidate, e := brReplay642(block, plain, z)
						if e != nil || !bytes.Equal(candidate, payload) {
							return fmt.Errorf("exact original compressed page: %v", e)
						}
						check, e := hcBrotliz3Decode(candidate, len(plain))
						if e != nil || !bytes.Equal(check, plain) {
							return fmt.Errorf("exact decoded page: %v", e)
						}
						eligible++
						original += int64(len(payload))
						decoded += int64(len(plain))
						sideRaw += int64(len(unz))
						sidePacked += int64(len(z))
						// Actual producer replay versus command recipe inflate + exact native histogram/bit writer.
						for round := 0; round < 3; round++ {
							for j := 0; j < 2; j++ {
								arm := (round + j) % 2
								var a, b runtime.MemStats
								runtime.GC()
								runtime.ReadMemStats(&a)
								begin := time.Now()
								var res []byte
								var er error
								if arm == 0 {
									res, er = hcBrotliz3Encode(plain, q, 22)
								} else {
									res, er = brReplay642(block, plain, z)
								}
								elapsed := time.Since(begin)
								runtime.ReadMemStats(&b)
								if er != nil || !bytes.Equal(res, payload) {
									return fmt.Errorf("exact repeated page: %v", er)
								}
								if arm == 0 {
									sumStock += elapsed
									allocStock += b.TotalAlloc - a.TotalAlloc
								} else {
									sumCand += elapsed
									allocCand += b.TotalAlloc - a.TotalAlloc
								}
							}
						}
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			t.Logf("real_brotli_pages corpus=%s file_sha=%x native_logical_pages=%d all_brotli_pages=%d eligible=%d original=%d decoded=%d recipe_varint=%d recipe_deflate=%d stock_wall_3x=%s command_wall_3x=%s stock_alloc_3x=%d command_alloc_3x=%d", name, sha256.Sum256(body), st.LogicalPages, pages, eligible, original, decoded, sideRaw, sidePacked, sumStock, sumCand, allocStock, allocCand)
			if pages == 0 {
				t.Fatal("no actual Brotli pages")
			}
		})
	}
}
