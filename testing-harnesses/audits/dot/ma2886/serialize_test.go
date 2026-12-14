package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func ma2886VarintBytes(x uint64) int { return max(1, (bits.Len64(x)+6)/7) }
func ma2886Payload(b []byte, ents []agEnt) []byte {
	b = binary.AppendUvarint(b, uint64(len(ents)))
	for _, e := range ents {
		b = append(b, e.loc.kind)
		b = append(b, e.sha[:]...)
		b = binary.AppendUvarint(b, uint64(e.loc.off))
		b = binary.AppendUvarint(b, uint64(e.loc.n))
	}
	return b
}
func ma2886Tail(ents []agEnt, at uint64, arm int) []byte {
	payloadBytes := 0
	if arm != 0 && (arm == 2 || len(ents) >= 64) {
		payloadBytes = ma2886VarintBytes(uint64(len(ents)))
		for _, e := range ents {
			payloadBytes += 33 + ma2886VarintBytes(uint64(e.loc.off)) + ma2886VarintBytes(uint64(e.loc.n))
		}
	}
	if arm == 2 {
		b := make([]byte, 0, agFrameOver+payloadBytes+agTrailerLen)
		b = append(b, agFrameMagic...)
		b = append(b, agSealFrame)
		b = binary.LittleEndian.AppendUint32(b, uint32(payloadBytes))
		b = ma2886Payload(b, ents)
		b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(b[4:], castagnoliTable))
		b = binary.LittleEndian.AppendUint64(b, at)
		return append(b, agTrailMagic...)
	}
	var p []byte
	if arm == 0 {
		p = agSealPayload(ents)
	} else {
		p = ma2886Payload(make([]byte, 0, payloadBytes), ents)
	}
	f := agFrame(agSealFrame, p)
	f = binary.LittleEndian.AppendUint64(f, at)
	return append(f, agTrailMagic...)
}

func TestMA2886NativeSealSerialization(t *testing.T) {
	root := filepath.Join("..", "..", "ma2885", "tmp", "native-authority-groups")
	items, e := os.ReadDir(root)
	mustOK(t, e)
	type sample struct {
		ents   []agEnt
		at     uint64
		actual []byte
	}
	var ss []sample
	for _, f := range items {
		name := f.Name()
		id, ok := strings.CutSuffix(name, agSuffix)
		if !ok || f.IsDir() {
			continue
		}
		seq, e := strconv.ParseUint(id, 16, 64)
		mustOK(t, e)
		g, e := agOpenGroup(filepath.Join(root, name), seq)
		mustOK(t, e)
		if !g.sealed {
			mustOK(t, g.f.Close())
			continue
		}
		var tr [agTrailerLen]byte
		_, e = g.f.ReadAt(tr[:], g.size-agTrailerLen)
		mustOK(t, e)
		at := binary.LittleEndian.Uint64(tr[:])
		old := make([]byte, g.size-int64(at))
		_, e = g.f.ReadAt(old, int64(at))
		mustOK(t, e)
		mustOK(t, g.f.Close())
		for arm := range 3 {
			if result := ma2886Tail(g.ents, at, arm); !bytes.Equal(old, result) {
				t.Fatal(fmt.Sprintf("native seal bytes differ: %s arm %d", name, arm))
			}
		}
		ss = append(ss, sample{g.ents, at, old})
	}
	if len(ss) < 2 {
		t.Fatal("must include two genuinely sealed groups", len(ss))
	}
	tiny := sample{ss[0].ents[:8], ss[0].at, nil}
	tiny.actual = ma2886Tail(tiny.ents, tiny.at, 0)
	for arm := range 3 {
		if !bytes.Equal(tiny.actual, ma2886Tail(tiny.ents, tiny.at, arm)) {
			t.Fatal("small control differs")
		}
	}
	for _, s := range []struct {
		name string
		v    []sample
	}{{"native", ss}, {"tiny", []sample{tiny}}} {
		for pair := range 7 {
			for order := range 3 {
				arm := (pair + order) % 3
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				for range 128 {
					for _, f := range s.v {
						if !bytes.Equal(f.actual, ma2886Tail(f.ents, f.at, arm)) {
							t.Fatal("paired serialization differs")
						}
					}
				}
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&z)
				t.Logf("MA2886 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", s.name, pair, []string{"stock", "reserve", "fused"}[arm], cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
			}
		}
	}
	t.Logf("MA2886 exact native sealed groups=%d", len(ss))
}
