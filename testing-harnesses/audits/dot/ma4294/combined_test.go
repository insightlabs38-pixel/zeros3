package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMA4294ViewAndCross(t *testing.T) {
	top := os.Getenv("ZEROS3_MA4294_ROOT")
	read := func(p string) []byte { out, e := os.ReadFile(filepath.Join(top, p)); mustOK(t, e); return out }
	type pin struct {
		File, Sha256 string
		Size         int
	}
	var from []pin
	var arrow, thin, wide pin
	mustOK(t, json.Unmarshal(read("ma4110/manifest.json"), &from))
	for _, p := range from {
		if p.File == "pa_nested.parquet" {
			arrow = p
		}
	}
	mustOK(t, json.Unmarshal(read("ma4288/fixture.json"), &thin))
	mustOK(t, json.Unmarshal(read("ma4270/fixture.json"), &wide))
	thin.File, wide.File = "duckdb-thin-list.parquet", "duckdb-mixed-list.parquet"
	for i, f := range []pin{arrow, thin, wide} {
		t.Run(f.File, func(t *testing.T) {
			data := read(filepath.Join([]string{"ma4110/data", "ma4288/data", "ma4270/data"}[i], f.File))
			if len(data) != f.Size || fmt.Sprintf("%x", sha256.Sum256(data)) != f.Sha256 {
				t.Fatal("wrong fixture pin")
			}
			l := &repLab{t: t, dir: t.TempDir(), mode: repModePrefer, want: map[string][]byte{}}
			l.open()
			t.Cleanup(l.close)
			mustOK(t, l.s.CreateBucket("b"))
			l.put(f.File, data)
			l.offline(func() {})
			l.s.SetAuthorityCache(0)
			l.s.SetWindowCache(0)
			ent, _ := l.manifest(f.File)
			r := repMustRoot(t, l.s, ent.manifestUUID)
			open := func() (*storeRepSource, *repCall) {
				src := l.s.newRepSource(r.Descs, nil)
				c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(r.Rep)
				mustOK(t, e)
				return src, c
			}
			s, c := open()
			raw, e := repSCparquetRecipe(c)
			mustOK(t, e)
			lim := repStructuredParquetLimits()
			layout, e := repPQParseRecipe(raw, lim)
			mustOK(t, e)
			var seg repPQSeg
			for _, x := range layout.Segs {
				if x.Kind == repPQSegOpaque && x.Total > seg.Total {
					seg = x
				}
			}
			if seg.Page == nil {
				t.Fatal("no opaque layout")
			}
			id := layout.Digests[seg.Member]
			bodyN := int64(seg.Page.Comp)
			verified, e := c.structuredOpaqueView(id)
			mustOK(t, e)
			isDirect := s.desc(id) == nil
			alias := len(verified) > 0 && len(verified) == len(s.lastD) && &verified[0] == &s.lastD[0]
			if alias != isDirect || isDirect != (i < 2) {
				t.Fatal("invalid view lifetime or descriptor classification", alias, isDirect, bodyN)
			}
			s.close()
			if int64(len(verified)) != bodyN || sha256.Sum256(verified) != id {
				t.Fatal("immutable proof after cleanup")
			}
			h := int64(len(seg.Hdr))
			for _, q := range [][2]int64{{seg.Off + 1, h - 1}, {seg.Off + h + 1, min(4096, bodyN-1)},
				{seg.Off + h - 1, 2}, {seg.Off + h - 1, min(bodyN+1, 4096)}, {seg.Off + h - 1, min(bodyN+1, 128<<10)},
				{seg.Off + h - 1, min(bodyN+1, 256<<10+1)}, {seg.Off, seg.Total}} {
				type row struct {
					decoder repPQRangeStats
					source  any
				}
				var x [2]row
				for j := range x {
					src, call := open()
					var out bytes.Buffer
					if j == 0 {
						x[j].decoder, e = ma4284Stock(&out, layout, call.structuredGet, q[0], q[1], lim)
					} else {
						x[j].decoder, e = repSCParquetRangeTo(call, &out, q[0], q[1])
					}
					mustOK(t, e)
					if !bytes.Equal(out.Bytes(), data[q[0]:q[0]+q[1]]) {
						t.Fatal("typed output mismatch", q)
					}
					x[j].source = src.stats
					src.close()
				}
				if !reflect.DeepEqual(x[0], x[1]) {
					t.Fatal("source stats differ", q, x)
				}
			}
			signed := gf2SignedReader(t, &authLab{t: t, s: l.s, dir: l.dir})
			count := int(min(bodyN+1, 4096))
			off := int(seg.Off + h - 1)
			prior := l.s.rep.rangeReads.Load()
			if !bytes.Equal(signed(f.File, off, count), data[off:off+count]) || l.s.rep.rangeReads.Load()-prior != 1 {
				t.Fatal("signed verified clipping drift")
			}
			t.Logf("MA4294 combined exact fixture=%s direct=%t payload=%d", f.File, isDirect, bodyN)
		})
	}
}
