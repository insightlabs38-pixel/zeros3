package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Old record bytes remain read-only. Candidate containers use a lab marker.
func labHeaders(original []byte, in input, shorter bool) []byte {
	oldAt := int(le.Uint64(original[len(original)-48:]))
	index := bytes.Clone(in.raw40)
	var base []byte
	if !shorter {
		base = bytes.Clone(original[:oldAt])
	} else {
		base = append(base, original[:16]...)
		for i := 0; i < in.a.n; i++ {
			r := stock(in.index, i)
			p := original[int(r.off)-16 : int(r.off)+int(r.stored)]
			if r.codec != 0 || r.stored != r.logical || r.stored != u24(p[8:]) || r.stored != u24(p[11:]) ||
				!bytes.Equal(p[:8], in.index[52*i:52*i+8]) || p[14] != 0 || p[15] != 0 {
				panic("raw header not eligible")
			}
			// Keep the complete digest anchor; only the provably implicit raw fields go.
			base = append(base, p[:8]...)
			base = append(base, p[11:14]...)
			base = append(base, 0)
			le.PutUint32(index[i*40+32:], uint32(len(base)))
			base = append(base, p[16:]...)
		}
	}
	at := len(base)
	if shorter {
		base = append(base, "LAB12R40"...)
	} else {
		base = append(base, "LAB16R40"...)
	}
	base = append(base, index...)
	var f [64]byte
	copy(f[:4], "LBRF")
	le.PutUint64(f[8:], uint64(in.a.n))
	le.PutUint64(f[16:], uint64(at))
	d := sha256.Sum256(base)
	copy(f[24:], d[:])
	table := crc32.MakeTable(crc32.Castagnoli)
	le.PutUint32(f[56:], crc32.Checksum(index, table))
	le.PutUint32(f[60:], crc32.Checksum(f[:60], table))
	return append(base, f[:]...)
}

func rowReader(arm string) (width, header int, get func([]byte, int) row) {
	if arm == "stock" {
		return 52, 16, stock
	}
	if arm == "raw40" {
		return 40, 16, raw40
	}
	if arm == "raw12" {
		return 40, 12, raw40
	}
	panic("unknown arm")
}
func verifyHeader(rec []byte, header int, field []byte, r row) {
	if !bytes.Equal(rec[:8], field[:8]) || r.codec != 0 || r.stored != r.logical {
		panic("anchor or raw flags")
	}
	if header == 16 {
		if u24(rec[8:]) != r.logical || u24(rec[11:]) != r.stored || rec[14] != 0 || rec[15] != 0 {
			panic("V2 header")
		}
	} else if u24(rec[8:]) != r.stored || rec[11] != 0 {
		panic("compact header")
	}
}
func main() {
	path, arm, pair := os.Args[1], os.Args[2], os.Args[3]
	in := open(path)
	old, e := os.ReadFile(path)
	must(e)
	body := old
	if arm != "stock" {
		body = labHeaders(old, in, arm == "raw12")
	}
	width, header, get := rowReader(arm)
	start := int(le.Uint64(body[len(body)-48:]))
	if arm != "stock" {
		start += 8
	}
	index := body[start : len(body)-64]
	if len(index) != in.a.n*width {
		panic("index length")
	}
	for i := 0; i < in.a.n; i++ {
		original := stock(in.index, i)
		p := get(index, i)
		rec := body[int(p.off)-header : int(p.off)+int(p.stored)]
		field := index[i*width:][:32]
		if p.stored != original.stored || !bytes.Equal(field, in.index[i*52:][:32]) ||
			!bytes.Equal(rec[header:], old[original.off:original.off+uint64(original.stored)]) {
			panic("physical replay differs")
		}
		verifyHeader(rec, header, field, p)
	}
	dir, e := os.MkdirTemp("", "tiny-header-price.")
	must(e)
	defer os.RemoveAll(dir)
	f := syncedFile(filepath.Join(dir, "pack.lab"), body)
	defer f.Close()
	const probes = 8192
	var q [probes]int
	var s uint64 = 806
	for i := range q {
		s ^= s << 13
		s ^= s >> 7
		s ^= s << 17
		q[i] = int(s % uint64(in.a.n))
	}
	var buf [52]byte
	record := make([]byte, (1<<18)+16)
	runtime.GC()
	c, u := cpuNS(), time.Now()
	var proof uint64
	for _, i := range q {
		n, e := f.ReadAt(buf[:width], int64(start+i*width))
		must(e)
		if n != width {
			panic("short index row")
		}
		p := get(buf[:width], 0)
		rec := record[:int(p.stored)+header]
		n, e = f.ReadAt(rec, int64(p.off)-int64(header))
		must(e)
		if n != len(rec) {
			panic("short record")
		}
		verifyHeader(rec, header, buf[:32], p)
		h := sha256.Sum256(rec[header:])
		if !bytes.Equal(h[:], buf[:32]) {
			panic("logical digest")
		}
		proof ^= p.anchor + uint64(p.stored)
	}
	cpu, wall := cpuNS()-c, time.Since(u).Nanoseconds()
	st, e := f.Stat()
	must(e)
	fmt.Printf("MA2842 pack=%s rows=%d arm=%s pair=%s exact=%x probes=%d bytes=%d disk=%d cpu=%d wall=%d\n",
		in.hash, in.a.n, arm, pair, proof, probes, st.Size(), blocks(f), cpu, wall)
}
