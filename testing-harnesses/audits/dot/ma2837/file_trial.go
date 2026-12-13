package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

func syncedFile(path string, pieces ...[]byte) *os.File {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	must(e)
	for _, p := range pieces {
		n, e := f.Write(p)
		must(e)
		if n != len(p) {
			panic("short write")
		}
	}
	must(f.Sync())
	return f
}
func must(e error) {
	if e != nil {
		panic(e)
	}
}
func blocks(f *os.File) int64 {
	st, e := f.Stat()
	must(e)
	return st.Sys().(*syscall.Stat_t).Blocks * 512
}
func main() {
	source, arm, pair := os.Args[1], os.Args[2], os.Args[3]
	x := open(source)
	original, e := os.ReadFile(source)
	must(e)
	ft := original[len(original)-64:]
	idxOff := le.Uint64(ft[16:24])
	n := x.a.n
	dir, e := os.MkdirTemp("", "zero-pack-price.")
	must(e)
	defer os.RemoveAll(dir)
	var f *os.File
	var width, start int
	if arm == "stock" {
		f = syncedFile(filepath.Join(dir, "stock.lab"), original)
		width, start = 52, int(idxOff)
	} else if arm == "raw40" {
		// Lab marker deliberately avoids a valid ZeroS3 footer. Nothing in
		// this trial is accepted as a pack by the production engine.
		marker := []byte("LABRAW40")
		table := crc32.MakeTable(crc32.Castagnoli)
		var newft [64]byte
		copy(newft[:4], "LABF")
		le.PutUint64(newft[8:16], uint64(n))
		le.PutUint64(newft[16:24], idxOff)
		hash := sha256.New()
		for _, p := range [][]byte{original[:idxOff], marker, x.raw40} {
			hash.Write(p)
		}
		copy(newft[24:56], hash.Sum(nil))
		le.PutUint32(newft[56:60], crc32.Checksum(x.raw40, table))
		le.PutUint32(newft[60:64], crc32.Checksum(newft[:60], table))
		f = syncedFile(filepath.Join(dir, "raw40.lab"), original[:idxOff], marker, x.raw40, newft[:])
		width, start = 40, int(idxOff)+len(marker)
		after, e := os.ReadFile(f.Name())
		must(e)
		if !bytes.Equal(after[:idxOff], original[:idxOff]) || !bytes.Equal(after[start:start+n*width], x.raw40) ||
			!bytes.Equal(after[len(after)-64:], newft[:]) {
			panic("prototype bytes")
		}
	} else {
		panic("unknown arm")
	}
	defer f.Close()
	const probes = 8192
	var q [probes]int
	var s uint64 = 806
	for i := range q {
		s ^= s << 13
		s ^= s >> 7
		s ^= s << 17
		q[i] = int(s % uint64(n))
	}
	var field [52]byte
	body := make([]byte, 1<<18)
	runtime.GC()
	cpu0, t0 := cpuNS(), time.Now()
	var result uint64
	for _, i := range q {
		got, e := f.ReadAt(field[:width], int64(start+i*width))
		must(e)
		if got != width {
			panic("short row")
		}
		var observed row
		if arm == "stock" {
			observed = stock(field[:width], 0)
		} else {
			observed = raw40(field[:width], 0)
		}
		if observed != stock(x.index, i) || !bytes.Equal(field[:32], x.index[52*i:52*i+32]) {
			panic("index row mismatch")
		}
		o := body[:observed.stored]
		got, e = f.ReadAt(o, int64(observed.off))
		must(e)
		dig := sha256.Sum256(o)
		if got != len(o) || !bytes.Equal(dig[:], field[:32]) {
			panic("payload proof failed")
		}
		result = mix(result, observed)
	}
	cpu, wall := cpuNS()-cpu0, time.Since(t0).Nanoseconds()
	st, e := f.Stat()
	must(e)
	fmt.Printf("MA2837 pack=%s rows=%d arm=%s pair=%s probes=%d exact=%x bytes=%d disk=%d cpu=%d wall=%d\n", x.hash, n, arm, pair, probes, result, st.Size(), blocks(f), cpu, wall)
}
