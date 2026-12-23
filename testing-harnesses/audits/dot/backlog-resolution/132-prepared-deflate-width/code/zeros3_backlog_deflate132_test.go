package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type def132Record struct {
	b   []byte
	sum [32]byte
}

func def132Abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
func def132Case(t *testing.T, b []byte, size int) {
	t.Helper()
	var records []def132Record
	for i := 0; i < 12; i++ {
		start := i * (len(b) - size) / 11
		q := b[start : start+size]
		records = append(records, def132Record{q, sha256.Sum256(q)})
	}
	// Compare old native prepared DEFLATE direct candidate with actual
	// current packed payload choice; no stock thresholds changed.
	type result struct {
		stream []byte
		codec  byte
	}
	var current []int64
	for _, mode := range []string{"actual-current", "prepared-wide"} {
		var out []result
		var pd pdEncoder
		c := newPackCompressor()
		c.static = true
		c.num = true
		at, cpu := time.Now(), heat93CPU()
		for _, r := range records {
			var v []byte
			var codec byte
			if mode == "actual-current" {
				v, codec = c.encode(r.b)
			} else {
				p, ok := pd.Encode(nil, nil, r.b, len(r.b)-max(1, len(r.b)/16))
				if ok {
					v, codec = p, packCodecDeflate
				} else {
					v, codec = r.b, packCodecRaw
				}
			}
			out = append(out, result{bytes.Clone(v), codec})
		}
		ec, wall := heat93CPU()-cpu, time.Since(at)
		var sz, price, absErr int64
		var modeHist [256]int
		at, cpu = time.Now(), heat93CPU()
		for i, z := range out {
			q, e := decodePackPayload(z.codec, z.stream, uint32(size), records[i].sum, nil)
			if e != nil || !bytes.Equal(q, records[i].b) {
				t.Fatalf("exact verified native record %s %v", mode, e)
			}
			sz += int64(len(z.stream))
			modeHist[z.codec]++
			if mode == "actual-current" {
				current = append(current, int64(len(z.stream)))
			}
		}
		dc := heat93CPU() - cpu
		at, cpu = time.Now(), heat93CPU()
		for i, r := range records {
			if mode == "actual-current" {
				p := packPriceLen(r.b)
				price += p
				absErr += def132Abs(p - current[i])
			} else {
				p, ok := pd.Encode(nil, nil, r.b, len(r.b)-max(1, len(r.b)/16))
				n := int64(len(r.b))
				if ok {
					n = int64(len(p))
				}
				price += n
				absErr += def132Abs(n - current[i])
			}
		}
		pc := heat93CPU() - cpu
		t.Logf("size=%d mode=%s records=%d payload=%d framed=%d price=%d price_absolute_error_vs_current=%d raw=%d deflate=%d static=%d numeric=%d encodeCPU=%s encodeWall=%s verifyCPU=%s priceCPU=%s", size, mode, len(records), sz, sz+int64(len(records))*packRecordBytesMin, price, absErr, modeHist[packCodecRaw], modeHist[packCodecDeflate], modeHist[packCodecStatic], modeHist[packCodecNum], ec, wall, dc, pc)
	}
}
func TestBacklogDeflate132(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	if root == "" {
		t.Fatal("root")
	}
	wheel, e := filepath.Glob(filepath.Join(root, "reference51", "holdout", "*", "*.whl"))
	if e != nil || len(wheel) == 0 {
		t.Fatal(e)
	}
	for _, c := range []struct{ name, file string }{
		{"cldr-real", filepath.Join(root, "ingest84", "corpus", "real-cldr-crd-concat")},
		{"actual-history-source", filepath.Join(root, "wholetrace47", "corpus", "6a8f18084021014b79f5b379c56c77554baa746e.go.txt")},
		{"scientific-array", filepath.Join(root, "arrays108", "fixtures", "ncep-air-hold-2-53.bin")},
		{"go-elf", filepath.Join(root, "exe71", "6a8f18084021014b79f5b379c56c77554baa746e", "zeros3")},
		{"compressed-wheel", wheel[0]},
	} {
		t.Run(c.name, func(t *testing.T) {
			b, e := os.ReadFile(c.file)
			if e != nil || len(b) < 64<<10 {
				t.Fatal(e)
			}
			for _, n := range []int{4 << 10, 8 << 10, 16 << 10, 32 << 10, 64 << 10} {
				def132Case(t, b, n)
			}
		})
	}
}
