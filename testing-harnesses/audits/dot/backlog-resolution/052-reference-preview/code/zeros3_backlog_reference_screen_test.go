package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type screen51Sample struct {
	rec     int
	bytes   []byte
	partial bool
}
type screen51Seen struct {
	bytes   []byte
	records map[int]bool
}

// Native segment boundaries, exact byte equality on colliding fingerprints.
// Discard clipped edge segments of a partial sample.
func screen51Repeated(samples []screen51Sample) (repeat, total int64) {
	seen := map[uint64][]*screen51Seen{}
	for _, sample := range samples {
		segs := refSegments(nil, sample.bytes, int32(sample.rec))
		if sample.partial {
			if len(segs) <= 2 {
				continue
			}
			segs = segs[1 : len(segs)-1]
		}
		for _, seg := range segs {
			b := sample.bytes[seg.off : seg.off+seg.n]
			total += int64(len(b))
			var match *screen51Seen
			for _, v := range seen[seg.h] {
				if bytes.Equal(v.bytes, b) {
					match = v
					break
				}
			}
			if match == nil {
				match = &screen51Seen{b, map[int]bool{sample.rec: true}}
				seen[seg.h] = append(seen[seg.h], match)
			} else if !match.records[sample.rec] {
				repeat += int64(len(b))
				match.records[sample.rec] = true
			}
		}
	}
	return
}

