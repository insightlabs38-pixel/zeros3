package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type nrcResolver1859 struct {
	id  ncNumcoreID
	raw []byte
	lay *ncNumcoreLayout
}

func (r nrcResolver1859) Open(ctx context.Context, id ncNumcoreID) (ncNumcoreStored, error) {
	if id != r.id {
		return ncNumcoreStored{}, fmt.Errorf("unexpected base")
	}
	return ncNumcoreStored{Raw: bytes.NewReader(r.raw), Lay: r.lay}, nil
}
func (r nrcResolver1859) Aux(context.Context, ncNumcoreID) ([]byte, error) {
	return nil, fmt.Errorf("no aux")
}

func TestBacklogNativeNRCFlat1859(t *testing.T) {
	ctx := context.Background()
	dir := os.Getenv("ZS_DOT_NUMCORE1858")
	if dir == "" {
		dir = "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4168/data"
	}
	type window struct {
		d                ncNumcoreDType
		pay, pred, resid []byte
		header           string
	}
	nativeNRC := 0
	for _, name := range []string{"bert.safetensors", "llama.safetensors", "t5.safetensors"} {
		raw, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil {
			t.Fatal(e)
		}
		l, e := authZN7Layout(bytes.NewReader(raw), int64(len(raw)))
		if e != nil {
			t.Fatal(e)
		}
		base := bytes.Clone(raw)
		// A deterministic precision-lowered base derived from the full actual model
		// bytes, not a claimed separately trained revision.
		for _, x := range l.T {
			if x.DT.IsFloat() {
				w := x.DT.Width()
				for i := x.Off; i < x.Off+x.Len; i += int64(w) {
					base[i] &= 0xf0
				}
			}
		}
		r := nrcResolver1859{ncNumcoreID(sha256.Sum256(base)), base, l}
		var packed bytes.Buffer
		_, e = ncNumcoreEncode(ctx, &packed, bytes.NewReader(raw), l, []ncNumcoreBaseIn{{ID: r.id, Len: int64(len(base)), Src: ncNumcoreRawSource{bytes.NewReader(base), l}}}, func(i int) []ncNumcoreCand { return []ncNumcoreCand{{Slot: 0, TIdx: i}} }, nil, ncNumcoreEncOpts{Window: 4096, Workers: 2, NoNarrow: true})
		if e != nil {
			t.Fatal(e)
		}
		o, e := ncNumcoreOpenObject(bytes.NewReader(packed.Bytes()), int64(packed.Len()))
		if e != nil {
			t.Fatal(e)
		}
		chosen := 0
		for _, x := range o.T {
			for _, wd := range x.W {
				if wd.Mode == ncNumcoreMPred && wd.Coder == ncNumcoreCNRC {
					chosen++
				}
			}
		}
		nativeNRC += chosen
		var decoded bytes.Buffer
		if _, e = o.DecodeTo(ctx, &decoded, r, ncNumcoreDecOpts{Workers: 2}); e != nil || !bytes.Equal(decoded.Bytes(), raw) {
			t.Fatalf("full decode %s %v", name, e)
		}
		for i := 0; i < 32; i++ {
			off := int64(i) * int64(len(raw)-4096) / 31
			v, _, e := o.ReadRange(ctx, off, 4096, r, ncNumcoreDecOpts{Workers: 2})
			if e != nil || !bytes.Equal(v, raw[off:off+4096]) {
				t.Fatalf("range %s %v", name, e)
			}
		}
		t.Logf("body=%s original=%x packed=%x nativeNRCwindows=%d", name, sha256.Sum256(raw), sha256.Sum256(packed.Bytes()), chosen)
		for _, nmax := range []int{256, 4096, 32768} {
			var calls []window
			headers := map[string]int{}
			// All sampled source windows are real float words from existing models.
			// Exact selected config plus each native config separately on first windows.
			for _, x := range l.T {
				if !x.DT.IsFloat() {
					continue
				}
				w := x.DT.Width()
				for i := x.Off; i < x.Off+x.Len && len(calls) < 96; i += int64(nmax * w) {
					end := min(x.Off+x.Len, i+int64(nmax*w))
					p := base[i:end]
					want := raw[i:end]
					n := len(p) / w
					if n == 0 {
						continue
					}
					resid := ncNumcoreMakeResidual(ncNumcoreRKey, w, want, p)
					er, eb := ncNumcoreExps(x.DT, p)
					pays := [][]byte{ncNumcoreNRCEncode(x.DT, resid, p)}
					if len(calls) < 8 {
						for _, c := range []ncNumcore_nrcCfg{{true, 1}, {false, 1}, {true, 4}, {false, 4}} {
							pays = append(pays, ncNumcore_nrcEncodeCfg(c, w, resid, er, eb, n))
						}
					}
					for _, pay := range pays {
						a, e := stockNRCDecode1859(x.DT, pay, p, n)
						b, ne := ncNumcoreNRCDecode(x.DT, pay, p, n)
						if e != nil || ne != nil || !bytes.Equal(a, b) || !bytes.Equal(b, resid) || !bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey, w, b, p), want) {
							t.Fatalf("NRC exact %s %d %v %v", name, n, e, ne)
						}
						c, ok := ncNumcore_cfgFromByte(pay[0])
						if !ok {
							t.Fatal("config")
						}
						pos := 2
						for j := 0; j < c.nc; j++ {
							_, k, e := ncNumcore_readFreqs(pay[pos:], ncNumcoreNRCSyms)
							if e != nil {
								t.Fatal(e)
							}
							pos += k
						}
						key := string(pay[0:pos])
						headers[key]++
						calls = append(calls, window{x.DT, pay, p, resid, key})
					}
				}
			}
			if len(calls) == 0 {
				continue
			}
			t.Logf("body=%s maxWords=%d calls=%d distinctHeaders=%d", name, nmax, len(calls), len(headers))
			for pair := 0; pair < 3; pair++ {
				for j := 0; j < 2; j++ {
					cand := (pair+j)%2 == 1
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					hash := sha256.New()
					for _, w := range calls {
						var v []byte
						var e error
						n := len(w.pred) / w.d.Width()
						if cand {
							v, e = ncNumcoreNRCDecode(w.d, w.pay, w.pred, n)
						} else {
							v, e = stockNRCDecode1859(w.d, w.pay, w.pred, n)
						}
						if e != nil || !bytes.Equal(v, w.resid) {
							t.Fatal("panel")
						}
						hash.Write(v)
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					t.Logf("body=%s maxWords=%d pair=%d candidate=%t time=%v alloc=%d result=%x", name, nmax, pair, cand, elapsed, b.TotalAlloc-a.TotalAlloc, hash.Sum(nil))
				}
			}
		}
	}
	if nativeNRC == 0 {
		t.Fatal("native encoder never selected NRC; cannot qualify whole path")
	}
}
