package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestActualDirectPoints5251(t *testing.T) {
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT_NG5247"), "studies/5251/out/expected.jsonl"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	d := json.NewDecoder(bufio.NewReader(f))
	n := 0
	for {
		var x struct {
			Label, Kind string
			Positions   [][3]int64
			Values      []uint64
		}
		e = d.Decode(&x)
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		for _, cap := range []int64{0, 16 << 10, 64 << 10} {
			r, e := openNG(srcPathNG(filepath.Join(os.Getenv("ZS_SEG_NG5247"), x.Label)), 0, 64<<20)
			if e != nil {
				t.Fatal(e)
			}
			dataCap, indexCap := cap, cap
			if os.Getenv("ZS_TOTAL_POINT_CACHE") == "1" {
				indexCap = cap / 2
				dataCap = cap - indexCap
			}
			r.cacheLimit = max(1, indexCap)
			p := newPointsNG(r, dataCap, dataCap)
			p.encodedOnly = os.Getenv("ZS_ENCODED_POINT_CACHE") == "1"
			p.freeze = os.Getenv("ZS_FREEZE_POINT_CACHE") == "1"
			for i, pos := range x.Positions {
				b, e := p.point(pos)
				if e != nil {
					t.Fatal(x.Label, x.Kind, i, e)
				}
				var v uint64
				if len(b) == 4 {
					v = uint64(binary.LittleEndian.Uint32(b))
				} else if len(b) == 8 {
					v = binary.LittleEndian.Uint64(b)
				} else {
					t.Fatal("point width")
				}
				if v != x.Values[i] {
					t.Fatal("actual point", x.Label, x.Kind, i, v, x.Values[i])
				}
				n++
			}
			if p.rawPeak > dataCap || p.decodedPeak > dataCap || r.cacheCharge > max(1, indexCap) || os.Getenv("ZS_TOTAL_POINT_CACHE") == "1" && p.rawPeak+p.decodedPeak+r.cacheCharge > cap {
				t.Fatal("bounded charge")
			}
			t.Log(fmt.Sprintf("actual %s %s cache=%d points=%d bytes=%d reads=%d exact_cache=%d decoded_cache=%d index_cache=%d hits=%d/%d exact=true", x.Label, x.Kind, cap, len(x.Positions), r.stats.Bytes, r.stats.Reads, p.rawPeak, p.decodedPeak, r.cacheCharge, p.rawHits, p.decodedHits))
		}
	}
	if n != 3072 {
		t.Fatal("point coverage", n)
	}
}
