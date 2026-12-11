package main

import (
	"bytes"
	"crypto/sha256"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func ma1516Save(c *packCompressor, p []byte) float64 {
	out, codec := c.encode(p)
	if codec == packCodecRaw {
		return 0
	}
	return float64(len(p)-len(out)) / float64(len(p))
}

func ma1516FourWindows(p []byte, n int) [][]byte {
	const budget = 16 << 10
	w := budget / n
	out := make([][]byte, n)
	for i := range out {
		lo := (len(p) - w) * i / max(1, n-1)
		out[i] = p[lo : lo+w]
	}
	return out
}

func ma1516Entropy(spans [][]byte) float64 {
	var counts [256]int
	bytes := 0
	for _, v := range spans {
		for _, x := range v {
			counts[x]++
		}
		bytes += len(v)
	}
	var h float64
	for _, n := range counts {
		if n > 0 {
			p := float64(n) / float64(bytes)
			h -= p * math.Log2(p)
		}
	}
	return max(0, 1-h/8)
}

func TestMA1516ShortWindowCompressionShadow(t *testing.T) {
	root := os.Getenv("MA1516_WORKSPACE")
	engine, e := os.ReadFile(filepath.Join(root, "recovery-df7172/src/zeros3.go"))
	mustOK(t, e)
	curl, e := os.ReadFile(filepath.Join(root, "lr508/corpus/curl-8.14.1.txt"))
	mustOK(t, e)
	git, e := os.ReadFile(filepath.Join(root, "ma1510/corpus/git-2.51.3.tar.xz"))
	mustOK(t, e)
	ff, e := os.ReadFile(filepath.Join(root, "ma1510/corpus/ffmpeg-7.1.6.tar.xz"))
	mustOK(t, e)
	type stats struct {
		n, good, fp, fn    int
		truth, sample, mae float64
	}
	warp := newBlockCompressor(true, 0)
	for j := 0; j < 2; j++ {
		plain, opaque := engine, git
		if j == 1 {
			plain, opaque = curl, ff
		}
		for _, shape := range []string{"text", "archive", "head-text", "tail-text", "stripe", "cross-window"} {
			s := map[string]*stats{"prefix16": {}, "spread2": {}, "spread4": {}, "entropy": {}}
			for i := 0; i < 36; i++ {
				n := 64<<10 + i%7*(16<<10)
				t0 := (i*39319 + j*7817) % (len(plain) - n)
				x0 := (i*313613 + j*50003) % (len(opaque) - n)
				tbuf, xbuf := plain[t0:t0+n], opaque[x0:x0+n]
				b := make([]byte, n)
				copy(b, xbuf)
				switch shape {
				case "text":
					copy(b, tbuf)
				case "head-text":
					copy(b[:3*n/10], tbuf[:3*n/10])
				case "tail-text":
					copy(b[7*n/10:], tbuf[7*n/10:])
				case "stripe":
					for at := 0; at < n; at += 9 << 10 {
						if at/(9<<10)%3 == 0 {
							copy(b[at:min(n, at+(9<<10))], tbuf[at:min(n, at+(9<<10))])
						}
					}
				case "cross-window":
					period := 18<<10 + i%5*(2<<10)
					for at := 0; at < n; at += period {
						copy(b[at:], xbuf[:min(period, n-at)])
					}
				}
				sum := sha256.Sum256(b)
				packed, codec := warp.encode(b)
				truth := 0.0
				if codec != packCodecRaw {
					truth = 1 - float64(len(packed))/float64(n)
				}
				body, e := decodePackPayloadD(codec, packed, uint32(n), sum, nil, nil, true)
				if e != nil || !bytes.Equal(body, b) {
					t.Fatal("native encoded record differs", shape, i, e)
				}
				probes := []struct {
					key   string
					spans [][]byte
				}{{"prefix16", [][]byte{b[:16<<10]}}, {"spread2", ma1516FourWindows(b, 2)}, {"spread4", ma1516FourWindows(b, 4)}, {"entropy", ma1516FourWindows(b, 4)}}
				for _, p := range probes {
					estimate := 0.0
					if p.key == "entropy" {
						estimate = ma1516Entropy(p.spans)
					} else {
						for _, probe := range p.spans {
							estimate += ma1516Save(warp, probe)
						}
						estimate /= float64(len(p.spans))
					}
					m := s[p.key]
					m.n++
					m.truth += truth
					m.sample += estimate
					m.mae += math.Abs(estimate - truth)
					if truth >= 0.25 {
						m.good++
					}
					if estimate >= 0.25 && truth < 0.25 {
						m.fp++
					}
					if estimate < 0.25 && truth >= 0.25 {
						m.fn++
					}
				}
			}
			for _, mode := range []string{"prefix16", "spread2", "spread4", "entropy"} {
				m := s[mode]
				n := float64(m.n)
				t.Logf("MA1516 shadow family=%d shape=%s mode=%s records=%d target_positives=%d fp=%d fn=%d actual_mean=%.6f predicted_mean=%.6f mae=%.6f",
					j, shape, mode, m.n, m.good, m.fp, m.fn, m.truth/n, m.sample/n, m.mae/n)
			}
		}
	}
}
