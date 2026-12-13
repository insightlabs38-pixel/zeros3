// Standalone measurement on unmodified, ordinary CRC-verified group files.
// This is not ZeroS3 production or recovery code.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"time"
)

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

const limit = 512

func expected() [limit + 1]uint32 {
	var table [limit + 1]uint32
	var synthetic [5 + limit]byte
	synthetic[0] = 1 // record frame; excludes its constant magic
	for n := 4; n <= limit; n++ {
		binary.LittleEndian.PutUint32(synthetic[1:5], uint32(n))
		body := synthetic[5 : 5+n-4]
		clear(body)
		binary.LittleEndian.PutUint32(synthetic[5+n-4:5+n], crc32.Checksum(body, castagnoli))
		table[n] = crc32.Checksum(synthetic[:5+n], castagnoli)
	}
	return table
}

func load(dir string) [][]byte {
	paths, e := filepath.Glob(filepath.Join(dir, "*.zrg"))
	if e != nil || len(paths) == 0 {
		panic(fmt.Sprint("no files: ", dir))
	}
	var rows [][]byte
	for _, p := range paths {
		b, e := os.ReadFile(p)
		if e != nil {
			panic(e)
		}
		if len(b) < 16 || !bytes.Equal(b[:4], []byte("ZRG1")) {
			panic("unexpected real seed header")
		}
		end := len(b)
		if end >= 28 && string(b[end-4:]) == "ZRGE" {
			end = int(binary.LittleEndian.Uint64(b[end-12:]))
		}
		if end < 16 || end > len(b) {
			panic("unexpected extent")
		}
		for off := 16; off < end; {
			if end-off < 13 || string(b[off:off+4]) != "ZRF1" {
				panic("unexpected normal frame")
			}
			n := int(binary.LittleEndian.Uint32(b[off+5 : off+9]))
			if n < 4 || n > end-off-13 {
				panic("unexpected normal payload extent")
			}
			stop := off + 13 + n
			f := b[off+4 : stop]
			if f[0] == 1 {
				rows = append(rows, f)
			}
			off = stop
		}
	}
	return rows
}

func verify(rows [][]byte, tab *[limit + 1]uint32, n int) uint64 {
	var out uint64
	for rep := 0; rep < n; rep++ {
		for _, f := range rows {
			outer := binary.LittleEndian.Uint32(f[len(f)-4:])
			if crc32.Checksum(f[:len(f)-4], castagnoli) != outer {
				panic("original frame invalid")
			}
			p := f[5 : len(f)-4]
			if tab != nil && len(p) <= limit {
				if tab[len(p)] != outer {
					panic("nested comparison inconsistent on intact frame")
				}
			} else {
				if crc32.Checksum(p[:len(p)-4], castagnoli) != binary.LittleEndian.Uint32(p[len(p)-4:]) {
					panic("original record invalid")
				}
			}
			out += uint64(outer)
		}
	}
	return out
}

type receipt struct {
	Source                                             string
	Frames, Covered, BodyBytes, EligibleBytes, Repeats int
	Check                                              uint64
	StockNS, TableNS                                   []int64
	TableBuildNS                                       int64
}

func main() {
	if len(os.Args) < 2 {
		panic("supply one or more frozen native group directories")
	}
	tableAt := time.Now()
	tab := expected()
	tableBuild := time.Since(tableAt).Nanoseconds()
	out := make([]receipt, 0, len(os.Args)-1)
	for _, arg := range os.Args[1:] {
		slash := bytes.IndexByte([]byte(arg), '=')
		if slash < 1 {
			panic("LABEL=DIR required")
		}
		rows := load(arg[slash+1:])
		r := receipt{Source: arg[:slash], Frames: len(rows), TableBuildNS: tableBuild}
		for _, f := range rows {
			p := len(f) - 9
			r.BodyBytes += p - 4
			if p <= limit {
				r.Covered++
				r.EligibleBytes += p - 4
			}
		}
		if r.Frames < 1 {
			panic("missing valid frames")
		}
		r.Repeats = max(1, 2500000/r.Frames)
		r.Check = verify(rows, nil, 1)
		if r.Check != verify(rows, &tab, 1) {
			panic("exact validation differs")
		}
		for j := 0; j < 10; j++ {
			for arm := 0; arm < 2; arm++ {
				var trial *[limit + 1]uint32
				if (j+arm)%2 == 1 {
					trial = &tab
				}
				t0 := time.Now()
				got := verify(rows, trial, r.Repeats)
				n := time.Since(t0).Nanoseconds()
				if got != r.Check*uint64(r.Repeats) {
					panic("unexpected validation result")
				}
				if trial == nil {
					r.StockNS = append(r.StockNS, n)
				} else {
					r.TableNS = append(r.TableNS, n)
				}
			}
		}
		out = append(out, r)
	}
	e := json.NewEncoder(os.Stdout)
	e.SetIndent("", "  ")
	if er := e.Encode(out); er != nil {
		panic(er)
	}
}
