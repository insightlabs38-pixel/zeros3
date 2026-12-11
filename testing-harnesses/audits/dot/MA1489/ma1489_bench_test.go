package main

import (
	"bytes"
	"fmt"
	"sort"
	"testing"
)

func BenchmarkMA1489VerifiedLocalSpans(b *testing.B) {
	for _, codec := range []byte{packCodecBlocked, packCodecNative} {
		b.Run(fmt.Sprintf("codec%d", codec), func(b *testing.B) {
			// Match actual encoder paths without depending on a previous benchmark tree.
			obj := map[string][]byte{"text": b5Text(87, 3<<20), "mixed": b5Text(102, 1<<20)}
			dir := b.TempDir()
			w, e := OpenStore(dir)
			mustOKTB(b, e)
			mustOKTB(b, w.CreateBucket("b"))
			for _, k := range []string{"text", "mixed"} {
				_, e := w.PutObject("b", k, obj[k], "text/plain", nil)
				mustOKTB(b, e)
			}
			w.sealSegments()
			mustOKTB(b, w.Close())
			if codec == packCodecNative {
				_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, Apply: true, All: true})
				mustOKTB(b, e)
			}
			tier := ""
			log := uint8(0)
			if codec == packCodecBlocked {
				log = 14
			} else {
				tier = "cold"
			}
			_, e = repackStore(dir, repackOptions{Tier: tier, TargetBytes: 64 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, BlockLog: log})
			mustOKTB(b, e)
			r, e := OpenStore(dir)
			mustOKTB(b, e)
			defer r.Close()
			st := r.packSnap()
			type row struct {
				sum  [32]byte
				loc  packLoc
				want []byte
			}
			rows := make([]row, 0, 16)
			for key, l := range st.primaries() {
				if l.codec == codec && l.logical >= 16<<10 {
					rows = append(rows, row{sum: *key, loc: l})
				}
			}
			if len(rows) < 2 {
				b.Fatalf("missing fixture: codec=%d records=%d", codec, len(rows))
			}
			sort.Slice(rows, func(i, j int) bool { return bytes.Compare(rows[i].sum[:], rows[j].sum[:]) < 0 })
			rows = rows[:min(8, len(rows))]
			for i := range rows {
				x := &rows[i]
				x.want, e = r.casRead(x.sum)
				mustOKTB(b, e)
			}
			for _, wide := range []int64{4096, 65536} {
				b.Run(fmt.Sprintf("range%d", wide), func(b *testing.B) {
					b.ReportAllocs()
					i := 0
					for b.Loop() {
						x := rows[i%len(rows)]
						n := min(wide, int64(x.loc.logical)/2)
						off := int64(i*1777) % max(1, int64(x.loc.logical)-n)
						data, at, e := st.readPackedSpan(x.sum, x.loc, off, n, nil, nil, nil)
						if e != nil || at > off || off+n > at+int64(len(data)) || !bytes.Equal(data[off-at:off-at+n], x.want[off:off+n]) {
							b.Fatalf("range content differs: %v", e)
						}
						i++
					}
				})
			}
		})
	}
}
