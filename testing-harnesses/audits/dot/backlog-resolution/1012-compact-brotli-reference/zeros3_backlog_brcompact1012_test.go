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
	"slices"
	"testing"
	"time"
)

func brCompact1012(c []hcBrotliz3_command, column bool, level int) ([]byte, error) {
	vals := make([][4]uint32, len(c))
	delta := false
	for i, x := range c {
		lenDelta := int32(x.copyLenCode()) - int32(x.copyLength())
		delta = delta || lenDelta != 0
		vals[i] = [4]uint32{x.insertLen, x.copyLength(), uint32(lenDelta<<1) ^ uint32(lenDelta>>31), x.restoreDistanceCode()}
	}
	raw := binary.AppendUvarint(nil, uint64(len(c)))
	var flags byte
	if column {
		flags |= 1
	}
	if delta {
		flags |= 2
	}
	raw = append(raw, flags)
	put := func(i, j int) { raw = binary.AppendUvarint(raw, uint64(vals[i][j])) }
	if column {
		for j := 0; j < 4; j++ {
			if j == 2 && !delta {
				continue
			}
			for i := range vals {
				put(i, j)
			}
		}
	} else {
		for i := range vals {
			for j := 0; j < 4; j++ {
				if j == 2 && !delta {
					continue
				}
				put(i, j)
			}
		}
	}
	var b bytes.Buffer
	w, e := flate.NewWriter(&b, level)
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(raw); e != nil {
		w.Close()
		return nil, e
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
func brDecode1012(p []byte, count int) ([]hcBrotliz3_command, error) {
	r := flate.NewReader(bytes.NewReader(p))
	b, e := io.ReadAll(r)
	ce := r.Close()
	if e != nil || ce != nil {
		return nil, fmt.Errorf("inflate")
	}
	pull := func() (uint64, bool) {
		v, n := binary.Uvarint(b)
		if n <= 0 {
			return 0, false
		}
		b = b[n:]
		return v, true
	}
	n, ok := pull()
	if !ok || n != uint64(count) || len(b) == 0 {
		return nil, fmt.Errorf("count")
	}
	f := b[0]
	b = b[1:]
	if f&^byte(3) != 0 {
		return nil, fmt.Errorf("flags")
	}
	vals := make([][4]uint32, count)
	get := func(i, j int) bool {
		v, ok := pull()
		if !ok || v > 0xffffffff {
			return false
		}
		vals[i][j] = uint32(v)
		return true
	}
	if f&1 != 0 {
		for j := 0; j < 4; j++ {
			if j == 2 && f&2 == 0 {
				continue
			}
			for i := range vals {
				if !get(i, j) {
					return nil, fmt.Errorf("column")
				}
			}
		}
	} else {
		for i := range vals {
			for j := 0; j < 4; j++ {
				if j == 2 && f&2 == 0 {
					continue
				}
				if !get(i, j) {
					return nil, fmt.Errorf("row")
				}
			}
		}
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("tail")
	}
	out := make([]hcBrotliz3_command, count)
	for i, v := range vals {
		if v[1] == 0 {
			out[i].initInsert(v[0])
		} else {
			delta := int32(v[2]>>1) ^ -int32(v[2]&1)
			out[i].init(v[0], v[1], delta, v[3])
		}
	}
	return out, nil
}
func brReplayCompact1012(block brblock642, plain, p []byte) ([]byte, error) {
	cmds, e := brDecode1012(p, len(block.cmd))
	if e != nil {
		return nil, e
	}
	if !slices.Equal(cmds, block.cmd) {
		return nil, fmt.Errorf("command representation not exact")
	}
	enc := hcBrotliz3_newEncoder(hcBrotliz3Params{Quality: block.quality, LgWin: block.win, SizeHint: block.hint})
	lin := make([]byte, 2+len(plain)+16)
	lin[0], lin[1] = block.prev2, block.prev1
	copy(lin[2:], plain)
	n, ctx := hcBrotliz3_decideLiteralContexts(lin, 2, len(plain), block.quality, int(block.hint))
	mb := hcBrotliz3_buildMetaBlockGreedy(lin, 2, block.prev1, block.prev2, n, ctx, cmds)
	enc.w.storeMetaBlock(lin, 2, len(plain), block.prev1, block.prev2, true, cmds, mb)
	if enc.w.nacc != 0 {
		return nil, fmt.Errorf("unaligned")
	}
	return enc.w.buf, nil
}
func TestBacklogCompactBrotli1012(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1012_PQ")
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
			raw, _, _, e := repPQEncode(bytes.NewReader(body), int64(len(body)), repPQOptions{Limits: lim, Target: 64 << 10}, func(_ string, id repPQID, b []byte) error {
				if old, ok := comps[id]; ok && !bytes.Equal(old, b) {
					return fmt.Errorf("component")
				}
				comps[id] = bytes.Clone(b)
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			get := func(id repPQID) ([]byte, error) {
				b, ok := comps[id]
				if !ok || sha256.Sum256(b) != [32]byte(id) {
					return nil, fmt.Errorf("identity")
				}
				return b, nil
			}
			var out bytes.Buffer
			if e = repPQDecode(&out, raw, get, lim); e != nil || !bytes.Equal(out.Bytes(), body) {
				t.Fatal("exact full file", e)
			}
			var total, eligible, unsupported, original, legacy int
			var costs, wins [3]int
			var times [3]time.Duration
			for _, rg := range f.RowGroups {
				for _, c := range rg.Chunks {
					if c.Codec != repPQCodecBrotli {
						continue
					}
					comp := repPQNewCompressor(c.Codec, lim)
					e = f.Pages(bytes.NewReader(body), &c, func(pg *repPQPage, _ []byte) error {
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
						total++
						plain, rec, e := comp.Analyze(payload, want)
						if e != nil || rec.ID < repPQCompBrotli5 || rec.ID > repPQCompBrotli5+4 {
							return nil
						}
						q := int(rec.ID-repPQCompBrotli5) + 5
						brBlocks642 = nil
						brCapture642 = true
						stock, e := hcBrotliz3Encode(plain, q, 22)
						brCapture642 = false
						if e != nil || !bytes.Equal(stock, payload) {
							return fmt.Errorf("native predictor %v", e)
						}
						if len(brBlocks642) != 1 || brBlocks642[0].stored || !brBlocks642[0].last {
							return nil
						}
						block := brBlocks642[0]
						brBlocks642 = nil
						_, z, e := brRecipe642(block.cmd)
						if e != nil {
							return e
						}
						var packed [3][]byte
						for i, o := range []struct {
							col   bool
							level int
						}{{false, flate.BestSpeed}, {true, flate.BestSpeed}, {true, flate.BestCompression}} {
							packed[i], e = brCompact1012(block.cmd, o.col, o.level)
							if e != nil {
								return e
							}
							cmds, e := brDecode1012(packed[i], len(block.cmd))
							if e != nil {
								return e
							}
							if !slices.Equal(cmds, block.cmd) {
								unsupported++
								return nil
							}
						}
						eligible++
						original += len(payload)
						legacy += len(z)
						for i, p := range packed {
							costs[i] += len(p)
							if len(p)+16 < len(payload) {
								wins[i]++
							}
							at := time.Now()
							got, e := brReplayCompact1012(block, plain, p)
							times[i] += time.Since(at)
							if e != nil || !bytes.Equal(got, payload) {
								return fmt.Errorf("exact page %v", e)
							}
							check, e := hcBrotliz3Decode(got, len(plain))
							if e != nil || !bytes.Equal(check, plain) {
								return fmt.Errorf("exact body %v", e)
							}
						}
						t.Logf("brcompact1012_page corpus=%s commands=%d original=%d legacy=%d inter=%d column=%d column_best=%d", name, len(block.cmd), len(payload), len(z), len(packed[0]), len(packed[1]), len(packed[2]))
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			if eligible == 0 {
				t.Fatal("no authentic eligible native pages")
			}
			t.Logf("brcompact1012_summary corpus=%s full_sha=%x total=%d eligible=%d unsupported=%d original=%d legacy=%d compact_costs=%v winning_pages_with_16B_framing=%v replay_wall=%v", name, sha256.Sum256(body), total, eligible, unsupported, original, legacy, costs, wins, times)
		})
	}
}
