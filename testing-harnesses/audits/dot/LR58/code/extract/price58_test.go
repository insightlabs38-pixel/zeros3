package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func price58Stock(t *testing.T, b []byte) (int64, int, int) {
	t.Helper()
	if len(b) <= repDirectMax {
		return packPriceLen(b) + packRecordBytes, 1, 0
	}
	c := newCDCChunker(bytes.NewReader(b))
	d := repDesc{Size: int64(len(b))}
	var p int64
	for {
		v, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		d.Refs = append(d.Refs, repChunkRef{Len: uint32(len(v))})
		p += packPriceLen(v) + packRecordBytes
	}
	s := 32 + len(d.appendTo(nil))
	return p + int64(s), len(d.Refs), s
}
func TestLR58PackPrice(t *testing.T) {
	for _, p := range ma99Paths(t) {
		if strings.Contains(p, "sqlite-zstd") {
			continue
		}
		data := ma99GoRead(t, p)
		x := ma99SS(t, data, repSSFormUKV)
		normal, e := x.obj.marshal()
		if e != nil {
			t.Fatal(e)
		}
		price, n, d := price58Stock(t, normal)
		for _, g := range []int{64, 256, 1024} {
			b, seal := lr58ShadowBuild(x, g, true, true, false)
			root := packPriceLen(b[:seal.rootN])
			pieces := int(binary.LittleEndian.Uint32(b[72:]))
			var frames int64
			for j := 0; j < pieces; j++ {
				v := lr58ReadRef(b[lr58Root+j*lr58Ref:])
				frames += packPriceLen(b[v.at : v.at+v.length])
			}
			// Adjacent independent frames avoid one extra CAS record per frame.
			// A per-frame CAS design instead pays each record envelope separately.
			asBundle := root + frames + packRecordBytes
			asRecords := root + frames + int64(pieces+1)*packRecordBytes
			t.Logf("pack\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d", filepath.Base(p), g, len(normal), price, n, d, len(b), seal.rootN, root, frames, asBundle, asRecords)
		}
	}
}
