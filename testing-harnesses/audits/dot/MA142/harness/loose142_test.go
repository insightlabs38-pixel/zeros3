package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func looseCopyRef142(path string, sum [32]byte) bool {
	data, e := os.ReadFile(path)
	return e == nil && sha256.Sum256(data) == sum
}
func TestMA142LooseProofSemantics(t *testing.T) {
	path := filepath.Join(t.TempDir(), "proof")
	var h packHandles
	for _, n := range []int{0, 64, 4096, 4113, 65536, 300001} {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(i % 251)
		}
		mustOK(t, os.WriteFile(path, data, 0600))
		want := sha256.Sum256(data)
		wrong := want
		wrong[2] ^= 64
		for _, d := range [][32]byte{want, wrong} {
			a, b, c := looseCopyRef142(path, d), looseProof142(path, d, nil), looseProof142(path, d, &h)
			if a != b || a != c || a != (d == want) {
				t.Fatal("loose result differs", n, a, b, c)
			}
		}
	}
	mustOK(t, os.Remove(path))
	if looseProof142(path, sha256.Sum256(nil), &h) {
		t.Fatal("absent loose file accepted")
	}
}
func TestMA142LooseOwnership(t *testing.T) {
	mode := os.Getenv("ZS_MA142_LOOSE")
	if mode == "" {
		t.Skip("choose read or stream")
	}
	width, e := strconv.Atoi(os.Getenv("ZS_MA142_WIDTH"))
	if e != nil || width < 8 {
		t.Fatal("width", width, e)
	}
	const n = 96
	var ids [n][32]byte
	var paths [n]string
	root := t.TempDir()
	for i := range n {
		p := make([]byte, width)
		for j := range p {
			p[j] = byte(j * 21 % 251)
		}
		binary.LittleEndian.PutUint64(p, uint64(i))
		ids[i] = sha256.Sum256(p)
		paths[i] = filepath.Join(root, fmt.Sprint(i))
		mustOK(t, os.WriteFile(paths[i], p, 0600))
	}
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	begin := time.Now()
	var h packHandles
	for i := range paths {
		var ok bool
		if mode == "read" {
			ok = looseCopyRef142(paths[i], ids[i])
		} else {
			ok = looseProof142(paths[i], ids[i], &h)
		}
		if !ok {
			t.Fatal("verified file rejected", i)
		}
	}
	wall := time.Since(begin)
	runtime.ReadMemStats(&b)
	fmt.Printf("LOOSE142\t%s\t%d\t%d\t%d\t%d\n", mode, width, n, wall.Microseconds(), b.TotalAlloc-a.TotalAlloc)
}
