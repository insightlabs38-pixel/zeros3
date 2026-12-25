package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type rec778 struct {
	sum  [32]byte
	data []byte
}

func build778(t *testing.T, s *Store, rs []rec778, ctx *packDict, compress bool) (int64, int) {
	t.Helper()
	b, e := s.newPackBuilder(tierHot, nil, len(rs)+2)
	if e != nil {
		t.Fatal(e)
	}
	comp := newPackCompressor()
	if ctx != nil {
		b.addEncoded(ctx.sha, len(ctx.data), ctx.data, packCodecPresetDict)
		comp.blk = ctx
	}
	want := map[[32]byte][]byte{}
	used := 0
	for _, r := range rs {
		want[r.sum] = r.data
		out, codec := r.data, byte(packCodecRaw)
		if compress {
			out, codec = comp.encodeIndependent(r.data)
			if ctx != nil {
				if q := comp.encodePreset(r.data, len(out)); q != nil {
					out, codec = q, packCodecPreset
					used++
				}
			}
		}
		b.addEncoded(r.sum, len(r.data), out, codec)
	}
	if ctx != nil {
		b.addDictCopy(ctx, packCodecPresetDict)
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
	if e != nil || count != len(rs) {
		t.Fatal("native packed exact", count, len(rs), e)
	}
	info, e := os.Stat(path)
	if e != nil {
		t.Fatal(e)
	}
	return info.Size(), used
}
func probe778(rs []rec778, budget int) (float64, bool, int) {
	var train, hold []rec778
	for _, r := range rs {
		if r.sum[31]&1 == 0 {
			train = append(train, r)
		} else {
			hold = append(hold, r)
		}
	}
	choose := func(rows []rec778, limit int) [][]byte {
		if len(rows) == 0 {
			return nil
		}
		n := min(len(rows), limit/len(rows[0].data))
		if n <= 0 {
			return nil
		}
		out := make([][]byte, n)
		for i := range n {
			out[i] = rows[i*len(rows)/n].data
		}
		return out
	}
	trainSet, held := choose(train, budget/2), choose(hold, budget/2)
	if len(trainSet) < 4 || len(held) == 0 {
		return 0, false, 0
	}
	ctx := coverPackDict(trainSet, smallContextBytes)
	if ctx == nil {
		return 0, false, 0
	}
	c := newPackCompressor()
	c.blk = &packDict{data: ctx}
	var raw, stored, read, saved int
	for _, x := range trainSet {
		read += len(x)
	}
	for _, x := range held {
		read += len(x)
		p, _ := c.encodeIndependent(x)
		if q := c.encodePreset(x, len(p)); q != nil {
			saved += len(p) - len(q)
			p = q
		}
		raw += len(x)
		stored += len(p)
	}
	total := len(rs) * len(rs[0].data)
	cost := 2*len(ctx) + len(packDictCopyMagic) + 2*packRecordBytes
	// Price the sampled context itself and fall back when it cannot pay native 25% margin.
	if saved*len(rs)*4 <= 5*cost*len(held) {
		return float64(raw-stored)/float64(raw) - float64(saved)/float64(raw), false, read
	}
	return float64(raw-stored)/float64(raw) - float64(cost)/float64(total), true, read
}
func TestBacklogContext778(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_778_ROOT")
	logs, _ := filepath.Glob(filepath.Join(root, "f49-measure", "*data", "*.log"))
	slices.Sort(logs)
	if len(logs) < 8 {
		t.Fatal("logs absent", logs)
	}
	decoy, e := os.ReadFile("/tmp/zs-pythia772/late-b-subset.safetensors")
	if e != nil {
		t.Fatal(e)
	}
	for _, path := range logs {
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		for _, width := range []int{1024, 2048} {
			for _, mix := range []int{0, 50, 75} {
				t.Run(fmt.Sprintf("%s/%d/%d", filepath.Base(path), width, mix), func(t *testing.T) {
					var rs []rec778
					seen := map[[32]byte]bool{}
					for off, i := 0, 0; off+width <= len(raw); off, i = off+width, i+1 {
						v := raw[off : off+width]
						if (i*37)%100 < mix {
							at := (i*131071 + 177) % (len(decoy) - width)
							v = decoy[at : at+width]
						}
						sum := sha256.Sum256(v)
						if !seen[sum] {
							seen[sum] = true
							rs = append(rs, rec778{sum, v})
						}
					}
					if len(rs) < smallContextMinRecords {
						t.Skip("under minimum records")
					}
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					live := &liveSet{chunks: newDigestTable(len(rs)), manifests: newDigestTable(0)}
					sink := s.newPackSink(32 << 20)
					var candidates []compactCandidate
					by := map[[32]byte][]byte{}
					for _, r := range rs {
						if e = sink.putEncoded(r.sum, r.data, r.data, packCodecRaw); e != nil {
							t.Fatal(e)
						}
						live.chunks.put(r.sum, int64(len(r.data)))
						candidates = append(candidates, compactCandidate{sum: r.sum, size: int64(len(r.data))})
						by[r.sum] = r.data
					}
					if e = sink.Flush(); e != nil {
						t.Fatal(e)
					}
					sampler := newRawSampler(s.packSnap(), live, 0)
					now := time.Now()
					var stock float64
					var count int
					for _, u := range s.packUsagesLive(live) {
						if u.rawCandidate() {
							x, e := sampler.saving(u, rawSamplePackBytes)
							if e != nil {
								t.Fatal(e)
							}
							stock = x
							count++
						}
					}
					stockTime := time.Since(now)
					sampleBytes := sampler.read
					sampler.close()
					if count != 1 {
						t.Fatal("expected one raw pack", count)
					}
					now = time.Now()
					pred, used, read := probe778(rs, rawSamplePackBytes)
					if read == 0 {
						pred = stock
					}
					probeTime := time.Since(now)
					now = time.Now()
					ctx := chooseSmallRecordContext(candidates, func(k [32]byte) ([]byte, error) { return by[k], nil }, newPackCompressor())
					contextTime := time.Since(now)
					rawBytes, _ := build778(t, s, rs, nil, false)
					noCtx, _ := build778(t, s, rs, nil, true)
					actual, ctxUsed := build778(t, s, rs, ctx, true)
					gain := float64(rawBytes-actual) / float64(rawBytes)
					t.Logf("context778 dataset=%s width=%d mixture=%d records=%d stock=%.6f probe=%.6f actual=%.6f raw=%d independent=%d native_context_pack=%d native_context_records=%d probe_context=%t probe_bytes=%d stock_bytes=%d stock_time=%s probe_time=%s full_context_time=%s threshold_stock=%t threshold_probe=%t threshold_actual=%t", filepath.Base(path), width, mix, len(rs), stock, pred, gain, rawBytes, noCtx, actual, ctxUsed, used, read, sampleBytes, stockTime, probeTime, contextTime, stock >= .25, pred >= .25, gain >= .25)
				})
			}
		}
	}
}
