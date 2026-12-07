package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

type lr215Cutter func([]byte) int

// A scalar WRAM formulation from WideCDC §4.1. Every valid overlapping word
// participates unless stride is deliberately widened for the disjoint ablation.
func lr215WordCut(width, stride, sample int) lr215Cutter {
	get := func(b []byte) uint64 {
		switch width {
		case 1:
			return uint64(b[0])
		case 2:
			return uint64(binary.BigEndian.Uint16(b))
		case 4:
			return uint64(binary.BigEndian.Uint32(b))
		case 8:
			return binary.BigEndian.Uint64(b)
		}
		panic("invalid width")
	}
	return func(b []byte) int {
		stop := min(cdcMaxChunkSize, len(b))
		if stop <= sample {
			return stop
		}
		var peak uint64
		// Treat p as the end of the candidate word. The recorded boundary never
		// includes bytes after p and never exceeds the native hard maximum.
		for p := width; p <= sample; p += stride {
			peak = max(peak, get(b[p-width:p]))
		}
		for p := sample + stride; p <= stop; p += stride {
			if peak <= get(b[p-width:p]) {
				return p
			}
		}
		return stop
	}
}
func lr215Walk(b []byte, cut lr215Cutter, visit func([]byte)) {
	for len(b) > 0 {
		n := cut(b)
		if n < 1 || n > len(b) || n > cdcMaxChunkSize || (n < cdcMinChunkSize && n != len(b)) {
			panic("invalid cut")
		}
		visit(b[:n])
		b = b[n:]
	}
}
func lr215Versions(base []byte, variant int) [][]byte {
	a := slices.Clone(base)
	b := slices.Clone(base)
	var c []byte
	for i, off := range []int{1171, len(a) / 4, len(a) / 2, len(a) * 3 / 4} {
		inc := bytes.Repeat([]byte{byte(variant + i + 2), 0, 255, 55}, 9+i)
		b = append(slices.Clone(b[:off]), append(inc, b[off:]...)...)
		c = append(c, a[off-min(101, off):off]...)
	}
	z := append(slices.Clone(a[:111]), a[112:]...)
	copy(z[len(z)/3:], c)
	return [][]byte{a, b, z}
}
func TestLR215WideCDC(t *testing.T) {
	sourceNames := strings.Split(os.Getenv("LR215_GOSOURCES"), ":")
	if len(sourceNames) < 2 || sourceNames[0] == "" {
		t.Fatal("set LR215_GOSOURCES to at least two retained tracked ZeroS3 source versions")
	}
	var real [][]byte
	for _, p := range sourceNames {
		data, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("source-sha256=%x bytes=%d", sha256.Sum256(data), len(data))
		real = append(real, data)
	}
	r := rand.New(rand.NewSource(215))
	hi := make([]byte, 4<<20)
	_, _ = r.Read(hi)
	// Sparse-valued block records, 0x00 or 0xff most of the time. Unique record labels
	// and variable structures keep this from being only a periodic adversarial string.
	lo := make([]byte, 4<<20)
	for p := 0; p+4096 <= len(lo); p += 4096 {
		binary.LittleEndian.PutUint64(lo[p:], uint64(p))
		_, _ = r.Read(lo[p+102 : p+141])
		for i := range 270 {
			lo[p+3072+i] = 255
		}
		width := r.Intn(548)
		_, _ = r.Read(lo[p+224 : p+224+width])
	}
	fixture := gf2TarFixture(t, true)
	if len(fixture) < cdcMinChunkSize {
		t.Fatal("tiny archive")
	}
	cases := []struct {
		name     string
		versions [][]byte
	}{
		{"random-insertion", lr215Versions(hi, 1)},
		{"sparse-value-records", lr215Versions(lo, 2)},
		{"tar-insertion", lr215Versions(fixture, 3)},
		{"zeros3-native-revisions", real},
	}
	choices := []struct {
		name string
		cut  lr215Cutter
	}{{"frozen-gear", func(b []byte) int { return findCDCBoundary(b, true) }}}
	// Calibrate scalar boundary density on a disjoint seeded byte stream;
	// evaluation cases below are never used to pick a window length.
	train := make([]byte, 4<<20)
	_, _ = rand.New(rand.NewSource(48215)).Read(train)
	average := func(cut lr215Cutter) int {
		count := 0
		lr215Walk(train, cut, func(_ []byte) { count++ })
		return len(train) / count
	}
	trainingTarget := average(choices[0].cut)
	cal := func(width, stride int) (int, int) {
		bestWindow, bestAvg, bestError := 0, 0, 1<<30
		for win := 16 << 10; win <= 68<<10; win += 4 << 10 {
			avg := average(lr215WordCut(width, stride, win))
			err := avg - trainingTarget
			if err < 0 {
				err = -err
			}
			if err < bestError {
				bestWindow, bestAvg, bestError = win, avg, err
			}
		}
		return bestWindow, bestAvg
	}
	t.Logf("LR215 independent training frozen mean=%d", trainingTarget)
	for _, n := range []int{1, 2, 4, 8} {
		choices = append(choices, struct {
			name string
			cut  lr215Cutter
		}{fmt.Sprintf("wr%d-overlap", n), lr215WordCut(n, 1, 32<<10)})
		if n > 1 {
			choices = append(choices, struct {
				name string
				cut  lr215Cutter
			}{fmt.Sprintf("wr%d-disjoint-control", n), lr215WordCut(n, n, 32<<10)})
		}
	}
	for _, width := range []int{1, 2, 4, 8} {
		for j, stride := range []int{1, width} {
			if width == 1 && j == 1 {
				continue
			}
			win, avg := cal(width, stride)
			name := fmt.Sprintf("wr%d-calibrated-s%d", width, stride)
			t.Logf("LR215 training lane=%s window=%d mean=%d", name, win, avg)
			choices = append(choices, struct {
				name string
				cut  lr215Cutter
			}{name, lr215WordCut(width, stride, win)})
		}
	}

	for _, f := range cases {
		for _, l := range choices {
			var sizes []int
			var total, raw, priced int64
			seen := map[[32]byte]bool{}
			var elapsed time.Duration
			for _, b := range f.versions {
				start := time.Now()
				var positions []int
				lr215Walk(b, l.cut, func(p []byte) { positions = append(positions, len(p)) })
				elapsed += time.Since(start)
				at := 0
				for _, n := range positions {
					p := b[at : at+n]
					at += n
					sizes = append(sizes, n)
					total += int64(n)
					h := sha256.Sum256(p)
					if !seen[h] {
						seen[h] = true
						raw += int64(n)
						priced += packPriceLen(p) + int64(packRecordHeaderSize)
					}
				}
				if at != len(b) {
					t.Fatal("chunk coverage")
				}
			}
			slices.Sort(sizes)
			t.Logf("LR215 dataset=%s lane=%s input_B=%d unique_raw_B=%d native_record_proxy_B=%d unique=%d chunks=%d average_B=%d p95_B=%d scan_us=%d",
				f.name, l.name, total, raw, priced, len(seen), len(sizes), total/int64(len(sizes)), sizes[95*(len(sizes)-1)/100], elapsed.Microseconds())
		}
	}
}
