package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

func TestLR508BlockSpanSensitivity(t *testing.T) {
	root := os.Getenv("LR508_CORPUS")
	type cohort struct {
		name string
		in   []byte
	}
	var test []cohort
	paths, err := filepath.Glob(filepath.Join(root, "*.txt"))
	if err != nil || len(paths) != 4 {
		t.Fatal("fixture selection", err, len(paths))
	}
	for _, p := range paths {
		b, e := os.ReadFile(p)
		mustOK(t, e)
		test = append(test, cohort{filepath.Base(p), b})
	}
	test = append(test, cohort{"repeated-control", bytes.Repeat([]byte("frame-data header marker 0032\n"), 8000)})
	for _, x := range test {
		for _, codec := range []byte{packCodecBlocked, packCodecNative} {
			for _, log := range []uint8{12, 14, 15, 16, 17} {
				pc := newBlockCompressor(true, log)
				var raw []byte
				var ok bool
				if codec == packCodecNative {
					raw, ok = pc.encodeNative(x.in)
				} else {
					raw, ok = pc.encodeBlocked(x.in)
				}
				if !ok {
					t.Logf("LR508 declined fixture=%s codec=%d log=%d logical=%d", x.name, codec, log, len(x.in))
					continue
				}
				tbl, e := parsePackBlocksCodec(codec, raw, len(raw), uint32(len(x.in)))
				mustOK(t, e)
				got, e := decodePackPayloadD(codec, raw, uint32(len(x.in)), sha256.Sum256(x.in), nil, nil, true)
				if e != nil || !bytes.Equal(got, x.in) {
					t.Fatal("exact round trip", x.name, codec, log, e)
				}
				head := min(len(raw), packBlockHeader+packBlockEntry*((len(x.in)>>packBlockMinLog)+1))
				for _, shape := range []string{"start", "uniform", "cluster", "wide"} {
					const count = 768
					rng := rand.New(rand.NewPCG(11457, 98753))
					payload, prefixReused, allCovered, decoded := 0, 0, 0, 0
					for i := range count {
						width, begin := 4096, 0
						if shape == "wide" {
							width = 64 << 10
						}
						switch shape {
						case "start":
							begin = rng.IntN(min(4096, len(x.in)-width+1))
						case "cluster":
							begin = (i/24*29*4096 + rng.IntN(16384)) % (len(x.in) - width + 1)
						default:
							begin = rng.IntN(len(x.in) - width + 1)
						}
						first, last := begin>>log, (begin+width-1)>>log
						p0, p1 := tbl.offs[first], tbl.offs[last]+int(tbl.lens[last]&^packBlockRaw)
						payload += p1 - p0
						prefixReused += max(0, min(p1, head)-p0)
						if p1 <= head {
							allCovered++
						}
						decoded += min(len(x.in), (last+1)<<log) - (first << log)
					}
					t.Logf("LR508 panel fixture=%s codec=%d log=%d shape=%s logical=%d stored=%d count=%d head=%d payload=%d prefix=%d full=%d decoded=%d", x.name, codec, log, shape, len(x.in), len(raw), count, head, payload, prefixReused, allCovered, decoded)
				}
			}
		}
	}
}
