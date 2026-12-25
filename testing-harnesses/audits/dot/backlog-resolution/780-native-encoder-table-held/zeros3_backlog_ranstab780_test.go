package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func refFPE780(d ncNumcoreDType, words []byte) ([]byte, bool) {
	sh, eb, ok := ncNumcore_fpeSplit(d)
	if !ok {
		return nil, false
	}
	w := d.Width()
	n := len(words) / w
	cnt := make([]uint32, 1<<eb)
	syms := make([]uint8, n)
	rawN := uint(8*w) - eb
	raw := make([]byte, 0, n*int(rawN)/8+8)
	var acc uint64
	var nacc uint
	lowMask := uint32(1)<<sh - 1
	for i := 0; i < n; i++ {
		v := ncNumcoreLE(words, w, i)
		e := (v >> sh) & (1<<eb - 1)
		syms[i] = uint8(e)
		cnt[e]++
		r := v&lowMask | (v>>(sh+eb))<<sh
		acc |= uint64(r) << nacc
		nacc += rawN
		for nacc >= 8 {
			raw = append(raw, byte(acc))
			acc >>= 8
			nacc -= 8
		}
	}
	if nacc > 0 {
		raw = append(raw, byte(acc))
	}
	f := ncNumcore_normFreqs(cnt)
	tab, err := ncNumcore_newTab(f)
	if err != nil {
		return nil, false
	}
	out := ncNumcore_appendFreqs(nil, f)
	out = binary.AppendUvarint(out, uint64(len(raw)))
	enc := ncNumcore_newRansEnc()
	for i := n - 1; i >= 0; i-- {
		s := int(syms[i])
		enc.put(i&1, uint32(tab.freq[s]), uint32(tab.start[s]))
	}
	out = append(out, enc.finish()...)
	return append(out, raw...), true
}

func refNRCConfig780(c ncNumcore_nrcCfg, w int, resid []byte, er []uint8, eb, n int) []byte {
	cnt := make([][]uint32, c.nc)
	for i := range cnt {
		cnt[i] = make([]uint32, ncNumcoreNRCSyms)
	}
	var rawBits int
	syms := make([]uint8, n)
	ctxAt := make([]uint8, n)
	for i := 0; i < n; i++ {
		r := ncNumcoreLE(resid, w, i)
		s := ncNumcoreBitlen(r)
		sy := ncNumcore_nrcSym(c, s, er[i])
		syms[i] = uint8(sy)
		x := ncNumcore_nrcCtx(c, er[i])
		ctxAt[i] = uint8(x)
		cnt[x][sy]++
		if s > 1 {
			rawBits += s - 1
		}
	}
	tabs := make([]*ncNumcore_ransTab, c.nc)
	hdr := []byte{c.byte(), byte(eb)}
	for i := range cnt {
		f := ncNumcore_normFreqs(cnt[i])
		hdr = ncNumcore_appendFreqs(hdr, f)
		tabs[i], _ = ncNumcore_newTab(f)
	}
	raw := make([]byte, 0, (rawBits+7)/8)
	var acc uint64
	var nacc uint
	for i := 0; i < n; i++ {
		r := ncNumcoreLE(resid, w, i)
		if s := ncNumcoreBitlen(r); s > 1 {
			nb := uint(s - 1)
			acc |= (uint64(r) & (1<<nb - 1)) << nacc
			nacc += nb
			for nacc >= 8 {
				raw = append(raw, byte(acc))
				acc >>= 8
				nacc -= 8
			}
		}
	}
	if nacc > 0 {
		raw = append(raw, byte(acc))
	}
	enc := ncNumcore_newRansEnc()
	for i := n - 1; i >= 0; i-- {
		t := tabs[ctxAt[i]]
		sy := int(syms[i])
		enc.put(i&1, uint32(t.freq[sy]), uint32(t.start[sy]))
	}
	out := hdr
	out = binary.AppendUvarint(out, uint64(len(raw)))
	out = append(out, enc.finish()...)
	return append(out, raw...)
}

func refNRC780(d ncNumcoreDType, resid, pred []byte) []byte {
	w := d.Width()
	n := len(resid) / w
	er, eb := ncNumcoreExps(d, pred)
	best, bestE := ncNumcore_nrcCfg{true, 1}, math.Inf(1)
	for _, c := range []ncNumcore_nrcCfg{{true, 1}, {false, 1}, {true, 4}, {false, 4}} {
		if e := ncNumcore_nrcEstimate(c, w, resid, er, n); e < bestE {
			best, bestE = c, e
		}
	}
	return refNRCConfig780(best, w, resid, er, eb, n)
}
func cpu780() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type w780 struct {
	d                 ncNumcoreDType
	target, pred, res []byte
}

