package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA1518NativeEntropyGateOracle(t *testing.T) {
	defer func() { ma1518Mode = 0 }()
	w := os.Getenv("MA1518_WORKSPACE")
	git, e := os.ReadFile(filepath.Join(w, "ma1510/corpus/git-2.51.3.tar.xz"))
	mustOK(t, e)
	ff, e := os.ReadFile(filepath.Join(w, "ma1510/corpus/ffmpeg-7.1.6.tar.xz"))
	mustOK(t, e)
	text, e := os.ReadFile(filepath.Join(w, "recovery-df7172/src/zeros3.go"))
	mustOK(t, e)
	exe, e := os.Executable()
	mustOK(t, e)
	binary, e := os.ReadFile(exe)
	mustOK(t, e)
	var kinds = []string{"git-xz", "ffmpeg-xz", "go-binary", "engine-text", "short-repeat", "long-repeat", "late-repeat"}
	type result struct {
		size   int64
		native int
		ns     int64
		wins   int
	}
	for _, kind := range kinds {
		src := git
		switch kind {
		case "ffmpeg-xz":
			src = ff
		case "go-binary":
			src = binary
		case "engine-text":
			src = text
		}
		gates, anchors := 0, 0
		var stats [3]result
		enc := make([]*packCompressor, 3)
		for i := range enc {
			enc[i] = newBlockCompressor(true, 16)
			enc[i].native = true
		}
		for i := 0; i < 80; i++ {
			n := 64 << 10
			start := (i*77033 + 551) % (len(src) - n)
			raw := bytes.Clone(src[start : start+n])
			switch kind {
			case "short-repeat", "long-repeat":
				period := 18<<10 + i%9*811
				if kind == "long-repeat" {
					period = 37<<10 + i%11*1071
				}
				for j := period; j < n; j += period {
					copy(raw[j:min(n, j+period)], raw[:min(period, n-j)])
				}
			case "late-repeat":
				copy(raw[48<<10:], raw[6<<10:22<<10])
			}
			sum := sha256.Sum256(raw)
			if !lzrcWorthTrying(raw) {
				gates++
				if ma1518RepeatAnchor(raw) {
					anchors++
				}
			}
			var sizes [3]int
			for mode := range enc {
				ma1518Mode = mode
				st := time.Now()
				packed, codec := enc[mode].encode(raw)
				stats[mode].ns += time.Since(st).Nanoseconds()
				sizes[mode] = len(packed)
				stats[mode].size += int64(len(packed))
				if codec == packCodecNative {
					stats[mode].native++
				}
				original, e := decodePackPayloadD(codec, packed, uint32(len(raw)), sum, nil, nil, true)
				if e != nil || !bytes.Equal(original, raw) {
					t.Fatal("verification or round trip changed", kind, i, mode, e)
				}
			}
			if sizes[1] > sizes[0] || sizes[2] > sizes[0] {
				t.Logf("MA1518 choose wider alternative kind=%s ordinal=%d stock=%d force=%d anchored=%d", kind, i, sizes[0], sizes[1], sizes[2])
			}
			for j := 1; j < 3; j++ {
				if sizes[j] < sizes[0] {
					stats[j].wins++
				}
			}
		}
		for mode, m := range stats {
			t.Logf("MA1518 exact kind=%s mode=%d records=80 gated=%d anchor=%d selected_native=%d bytes=%d improved=%d ns=%d", kind, mode, gates, anchors, m.native, m.size, m.wins, m.ns)
		}
	}
}