func screen51Files(t *testing.T, root string) [][]byte {
	t.Helper()
	var paths []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && (strings.HasSuffix(path, ".whl") || strings.HasSuffix(path, ".woff2")) {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(paths)
	var data [][]byte
	for _, path := range paths {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if len(b) > 0 {
			data = append(data, b)
		}
	}
	if len(data) < 8 {
		t.Fatalf("only %d corpus files", len(data))
	}
	return data
}

func screen51RawSamples(data [][]byte, e []packEntry, l *liveSet, seed uint64, aligned bool) (samples []screen51Sample, read int64) {
	pos, total := rawSamplePositions(e, l, seed)
	if total == 0 {
		return
	}
	seen := map[int]bool{}
	for _, p := range pos {
		b := data[p.idx]
		if int64(len(b)) > rawSampleSlice {
			if read >= rawSamplePackBytes || rawSampleSlice > rawSamplePackBytes-read {
				break
			}
			at := p.pos
			// Alternative preserves the exact selected record order and byte budget,
			// but uses a fixed seed-derived relative position for all large records.
			if aligned {
				at = int64(seed%65536) * int64(len(b)-1) / 65535
			}
			lo := min(max(0, at-rawSampleSlice/2), int64(len(b))-rawSampleSlice)
			samples = append(samples, screen51Sample{p.idx, b[lo : lo+rawSampleSlice], true})
			read += rawSampleSlice
		} else if !seen[p.idx] {
			if read >= rawSamplePackBytes || int64(len(b)) > rawSamplePackBytes-read {
				break
			}
			seen[p.idx] = true
			samples = append(samples, screen51Sample{p.idx, b, false})
			read += int64(len(b))
		}
	}
	return
}

func screen51Run(t *testing.T, name string, data [][]byte) {
	t.Helper()
	// Native CAS never packs the exact same chunk twice. Preserve the
	// original sample order but discard exact duplicate inputs first.
	original := len(data)
	unique := make([][]byte, 0, len(data))
	digests := map[[32]byte]bool{}
	for _, b := range data {
		sum := sha256.Sum256(b)
		if !digests[sum] {
			digests[sum] = true
			unique = append(unique, b)
		}
	}
	data = unique
	if len(data) == 0 {
		t.Fatal("empty cohort")
	}
	var batch []compactCandidate
	es := make([]packEntry, len(data))
	live := &liveSet{chunks: newDigestTable(len(data)), manifests: newDigestTable(0)}
	bySHA := map[[32]byte][]byte{}
	var all []screen51Sample
	for i, b := range data {
		sum := sha256.Sum256(b)
		es[i] = packEntry{sha: sum, logical: uint32(len(b)), stored: uint32(len(b)), codec: packCodecRaw}
		live.chunks.put(sum, int64(len(b)))
		batch = append(batch, compactCandidate{sum: sum, size: int64(len(b))})
		bySHA[sum] = b
		all = append(all, screen51Sample{i, b, false})
	}
	rep, total := screen51Repeated(all)
	comp := newBlockCompressor(true, 0)
	var base int64
	for _, b := range data {
		z, _ := comp.encode(b)
		base += int64(len(z)) + packRecordBytes
	}
	r, err := choosePackReference(batch, func(sum [32]byte) ([]byte, error) {
		b := bySHA[sum]
		if b == nil {
			return nil, fmt.Errorf("missing")
		}
		return b, nil
	}, comp, nil)
	if err != nil {
		t.Fatal(err)
	}
	var proposed int64 = base
	if r != nil {
		comp.ref = r
		proposed = 0
		for _, page := range r.pages {
			proposed += int64(len(page)) + packRecordBytes
		}
		for _, b := range data {
			z, _ := comp.encode(b)
			proposed += int64(len(z)) + packRecordBytes
		}
	}
	t.Logf("cohort=%s input=%d unique=%d full-repeat=%d/%d ref-admitted=%v estimated-code-bytes=%d/%d", name, original, len(data), rep, total, r != nil, proposed, base)
	for _, aligned := range []bool{false, true} {
		var hits [3]int
		var ratios []float64
		var nread int64
		for seed := uint64(1); seed <= 128; seed++ {
			samples, read := screen51RawSamples(data, es, live, seed, aligned)
			nread += read
			repeated, n := screen51Repeated(samples)
			if n > 0 {
				ratios = append(ratios, float64(repeated)/float64(n))
			} else {
				ratios = append(ratios, 0)
			}
			for j, threshold := range []int64{5, 10, 50} {
				if n > 0 && repeated*1000 >= threshold*n {
					hits[j]++
				}
			}
		}
		slices.Sort(ratios)
		t.Logf("cohort=%s aligned=%v 128 seeds hit>=0.5/1/5pct=%v mean-sampled-bytes=%d repeat-p10/p50/p90=%.4f/%.4f/%.4f", name, aligned, hits, nread/128, ratios[12], ratios[64], ratios[115])
	}
}

func TestBacklogReferenceScreen51(t *testing.T) {
	dev := screen51Files(t, os.Getenv("ZEROS3_REFERENCE51_DEV"))
	hold := screen51Files(t, os.Getenv("ZEROS3_REFERENCE51_HOLD"))
	random := func(data [][]byte) [][]byte {
		r := rand.New(rand.NewPCG(51, 1))
		out := make([][]byte, len(data))
		for i, b := range data {
			p := make([]byte, len(b))
			for j := range p {
				p[j] = byte(r.Uint32())
			}
			out[i] = p
		}
		return out
	}
	group := func(data [][]byte) [][]byte {
		var out [][]byte
		for i := 0; i < len(data); i += 3 {
			out = append(out, bytes.Join(data[i:min(i+3, len(data))], nil))
		}
		return out
	}
	for _, c := range []struct {
		name string
		data [][]byte
	}{
		{"dev-wheels", dev}, {"held-wheels", hold}, {"dev-random-control", random(dev)}, {"held-random-control", random(hold)},
		{"dev-grouped-synthetic", group(dev)}, {"held-grouped-synthetic", group(hold)}, {"dev-mixed", append(slices.Clone(dev[:len(dev)/2]), random(dev[len(dev)/2:])...)},
	} {
		screen51Run(t, c.name, c.data)
	}
}

func screen51Chunks(data [][]byte) (out [][]byte) {
	for _, b := range data {
		for len(b) > 0 {
			n := findCDCBoundary(b)
			out = append(out, b[:n:n])
			b = b[n:]
		}
	}
	return
}

// Lab-only read-only cost preview. Every logical read is reserved against the
// remaining existing raw-pass budget; a declined read invalidates the result.
func screen52Preview(batch []compactCandidate, bySHA map[[32]byte][]byte, budget int64, recCost int64) (size, read int64, elapsed time.Duration, complete bool) {
	start := time.Now()
	var charged atomic.Int64
	var exhausted atomic.Bool
	reader := func(sum [32]byte) ([]byte, error) {
		b := bySHA[sum]
		if b == nil {
			exhausted.Store(true)
			return nil, fmt.Errorf("missing lab record")
		}
		n := int64(len(b))
		for {
			old := charged.Load()
			if n > budget-old {
				exhausted.Store(true)
				return nil, errRawSampleBudget
			}
			if charged.CompareAndSwap(old, old+n) {
				return b, nil
			}
		}
	}
	comp := newBlockCompressor(true, 0)
	// Match the hot-pack path of stagePackWithin (independent coder + optional context).
	comp.static = packStaticRecords
	var preset *packDict
	if !comp.noAutoPreset {
		preset = chooseSmallRecordContext(batch, reader, comp)
	}
	if comp.blk = preset; preset != nil {
		comp.preset = true
	}
	ref, e := choosePackReference(batch, reader, comp, func(int64) error {
		if exhausted.Load() {
			return errRawSampleBudget
		}
		return nil
	})
	comp.preset = false
	if e != nil || exhausted.Load() || ref == nil {
		return 0, charged.Load(), time.Since(start), false
	}
	comp.ref = ref
	size = packFixedBytes
	for _, page := range ref.pages {
		size += int64(len(page)) + recCost
	}
	for _, c := range batch {
		b := ref.held[c.sum]
		if b == nil {
			b, e = reader(c.sum)
			if e != nil {
				return 0, charged.Load(), time.Since(start), false
			}
		}
		z, _ := comp.encode(b)
		size += int64(len(z)) + recCost
	}
	return size, charged.Load(), time.Since(start), !exhausted.Load()
}

func TestBacklogReferenceStage51(t *testing.T) {
	dev := screen51Files(t, os.Getenv("ZEROS3_REFERENCE51_DEV"))
	held := screen51Files(t, os.Getenv("ZEROS3_REFERENCE51_HOLD"))
	confirm := screen51Files(t, os.Getenv("ZEROS3_REFERENCE51_CONFIRM"))
	fonts := screen51Files(t, os.Getenv("ZEROS3_REFERENCE51_FONTS"))
	control := func(data [][]byte) [][]byte {
		r := rand.New(rand.NewPCG(510, 1))
		out := make([][]byte, len(data))
		for i, b := range data {
			v := make([]byte, len(b))
			for j := range v {
				v[j] = byte(r.Uint32())
			}
			out[i] = v
		}
		return out
	}
	for _, c := range []struct {
		name string
		data [][]byte
	}{{"dev", dev}, {"held", held}, {"random", control(held)}, {"mixed", append(slices.Clone(dev[:len(dev)/2]), control(dev[len(dev)/2:])...)}, {"confirm", confirm}, {"fonts", fonts}} {
		t.Run(c.name, func(t *testing.T) {
			chunks := screen51Chunks(c.data)
			if os.Getenv("ZEROS3_REFERENCE51_ORDER") == "sha" {
				slices.SortFunc(chunks, func(a, b []byte) int {
					x, y := sha256.Sum256(a), sha256.Sum256(b)
					return bytes.Compare(x[:], y[:])
				})
			}
			screen51Run(t, c.name+"-native-CDC", chunks)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			bySHA := map[[32]byte][]byte{}
			var batch []compactCandidate
			live := &liveSet{chunks: newDigestTable(len(c.data)), manifests: newDigestTable(0)}
			for _, b := range chunks {
				sum := sha256.Sum256(b)
				if _, exists := bySHA[sum]; exists {
					continue
				}
				bySHA[sum] = b
				batch = append(batch, compactCandidate{sum: sum, size: int64(len(b))})
				live.chunks.put(sum, int64(len(b)))
			}
			read := func(sum [32]byte) ([]byte, error) {
				b := bySHA[sum]
				if b == nil {
					return nil, fmt.Errorf("missing")
				}
				return b, nil
			}
			skip := func(_ compactCandidate, e error) error { return e }
			check := func(path string) (int64, int64, int, int) {
				info, entries, e := verifyPackFile(path)
				if e != nil {
					t.Fatal(e)
				}
				seen := map[[32]byte]bool{}
				pages, relative := 0, 0
				for _, x := range entries {
					if x.codec == packCodecRefPage {
						pages++
					}
					if isPackDict(x.codec) {
						continue
					}
					if x.codec == packCodecRel {
						relative++
					}
					if _, ok := bySHA[x.sha]; !ok || seen[x.sha] {
						t.Fatal("unexpected logical record")
					}
					seen[x.sha] = true
				}
				if len(seen) != len(bySHA) {
					t.Fatal("missing logical records")
				}
				return info.size, allocatedBytes(path), pages, relative
			}
			rawPath, rawEntries, e := s.stagePack(tierHot, batch, read, skip, nil)
			if e != nil {
				t.Fatal(e)
			}
			raw, rawAlloc, _, _ := check(rawPath)
			info, e := s.publishPack(tierHot, rawPath, rawEntries)
			if e != nil {
				t.Fatal(e)
			}
			var sample float64
			var sampled int64
			var got bool
			for _, u := range s.packUsagesLive(live) {
				if u.ID != info.id || !u.rawCandidate() {
					continue
				}
				sm := newRawSampler(s.packSnap(), live, 0)
				sample, e = sm.saving(u, rawPassSampleBytes)
				sampled = sm.read
				sm.close()
				if e != nil {
					t.Fatal(e)
				}
				got = true
				t.Logf("stock raw screen: saving=%.6f raw-bytes=%d estimated-gain=%d threshold=%.0f admitted=%v sampled=%d", sample, u.Size, u.gainOf(sample), archiveMinBenefit*float64(u.Size), float64(u.gainOf(sample)) >= archiveMinBenefit*float64(u.Size), sampled)
			}
			if !got {
				t.Fatal("raw stage not visible")
			}
			// The raw screen ran first. Nominate only a weak repeat hit for
			// further assessment, never directly for a rewrite. Evaluate all
			// three predeclared hint thresholds at this actual raw pack identity.
			_, rawEntriesForHint, e := loadPackFile(info.path)
			if e != nil {
				t.Fatal(e)
			}
			var hintData [][]byte
			for _, x := range rawEntriesForHint {
				hintData = append(hintData, bySHA[x.sha])
			}
			samples, hintRead := screen51RawSamples(hintData, rawEntriesForHint, live, sealedPackKey(tierHot, info.id), true)
			repeated, hintBytes := screen51Repeated(samples)
			hint := 0.0
			if hintBytes > 0 {
				hint = float64(repeated) / float64(hintBytes)
			}
			remaining := int64(rawPassSampleBytes) - sampled - hintRead
			predicted, previewRead, previewTime, complete := screen52Preview(batch, bySHA, remaining, packRecHdr(s.packFormatV2())+packIndexEntrySize)
			gain := int64(0)
			if complete {
				gain = raw - predicted
			}
			t.Logf("preview hint=%.5f hint-read=%d remaining=%d preview-read=%d elapsed=%s complete=%v preview-bytes=%d candidate-gain=%d candidate-clears-threshold=%v", hint, hintRead, remaining, previewRead, previewTime, complete, predicted, gain, complete && float64(gain) >= archiveMinBenefit*float64(raw))

			for _, ref := range []bool{false, true} {
				comp := newBlockCompressor(true, 0)
				comp.noRef = !ref
				path, _, e := s.stagePack(tierHot, batch, read, skip, comp)
				if e != nil {
					t.Fatal(e)
				}
				logical, alloc, pages, relative := check(path)
				t.Logf("ref=%v raw=%d/%d logical-file=%d alloc=%d pages=%d relative=%d raw-gain=%d raw-gain-frac=%.5f", ref, raw, rawAlloc, logical, alloc, pages, relative, raw-logical, float64(raw-logical)/float64(raw))
				if e = os.Remove(path); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