func compare780(t *testing.T, x w780) {
	t.Helper()
	n := len(x.target) / x.d.Width()
	a, ok := refFPE780(x.d, x.target)
	b, ok2 := ncNumcoreFPEEncode(x.d, x.target)
	if ok != ok2 || !bytes.Equal(a, b) {
		t.Fatal("FPE wire", x.d, n)
	}
	v, e := ncNumcoreFPEDecode(x.d, b, n)
	if e != nil || !bytes.Equal(v, x.target) {
		t.Fatal("FPE exact", e)
	}
	a = refNRC780(x.d, x.res, x.pred)
	b = ncNumcoreNRCEncode(x.d, x.res, x.pred)
	if !bytes.Equal(a, b) {
		t.Fatal("NRC wire", x.d, n)
	}
	v, e = ncNumcoreNRCDecode(x.d, b, x.pred, n)
	if e != nil || !bytes.Equal(v, x.res) || !bytes.Equal(ncNumcoreApplyResidual(ncNumcoreRKey, x.d.Width(), v, x.pred), x.target) {
		t.Fatal("NRC exact", e)
	}
}
func TestBacklogRansTab780(t *testing.T) {
	for _, f := range [][]uint16{nil, {0, 0}, {4096}, {4095, 1}, {2000, 2096}, {4097}, {4096, 1}, {4095}, {1, 1}} {
		a, e := ncNumcore_newTab(f)
		b, e2 := ncNumcore_newEncodeTab(f)
		if e != e2 {
			t.Fatal("validation", f, e, e2)
		}
		if e == nil {
			if len(b.dec) != 0 || len(a.start) != len(b.start) {
				t.Fatal("encoder table", f)
			}
			for i := range a.start {
				if a.start[i] != b.start[i] {
					t.Fatal("start", f, i)
				}
			}
		}
	}
	r := rand.New(rand.NewSource(780))
	for _, d := range []ncNumcoreDType{ncNumcoreDF32, ncNumcoreDBF16, ncNumcoreDF16} {
		w := d.Width()
		for _, n := range []int{0, 1, 2, 32, 255, 4096, 65536} {
			for mode := 0; mode < 3; mode++ {
				a, b := make([]byte, n*w), make([]byte, n*w)
				r.Read(a)
				r.Read(b)
				if mode == 1 {
					clear(a)
					clear(b)
				} else if mode == 2 {
					for j := range a {
						a[j] = 255
					}
				}
				compare780(t, w780{d, b, a, ncNumcoreMakeResidual(ncNumcoreRKey, w, b, a)})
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
			for _, width := range []int{4096, 65536} {
				var wins []w780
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
					for at := 0; at < len(bb); at += width * w {
						end := min(at+width*w, len(bb))
						pred, tar := aa[at:end], bb[at:end]
						z := w780{d, tar, pred, ncNumcoreMakeResidual(ncNumcoreRKey, w, tar, pred)}
						if os.Getenv("ZEROS3_780_RACE_SMALL") != "1" || at == 0 || end == len(bb) {
							compare780(t, z)
						}
						wins = append(wins, z)
					}
				}
				if os.Getenv("ZEROS3_780_RACE_SMALL") == "1" {
					continue
				}
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 2; j++ {
						mode := (j + rep) % 2
						for _, coder := range []string{"fpe", "nrc"} {
							runtime.GC()
							var m0, m1 runtime.MemStats
							runtime.ReadMemStats(&m0)
							now, cpu := time.Now(), cpu780()
							sz := 0
							for _, x := range wins {
								if coder == "nrc" {
									if mode == 0 {
										sz += len(refNRC780(x.d, x.res, x.pred))
									} else {
										sz += len(ncNumcoreNRCEncode(x.d, x.res, x.pred))
									}
								} else {
									var v []byte
									if mode == 0 {
										v, _ = refFPE780(x.d, x.target)
									} else {
										v, _ = ncNumcoreFPEEncode(x.d, x.target)
									}
									sz += len(v)
								}
							}
							spent, wall := cpu780()-cpu, time.Since(now)
							runtime.ReadMemStats(&m1)
							t.Logf("rans780 family=%s width=%d coder=%s mode=%d rep=%d windows=%d bytes=%d cpu=%s wall=%s alloc=%d", p[0], width, coder, mode, rep, len(wins), sz, spent, wall, m1.TotalAlloc-m0.TotalAlloc)
						}
					}
				}
			}
		})
	}
}
