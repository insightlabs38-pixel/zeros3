package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Research-only F stream. The engine's cache format and keys are unchanged.
func ma64FeatWire(e *rgFeatEntry, mode byte) []byte {
	w := rgPW{b: []byte{mode}}
	hash := func(x uint64) {
		if mode&1 != 0 {
			w.b = binary.LittleEndian.AppendUint64(w.b, x)
		} else {
			w.u(x)
		}
	}
	writeHashList := func(xs []uint64) {
		w.u(uint64(len(xs)))
		for _, x := range xs {
			hash(x)
		}
	}
	writeHashList(e.sk)
	w.bool(e.region)
	w.u(uint64(e.lvl))
	w.u(uint64(len(e.feats)))
	var p uint32
	pos := func(f rsFeat) { w.i(int64(f.pos) - int64(p)); p = f.pos }
	if mode&2 == 0 {
		for _, x := range e.feats {
			hash(x.h)
			pos(x)
			w.u(uint64(x.lvl))
		}
	} else {
		for _, x := range e.feats {
			hash(x.h)
		}
		for _, x := range e.feats {
			pos(x)
		}
		for _, x := range e.feats {
			w.u(uint64(x.lvl))
		}
	}
	w.bool(e.hasSp)
	writeHashList(e.sparse)
	w.u(uint64(len(e.prices)))
	for _, p := range e.prices {
		w.i(p)
	}
	return w.b
}
func ma64DecodeFeatWire(data []byte) (*rgFeatEntry, bool) {
	if len(data) == 0 || data[0] == 0 || data[0] > 3 {
		return nil, false
	}
	mode := data[0]
	r := rgPR{b: data[1:]}
	hash := func() uint64 {
		if mode&1 == 0 {
			return r.u()
		}
		if len(r.b) < 8 {
			r.bad, r.b = true, nil
			return 0
		}
		x := binary.LittleEndian.Uint64(r.b[:8])
		r.b = r.b[8:]
		return x
	}
	minHash := 1
	if mode&1 != 0 {
		minHash = 8
	}
	hashes := func(keepEmpty bool) []uint64 {
		n := r.n(minHash)
		if n == 0 && !keepEmpty {
			return nil
		}
		a := make([]uint64, n)
		for i := range a {
			a[i] = hash()
		}
		return a
	}
	e := &rgFeatEntry{}
	e.sk = hashes(false)
	e.region = r.bool()
	l := r.u()
	if l > 255 {
		return nil, false
	}
	e.lvl = uint8(l)
	if n := r.n(minHash + 2); n > 0 {
		e.feats = make([]rsFeat, n)
	}
	var p int64
	pos := func(i int) bool {
		p += r.i()
		if p < 0 || p > math.MaxUint32 {
			return false
		}
		e.feats[i].pos = uint32(p)
		return true
	}
	level := func(i int) bool {
		x := r.u()
		if x > 255 {
			return false
		}
		e.feats[i].lvl = uint8(x)
		return true
	}
	if mode&2 == 0 {
		for i := range e.feats {
			e.feats[i].h = hash()
			if !pos(i) || !level(i) {
				return nil, false
			}
		}
	} else {
		for i := range e.feats {
			e.feats[i].h = hash()
		}
		for i := range e.feats {
			if !pos(i) {
				return nil, false
			}
		}
		for i := range e.feats {
			if !level(i) {
				return nil, false
			}
		}
	}
	e.hasSp = r.bool()
	e.sparse = hashes(e.hasSp)
	e.prices = make([]int64, r.n(1))
	for i := range e.prices {
		e.prices[i] = r.i()
	}
	return e, r.done()
}

func TestMA64ExperimentalFeatureWire(t *testing.T) {
	for _, n := range []int{0, 1, 4, 65, 247, 2048, 8491} {
		for _, high := range []bool{false, true} {
			x := ma64Feature(n, high)
			for _, mode := range []byte{1, 2, 3} {
				raw := ma64FeatWire(x, mode)
				y, ok := ma64DecodeFeatWire(raw)
				if !ok || !bytes.Equal(x.encode(), y.encode()) {
					t.Fatal("prototype lost original semantics", n, high, mode)
				}
			}
		}
	}
}

type ma64FeatFixture struct {
	entry   *rgFeatEntry
	base    []byte
	encoded int
}

