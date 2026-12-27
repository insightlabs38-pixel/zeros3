package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu2046() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogNativeRemoteBlockGeometry2046(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	srcs := []string{"/tmp/zs-base215/zeros3.go"}
	dlls, e := filepath.Glob("/tmp/zs-resume/studies/2022/data/*.dll")
	must(e)
	if len(dlls) != 6 {
		t.Fatal("actual CLR fixtures")
	}
	srcs = append(srcs, dlls[0], dlls[len(dlls)-1])
	var data [][]byte
	for _, p := range srcs {
		b, e := os.ReadFile(p)
		must(e)
		if len(b) < 256<<10 {
			t.Fatal("actual source coverage")
		}
		data = append(data, b)
	}
	builder, e := s.newPackBuilder(tierHot, nil, 32)
	must(e)
	var codecs [2]byte
	codecs[0] = packCodecBlocked
	codecs[1] = packCodecNative
	var accepted [2]int
	seen := map[[32]byte]bool{}
	// Unique actual source ranges per coder/width; directly encode the existing
	// native restartable format, then independently verify the physical pack.
	for arm, codec := range codecs {
		for k, log := range []uint8{12, 14, 16} {
			c := newBlockCompressor(true, log)
			for i, b := range data {
				lo := (arm*3+k)*4096 + i*17
				n := min(128<<10+(k*16384), len(b)-lo)
				v := b[lo : lo+n]
				id := sha256.Sum256(v)
				if seen[id] {
					t.Fatal("unique original record")
				}
				var payload []byte
				var ok bool
				if arm == 0 {
					payload, ok = c.encodeBlocked(v)
				} else {
					payload, ok = c.encodeNative(v)
				}
				if !ok {
					t.Logf("actual native coder declined code=%d log=%d source=%d", codec, log, i)
					continue
				}
				seen[id] = true
				builder.addEncoded(id, len(v), payload, codec)
				accepted[arm]++
			}
		}
	}
	if accepted[0] == 0 || accepted[1] == 0 {
		t.Fatal("actual complete codec coverage", accepted)
	}
	pack, entries, e := builder.Finish()
	must(e)
	info, check, e := verifyPackFile(pack)
	must(e)
	if len(check) != len(entries) {
		t.Fatal("complete physical pack validation")
	}
	f, e := os.Open(pack)
	must(e)
	idx, e := buildRemoteReadIndex(f, info.id, entries, 0)
	must(e)
	var hdr [packHeaderSize]byte
	_, e = f.ReadAt(hdr[:], 0)
	must(e)
	f.Close()
	must(os.Remove(pack))
	ri, e := parseRemoteReadIndex(idx)
	must(e)
	id := sha256.Sum256(idx)
	stub := filepath.Join(t.TempDir(), "verified.pack")
	must(os.WriteFile(stub, append(hdr[:], idx...), 0600))
	b := &remoteBody{side: remoteSidecar{ID: info.id, ReadIndexBytes: int64(len(idx)), ReadIndexSHA256: hex.EncodeToString(id[:])}}
	st := &packState{packs: []packInfo{{path: stub}}}
	type span struct {
		loc    packLoc
		lo, hi int64
	}
	var spans []span
	for _, rec := range entries {
		loc := packLoc{pack: 0, off: rec.off, stored: rec.stored, logical: rec.logical, codec: rec.codec}
		r, ok := ri.find(rec.off)
		if !ok {
			t.Fatal("verified index entry")
		}
		// Actual valid metadata and complete malformed controls compared against
		// original full parser; no partially validated table may yield a plan.
		for _, n := range []int{0, 1, packBlockHeader - 1, packBlockHeader, len(r.data) - 1, len(r.data)} {
			if n < 0 || n > len(r.data) {
				continue
			}
			a, e := parsePackBlocksCodec(loc.codec, r.data[:n], int(loc.stored), loc.logical)
			x, y, yes := packBlockStoredRange(loc.codec, r.data[:n], int(loc.stored), loc.logical, 0, 1)
			if yes != (e == nil) {
				t.Fatal("exact truncated table")
			}
			if yes && (x != int64(a.offs[0]) || y != int64(a.offs[0])+int64(a.lens[0]&^packBlockRaw)) {
				t.Fatal("exact valid table")
			}
		}
		for _, at := range []int{0, 1, 2, 3, packBlockHeader, packBlockHeader + 1, len(r.data) - packBlockEntry} {
			if at < 0 || at >= len(r.data) {
				continue
			}
			bad := bytes.Clone(r.data)
			bad[at] ^= 0x80
			_, err := parsePackBlocksCodec(loc.codec, bad, int(loc.stored), loc.logical)
			_, _, yes := packBlockStoredRange(loc.codec, bad, int(loc.stored), loc.logical, 0, 1)
			if yes != (err == nil) {
				t.Fatal("exact damaged table acceptance", at)
			}
		}
		for i := 0; i < 64; i++ {
			lo := int64(i*3731) % int64(loc.logical)
			hi := min(int64(loc.logical), lo+int64(1+(i*193)%32768))
			x, y, ok := st.remoteSpanRangeStock2046(loc, b, lo, hi)
			a, z, yes := st.remoteSpanRange(loc, b, lo, hi)
			if !ok || !yes || x != a || y != z || a >= z {
				t.Fatal("actual selected physical range")
			}
			spans = append(spans, span{loc, lo, hi})
		}
		t.Logf("actual code=%d logical=%d stored=%d table=%d", loc.codec, loc.logical, loc.stored, len(r.data))
	}
	t.Logf("actual verified records=%d codecs=%v spans=%d", len(entries), accepted, len(spans))
	for pair := 0; pair < 6; pair++ {
		for j := 0; j < 2; j++ {
			arm := (pair + j) % 2
			runtime.GC()
			var m, n runtime.MemStats
			runtime.ReadMemStats(&m)
			start := cpu2046()
			now := time.Now()
			var sum int64
			for repeat := 0; repeat < 16; repeat++ {
				for _, q := range spans {
					var x, y int64
					var ok bool
					if arm == 0 {
						x, y, ok = st.remoteSpanRangeStock2046(q.loc, b, q.lo, q.hi)
					} else {
						x, y, ok = st.remoteSpanRange(q.loc, b, q.lo, q.hi)
					}
					if !ok {
						t.Fatal("repeat exact")
					}
					sum += x + y
				}
			}
			cpu := cpu2046() - start
			wall := time.Since(now)
			runtime.ReadMemStats(&n)
			t.Logf("actual pair=%d arm=%d cpu=%d wall=%d alloc=%d checksum=%d", pair, arm, cpu, wall.Nanoseconds(), n.TotalAlloc-m.TotalAlloc, sum)
		}
	}
}
func (st *packState) remoteSpanRangeStock2046(loc packLoc, b *remoteBody, lo, hi int64) (int64, int64, bool) {
	if !st.spanReadable(loc) || lo >= hi {
		return 0, 0, false
	}
	ri := b.readIndex(st.packs[loc.pack].path)
	if ri == nil {
		return 0, 0, false
	}
	e, ok := ri.find(loc.off)
	if !ok {
		return 0, 0, false
	}
	o := int64(loc.off)
	switch {
	case loc.codec == packCodecRaw && e.kind == remoteReadRaw:
		g1, _ := rawGrid(o, int64(loc.logical), ri.align, ri.rawLog)
		start := func(k int64) int64 {
			if k == 0 {
				return o
			}
			return g1 + (k-1)<<ri.rawLog
		}
		first, last := rawBlock(o+lo, g1, ri.rawLog), rawBlock(o+hi-1, g1, ri.rawLog)
		return start(first), min(o+int64(loc.logical), start(last+1)), true
	case isBlockedCodec(loc.codec) && e.kind == remoteReadTable:
		blk, err := parsePackBlocksCodec(loc.codec, e.data, int(loc.stored), loc.logical)
		if err != nil {
			return 0, 0, false
		}
		first, last := int(lo>>blk.log), int((hi-1)>>blk.log)
		return o + int64(blk.offs[first]), o + int64(blk.offs[last]) + int64(blk.lens[last]&^packBlockRaw), true
	}
	return 0, 0, false
}
