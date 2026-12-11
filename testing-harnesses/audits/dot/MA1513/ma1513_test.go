package main

import (
	"bytes"
	"crypto/sha256"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type ma1513Row struct{ n, saved int64 }
type ma1513Guess struct {
	read, totalChoices, unique int64
	sum                        float64
}

func (x ma1513Guess) rate() float64 { return x.sum / float64(max(1, x.totalChoices)) }
func ma1513Sample(rows []ma1513Row, ends []int64, total int64, seed uint64, cap int64, visits int) ma1513Guess {
	rng := rand.New(rand.NewPCG(seed, uint64(total)))
	seen := map[int]float64{}
	var g ma1513Guess
	for j := 0; j < visits; j++ {
		k := rawSampleOrder[j%rawSampleStrata]
		lo, hi := int64(k)*total/rawSampleStrata, (int64(k)+1)*total/rawSampleStrata
		at := lo + rng.Int64N(max(1, hi-lo))
		i, _ := slices.BinarySearch(ends, at+1)
		f, ok := seen[i]
		if !ok {
			if g.read >= cap {
				break
			}
			a := rows[i]
			g.read += a.n
			g.unique++
			f = float64(a.saved) / float64(a.n)
			seen[i] = f
		}
		g.sum += f
		g.totalChoices++
	}
	return g
}
func ma1513Rows(t *testing.T, text, opaque []byte, target int, shape string, k int) []ma1513Row {
	rng := rand.New(rand.NewPCG(uint64(65*k+target+37), 1513))
	rows := make([]ma1513Row, 0, 38)
	comp := newBlockCompressor(true, 0)
	for i := 0; i < 38; i++ {
		size := 4<<10 + rng.IntN(15<<10)
		if shape == "wide" {
			size = 52<<10 + rng.IntN(160<<10)
		}
		if shape == "mixed" && i%3 == 0 {
			size = 64<<10 + rng.IntN(120<<10)
		}
		src := opaque
		if shape == "cluster" {
			if (i+5*k)%38 < (38*target)/100 {
				src = text
			}
		} else if rng.IntN(100) < target {
			src = text
		}
		at := rng.IntN(len(src) - size + 1)
		raw := src[at : at+size]
		sum := sha256.Sum256(raw)
		coded, codec := comp.encode(raw)
		data, e := decodePackPayloadD(codec, coded, uint32(size), sum, nil, nil, true)
		if e != nil || !bytes.Equal(data, raw) {
			t.Fatal("exact priced record differs", shape, i, e)
		}
		gain := int64(0)
		if codec != packCodecRaw {
			gain = int64(size - len(coded))
		}
		rows = append(rows, ma1513Row{int64(size), gain})
	}
	return rows
}
func TestMA1513StageTwoRawSamplingShadow(t *testing.T) {
	w := os.Getenv("MA1513_WORKSPACE")
	picks := []struct{ name, text, opaque string }{
		{"go-git", "recovery-df7172/src/zeros3.go", "ma1510/corpus/git-2.51.3.tar.xz"},
		{"curl-ffmpeg", "lr508/corpus/curl-8.14.1.txt", "ma1510/corpus/ffmpeg-7.1.6.tar.xz"},
	}
	const cut = 0.25
	type summary struct {
		count, wanted, selected, fp, fn, armed int
		read, waste, missed                    int64
		err                                    float64
	}
	for c, x := range picks {
		text, e := os.ReadFile(filepath.Join(w, x.text))
		mustOK(t, e)
		opaque, e := os.ReadFile(filepath.Join(w, x.opaque))
		mustOK(t, e)
		for _, shape := range []string{"metadata", "mixed", "wide", "cluster"} {
			bins := map[string]*summary{"baseline": {}, "narrow-band": {}, "band-or-thin": {}, "double": {}}
			for i, fraction := range []int{19, 26, 32, 38, 47, 57} {
				rows := ma1513Rows(t, text, opaque, fraction, shape, 100*c+i)
				ends := make([]int64, len(rows))
				var total, save int64
				for j, r := range rows {
					total += r.n
					save += r.saved
					ends[j] = total
				}
				pack := total + packHeaderSize + packFooterSize + int64(len(rows))*(packRecHdr(true)+packIndexEntrySize)
				truth := float64(save) / float64(pack)
				for seed := uint64(1801); seed < 1817; seed++ {
					a := ma1513Sample(rows, ends, total, seed, rawSamplePackBytes, rawSampleStrata)
					est := a.rate() * float64(total) / float64(pack)
					band := math.Abs(est-cut) <= 0.08
					thin := a.unique < 3 && pack > 512<<10
					for _, mode := range []string{"baseline", "narrow-band", "band-or-thin", "double"} {
						g := a
						armed := mode == "double" || mode == "narrow-band" && band || mode == "band-or-thin" && (band || thin)
						if armed {
							g = ma1513Sample(rows, ends, total, seed, 2*rawSamplePackBytes, 2*rawSampleStrata)
						}
						y := g.rate() * float64(total) / float64(pack)
						b := bins[mode]
						b.count++
						b.read += g.read
						b.err += math.Abs(y - truth)
						if armed {
							b.armed++
						}
						if truth >= cut {
							b.wanted++
						}
						if y >= cut {
							b.selected++
						}
						if y >= cut && truth < cut {
							b.fp++
							b.waste += pack
						}
						if y < cut && truth >= cut {
							b.fn++
							b.missed += save
						}
					}
				}
				t.Logf("MA1513 truth family=%s shape=%s requested_text_rows=%d total=%d verified_saved=%d gain=%.4f", x.name, shape, fraction, pack, save, truth)
			}
			for _, mode := range []string{"baseline", "narrow-band", "band-or-thin", "double"} {
				b := bins[mode]
				t.Logf("MA1513 shadow family=%s shape=%s policy=%s cases=%d oracle_accept=%d selected=%d fp=%d fn=%d resampled=%d read=%d missed_saving=%d needless_rewrite=%d mae=%.6f",
					x.name, shape, mode, b.count, b.wanted, b.selected, b.fp, b.fn, b.armed, b.read, b.missed, b.waste, b.err/float64(b.count))
			}
		}
	}
	t.Logf("MA1513 exactly verified native encoder outputs at decision level; cost is payload file bytes modeled from complete selected records")
}