func ma64ReadFeatures(t testing.TB, path string) []ma64FeatFixture {
	t.Helper()
	d, err := os.ReadDir(path)
	if err != nil {
		t.Fatal(err)
	}
	out := []ma64FeatFixture{}
	for _, f := range d {
		if len(f.Name()) != 64 || !f.Type().IsRegular() {
			continue
		}
		h, err := decodeHexSHA256(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		frame, err := os.ReadFile(filepath.Join(path, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if len(frame) < 45 || frame[4] != 'F' {
			continue
		}
		payload, ok := rgPlanCacheOpen(frame, 'F', h)
		if !ok {
			t.Fatal("native feature frame mismatch", f.Name())
		}
		z := flate.NewReader(bytes.NewReader(payload))
		raw, err := io.ReadAll(io.LimitReader(z, rgPlanCacheEntry+1))
		z.Close()
		if err != nil || len(raw) > rgPlanCacheEntry {
			t.Fatal("native feature failed to decode", f.Name())
		}
		e, ok := decodeRGFeatEntry(raw)
		if !ok || !bytes.Equal(e.encode(), raw) {
			t.Fatal("native feature failed exact reconstruction", f.Name())
		}
		out = append(out, ma64FeatFixture{e, raw, len(frame)})
	}
	if len(out) == 0 {
		t.Fatal("selected native snapshot has no features")
	}
	return out
}
func TestMA64NativeFeatureStorage(t *testing.T) {
	root := os.Getenv("MA64_FEATS")
	if root == "" {
		t.Skip("use the LR40 generated cache frame receipts")
	}
	for _, fam := range []string{"df32", "text-wide", "ladder-wide", "group-true"} {
		grid := ma64ReadFeatures(t, filepath.Join(root, fam, "frames"))
		var baseRaw, baseZ, baseBlock, maxFeats int64
		var raws, zs, blocks [4]int64
		var won, tied [4]int
		h := sha256.New()
		var b bytes.Buffer
		w, e := flate.NewWriter(&b, flate.BestSpeed)
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range grid {
			baseRaw += int64(len(r.base))
			baseZ += int64(r.encoded)
			baseBlock += int64((r.encoded + 4095) &^ 4095)
			maxFeats = max(maxFeats, int64(len(r.entry.feats)))
			h.Write(r.base)
			for m := 0; m < 4; m++ {
				raw := r.base
				if m != 0 {
					raw = ma64FeatWire(r.entry, byte(m))
					got, ok := ma64DecodeFeatWire(raw)
					if !ok || !bytes.Equal(r.base, got.encode()) {
						t.Fatal("prototype changed a native feature", fam, m)
					}
				}
				b.Reset()
				w.Reset(&b)
				if _, e := w.Write(raw); e != nil {
					t.Fatal(e)
				}
				if e := w.Close(); e != nil {
					t.Fatal(e)
				}
				sz := b.Len() + 45
				if m == 0 && sz != r.encoded {
					t.Fatal("same writer failed to match captured native frame size", fam, sz, r.encoded)
				}
				raws[m] += int64(len(raw))
				zs[m] += int64(sz)
				blocks[m] += int64((sz + 4095) &^ 4095)
				if sz < r.encoded {
					won[m]++
				} else if sz == r.encoded {
					tied[m]++
				}
			}
		}
		for m := 0; m < 4; m++ {
			t.Logf("MA64FSTORE family=%s mode=%d entries=%d max_features=%d stock_raw=%d raw=%d stock_encoded=%d encoded=%d stock_loose=%d loose=%d wins=%d ties=%d exact=%x", fam, m, len(grid), maxFeats, baseRaw, raws[m], baseZ, zs[m], baseBlock, blocks[m], won[m], tied[m], h.Sum(nil))
		}
	}
}

func BenchmarkMA64RealFeatureEncode(b *testing.B) {
	root := os.Getenv("MA64_FEATS")
	if root == "" {
		b.Skip("explicit captured cache frames needed")
	}
	var keep []byte
	for _, fam := range []string{"df32", "text-wide", "ladder-wide", "group-true"} {
		a := ma64ReadFeatures(b, filepath.Join(root, fam, "frames"))
		b.Run(fam, func(b *testing.B) {
			b.ReportAllocs()
			wire := 0
			for _, x := range a {
				wire += len(x.base)
			}
			for b.Loop() {
				for _, x := range a {
					keep = x.entry.encode()
				}
			}
			b.ReportMetric(float64(len(a)), "frames/op")
			b.ReportMetric(float64(wire), "wire_B")
		})
	}
	runtime.KeepAlive(keep)
}
