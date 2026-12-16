package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMA4244ExplicitBoundaries(t *testing.T) {
	n := 0
	for _, bw := range []int{0, 1, 2, 5, 8, 16, 32} {
		for _, m := range []int{0, 1, 2, 7, 8, 9, 4095, 4096, 4097} {
			if bw == 0 && m != 0 {
				continue
			}
			pad := make([]uint32, m)
			for i := range pad {
				pad[i] = uint32(((uint64(1) << uint(bw)) - 1) & uint64(i*131+19))
			}
			wire := repPQappendExplicit(nil, []uint64{1, 17, 4096}, pad, bw)
			for _, lim := range []uint64{0, 3, 4096} {
				for _, cut := range []int{0, 1, 2, len(wire) / 2, len(wire) - 1, len(wire)} {
					x, y := repPQrrd{b: wire[:cut]}, repPQrrd{b: wire[:cut]}
					a, b := x.ma4244StockExplicit(bw, lim)
					c, d := y.explicit(bw, lim)
					if !reflect.DeepEqual(a, c) || !reflect.DeepEqual(b, d) || fmt.Sprint(x.err) != fmt.Sprint(y.err) || x.pos != y.pos {
						t.Fatal("explicit mismatch", bw, m, lim, cut, x.err, y.err, x.pos, y.pos)
					}
					n++
				}
			}
		}
	}
	t.Logf("MA4244 pad exact: %d boundaries", n)
}

func TestMA4244IndependentParquet(t *testing.T) {
	dir := os.Getenv("ZEROS3_MA4244_HOLD")
	b, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	mustOK(t, e)
	var files []struct {
		File, Sha256 string
		Size         int
	}
	mustOK(t, json.Unmarshal(b, &files))
	count := 0
	for _, f := range files {
		if !strings.HasSuffix(f.File, ".parquet") {
			continue
		}
		t.Run(f.File, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(dir, "data", f.File))
			mustOK(t, e)
			sha := sha256.Sum256(raw)
			if len(raw) != f.Size || hex.EncodeToString(sha[:]) != f.Sha256 {
				t.Fatal("fixture pin", f.File)
			}
			lim := repStructuredParquetLimits()
			lim.Hard = true
			comps := map[repPQID][]byte{}
			wire, _, _, e := repPQEncode(bytes.NewReader(raw), int64(len(raw)), repPQOptions{Limits: lim, Target: 64 << 10}, func(_ string, id repPQID, p []byte) error {
				comps[id] = bytes.Clone(p)
				return nil
			})
			if e != nil && f.File == "pa_gzip.parquet" && strings.Contains(e.Error(), "no column chunk is logically decodable") {
				l := newAuthLab(t)
				l.put(f.File, raw)
				if got := gf2SignedReader(t, l)(f.File, 0, 0); !bytes.Equal(got, raw) {
					t.Fatal("fallback changed signed bytes")
				}
				t.Logf("MA4244 hold exact: %s unchanged clean fallback", f.File)
				return
			}
			mustOK(t, e)
			a, e := ma4244StockSplit(wire, nil, false, lim)
			mustOK(t, e)
			b, e := repPQParseRecipe(wire, lim)
			mustOK(t, e)
			if !reflect.DeepEqual(a, b) {
				t.Fatal("ordinary recipe changed")
			}
			get := func(id repPQID) ([]byte, error) {
				data, ok := comps[id]
				if !ok {
					return nil, fmt.Errorf("missing fixture component %x", id)
				}
				return data, nil
			}
			for _, r := range [][2]int64{{0, int64(len(raw))}, {int64(len(raw)) - 1024, 1024}, {9, 4096}} {
				var got bytes.Buffer
				_, e := repPQDecodeRange(&got, wire, get, r[0], r[1], lim)
				mustOK(t, e)
				if !bytes.Equal(got.Bytes(), raw[r[0]:r[0]+r[1]]) {
					t.Fatal("holdout range drift", r)
				}
			}
			t.Logf("MA4244 hold exact: %s", f.File)
		})
		count++
	}
	if count != 4 {
		t.Fatal("incomplete holdouts", count)
	}
}
