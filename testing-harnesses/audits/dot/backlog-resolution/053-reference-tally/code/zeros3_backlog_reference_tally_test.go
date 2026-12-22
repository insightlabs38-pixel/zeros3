package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func choosePackReference53Old(batch []compactCandidate, read func([32]byte) ([]byte, error), comp *packCompressor, pause func(int64) error) (*packRefEnc, error) {
	var total int64
	for _, c := range batch {
		total += c.size
	}
	if !packRefOn || comp.noRef || len(batch) < refMinRecords || total < refMinBatch {
		return nil, nil
	}
	workers := maintWorkers()
	if comp.fanout != nil {
		workers = comp.fanout(workers)
	}
	held, heldBytes := map[[32]byte][]byte{}, int64(0)
	// A cancelled or throttled pass stops within the bytes staging would read between two of its own pauses.
	window := int64(stageWindowBytes)
	if workers <= 1 || len(batch) < 2*stageWindowRecords {
		window = 256 << 10
	}
	segs := make([][]refSeg, len(batch))
	scan := func(idx []int) error {
		for lo := 0; lo < len(idx); {
			hi, size := lo, int64(0)
			for ; hi < len(idx) && hi-lo < stageWindowRecords && (hi == lo || size+batch[idx[hi]].size <= window); hi++ {
				size += batch[idx[hi]].size
			}
			win := idx[lo:hi]
			lo = hi
			data := make([][]byte, len(win))
			rgParallel(len(win), workers, func(k int) {
				b, err := read(batch[win[k]].sum)
				if err != nil {
					return // staging judges it
				}
				data[k], segs[win[k]] = bytes.Clone(b), refSegments(nil, b, int32(win[k]))
			})
			var n int64
			for k, b := range data {
				if n += int64(len(b)); b != nil && heldBytes+int64(len(b)) <= refReadAheadBytes {
					held[batch[win[k]].sum] = b
					heldBytes += int64(len(b))
				}
			}
			if pause != nil {
				if err := pause(n); err != nil {
					return err
				}
			}
		}
		return nil
	}
	type seen struct {
		first refSeg
		last  int32
		n     int32
	}
	count := func(idx []int) (map[uint64]*seen, int64) {
		m := map[uint64]*seen{}
		var repeated int64
		for _, i := range idx {
			for _, s := range segs[i] {
				if q := m[s.h]; q == nil {
					m[s.h] = &seen{s, s.rec, 1}
				} else if q.last != s.rec {
					q.last, q.n = s.rec, q.n+1
					repeated += int64(s.n)
				}
			}
		}
		return m, repeated
	}
	var some, rest, every []int
	for i := range batch {
		every = append(every, i)
		if len(batch) < 64 || batch[i].sum[0]&3 == 0 { // by digest: chunks and manifests alternate, and a stride may meet only one kind
			some = append(some, i)
		} else {
			rest = append(rest, i)
		}
	}
	if err := scan(some); err != nil {
		return nil, err
	}
	if _, rep := count(some); rep < total/int64(len(batch))*int64(len(some))/200 {
		return nil, nil
	}
	if err := scan(rest); err != nil {
		return nil, err
	}
	m, _ := count(every)
	var pick []*seen
	var n int64
	for _, q := range m {
		if q.n > 1 {
			pick, n = append(pick, q), n+int64(q.first.n)
		}
	}
	order := func(a, b *seen) int {
		return cmp.Or(cmp.Compare(a.first.rec, b.first.rec), cmp.Compare(a.first.off, b.first.off))
	}
	if n > refMaxPages*refPageSize {
		slices.SortFunc(pick, func(a, b *seen) int { return cmp.Or(cmp.Compare(b.n, a.n), order(a, b)) })
		n = 0
		for i, q := range pick {
			if n+int64(q.first.n) > refMaxPages*refPageSize {
				pick = pick[:i]
				break
			}
			n += int64(q.first.n)
		}
	}
	if n < refMinBytes {
		return nil, nil
	}
	slices.SortFunc(pick, order)
	data := make([]byte, 0, n)
	var cur []byte
	rec := int32(-1)
	for _, q := range pick {
		if q.first.rec != rec {
			rec = q.first.rec
			if cur = held[batch[rec].sum]; cur == nil {
				var err error
				if cur, err = read(batch[rec].sum); err != nil {
					cur = nil
				}
			}
		}
		if cur != nil {
			data = append(data, cur[q.first.off:q.first.off+q.first.n]...)
		}
	}
	if len(data) < refMinBytes {
		return nil, nil
	}
	r := newPackRefEnc(data)
	cost := int64(0)
	uniq := map[[32]byte]bool{}
	for lo := 0; lo < len(data); lo += refPageSize {
		p := data[lo:min(lo+refPageSize, len(data))]
		z, codec := comp.encodeIndependent(p)
		if codec == packCodecDeflate {
			z = bytes.Clone(z)
		}
		sum := refPageSum(p)
		if uniq[sum] {
			return nil, nil // a pack names each digest once
		}
		uniq[sum] = true
		r.pages, r.sums = append(r.pages, z), append(r.sums, sum)
		cost += int64(len(z)) + packRecordBytes
	}
	// The saving is measured on records spread over the batch, against the codings the pack would use without it.
	var sampled, plain, rel int64
	preset := comp.preset
	step := max(1, int(total/refSampleBytes))
	for i := step / 2; i < len(batch); i += step {
		b := held[batch[i].sum]
		if b == nil {
			continue
		}
		comp.ref, comp.preset = nil, preset
		z, _ := comp.encode(b)
		sampled, plain = sampled+int64(len(b)), plain+int64(len(z))
		comp.ref, comp.preset = r, false
		z, _ = comp.encode(b)
		rel += int64(len(z))
	}
	comp.ref, comp.preset = nil, preset
	if sampled == 0 {
		return nil, nil
	}
	if preset {
		cost -= int64(2*len(comp.blk.data) + 2*packRecordBytes) // the context the reference replaces
	}
	scale := float64(total) / float64(sampled)
	if save := float64(plain-rel)*scale - float64(cost); save < max(float64(plain)*scale/64, refMinBytes) {
		return nil, nil
	}
	r.held = held
	return r, nil
}

