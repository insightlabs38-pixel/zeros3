package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

var depth917 int

func cpu917() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func chunks917(t *testing.T, raw []byte) ([]compactCandidate, map[[32]byte][]byte) {
	t.Helper()
	c := newCDCChunker(bytes.NewReader(raw))
	defer c.release()
	var out []compactCandidate
	payload := map[[32]byte][]byte{}
	for {
		b, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		id := sha256.Sum256(b)
		if payload[id] == nil {
			payload[id] = bytes.Clone(b)
			out = append(out, compactCandidate{sum: id, size: int64(len(b))})
		}
	}
	return out, payload
}
func TestBacklogColdDepth917(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_917_ROOT")
	old := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = old; depth917 = 0 }()
	paths := []string{"wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "elf116-corpus/rg-15.1.0.elf", "dex111-corpus/calendar-25.dex", "arrays108/fixtures/ncep-air-hold-2-53.bin", "ingest84/corpus/real-cldr-crd-concat"}
	bodies := [][]byte{}
	for _, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		bodies = append(bodies, b)
	}
	wheels, e := filepath.Glob(filepath.Join(root, "reference51", "holdout", "*", "*.whl"))
	if e != nil || len(wheels) == 0 {
		t.Fatal("wheel", e)
	}
	b, e := os.ReadFile(wheels[0])
	if e != nil {
		t.Fatal(e)
	}
	bodies = append(bodies, b)
	paths = append(paths, wheels[0])
	for i, b := range bodies {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			for _, n := range []int{512 << 10, 2 << 20} {
				if len(b) < n {
					continue
				}
				t.Run(fmt.Sprint(n), func(t *testing.T) {
					off := (len(b) - n) * 2 / 3
					fixture := b[off : off+n]
					batch, data := chunks917(t, fixture)
					t.Logf("source917 family=%s n=%d digest=%x rows=%d", paths[i], len(fixture), sha256.Sum256(fixture), len(batch))
					source := func(id [32]byte) ([]byte, error) {
						p, ok := data[id]
						if !ok {
							return nil, fmt.Errorf("source absent")
						}
						return p, nil
					}
					gold := map[int][32]byte{}
					for rep := 0; rep < 3; rep++ {
						for j := 0; j < 3; j++ {
							mode := (rep + j) % 3
							depth917 = mode
							s, e := OpenStore(t.TempDir())
							if e != nil {
								t.Fatal(e)
							}
							runtime.GC()
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							at, cpu := time.Now(), cpu917()
							p, _, e := s.stagePack(tierCold, batch, source, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
							encwall, encpu := time.Since(at), cpu917()-cpu
							runtime.ReadMemStats(&z)
							if e != nil || p == "" {
								s.Close()
								t.Fatal("native stage", e)
							}
							seen := map[[32]byte]bool{}
							var codecs [256]uint64
							h := sha256.New()
							var dict int64
							at, cpu = time.Now(), cpu917()
							info, _, e := verifyPackFileWhile(p, func(r packEntry, logical, stored []byte) bool {
								if orig, ok := data[r.sha]; ok {
									if !bytes.Equal(orig, logical) {
										return false
									}
									seen[r.sha] = true
								}
								if r.codec == packCodecNativeDict {
									dict += int64(len(stored))
								}
								codecs[r.codec]++
								h.Write(r.sha[:])
								h.Write([]byte{r.codec})
								var b [8]byte
								binary.LittleEndian.PutUint64(b[:], uint64(len(stored)))
								h.Write(b[:])
								x := sha256.Sum256(stored)
								h.Write(x[:])
								return true
							})
							verifywall, verifycpu := time.Since(at), cpu917()-cpu
							if e != nil || len(seen) != len(data) {
								s.Close()
								t.Fatal("native full record proof", e, len(seen), len(data))
							}
							var id [32]byte
							copy(id[:], h.Sum(nil))
							if r, ok := gold[mode]; ok && r != id {
								t.Fatal("nondeterministic same-profile native pack")
							}
							gold[mode] = id
							t.Logf("depth917 family=%d n=%d mode=%d rep=%d bytes=%d dict=%d raw=%d native=%d encodeCPU=%s encodeWall=%s verifyCPU=%s verifyWall=%s alloc=%d receipt=%x", i, n, mode, rep, info.size, dict, codecs[0], codecs[packCodecNative], encpu, encwall, verifycpu, verifywall, z.TotalAlloc-a.TotalAlloc, id)
							if e = s.Close(); e != nil {
								t.Fatal(e)
							}
						}
					}
				})
			}
		})
	}
}
