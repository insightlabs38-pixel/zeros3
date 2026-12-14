package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMA2962OwningDecoder(t *testing.T) {
	root := filepath.Join("..", "..", "ma2885", "tmp", "native-authority-groups")
	files, e := os.ReadDir(root)
	mustOK(t, e)
	var natural [][]byte
	for _, f := range files {
		name, ok := strings.CutSuffix(f.Name(), agSuffix)
		if !ok || f.IsDir() {
			continue
		}
		seq, e := strconv.ParseUint(name, 16, 64)
		mustOK(t, e)
		g, e := agOpenGroup(filepath.Join(root, f.Name()), seq)
		mustOK(t, e)
		for i := 0; i < len(g.ents); i += 16 {
			loc := g.ents[i].loc
			raw := make([]byte, loc.n)
			_, e = g.f.ReadAt(raw, loc.off)
			mustOK(t, e)
			kind, p, _, ok := agParse(raw)
			if !ok || kind != agRecordFrame {
				continue
			}
			r, e := unmarshalAuthRecord(p)
			mustOK(t, e)
			if r.Form == authFormPin && len(r.Pieces) == 1 {
				natural = append(natural, bytes.Clone(p))
			}
		}
		mustOK(t, g.f.Close())
	}
	if len(natural) < 1000 {
		t.Fatal("expected many real one-piece DF91 records", len(natural))
	}
	for _, lane := range []int{1, 64, 512} {
		blobs := natural
		if lane > 1 {
			p := make([]authPiece, lane)
			var bytesN int64
			for j := range p {
				p[j] = authPiece{SHA: sha256.Sum256([]byte(fmt.Sprint(lane, j))), Len: 4096}
				bytesN += p[j].Len
			}
			r := &authRecord{SHA: sha256.Sum256([]byte(fmt.Sprint("canonical-pin", lane))), Size: bytesN, Gen: 1, Form: authFormPin, Pieces: p}
			x, e := r.marshal()
			mustOK(t, e)
			blobs = [][]byte{x}
		}
		for _, q := range blobs {
			want, e := unmarshalAuthRecord(q)
			mustOK(t, e)
			for arm := 1; arm <= 1; arm++ {
				a, e := ma2962OriginalDecode(q)
				mustOK(t, e)
				b, e := ma2962OriginalDecode(q)
				mustOK(t, e)
				if !reflect.DeepEqual(a, want) || !reflect.DeepEqual(b, want) {
					t.Fatal("decoded typed record differs", lane, arm)
				}
				encoded, e := b.marshal()
				mustOK(t, e)
				if !bytes.Equal(q, encoded) {
					t.Fatal("canonical bytes changed")
				}
				a.Pieces[0].Len++
				if b.Pieces[0].Len != want.Pieces[0].Len {
					t.Fatal("decoded records share mutable piece ownership")
				}
			}
		}
		repeat := 32768
		if lane > 1 {
			repeat = 8192
		}
		var sink uint64
		for pair := range 7 {
			for order := range 2 {
				arm := (pair + order) % 2
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				for j := range repeat {
					q := blobs[j%len(blobs)]
					var r *authRecord
					var e error
					if arm == 0 {
						r, e = unmarshalAuthRecord(q)
					} else {
						r, e = ma2962OriginalDecode(q)
					}
					mustOK(t, e)
					sink += r.Gen + uint64(r.Pieces[0].Len)
				}
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&z)
				t.Logf("MA2962 owning lane=%d pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", lane, pair, []string{"shared", "stock"}[arm], cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
			}
		}
		if sink == 0 {
			t.Fatal("decode was not exercised")
		}
	}
	t.Log("MA2962 owning exact three widths")
}
