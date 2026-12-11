package main

import (
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

type ma1517Bucket struct {
	rows    []int
	bytes   int64
	choices int
	score   float64
}

// This plans a sample using only known record lengths, at no more payload
// cost than the incumbent's chosen read schedule in this shadow. Oracle
// compression ratios are only consulted after a record has been selected.
func ma1517LengthStrata(rows []ma1513Row, seed uint64, budget int64, fill bool) (float64, int64, bool) {
	var bins [3]ma1517Bucket
	var total int64
	for i, a := range rows {
		k := 0
		if a.n > 16<<10 {
			k = 1
		}
		if a.n > 64<<10 {
			k = 2
		}
		bins[k].rows = append(bins[k].rows, i)
		bins[k].bytes += a.n
		total += a.n
	}
	var active []int
	for j, b := range bins {
		if b.bytes > 0 {
			active = append(active, j)
		}
	}
	if len(active) < 2 {
		return 0, 0, false
	}
	rng := rand.New(rand.NewPCG(seed^53191, uint64(total)))
	seen := map[int]bool{}
	read := int64(0)
	selectRow := func(bin *ma1517Bucket) bool {
		at := rng.Int64N(bin.bytes)
		which := 0
		for _, i := range bin.rows {
			which = i
			if at < rows[i].n {
				break
			}
			at -= rows[i].n
		}
		r := rows[which]
		if !seen[which] {
			if read+r.n > budget {
				return false
			}
			seen[which] = true
			read += r.n
		}
		bin.choices++
		bin.score += float64(r.saved) / float64(r.n)
		return true
	}
	for _, k := range active {
		if !selectRow(&bins[k]) {
			return 0, 0, false
		}
	}
	if fill {
		var noMore [3]bool
		for i := len(active); i < rawSampleStrata; i++ {
			next := -1
			priority := 0.0
			for _, j := range active {
				if noMore[j] {
					continue
				}
				b := bins[j]
				newPriority := float64(b.bytes) / float64(b.choices+1)
				if newPriority > priority {
					priority = newPriority
					next = j
				}
			}
			if next < 0 {
				break
			}
			if !selectRow(&bins[next]) {
				noMore[next] = true
			}
		}
	}
	est := 0.0
	for _, k := range active {
		b := bins[k]
		est += float64(b.bytes) / float64(total) * b.score / float64(b.choices)
	}
	return est, read, true
}
func TestMA1517RawSizeStrataShadow(t *testing.T) {
	w := os.Getenv("MA1517_WORKSPACE")
	picks := []struct{ name, text, opaque string }{
		{"go-git", "recovery-df7172/src/zeros3.go", "ma1510/corpus/git-2.51.3.tar.xz"},
		{"curl-ffmpeg", "lr508/corpus/curl-8.14.1.txt", "ma1510/corpus/ffmpeg-7.1.6.tar.xz"},
	}
	type summary struct {
		eligible, n, fp, fn int
		read, miss, wrong   int64
		mae                 float64
	}
	for c, x := range picks {
		a, e := os.ReadFile(filepath.Join(w, x.text))
		mustOK(t, e)
		b, e := os.ReadFile(filepath.Join(w, x.opaque))
		mustOK(t, e)
		for _, shape := range []string{"metadata", "mixed", "wide", "cluster"} {
			out := make([]summary, 3)
			for i, r := range []int{19, 26, 32, 38, 47, 57} {
				records := ma1513Rows(t, a, b, r, shape, 100*c+i)
				var raw, trueSave int64
				ends := make([]int64, len(records))
				for j, x := range records {
					raw += x.n
					trueSave += x.saved
					ends[j] = raw
				}
				pack := raw + packHeaderSize + packFooterSize + int64(len(records))*(packRecHdr(true)+packIndexEntrySize)
				truth := float64(trueSave) / float64(pack)
				for seed := uint64(1801); seed < 1817; seed++ {
					baseline := ma1513Sample(records, ends, raw, seed, rawSamplePackBytes, rawSampleStrata)
					for mode := range out {
						f, count := baseline.rate(), baseline.read
						s := &out[mode]
						if mode > 0 {
							if est, n, ok := ma1517LengthStrata(records, seed, baseline.read, mode == 2); ok {
								f, count = est, n
								s.eligible++
								if n > baseline.read {
									t.Fatal("length-stratum bytes exceeded budget")
								}
							}
						}
						estimated := f * float64(raw) / float64(pack)
						s.n++
						s.mae += math.Abs(estimated - truth)
						s.read += count
						if estimated >= .25 && truth < .25 {
							s.fp++
							s.wrong += pack
						}
						if estimated < .25 && truth >= .25 {
							s.fn++
							s.miss += trueSave
						}
					}
				}
			}
			for i, s := range out {
				t.Logf("MA1517 shadow family=%s shape=%s mode=%d n=%d matched_budget=%d fp=%d fn=%d read=%d missed=%d unnecessary=%d mae=%.6f", x.name, shape, i, s.n, s.eligible, s.fp, s.fn, s.read, s.miss, s.wrong, s.mae/float64(s.n))
			}
		}
	}
}
