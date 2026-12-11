package main

import (
	"bytes"
	"encoding/binary"
	"math/rand/v2"
	"testing"
	"unsafe"
)

// Internal projection cost in memory; the existing cache policy stays
// deliberately unchanged until native capacity controls are available.
func TestMA1494WireProjection(t *testing.T) {
	for _, n := range []int{11, 1024, 32301} {
		wire := []byte(remoteReadIndexMagic)
		wire = append(wire, remoteReadIndexVersion, remoteRawBlockLog, 0, 0)
		wire = binary.LittleEndian.AppendUint32(wire, uint32(n))
		wire = binary.LittleEndian.AppendUint32(wire, 0)
		rng := rand.New(rand.NewPCG(1494, 32107))
		at := uint64(0)
		var data []byte
		keys := make([]uint64, n)
		starts := make([]int, n)
		for i := range keys {
			at += uint64(rng.IntN(90000) + 33)
			size := 64 + 2*rng.IntN(89)
			kind := byte(remoteReadRaw)
			if i%11 == 0 {
				kind = remoteReadTable
			}
			keys[i] = at
			starts[i] = len(data)
			wire = binary.LittleEndian.AppendUint64(wire, at)
			wire = append(wire, kind, 0, 0, 0)
			wire = binary.LittleEndian.AppendUint32(wire, uint32(size))
			data = append(data, bytes.Repeat([]byte{byte(i), byte(i >> 8)}, size/2)...)
		}
		wire = append(wire, data...)
		ri, e := parseRemoteReadIndex(wire)
		mustOK(t, e)
		if ri.count() != n || len(ri.pos) != n || len(ri.wide) != 0 || ri.bytes != int64(len(wire)) {
			t.Fatal("projection or wire accounting mismatch")
		}
		for i, k := range keys {
			v, ok := ri.find(k)
			end := len(data)
			if i+1 < n {
				end = starts[i+1]
			}
			if !ok || v.off != k || !bytes.Equal(v.data, data[starts[i]:end]) {
				t.Fatal("wire payload differs", n, i)
			}
			if _, ok = ri.find(k + 1); ok {
				t.Fatal("neighboring non-key found", n, i)
			}
		}
		t.Logf("MA1494 exact entries=%d charge=%d offset_bytes=%d", n, ri.bytes, uintptr(cap(ri.pos))*unsafe.Sizeof(uint32(0)))
	}
}
