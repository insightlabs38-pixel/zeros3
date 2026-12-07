package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func encode279(dst []byte, shape []segRecord, p []packEntry, size int, offset uint64, direct bool) ([]byte, []packEntry) {
	if direct {
		dst = dst[:size]
	}
	pos := 0
	for _, r := range shape {
		e := packEntry{sha: r.sum, off: offset + packRecordHeaderSize, stored: uint32(len(r.data)), logical: uint32(len(r.data)), codec: packCodecRaw}
		if direct {
			putPackRecordHeader(dst[pos:pos+packRecordHeaderSize], e)
			start := pos + packRecordHeaderSize
			pos = start + len(r.data)
			copy(dst[start:pos], r.data)
		} else {
			var hdr [packRecordHeaderSize]byte
			putPackRecordHeader(hdr[:], e)
			dst = append(append(dst, hdr[:]...), r.data...)
		}
		offset = e.off + uint64(e.stored)
		p = append(p, e)
	}
	return dst, p
}

var sinkBytes279 byte

func TestMA279PackedGroupAssemblyPanel(t *testing.T) {
	for _, n := range []int{1, 7, 64, 257} {
		for _, kind := range []int{0, 1, 2} {
			rs := make([]segRecord, n)
			total := 0
			for i := range rs {
				ln := []int{128, 4096, 65536}[kind] + i%29
				b := make([]byte, ln)
				for j := range b {
					b[j] = byte(i*23 + j + j/338)
				}
				rs[i] = segRecord{sum: sha256.Sum256(b), data: b}
				total += packRecordHeaderSize + ln
			}
			x, xt := encode279(make([]byte, 0, total), rs, make([]packEntry, 0, n), total, 480, false)
			y, yt := encode279(make([]byte, 0, total), rs, make([]packEntry, 0, n), total, 480, true)
			if !bytes.Equal(x, y) || !reflect.DeepEqual(xt, yt) {
				t.Fatal(kind, n)
			}
			buf := make([]byte, 0, total)
			places := make([]packEntry, 0, n)
			nTimes := max(4, min(2048, (8<<20)/total))
			for rep := range 11 {
				for j := range 3 {
					m := (rep + j) % 3
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					now := time.Now()
					for range nTimes {
						z, _ := encode279(buf, rs, places, total, 480, m == 1)
						sinkBytes279 ^= z[len(z)-1]
					}
					ms := time.Since(now).Nanoseconds()
					runtime.ReadMemStats(&m1)
					fmt.Printf("MA279 %d %d %d %d %d %d %d %d\n", n, kind, rep, m, total, nTimes, m1.TotalAlloc-m0.TotalAlloc, ms)
				}
			}
		}
	}
}
