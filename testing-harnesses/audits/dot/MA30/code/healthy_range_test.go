package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"testing"
)

type ma30Memory map[[32]byte][]byte

func (m ma30Memory) put(p []byte) [32]byte { id := sha256.Sum256(p); m[id] = p; return id }
func (m ma30Memory) Size(id [32]byte) (int64, error) {
	p, ok := m[id]
	if !ok {
		return 0, io.EOF
	}
	return int64(len(p)), nil
}
func (m ma30Memory) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	d := m[id]
	if off >= int64(len(d)) {
		return 0, io.EOF
	}
	n := copy(p, d[off:])
	if n != len(p) {
		return n, io.EOF
	}
	return n, nil
}
func FuzzMA30HealthyCARRange(f *testing.F) {
	for _, v := range [][2]uint32{{0, 5}, {4, 64}, {52, 1024}, {160, 2048}, {1440000, 8000}, {1300000, 20}, {2000000, 1044}} {
		f.Add(v[0], v[1])
	}
	// Use the existing native fixture encoders and exact buildCAR rather than
	// guessing a wire format. The immutable source is not modified by fuzzing.
	blocks := repTestBlocks(4096, 384, 9876)
	archive := repTestCARv2(repTestCAR(blocks), blocks)
	r, e := buildCAR(bytes.NewReader(archive), int64(len(archive)))
	if e != nil {
		f.Fatal(e)
	}
	h, idx, t := r.marshalParts()
	m := make(ma30Memory)
	body := binary.AppendUvarint(nil, uint64(len(h)))
	body = append(append(body, h...), t...)
	rep := &repObject{Kind: repKindCAR, Size: int64(len(archive)), Recipe: body, Members: []repMember{{Role: repStored, SHA: m.put(idx), Size: int64(len(idx))}}}
	for _, d := range blocks {
		m.put(d)
	}
	id := sha256.Sum256([]byte("fuzz-valid-car-root"))
	env := &repEnv{Src: m, Cache: newRepReadCache(64 << 20), Limits: repProdLimits}
	f.Fuzz(func(t *testing.T, start, size uint32) {
		a := int64(start % uint32(len(archive)))
		n := min(int64(size%32000)+1, int64(len(archive))-a)
		var w bytes.Buffer
		c := env.call(id, rep, 1, nil, nil)
		if e := carReadRange(c, a, n, &w); e != nil || !bytes.Equal(archive[a:a+n], w.Bytes()) {
			t.Fatal(a, n, e)
		}
	})
}
