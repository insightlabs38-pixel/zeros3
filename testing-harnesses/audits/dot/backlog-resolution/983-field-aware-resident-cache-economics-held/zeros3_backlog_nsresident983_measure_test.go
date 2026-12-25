package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"hash/crc32"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu983() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func measureNSResident983(t *testing.T, g *nsGen) {
	tab, _ := g.tables()
	raw := make([][]byte, tab.pages())
	var rawBytes, maxPage int
	digests := make([][32]byte, len(raw))
	for i := range raw {
		p, e := tab.readPage(i, nil)
		if e != nil {
			t.Fatal(e)
		}
		raw[i] = p
		digests[i] = sha256.Sum256(p)
		rawBytes += len(p)
		maxPage = max(maxPage, len(p))
	}
	d := dict983(raw, g.strs)
	// Retain dictionary tags only, not encoder's temporary lookup map.
	dictWire := binary.AppendUvarint(nil, uint64(len(d.tags)))
	for _, r := range d.tags {
		dictWire = append(dictWire, r[:]...)
	}
	type entry struct {
		wire []byte
		mode int
	}
	es := make([]entry, len(raw))
	var choices [3]int
	var noDictBytes, dictBytes int
	for _, p := range raw {
		q, e := encodePage983(p, g.strs, nil)
		if e != nil {
			t.Fatal(e)
		}
		noDictBytes += min(len(q), len(p)) + 1
		q, e = encodePage983(p, g.strs, &d)
		if e != nil {
			t.Fatal(e)
		}
		dictBytes += min(len(q), len(p)) + 1
	}
	useDict := dictBytes+len(dictWire) < noDictBytes
	var dp *pageDict983
	stored := 0
	if useDict {
		dp = &d
		stored += len(dictWire)
	}
	for i, p := range raw {
		best := entry{p, 0}
		if q, e := encodePage983(p, g.strs, nil); e != nil {
			t.Fatal(e)
		} else if len(q) < len(best.wire) {
			best = entry{q, 1}
		}
		if useDict {
			if q, e := encodePage983(p, g.strs, dp); e != nil {
				t.Fatal(e)
			} else if len(q) < len(best.wire) {
				best = entry{q, 2}
			}
		}
		es[i] = best
		stored += len(best.wire) + 1
		choices[best.mode]++
		if best.mode > 0 {
			var dict *pageDict983
			if best.mode == 2 {
				dict = dp
			}
			q, e := decodePage983(best.wire, dict, nil)
			if e != nil || !bytes.Equal(q, p) {
				t.Fatal("complete exact page", i, e)
			}
		}
	}
	// Decoder only needs tags (the encoder map is not part of residency).
	if dp != nil {
		dp.m = nil
	}
	t.Logf("resident983 pages=%d raw=%d encoded=%d dictionary=%d choices=%v maxpage=%d", len(raw), rawBytes, stored, len(dictWire), choices, maxPage)
	for trial := 0; trial < 8; trial++ {
		for j := 0; j < 3; j++ {
			mode := (trial + j) % 3
			runtime.GC()
			scratch := make([]byte, 0, maxPage)
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu, at := cpu983(), time.Now()
			for q := 0; q < 4096; q++ {
				i := (q*317 + trial*13) % len(raw)
				var v []byte
				var e error
				switch mode {
				case 0:
					v = raw[i]
				case 1:
					v, e = tab.readPage(i, scratch)
					if e != nil {
						t.Fatal(e)
					}
				case 2:
					x := es[i]
					if x.mode == 0 {
						v = x.wire
					} else {
						var dict *pageDict983
						if x.mode == 2 {
							dict = dp
						}
						v, e = decodePage983(x.wire, dict, scratch)
						if e != nil {
							t.Fatal(e)
						}
						var next []byte
						if i+1 < len(raw) {
							next = tab.firstKey(i + 1)
						}
						if len(v) < 12 || crc32.Checksum(v[:len(v)-4], castagnoliTable) != binary.LittleEndian.Uint32(v[len(v)-4:]) {
							t.Fatal("native CRC")
						}
						if e = nsValidatePage(v, tab.firstKey(i), next); e != nil {
							t.Fatal(e)
						}
					}
				}
				if sha256.Sum256(v) != digests[i] {
					t.Fatal("complete exact page", i)
				}
			}
			wall, cpu := time.Since(at), cpu983()-cpu
			runtime.ReadMemStats(&b)
			t.Logf("resident983 trial=%d mode=%d gets=4096 cpu_ns=%d wall=%s alloc=%d", trial, mode, cpu, wall, b.TotalAlloc-a.TotalAlloc)
		}
	}
}
