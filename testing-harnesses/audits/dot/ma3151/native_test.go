package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"os"
	"reflect"
	"sync/atomic"
	"testing"
)

var ma3151Copied atomic.Int64

func ma3151Stage(n int64) { ma3151Copied.Add(n) }

func TestMA3151ExactStagingBytes(t *testing.T) {
	type driver func(*Store, context.Context, packInventoryFile, map[int]packScrubIssue,
		func(context.Context, string) ([]byte, error), map[[32]byte][]byte, *packScrubRepairReport) (int, error)
	drivers := []struct {
		name string
		run  driver
	}{{"stock", (*Store).ma3151_stock}, {"local-lazy", (*Store).ma3151_candidate}}
	for _, arm := range drivers {
		t.Run(arm.name, func(t *testing.T) {
			dir := t.TempDir()
			s := b4OpenMaint(t, dir)
			defer s.Close()
			bodies := make([][]byte, 12)
			for i := range bodies {
				bodies[i] = b4Body(891+i, (128+i*9)<<10)
			}
			p, records := fb07AddRawPack(t, s, bodies...)
			e := records[0]
			type stats struct {
				copied int64
				n      int
				err    string
			}
			fs, err := listPackInventory(dir, s.formatSnapshot().StoreFormatVersion)
			mustOK(t, err)
			if len(fs) != 1 || fs[0].path != p.path {
				t.Fatal("wrong test inventory")
			}
			req := map[int]packScrubIssue{0: {SHA256: hex.EncodeToString(e.sha[:]), Length: e.logical, Offset: e.off}}
			original, err := os.ReadFile(p.path)
			mustOK(t, err)
			run := func() stats {
				ma3151Copied.Store(0)
				result := packScrubRepairReport{}
				n, err := arm.run(s, t.Context(), fs[0], req, nil, map[[32]byte][]byte{}, &result)
				if !reflect.DeepEqual(result, packScrubRepairReport{}) {
					t.Fatal("unexpected peer side effects")
				}
				label := ""
				if err != nil {
					label = err.Error()
				}
				return stats{ma3151Copied.Load(), n, label}
			}
			read := func() []byte {
				b, err := os.ReadFile(p.path)
				mustOK(t, err)
				return b
			}
			fb07FlipPackByte(t, p.path, int64(e.off)-e.recHdr())
			if got := run(); got != (stats{p.size, 1, ""}) || !bytes.Equal(read(), original) {
				t.Fatalf("repair changed: %+v", got)
			}
			want := p.size
			if arm.name == "local-lazy" {
				want = 0
			}
			for i := 0; i < 3; i++ {
				if got := run(); got != (stats{want, 0, ""}) || !bytes.Equal(read(), original) {
					t.Fatalf("healthy retry changed: %+v", got)
				}
			}
			// A healthy requested row cannot certify the rest of the pack.
			fb07FlipPackByte(t, p.path, int64(records[1].off))
			bad := read()
			res := run()
			if res.copied != want || res.n != 0 || res.err == "" || !bytes.Equal(read(), bad) {
				t.Fatalf("unrelated physical failure was lost: %+v", res)
			}
			fb07FlipPackByte(t, p.path, int64(records[1].off))
			mustOK(t, s.Close())
			reopened, err := OpenStore(dir)
			mustOK(t, err)
			defer reopened.Close()
			if !bytes.Equal(read(), original) {
				t.Fatal("reopened physical bytes differ")
			}
			t.Logf("MA3151_LANE arm=%s repair_staged=%d repeat_staged=%d failed_whole_proof_staged=%d healthy_repeats=3", arm.name, p.size, want, want)
		})
	}
	t.Log("MA3151 exact paired staging lanes=2")
}
