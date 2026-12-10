package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type ma1066Resolver struct {
	id     ncNumcoreID
	source ncNumcoreStored
}

func (m ma1066Resolver) Open(ctx context.Context, id ncNumcoreID) (ncNumcoreStored, error) {
	if id != m.id {
		return ncNumcoreStored{}, fmt.Errorf("unexpected identity")
	}
	return m.source, nil
}
func (m ma1066Resolver) Aux(context.Context, ncNumcoreID) ([]byte, error) {
	return nil, fmt.Errorf("unexpected auxiliary")
}
func TestMA1066RealZN7(t *testing.T) {
	receipts := map[[2]int]string{{1000, 16384}: "c1cfa477c38c48e9c061eed6aa1800a027890076cf94262375ab5a0203f25898",
		{1000, 65536}:   "8ceea507436a6ab6ca13de223e02b4d43072fcb024f10646f81b6367b9293d19",
		{100000, 16384}: "177d176cc968cb6cc9f12140301363b87dab4aa9e2b8129b92b3b885b7c67409",
		{100000, 65536}: "6089bd5805666937005fc0d7357e4ba24c1c787abe93b742e1dd55fb3c1bf847"}
	ctx := context.Background()
	for _, z := range [][2]int{{1000, 2000}, {100000, 101000}} {
		a, e := os.ReadFile(fmt.Sprintf("../../lr403/fixtures/step%d.safetensors", z[0]))
		if e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(fmt.Sprintf("../../lr403/fixtures/step%d.safetensors", z[1]))
		if e != nil {
			t.Fatal(e)
		}
		x, y := bytes.NewReader(a), bytes.NewReader(b)
		xl, e := authZN7Layout(x, int64(len(a)))
		if e != nil || xl == nil {
			t.Fatal("base layout", e)
		}
		yl, e := authZN7Layout(y, int64(len(b)))
		if e != nil || yl == nil {
			t.Fatal("target layout", e)
		}
		names := make(map[string]int)
		for i, v := range xl.T {
			names[v.Name] = i
		}
		cands := func(i int) []ncNumcoreCand {
			j, ok := names[yl.T[i].Name]
			if !ok {
				return nil
			}
			return []ncNumcoreCand{{Slot: 0, TIdx: j}}
		}
		id := ncNumcoreID(sha256.Sum256(a))
		bas := []ncNumcoreBaseIn{{ID: id, Len: int64(len(a)), Src: ncNumcoreRawSource{R: x, L: xl}}}
		resolver := ma1066Resolver{id, ncNumcoreStored{Raw: x, Lay: xl}}
		for _, n := range []int64{1 << 14, 1 << 16} {
			var want [32]byte
			var ws ncNumcoreEncStats
			for r := range 1 {
				for _, mode := range []int64{1} {

					var out bytes.Buffer
					var m, k runtime.MemStats
					runtime.ReadMemStats(&m)
					at := time.Now()
					st, e := ncNumcoreEncode(ctx, &out, y, yl, bas, cands, nil, ncNumcoreEncOpts{Window: n, Workers: 2})
					enc := time.Since(at)
					runtime.ReadMemStats(&k)
					if e != nil {
						t.Fatal(e)
					}
					alloc := k.TotalAlloc - m.TotalAlloc
					if st.ModeCount[ncNumcoreMPred] == 0 {
						t.Fatal("no predicted windows")
					}
					sha := sha256.Sum256(out.Bytes())
					if fmt.Sprintf("%x", sha) != receipts[[2]int{z[0], int(n)}] {
						t.Fatal("stock reference digest differs")
					}
					if want == ([32]byte{}) {
						want = sha
						ws = *st
					}
					if sha != want || !reflect.DeepEqual(ws, *st) {
						t.Fatal("exact native container or selection changed")
					}
					ob, e := ncNumcoreOpenObject(bytes.NewReader(out.Bytes()), int64(out.Len()))
					if e != nil {
						t.Fatal(e)
					}
					h := sha256.New()
					at = time.Now()
					d, e := ob.DecodeTo(ctx, h, resolver, ncNumcoreDecOpts{})
					dec := time.Since(at)
					if e != nil || !bytes.Equal(h.Sum(nil), sha256Bytes(b)) {
						t.Fatal("decoded whole file differs", e, d)
					}
					rng := rand.New(rand.NewSource(873))
					for range 8 {
						q := rng.Intn(len(b) - 4096)
						got, _, err := ob.ReadRange(ctx, int64(q), 4096, resolver, ncNumcoreDecOpts{})
						if err != nil || !bytes.Equal(got, b[q:q+4096]) {
							t.Fatal("decode range differs", err)
						}
					}
					t.Logf("MA1066 step=%d win=%d round=%d mode=%d bytes=%d nrc=%d alloc=%d encode=%d decode=%d hash=%x", z[0], n, r, mode, out.Len(), st.ModeCount[ncNumcoreMPred], alloc, enc.Nanoseconds(), dec.Nanoseconds(), sha)
				}
			}
		}
	}
}
func sha256Bytes(b []byte) []byte { h := sha256.Sum256(b); return h[:] }

var _ io.ReaderAt
