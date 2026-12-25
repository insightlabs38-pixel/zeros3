package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Standalone test-owned acceleration record decoder. Original output bytes
// and original command vectors are not provided. Validate the recorded
// full plaintext and output identities, and reconstruct via the unchanged
// native writer's single-final-block representation.
func replayBrWire1017(plain, frame []byte) ([]byte, error) {
	if len(frame) < 9 || !bytes.Equal(frame[:5], []byte("BRCP1")) {
		return nil, fmt.Errorf("frame header")
	}
	q, w := int(frame[5]), int(frame[6])
	prev1, prev2 := frame[7], frame[8]
	b := frame[9:]
	if q < 5 || q > 9 || w < 17 || w > 24 {
		return nil, fmt.Errorf("params")
	}
	pull := func() (uint64, error) {
		v, n := binary.Uvarint(b)
		if n <= 0 {
			return 0, fmt.Errorf("length")
		}
		b = b[n:]
		return v, nil
	}
	hint, e := pull()
	if e != nil || hint > 0xffffffff {
		return nil, fmt.Errorf("hint")
	}
	count, e := pull()
	if e != nil || count == 0 || count > uint64(len(plain))+1 {
		return nil, fmt.Errorf("count")
	}
	n, e := pull()
	if e != nil || n != uint64(len(plain)) {
		return nil, fmt.Errorf("plain size")
	}
	outn, e := pull()
	if e != nil || outn == 0 || outn > 1<<28 || len(b) < 64 {
		return nil, fmt.Errorf("output size")
	}
	ph, oh := [32]byte(b[:32]), [32]byte(b[32:64])
	b = b[64:]
	if sha256.Sum256(plain) != ph {
		return nil, fmt.Errorf("plain identity")
	}
	cmds, e := brDecode1012(b, int(count))
	if e != nil {
		return nil, e
	}
	enc := hcBrotliz3_newEncoder(hcBrotliz3Params{Quality: q, LgWin: w, SizeHint: uint32(hint)})
	lin := make([]byte, 2+len(plain)+16)
	lin[0], lin[1] = prev2, prev1
	copy(lin[2:], plain)
	ctxn, ctx := hcBrotliz3_decideLiteralContexts(lin, 2, len(plain), q, int(hint))
	mb := hcBrotliz3_buildMetaBlockGreedy(lin, 2, prev1, prev2, ctxn, ctx, cmds)
	enc.w.storeMetaBlock(lin, 2, len(plain), prev1, prev2, true, cmds, mb)
	out := enc.w.buf
	if enc.w.nacc != 0 || uint64(len(out)) != outn || sha256.Sum256(out) != oh {
		return nil, fmt.Errorf("output identity")
	}
	return out, nil
}
func TestBacklogBrotliWire1017(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1017_PQ")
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
			type witness struct {
				plain, original []byte
				q               int
			}
			var total, eligible int
			wits := map[[32]byte]witness{}
			store, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer store.Close()
			comp := newPackCompressor()
			comp.native = true
			builder, e := store.newPackBuilder(tierCold, comp, 64)
			if e != nil {
				t.Fatal(e)
			}
			defer builder.Abort()
			for _, rg := range f.RowGroups {
				for _, c := range rg.Chunks {
					if c.Codec != repPQCodecBrotli {
						continue
					}
					decoder := repPQNewCompressor(c.Codec, lim)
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
						plain, rec, e := decoder.Analyze(payload, want)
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
						p, e := brCompact1012(block.cmd, true, flate.BestCompression)
						if e != nil {
							return e
						}
						frame := frameBr1014(block, plain, payload, p)
						got, e := replayBrWire1017(plain, frame)
						if e != nil || !bytes.Equal(got, payload) {
							return fmt.Errorf("independent frame replay %v", e)
						}
						sum := sha256.Sum256(frame)
						if old, ok := wits[sum]; ok {
							if !bytes.Equal(old.plain, plain) || !bytes.Equal(old.original, payload) {
								return fmt.Errorf("witness identity")
							}
						} else {
							wits[sum] = witness{bytes.Clone(plain), bytes.Clone(payload), q}
							builder.Add(sum, frame)
						}
						eligible++
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			if eligible == 0 {
				t.Logf("brwire1017 no predictor eligibility %s", name)
				return
			}
			path, entries, e := builder.Finish()
			if e != nil {
				t.Fatal(e)
			}
			defer os.Remove(path)
			var seen int
			var base, compact time.Duration
			_, actual, e := verifyPackFileWhile(path, func(r packEntry, logical, _ []byte) bool {
				wit, ok := wits[r.sha]
				if !ok {
					return false
				}
				seen++
				got, e := replayBrWire1017(wit.plain, logical)
				if e != nil || !bytes.Equal(got, wit.original) {
					return false
				}
				dec, e := hcBrotliz3Decode(got, len(wit.plain))
				if e != nil || !bytes.Equal(dec, wit.plain) {
					return false
				}
				for trial := 0; trial < 3; trial++ {
					for j := 0; j < 2; j++ {
						arm := (trial + j) % 2
						at := time.Now()
						var got []byte
						var e error
						if arm == 0 {
							got, e = hcBrotliz3Encode(wit.plain, wit.q, 22)
							base += time.Since(at)
						} else {
							got, e = replayBrWire1017(wit.plain, logical)
							compact += time.Since(at)
						}
						if e != nil || !bytes.Equal(got, wit.original) {
							return false
						}
					}
				}
				return true
			})
			if e != nil || seen != len(wits) || len(actual) != len(entries) || len(entries) != len(wits) {
				t.Fatal("actual persisted frame pack", e, seen, len(wits))
			}
			st, e := os.Stat(path)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("brwire1017 corpus=%s all_pages=%d eligible=%d unique_actual_frames=%d actual_pack_bytes=%d original_full_sha=%x producer_replay_3x=%s independent_frame_replay_3x=%s", name, total, eligible, seen, st.Size(), sha256.Sum256(body), base, compact)
		})
	}
}
