package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"runtime"
	"testing"
	"time"
)

var ma3836Mode int

func ma3836VL(v uint64) int {
	if ma3836Mode&2 != 0 {
		return (bits.Len64(v|1) + 6) / 7
	}
	return len(binary.AppendUvarint(nil, v))
}
func TestMA3836WidthBoundaries(t *testing.T) {
	defer func() { ma3836Mode = 0 }()
	vals := []uint64{0, 1, ^uint64(0)}
	for k := range 64 {
		v := uint64(1) << k
		vals = append(vals, v-1, v, v+1)
	}
	var b [10]byte
	for _, v := range vals {
		ma3836Mode = 2
		if ma3836VL(v) != binary.PutUvarint(b[:], v) {
			t.Fatalf("width differs for %d", v)
		}
	}
}

func TestMA3836CarRangeWidth(t *testing.T) {
	defer func() { ma3836Mode = 0 }()
	for _, wide := range []bool{false, true} {
		n := 31
		if wide {
			n = 1537
		}
		blocks := repTestBlocks(n, 290, int64(n)+3806)
		v1 := repTestCAR(blocks)
		for _, v2 := range []bool{false, true} {
			t.Run(fmt.Sprintf("n%d-v2%t", n, v2), func(t *testing.T) {
				raw := v1
				if v2 {
					raw = repTestCARv2(v1, blocks)
				}
				portable, e := buildCAR(bytes.NewReader(raw), int64(len(raw)))
				mustOK(t, e)
				if v2 && (portable.indexMode != carIndexDerived || portable.hdrExact != nil) {
					t.Fatal("fixture did not choose derivable v2 header and index")
				}
				head, tab, tail := portable.marshalParts()
				mem := newRepMem()
				for _, b := range blocks {
					mem.put(b)
				}
				recipe := append(binary.AppendUvarint(nil, uint64(len(head))), head...)
				recipe = append(recipe, tail...)
				root := mem.putRep(&repObject{Kind: repKindCAR, Size: int64(len(raw)), Recipe: recipe, Members: []repMember{{Role: repStored, SHA: mem.put(tab), Size: int64(len(tab))}}})
				dataEnd := int64(len(v1))
				if v2 {
					dataEnd += int64(len(carV2Pragma)) + carV2HeaderLen
				}
				shapes := []struct {
					name   string
					off, n int64
				}{{"header", 0, 4}, {"early", 120, 128}, {"late", dataEnd - 616, 384}, {"whole", 0, int64(len(raw))}}
				if v2 {
					shapes = append(shapes, struct {
						name   string
						off, n int64
					}{"cross", dataEnd - 16, 64}, struct {
						name   string
						off, n int64
					}{"index", dataEnd + 16, 64})
				}
				for _, shape := range shapes {
					for _, cacheState := range []string{"cold", "parsed", "indexed"} {
						warm := cacheState != "cold"
						rounds := 5
						if testRace {
							rounds = 1
						}
						if shape.name == "whole" {
							rounds = 1
						}
						for round := range rounds {
							for i := range 4 {
								mode := (i + round) % 4
								ma3836Mode = mode
								env := &repEnv{Src: mem, Limits: repProdLimits}
								if warm {
									env.Cache = newRepReadCache(64 << 20)
								}
								call, e := env.open(root)
								mustOK(t, e)
								read, e := repRangeReader(call, shape.off, shape.n)
								mustOK(t, e)
								if read == nil {
									t.Fatal("native range missing")
								}
								if warm {
									parsed, e := carOf(call)
									mustOK(t, e)
									if cacheState == "indexed" && v2 {
										parsed.indexBytesOrRebuilt()
									}
								}
								got := new(bytes.Buffer)
								got.Grow(int(shape.n))
								var x, y runtime.MemStats
								runtime.ReadMemStats(&x)
								start := time.Now()
								e = read(got)
								ns := time.Since(start).Nanoseconds()
								runtime.ReadMemStats(&y)
								mustOK(t, e)
								if !bytes.Equal(got.Bytes(), raw[shape.off:shape.off+shape.n]) {
									t.Fatal("CAR range differs")
								}
								if warm {
									parsed, e := carOf(call)
									mustOK(t, e)
									wantIdx := v2 && (cacheState == "indexed" || mode&1 == 0 || shape.off+shape.n > dataEnd)
									if (len(parsed.idxMemo) > 0) != wantIdx {
										t.Fatalf("index warming differs: want %v", wantIdx)
									}
								}
								t.Logf("MA3836 price mode=%d state=%s shape=%s n=%d v2=%t round=%d ns=%d alloc=%d mallocs=%d", mode, cacheState, shape.name, n, v2, round, ns, y.TotalAlloc-x.TotalAlloc, y.Mallocs-x.Mallocs)
							}
						}
					}
				}
				t.Logf("MA3836 exact: %d refs v2=%t all cache and boundary controls", n, v2)
			})
		}
	}
}
