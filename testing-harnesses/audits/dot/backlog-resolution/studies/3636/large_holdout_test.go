package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeBF16FPEContainer3636(t *testing.T) {
	dir := "/workspace/scratch/59970b1bf780/zs-lr51-3635"
	f, e := os.Open(filepath.Join(dir, "manifest.tsv"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, e := r.ReadAll()
	if e != nil {
		t.Fatal(e)
	}
	var target []byte
	var lay ncNumcoreLayout
	seen := map[string]bool{}
	target = append(target, []byte("actual model slices in independent native layout")...)
	for _, x := range rows[1:] {
		if seen[x[1]] {
			continue
		}
		seen[x[1]] = true
		b, e := os.ReadFile(filepath.Join(dir, x[0]+".bin"))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != x[10] {
			t.Fatal("actual full slice", x[0], e)
		}
		lay.T = append(lay.T, ncNumcoreTensor{Name: x[0], DT: ncNumcoreDBF16, Off: int64(len(target)), Len: int64(len(b)), Cols: 0})
		target = append(target, b...)
		target = append(target, []byte{0, 7, 9, 0}...)
	}
	if len(lay.T) != 5 {
		t.Fatal("actual family coverage")
	}
	lay.Size = int64(len(target))
	ctx := context.Background()
	for _, win := range []int64{4096, 32768, 131072} {
		var wire bytes.Buffer
		st, e := ncNumcoreEncode(ctx, &wire, bytes.NewReader(target), &lay, nil, nil, nil, ncNumcoreEncOpts{Window: win, Workers: 2})
		if e != nil {
			t.Fatal(e)
		}
		obj, e := ncNumcoreOpenObject(bytes.NewReader(wire.Bytes()), int64(wire.Len()))
		if e != nil {
			t.Fatal(e)
		}
		if len(obj.T) != len(lay.T) {
			t.Fatal("native tensor count")
		}
		fpeCount := 0
		for j, td := range obj.T {
			at := td.pOff
			for k, wd := range td.W {
				off, n := td.winBytes(int64(k))
				raw := target[td.Off+off : td.Off+off+n]
				old, ok := stockFPEEncode3636(ncNumcoreDBF16, raw)
				if !ok {
					t.Fatal("stock FPE")
				}
				want := raw
				coder := uint8(ncNumcoreCStore)
				if len(old) < len(raw) {
					want = old
					coder = ncNumcoreCFPE
					fpeCount++
				}
				if wd.Mode != ncNumcoreMDirect || wd.Coder != coder || wd.PLen != int64(len(want)) || at+wd.PLen > int64(wire.Len()) || !bytes.Equal(wire.Bytes()[at:at+wd.PLen], want) {
					t.Fatal("native actual window stock wire", j, k, wd.Mode, wd.Coder, wd.PLen)
				}
				at += wd.PLen
			}
		}
		var decoded bytes.Buffer
		_, e = obj.DecodeTo(ctx, &decoded, nil, ncNumcoreDecOpts{Workers: 2})
		if e != nil || !bytes.Equal(decoded.Bytes(), target) {
			t.Fatal("native full model", e)
		}
		for _, off := range []int64{0, 100, lay.T[1].Off - 2, lay.T[3].Off + 123, lay.Size - 4096} {
			n := min(int64(4096), lay.Size-off)
			got, _, e := obj.ReadRange(ctx, off, n, nil, ncNumcoreDecOpts{Workers: 2})
			if e != nil || !bytes.Equal(got, target[off:off+n]) {
				t.Fatal("native selected", e)
			}
		}
		if fpeCount == 0 {
			t.Fatal("actual FPE not selected")
		}
		t.Logf("actual five-family native ZN7 layout bytes=%d windows=%d stock-identical FPE=%d exact model SHA=%x", wire.Len(), st.Windows, fpeCount, sha256.Sum256(target))
	}
}
