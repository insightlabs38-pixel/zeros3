// Owned ext4 experiment. Native DF55 default geometry and persisted trailer,
// but no claims about ZeroS3 read scheduling, durability, or eviction policy.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"
)

const page int64 = 16 << 10
const slot = page + 8
const punchKeep = 3 // Linux FALLOC_FL_PUNCH_HOLE | FALLOC_FL_KEEP_SIZE
var crc = crc32.MakeTable(crc32.Castagnoli)

func fatal(e error) {
	if e != nil {
		panic(e)
	}
}
func receipt(f *os.File) int64 {
	i, e := f.Stat()
	fatal(e)
	return i.Sys().(*syscall.Stat_t).Blocks * 512
}
func row(i int64, w int) []byte {
	p := make([]byte, w+8)
	r := rand.New(rand.NewPCG(uint64(i), 4415))
	for at := 0; at+8 <= w; at += 8 {
		binary.LittleEndian.PutUint64(p[at:], r.Uint64())
	}
	copy(p[w:], "ZRCP")
	var key [8]byte
	binary.LittleEndian.PutUint64(key[:], uint64(i))
	binary.LittleEndian.PutUint32(p[w+4:], crc32.Update(crc32.Checksum(key[:], crc), crc, p[:w]))
	return p
}
func main() {
	root, e := os.MkdirTemp("", "LR334-")
	fatal(e)
	defer os.RemoveAll(root)
	for _, shape := range []string{"dense", "strided", "clustered"} {
		for _, victims := range []string{"single", "runs4", "runs16"} {
			for rep := 0; rep < 2; rep++ {
				path := filepath.Join(root, "owned.rpc")
				f, e := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
				fatal(e)
				active := map[int64]int{}
				var order []int64
				for i := int64(0); i < 511; i++ {
					present := shape == "dense" || shape == "strided" && i%3 == 0 || shape == "clustered" && i%32 < 16
					if !present {
						continue
					}
					active[i] = int(page)
					order = append(order, i)
				}
				active[511] = 91
				order = append(order, 511)
				for _, i := range order {
					_, e := f.WriteAt(row(i, active[i]), i*slot)
					fatal(e)
				}
				fatal(f.Sync())
				before := receipt(f)
				doomed := map[int64]bool{}
				for _, i := range order {
					switch victims {
					case "single":
						doomed[i] = i%11 == 0
					case "runs4":
						doomed[i] = i%32 >= 8 && i%32 < 12
					case "runs16":
						doomed[i] = i%64 >= 8 && i%64 < 24
					}
				}
				doomed[511] = true
				var killed []int64
				for _, i := range order {
					if doomed[i] {
						killed = append(killed, i)
					}
				}
				calls, wanted := 0, int64(0)
				t0 := time.Now()
				for a := 0; a < len(killed); {
					b := a + 1
					for b < len(killed) && killed[b] == killed[b-1]+1 {
						b++
					}
					lo, last := killed[a], killed[b-1]
					n := (last-lo)*slot + int64(active[last]) + 8
					fatal(syscall.Fallocate(int(f.Fd()), punchKeep, lo*slot, n))
					calls++
					for _, i := range killed[a:b] {
						wanted += int64(active[i] + 8)
					}
					a = b
				}
				took := time.Since(t0).Nanoseconds()
				after := receipt(f)
				fatal(f.Sync())
				settled := receipt(f)
				fatal(f.Close())
				f, e = os.OpenFile(path, os.O_RDWR, 0600)
				fatal(e)
				for _, i := range order {
					want := row(i, active[i])
					got := make([]byte, len(want))
					_, e := f.ReadAt(got, i*slot)
					if e != nil && e != io.EOF {
						fatal(e)
					}
					if doomed[i] {
						if !bytes.Equal(got, make([]byte, len(got))) {
							panic("punch retained bytes")
						}
					} else if !bytes.Equal(want, got) {
						panic("unrelated page changed")
					}
				}
				refill := slices.Clone(killed)
				slices.Reverse(refill)
				for _, i := range refill {
					_, e := f.WriteAt(row(i, active[i]), i*slot)
					fatal(e)
				}
				fatal(f.Sync())
				restored := receipt(f)
				for _, i := range order {
					want := row(i, active[i])
					got := make([]byte, len(want))
					_, e := f.ReadAt(got, i*slot)
					fatal(e)
					if !bytes.Equal(want, got) {
						panic("refill changed page")
					}
				}
				fatal(f.Close())
				fatal(os.Remove(path))
				fmt.Printf("shape=%s victims=%s rep=%d requests=%d cached=%d pwrite=%d fallocate=%d targeted=%d before=%d post=%d synced=%d restored=%d ns=%d exact=true\n", shape, victims, rep, len(killed), len(order), len(refill), calls, wanted, before, after, settled, restored, took)
			}
		}
	}
}