func TestBacklogReferenceTally53(t *testing.T) {
	for _, cohort := range []string{"DEV", "HOLD", "CONFIRM", "FONTS"} {
		data := screen51Chunks(screen51Files(t, os.Getenv("ZEROS3_REFERENCE51_"+cohort)))
		for _, sorted := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%t", cohort, sorted), func(t *testing.T) {
				if sorted {
					slices.SortFunc(data, func(a, b []byte) int { x, y := sha256.Sum256(a), sha256.Sum256(b); return bytes.Compare(x[:], y[:]) })
				}
				by := map[[32]byte][]byte{}
				var batch []compactCandidate
				for _, b := range data {
					sum := sha256.Sum256(b)
					if by[sum] != nil {
						continue
					}
					by[sum] = b
					batch = append(batch, compactCandidate{sum: sum, size: int64(len(b))})
				}
				read := func(sum [32]byte) ([]byte, error) { return by[sum], nil }
				run := func(f func([]compactCandidate, func([32]byte) ([]byte, error), *packCompressor, func(int64) error) (*packRefEnc, error)) (*packRefEnc, time.Duration, uint64) {
					c := newPackCompressor()
					c.static = packStaticRecords
					var before, after runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&before)
					start := time.Now()
					r, e := f(batch, read, c, nil)
					elapsed := time.Since(start)
					runtime.ReadMemStats(&after)
					if e != nil {
						t.Fatal(e)
					}
					return r, elapsed, after.TotalAlloc - before.TotalAlloc
				}
				for trial := 0; trial < 3; trial++ {
					var a, b *packRefEnc
					var ta, tb time.Duration
					var ma, mb uint64
					if trial%2 == 0 {
						a, ta, ma = run(choosePackReference53Old)
						b, tb, mb = run(choosePackReference)
					} else {
						b, tb, mb = run(choosePackReference)
						a, ta, ma = run(choosePackReference53Old)
					}
					if (a == nil) != (b == nil) {
						t.Fatal("admission differs")
					}
					if a != nil && (!bytes.Equal(a.data, b.data) || !slices.Equal(a.sums, b.sums) || !slices.EqualFunc(a.pages, b.pages, bytes.Equal)) {
						t.Fatal("reference differs")
					}
					t.Logf("trial=%d records=%d admitted=%t stock=%s change=%s allocations=%d/%d", trial, len(batch), a != nil, ta, tb, ma, mb)
				}
			})
		}
	}
}
