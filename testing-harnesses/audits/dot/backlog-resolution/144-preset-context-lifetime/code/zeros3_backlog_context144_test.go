package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type ctx144Rec struct {
	data    []byte
	sum     [32]byte
	stored  []byte
	codec   byte
	current bool
	ordinal int
}

func ctx144Pack(t *testing.T, s *Store, ctx []byte, recs []ctx144Rec) int64 {
	t.Helper()
	b, e := s.newPackBuilder(tierHot, nil, len(recs)+2)
	if e != nil {
		t.Fatal(e)
	}
	var d *packDict
	if len(ctx) > 0 {
		d = &packDict{sha: sha256.Sum256(ctx), copySHA: sha256.Sum256(append([]byte(packDictCopyMagic), ctx...)), data: ctx}
		b.addEncoded(d.sha, len(ctx), ctx, packCodecPresetDict)
	}
	want := map[[32]byte][]byte{}
	for _, r := range recs {
		b.addEncoded(r.sum, len(r.data), r.stored, r.codec)
		want[r.sum] = r.data
	}
	if d != nil {
		b.addDictCopy(d, packCodecPresetDict)
	}
	path, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(path)
	count := 0
	_, _, e = verifyPackFileWhile(path, func(ent packEntry, data, stored []byte) bool {
		if isPackDict(ent.codec) {
			return true
		}
		count++
		return bytes.Equal(want[ent.sha], data)
	})
	if e != nil || count != len(recs) {
		t.Fatalf("native verify %d/%d %v", count, len(recs), e)
	}
	st, e := os.Stat(path)
	if e != nil {
		t.Fatal(e)
	}
	return st.Size()
}
func ctx144Encode(ctx []byte, recs []ctx144Rec) ([]ctx144Rec, int) {
	out := slices.Clone(recs)
	comp := newPackCompressor()
	if len(ctx) > 0 {
		comp.blk = &packDict{data: ctx}
	}
	n := 0
	for i := range out {
		p, codec := comp.encodeIndependent(out[i].data)
		if len(ctx) > 0 {
			if q := comp.encodePreset(out[i].data, len(p)); q != nil {
				p, codec = q, packCodecPreset
				n++
			}
		}
		out[i].stored, out[i].codec = bytes.Clone(p), codec
	}
	return out, n
}
func ctx144Cover(ctx []byte, recs []ctx144Rec) *ctxCover {
	c := newCtxCover(ctx)
	for _, r := range recs {
		c.feed(r.data)
	}
	return c
}
func ctx144Train(recs []ctx144Rec, current bool) []byte {
	var train [][]byte
	for _, r := range recs {
		if (!current || r.current) && r.sum[31]&1 == 0 {
			train = append(train, r.data)
		}
	}
	n := min(len(train), smallContextSample)
	sample := make([][]byte, n)
	for i := range sample {
		sample[i] = train[i*len(train)/n]
	}
	return coverPackDict(sample, smallContextBytes)
}
func TestBacklogContext144(t *testing.T) {
	root := os.Getenv("ZEROS3_CONTEXT144_ROOT")
	var paths []string
	for _, d := range []string{"data", "hold-data"} {
		p, _ := filepath.Glob(filepath.Join(root, d, "*.log"))
		paths = append(paths, p...)
	}
	slices.Sort(paths)
	if len(paths) < 8 {
		t.Fatal("missing real log corpus")
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			var records []ctx144Rec
			seen := map[[32]byte]bool{}
			for off, i := 0, 0; off < len(data); off, i = off+1024, i+1 {
				b := data[off:min(len(data), off+1024)]
				if len(b) < 64 {
					continue
				}
				h := sha256.Sum256(b)
				if seen[h] {
					continue
				}
				seen[h] = true
				records = append(records, ctx144Rec{data: b, sum: h, current: i%5 != 0, ordinal: i})
			}
			if len(records) < 64 {
				t.Fatalf("records %d", len(records))
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			// Ordinary native stage is an independent comparator: may select reference coding, preset, or independent.
			batch := make([]compactCandidate, 0, len(records))
			raw := map[[32]byte][]byte{}
			for _, r := range records {
				batch = append(batch, compactCandidate{sum: r.sum, size: int64(len(r.data))})
				raw[r.sum] = r.data
			}
			p, es, e := s.stagePack(tierHot, batch, func(h [32]byte) ([]byte, error) { return raw[h], nil }, func(_ compactCandidate, e error) error { return e }, newPackCompressor())
			if e != nil {
				t.Fatal(e)
			}
			_, _, e = verifyPackFile(p)
			if e != nil {
				t.Fatal(e)
			}
			st, e := os.Stat(p)
			if e != nil {
				t.Fatal(e)
			}
			hist := map[byte]int{}
			for _, v := range es {
				hist[v.codec]++
			}
			os.Remove(p)
			indep, _ := ctx144Encode(nil, records)
			indepSize := ctx144Pack(t, s, nil, indep)
			t.Logf("records=%d initial_exact_independent=%d native_default=%d native_codecs=%v", len(records), indepSize, st.Size(), hist)
			for _, cur := range []bool{false, true} {
				ctx := ctx144Train(records, cur)
				if len(ctx) == 0 {
					t.Fatalf("no context current=%v", cur)
				}
				encoded, used := ctx144Encode(ctx, records)
				if used == 0 {
					t.Logf("current_train=%v no preset members", cur)
					continue
				}
				size := ctx144Pack(t, s, ctx, encoded)
				t.Logf("current_train=%v initial_exact=%d context=%d preset=%d", cur, size, len(ctx), used)
				for epoch := 0; epoch <= 8; epoch++ {
					var live []ctx144Rec
					for _, r := range encoded {
						if epoch > 0 && (!r.current || r.ordinal%16 < epoch-1) {
							continue
						}
						live = append(live, r)
					}
					if len(live) == 0 {
						t.Fatal("empty live set")
					}
					cov := ctx144Cover(ctx, live)
					complete := cov.complete()
					maxHole, run := 0, 0
					for _, present := range cov.byte {
						if present {
							run = 0
						} else {
							run++
							maxHole = max(maxHole, run)
						}
					}
					t.Logf("current_train=%v epoch=%d cover=%t max_uncovered_run=%d short_only=%t", cur, epoch, complete, maxHole, !complete && maxHole < ctxCoverWindow)

					// Only uncovered bytes are considered, per existing exact coverage tracker.
					// No native carry rule is modified. Scrub variants are test-only and must
					// satisfy full existing coverage and decode identity before packing.
					zero, fill := bytes.Clone(ctx), bytes.Clone(ctx)
					// Deterministic live source for a same-length replacement, never dead data.
					donor := live[0].data
					for i, hit := range cov.byte {
						if !hit {
							zero[i] = 0
							fill[i] = donor[i%len(donor)]
						}
					}
					for _, v := range []struct {
						name string
						ctx  []byte
					}{{"zero", zero}, {"live-fill", fill}} {
						ok, failed := 0, 0
						for _, r := range live {
							if r.codec != packCodecPreset {
								continue
							}
							dst := make([]byte, len(r.data))
							if inflateExact(dst, r.stored, v.ctx) == nil && bytes.Equal(dst, r.data) {
								ok++
							} else {
								failed++
							}
						}
						validCover := ctx144Cover(v.ctx, live).complete()
						var size int64
						if ok > 0 && failed == 0 && validCover {
							size = ctx144Pack(t, s, v.ctx, live)
						}
						t.Logf("current_train=%v epoch=%d live=%d original_cover=%t raw_uncovered=%d scrub=%s full_cover=%t exact_preset=%d failed_preset=%d verified_native_size=%d", cur, epoch, len(live), complete, cov.left, v.name, validCover, ok, failed, size)
					}
				}
			}
		})
	}
}
