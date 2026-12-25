package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func bf16289Pack(t *testing.T, raw []byte, offsets []int64) (int64, time.Duration, [256]int) {
	t.Helper()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if _, e = seal199Put(s, "b", "a", raw, "application/octet-stream", nil); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = repackStore(dir, repackOptions{Tier: "all", TargetBytes: 16 << 20, MaxLivePercent: 50, Compress: true, RawMinBenefit: .01}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.SetWindowCache(0)
	var codecs [256]int
	var packBytes int64
	for _, p := range s.packSnap().packs {
		if p.open {
			continue
		}
		info, entries, e := verifyPackFile(p.path)
		if e != nil {
			t.Fatal(e)
		}
		packBytes += info.size
		for _, x := range entries {
			codecs[x.codec]++
		}
	}
	_, m, e := s.headServed("b", "a")
	if e != nil {
		t.Fatal(e)
	}
	full, e := s.readServedRange(m, 0, int64(len(raw)))
	if e != nil || !bytes.Equal(full, raw) {
		t.Fatal("full physical pack bytes", e)
	}
	at := time.Now()
	for _, off := range offsets {
		if off+4096 > int64(len(raw)) {
			continue
		}
		got, e := s.readServedRange(m, off, off+4096)
		if e != nil || !bytes.Equal(got, raw[off:off+4096]) {
			t.Fatal("native physical pack range", e)
		}
	}
	elapsed := time.Since(at)
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
	if packBytes == 0 {
		t.Fatal("native packed storage not exercised")
	}
	return packBytes, elapsed, codecs
}
func TestBacklogBF16289Baseless(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_289_ROOT")
	for _, name := range []string{"base", "instruct"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, name+"-subset.safetensors"))
			if e != nil {
				t.Fatal(e)
			}
			lay, e := authZN7Layout(bytes.NewReader(raw), int64(len(raw)))
			if e != nil {
				t.Fatal(e)
			}
			if len(lay.T) < 10 {
				t.Fatal("actual tensor subset")
			}
			for _, v := range lay.T {
				if v.DT != ncNumcoreDBF16 {
					t.Fatal("not BF16", v.Name)
				}
			}
			r := rand.New(rand.NewPCG(289, 5))
			offs := make([]int64, 24)
			for i := range offs {
				offs[i] = r.Int64N(int64(len(raw)) - 4096)
			}
			packed, readWall, codecs := bf16289Pack(t, raw, offs)
			t.Logf("model=%s baseline_size=%d packed=%d range24=%s numeric_records=%d deflate=%d static=%d raw=%d sha=%x", name, len(raw), packed, readWall, codecs[packCodecNum], codecs[packCodecDeflate], codecs[packCodecStatic], codecs[packCodecRaw], sha256.Sum256(raw))
			for _, window := range []int64{1 << 16, 1 << 14} {
				var z bytes.Buffer
				at := time.Now()
				stats, e := ncNumcoreEncode(t.Context(), &z, bytes.NewReader(raw), lay, nil, nil, nil, ncNumcoreEncOpts{Workers: 2, Window: window})
				if e != nil {
					t.Fatal("baseless native core", window, e)
				}
				encWall := time.Since(at)
				obj, e := ncNumcoreOpenObject(bytes.NewReader(z.Bytes()), int64(z.Len()))
				if e != nil || len(obj.Bases) != 0 || len(obj.Aux) != 0 {
					t.Fatal("standalone object", e)
				}
				expected := sha256.Sum256(raw)
				if obj.FileSHA != ncNumcoreID(expected) {
					t.Fatal("source hash")
				}
				h := sha256.New()
				at = time.Now()
				_, e = obj.DecodeTo(t.Context(), h, nil, ncNumcoreDecOpts{Workers: 2})
				if e != nil || !bytes.Equal(h.Sum(nil), expected[:]) {
					t.Fatal("native exact standalone decode", e)
				}
				whole := time.Since(at)
				at = time.Now()
				for _, off := range offs {
					out, _, e := obj.ReadRange(t.Context(), off, 4096, nil, ncNumcoreDecOpts{Workers: 2})
					if e != nil || !bytes.Equal(out, raw[off:off+4096]) {
						t.Fatal("exact standalone range", off, e)
					}
				}
				rangeWall := time.Since(at)
				packedProgram, _, _ := bf16289Pack(t, z.Bytes(), nil)
				t.Logf("model=%s window=%d native_container_bytes=%d native_pack_container=%d windows=%d modebytes=%v encode=%s whole=%s range24=%s ratio_to_cdc_pack=%.4f", name, window, z.Len(), packedProgram, stats.Windows, stats.ModeBytes, encWall, whole, rangeWall, float64(packedProgram)/float64(packed))
			}
		})
	}
}
