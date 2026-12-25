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
func TestBacklogBrotliPrice1014(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1014_PQ")
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	lim := repStructuredParquetLimits()
	lim.Hard = true
	for _, name := range []string{"small-brotli", "large-brotli", "mixed", "hold-logs5", "hold-code7", "hold-logs9"} {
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
			var originals, frames, chosen [][]byte
			var predictOrig, predictFrame int64
			var winner int
			var directReplay, compactReplay time.Duration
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
						frame := frameBr1014(block, plain, payload, packed[2])
						decoded, e := decodeFrameBr1014(block, plain, payload, frame)
						if e != nil || !bytes.Equal(decoded, payload) {
							return fmt.Errorf("framed replay %v", e)
						}
						originals = append(originals, bytes.Clone(payload))
						frames = append(frames, frame)
						po, pf := packPriceLen(payload), packPriceLen(frame)
						predictOrig += po
						predictFrame += pf
						if pf < po {
							chosen = append(chosen, frame)
							winner++
						} else {
							chosen = append(chosen, bytes.Clone(payload))
						}
						for trial := 0; trial < 2; trial++ {
							for j := 0; j < 2; j++ {
								arm := (trial + j) % 2
								at := time.Now()
								var got []byte
								var e error
								if arm == 0 {
									got, e = hcBrotliz3Encode(plain, q, 22)
									directReplay += time.Since(at)
								} else {
									got, e = decodeFrameBr1014(block, plain, payload, frame)
									compactReplay += time.Since(at)
								}
								if e != nil || !bytes.Equal(got, payload) {
									return fmt.Errorf("framed timing %v", e)
								}
							}
						}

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
				t.Logf("brprice1014 corpus=%s no predictor eligibility; no price claim", name)
				return
			}

			for _, native := range []bool{false, true} {
				a, ar, e := actualBrPack1014(t, originals, native)
				if e != nil {
					t.Fatal(e)
				}
				b, br, e := actualBrPack1014(t, frames, native)
				if e != nil {
					t.Fatal(e)
				}
				c, cr, e := actualBrPack1014(t, chosen, native)
				if e != nil {
					t.Fatal(e)
				}
				t.Logf("brprice1014 corpus=%s native=%t pages=%d predicted_original=%d predicted_frame=%d winners=%d original_pack=%d original_records=%d framed_pack=%d framed_records=%d selected_pack=%d selected_records=%d native_replay_2x=%s compact_replay_2x=%s", name, native, eligible, predictOrig, predictFrame, winner, a, ar, b, br, c, cr, directReplay, compactReplay)
			}
			t.Logf("brcompact1012_summary corpus=%s full_sha=%x total=%d eligible=%d unsupported=%d original=%d legacy=%d compact_costs=%v winning_pages_with_16B_framing=%v replay_wall=%v", name, sha256.Sum256(body), total, eligible, unsupported, original, legacy, costs, wins, times)
		})
	}
}

// Test-only concrete framing includes both identities and producer params.
func frameBr1014(block brblock642, plain, original, recipe []byte) []byte {
	f := []byte("BRCP1")
	f = append(f, byte(block.quality), byte(block.win), block.prev1, block.prev2)
	f = binary.AppendUvarint(f, uint64(block.hint))
	f = binary.AppendUvarint(f, uint64(len(block.cmd)))
	f = binary.AppendUvarint(f, uint64(len(plain)))
	f = binary.AppendUvarint(f, uint64(len(original)))
	p, o := sha256.Sum256(plain), sha256.Sum256(original)
	f = append(f, p[:]...)
	f = append(f, o[:]...)
	return append(f, recipe...)
}
func decodeFrameBr1014(block brblock642, plain, original, frame []byte) ([]byte, error) {
	hdr := frameBr1014(block, plain, original, nil)
	if !bytes.HasPrefix(frame, hdr) {
		return nil, fmt.Errorf("frame identity")
	}
	return brReplayCompact1012(block, plain, frame[len(hdr):])
}
func actualBrPack1014(t *testing.T, bodies [][]byte, native bool) (int64, int, error) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		return 0, 0, e
	}
	defer s.Close()
	comp := newPackCompressor()
	comp.native = native
	b, e := s.newPackBuilder(tierCold, comp, len(bodies))
	if e != nil {
		return 0, 0, e
	}
	defer b.Abort()
	seen := map[[32]byte][]byte{}
	for _, v := range bodies {
		sum := sha256.Sum256(v)
		if old, ok := seen[sum]; ok {
			if !bytes.Equal(old, v) {
				return 0, 0, fmt.Errorf("identity")
			}
			continue
		}
		seen[sum] = v
		b.Add(sum, v)
	}
	path, entries, e := b.Finish()
	if e != nil {
		return 0, 0, e
	}
	defer os.Remove(path)
	_, actual, e := verifyPackFileWhile(path, func(r packEntry, logical, _ []byte) bool { return bytes.Equal(logical, seen[r.sha]) })
	if e != nil || len(entries) != len(actual) || len(actual) != len(seen) {
		return 0, 0, fmt.Errorf("actual pack proof %v", e)
	}
	st, e := os.Stat(path)
	if e != nil {
		return 0, 0, e
	}
	return st.Size(), len(entries), nil
}
