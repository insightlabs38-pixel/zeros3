package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
	"time"
)

var ma3812Use, ma3812Count bool
var ma3812Hits int

type ma3812Read struct {
	*bytes.Reader
	bytes, calls int64
}

func (r *ma3812Read) ReadAt(p []byte, o int64) (int, error) {
	r.bytes += int64(len(p))
	r.calls++
	return r.Reader.ReadAt(p, o)
}
func TestMA3812ColumnsGuard(t *testing.T) {
	defer func() { ma3812Use = false; ma3812Count = false }()
	bins := b9GoBinaries(t)
	for _, os := range []string{"linux", "windows"} {
		t.Run(os, func(t *testing.T) {
			seenFun, seenPD, badControl := 0, 0, 0
			for v, raw := range bins[os] {
				im, e := exeParse(raw)
				mustOK(t, e)
				canon := bytes.Clone(raw)
				tb, e := exeNormalize(canon, im)
				mustOK(t, e)
				tb, e = exeParseTables(tb.marshal(), int64(len(raw)))
				mustOK(t, e)
				for ri, r := range tb.regions {
					if !r.columns() || r.size < 2048 {
						continue
					}
					cp := tb.pcp[ri]
					if len(cp) == 0 {
						t.Fatal("columns lack a checkpoint")
					}
					k := 0
					if !r.pdata {
						for j := 0; j+1 < len(cp); j++ {
							if cp[j].u > r.pcln && cp[j+1].off-cp[j].off > 4096 {
								k = j
								break
							}
						}
					}
					a, b := cp[k].off, r.size
					if k+1 < len(cp) {
						b = cp[k+1].off
					}
					if b-a < 2048 {
						t.Fatal("selected region window too short")
					}
					if r.pdata {
						seenPD++
					} else {
						seenFun++
					}
					for _, shape := range []struct {
						name    string
						lo, hi  int64
						wantHit bool
					}{
						{"early", a + 7, a + 135, true},
						{"late", b - 137, b - 9, false},
						{"whole", 0, r.size, false},
					} {
						read := func(arm bool) (int64, int64) {
							ma3812Use = arm
							rdr := ma3812Read{Reader: bytes.NewReader(canon)}
							var out bytes.Buffer
							out.Grow(int(shape.hi - shape.lo))
							mustOK(t, tb.readRegion(ri, &rdr, shape.lo, shape.hi, &out))
							if !bytes.Equal(out.Bytes(), raw[r.off+shape.lo:r.off+shape.hi]) {
								t.Fatalf("exact %s pdata=%t", shape.name, r.pdata)
							}
							return rdr.bytes, rdr.calls
						}
						ma3812Count = true
						ma3812Hits = 0
						n0, c0 := read(false)
						n1, c1 := read(true)
						if n0 != n1 || c0 != c1 || (ma3812Hits > 0) != shape.wantHit {
							t.Fatalf("bad geometry %s %v %d: %d/%d %d/%d", shape.name, r.pdata, ma3812Hits, n0, n1, c0, c1)
						}
						ma3812Count = false
						if v != 0 || testRace {
							continue
						}
						repetitions := 18
						for j := range 7 {
							for _, arm := range []int{j % 2, 1 - j%2} {
								start := time.Now()
								for range repetitions {
									read(arm == 1)
								}
								t.Logf("MA3812 price os=%s pdata=%t shape=%s round=%d arm=%d ns=%d demand=%d", os, r.pdata, shape.name, j, arm, time.Since(start).Nanoseconds(), int64(repetitions)*n0)
							}
						}
					}
					if v == 0 && !r.pdata && cp[k].u > r.pcln {
						n, e := cp[k].step(canon[r.off:r.off+r.size], 0, r, func([]byte, int64, int) {})
						mustOK(t, e)
						if n >= 44 && a+n+44 < b {
							short := bytes.Clone(canon)
							binary.LittleEndian.PutUint32(short[r.off+a+n+28:], ^uint32(0))
							var got [2]error
							for j := range got {
								ma3812Use = j == 1
								var out bytes.Buffer
								got[j] = tb.readRegion(ri, bytes.NewReader(short), a, a+8, &out)
								if out.Len() != 0 || got[j] == nil {
									t.Fatal("invalid unused row not rejected")
								}
							}
							if got[0].Error() != got[1].Error() {
								t.Fatal("unused row check changed")
							}
							badControl++
						}
					}
				}
			}
			if seenFun != 3 || (os == "windows" && seenPD != 3) || badControl != 1 {
				t.Fatal(fmt.Sprintf("controls missing: function=%d pdata=%d negative=%d", seenFun, seenPD, badControl))
			}
			t.Logf("MA3812 exact: %s real ELF/PE controls functions=%d pdata=%d", os, seenFun, seenPD)
		})
	}
}
