package main

import (
	"bytes"
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// nrcEstimate predicts the payload size of a configuration from histograms (no stream built).
func refEstimate775(c ncNumcore_nrcCfg, w int, resid []byte, er []uint8, n int) float64 {
	cnt := make([]int, c.nc*ncNumcoreNRCSyms)
	tot := make([]int, c.nc)
	raw := 0
	for i := 0; i < n; i++ {
		r := ncNumcoreLE(resid, w, i)
		s := ncNumcoreBitlen(r)
		x := ncNumcore_nrcCtx(c, er[i])
		cnt[x*ncNumcoreNRCSyms+ncNumcore_nrcSym(c, s, er[i])]++
		tot[x]++
		if s > 1 {
			raw += s - 1
		}
	}
	bitsTotal := float64(raw)
	tab := 0
	for x := 0; x < c.nc; x++ {
		for s := 0; s < ncNumcoreNRCSyms; s++ {
			if v := cnt[x*ncNumcoreNRCSyms+s]; v > 0 {
				bitsTotal -= float64(v) * math.Log2(float64(v)/float64(tot[x]))
				tab += 3
			}
		}
	}
	return bitsTotal/8 + float64(tab)
}

// NRCEncode codes residual words against prediction exponents with the best configuration.
func refEncode775(d ncNumcoreDType, resid, pred []byte) []byte {
	w := d.Width()
	n := len(resid) / w
	er, eb := ncNumcoreExps(d, pred)
	best, bestE := ncNumcore_nrcCfg{true, 1}, math.Inf(1)
	for _, c := range []ncNumcore_nrcCfg{{true, 1}, {false, 1}, {true, 4}, {false, 4}} {
		if e := refEstimate775(c, w, resid, er, n); e < bestE {
			best, bestE = c, e
		}
	}
	return ncNumcore_nrcEncodeCfg(best, w, resid, er, eb, n)
}

func cpu775() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type win775 struct {
	d         ncNumcoreDType
	res, pred []byte
}

func compare775(t *testing.T, x win775) {
	t.Helper()
	w := x.d.Width()
	n := len(x.res) / w
	er, _ := ncNumcoreExps(x.d, x.pred)
	actual := ncNumcore_nrcEstimates(w, x.res, er, n)
	for i, c := range []ncNumcore_nrcCfg{{true, 1}, {false, 1}, {true, 4}, {false, 4}} {
		want := refEstimate775(c, w, x.res, er, n)
		if math.Float64bits(want) != math.Float64bits(actual[i]) {
			t.Fatalf("score config=%v n=%d stock=%.17g candidate=%.17g", c, n, want, actual[i])
		}
	}
	a, b := refEncode775(x.d, x.res, x.pred), ncNumcoreNRCEncode(x.d, x.res, x.pred)
	if !bytes.Equal(a, b) {
		t.Fatal("encoded bytes changed", x.d, n)
	}
	v, e := ncNumcoreNRCDecode(x.d, b, x.pred, n)
	if e != nil || !bytes.Equal(v, x.res) {
		t.Fatal("native decode", e)
	}
}
func TestBacklogNRC775(t *testing.T) {
	r := rand.New(rand.NewSource(775))
	for _, d := range []ncNumcoreDType{ncNumcoreDF32, ncNumcoreDBF16, ncNumcoreDF16, ncNumcoreDRaw} {
		w := d.Width()
		for _, n := range []int{1, 2, 3, 7, 32, 255, 4096, 65536} {
			for mode := 0; mode < 4; mode++ {
				p, b := make([]byte, n*w), make([]byte, n*w)
				r.Read(p)
				r.Read(b)
				for i := 0; i < n; i++ {
					switch mode {
					case 0:
						for j := 0; j < w; j++ {
							b[i*w+j] = 0
						}
					case 1:
						ncNumcorePutLE(b, w, i, 1<<uint(i%(8*w)))
					case 2:
						for j := 0; j < w; j++ {
							p[i*w+j] = 255
						}
					}
				}
				compare775(t, win775{d, b, p})
			}
		}
	}
	pairs := [][3]string{{"qwen-general", "/tmp/zs-qwen572/base-subset.safetensors", "/tmp/zs-qwen572/instruct-subset.safetensors"}, {"qwen-coder", "/tmp/zs-coder584/coder-base-subset.safetensors", "/tmp/zs-coder584/coder-instruct-subset.safetensors"}, {"smol", "/tmp/zs289-corpus/base-subset.safetensors", "/tmp/zs289-corpus/instruct-subset.safetensors"}, {"pythia-early", "/tmp/zs-pythia772/early-a-subset.safetensors", "/tmp/zs-pythia772/early-b-subset.safetensors"}, {"pythia-late", "/tmp/zs-pythia772/late-a-subset.safetensors", "/tmp/zs-pythia772/late-b-subset.safetensors"}}
	for _, p := range pairs {
		t.Run(p[0], func(t *testing.T) {
			a, e := os.ReadFile(p[1])
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(p[2])
			if e != nil {
				t.Fatal(e)
			}
			fa, e := repSTParse(bytes.NewReader(a), int64(len(a)), repSTOptions{})
			if e != nil {
				t.Fatal(e)
			}
			fb, e := repSTParse(bytes.NewReader(b), int64(len(b)), repSTOptions{})
			if e != nil {
				t.Fatal(e)
			}
			am := map[string]repSTTensor{}
			for _, x := range fa.Tensors {
				am[x.Name] = x
			}
			var wins []win775
			for _, x := range fb.Tensors {
				y, ok := am[x.Name]
				if !ok || y.DType != x.DType || y.Size() != x.Size() || fmt.Sprint(y.Shape) != fmt.Sprint(x.Shape) {
					t.Fatal("unaligned", x.Name)
				}
				var d ncNumcoreDType
				switch x.DType {
				case "BF16":
					d = ncNumcoreDBF16
				case "F16":
					d = ncNumcoreDF16
				case "F32":
					d = ncNumcoreDF32
				default:
					continue
				}
				aa, bb := a[fa.DataStart+y.Begin:fa.DataStart+y.End], b[fb.DataStart+x.Begin:fb.DataStart+x.End]
				w := d.Width()
				for at := 0; at < len(bb); at += 65536 * w {
					end := min(at+65536*w, len(bb))
					for _, mode := range []ncNumcoreResidual{ncNumcoreRKey, ncNumcoreRXor, ncNumcoreRSub} {
						res := ncNumcoreMakeResidual(mode, w, bb[at:end], aa[at:end])
						z := win775{d, res, aa[at:end]}
						compare775(t, z)
						if !bytes.Equal(ncNumcoreApplyResidual(mode, w, res, z.pred), bb[at:end]) {
							t.Fatal("original")
						}
						if mode == ncNumcoreRKey {
							wins = append(wins, z)
						}
					}
				}
			}
			if os.Getenv("ZEROS3_775_RACE_SMALL") == "1" {
				return
			}
			for rep := 0; rep < 5; rep++ {
				for j := 0; j < 2; j++ {
					mode := (j + rep) % 2
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					wall, cpu := time.Now(), cpu775()
					total := 0
					for _, x := range wins {
						if mode == 0 {
							total += len(refEncode775(x.d, x.res, x.pred))
						} else {
							total += len(ncNumcoreNRCEncode(x.d, x.res, x.pred))
						}
					}
					spent, elapsed := cpu775()-cpu, time.Since(wall)
					runtime.ReadMemStats(&m1)
					t.Logf("nrc775 family=%s mode=%d rep=%d windows=%d bytes=%d cpu=%s wall=%s alloc=%d", p[0], mode, rep, len(wins), total, spent, elapsed, m1.TotalAlloc-m0.TotalAlloc)
				}
			}
		})
	}
}
func TestBacklogNRC775Small(t *testing.T) {
	if os.Getenv("ZEROS3_775_RACE_SMALL") == "1" {
		return
	}
	for _, n := range []int{1, 32, 255, 4096} {
		d := ncNumcoreDBF16
		w := d.Width()
		r := rand.New(rand.NewSource(int64(n)))
		p, b := make([]byte, n*w), make([]byte, n*w)
		r.Read(p)
		r.Read(b)
		res := ncNumcoreMakeResidual(ncNumcoreRKey, w, b, p)
		reps := max(50, min(500, 8192/n))
		for rep := 0; rep < 5; rep++ {
			for j := 0; j < 2; j++ {
				mode := (j + rep) % 2
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				wall, cpu := time.Now(), cpu775()
				sz := 0
				for i := 0; i < reps; i++ {
					if mode == 0 {
						sz += len(refEncode775(d, res, p))
					} else {
						sz += len(ncNumcoreNRCEncode(d, res, p))
					}
				}
				spent, elapsed := cpu775()-cpu, time.Since(wall)
				runtime.ReadMemStats(&m1)
				t.Logf("nrc775 small=%d mode=%d rep=%d reps=%d bytes=%d cpu=%s wall=%s alloc=%d", n, mode, rep, reps, sz, spent, elapsed, m1.TotalAlloc-m0.TotalAlloc)
			}
		}
	}
}
