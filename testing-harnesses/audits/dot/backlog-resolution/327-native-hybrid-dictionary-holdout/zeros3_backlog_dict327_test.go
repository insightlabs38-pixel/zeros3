package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogDict327(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	wheels, e := filepath.Glob(filepath.Join(root, "reference51/holdout/*/*.whl"))
	if e != nil || len(wheels) < 2 {
		t.Fatal(e)
	}
	for _, f := range []struct{ name, train, test string }{
		{"source", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"},
		{"formatjs", "ref64-structured/formatjs-locale/01/locale-data/en.js", "ref64-structured/formatjs-locale/02/locale-data/en.js"},
		{"cldr", "ingest84/corpus/real-cldr-crd-concat", "ingest84/corpus/real-cldr-crd-concat"},
		{"science", "arrays108/fixtures/ersst-sst-hold-4-180.bin", "arrays108/fixtures/ersst-sst-hold-4-180.bin"},
		{"wheel", wheels[0], wheels[len(wheels)-1]},
	} {
		t.Run(f.name, func(t *testing.T) {
			read := func(p string) []byte {
				if !filepath.IsAbs(p) {
					p = filepath.Join(root, p)
				}
				b, e := os.ReadFile(p)
				if e != nil || len(b) < 64<<10 {
					t.Fatal(p, e)
				}
				return b
			}
			train, hold := read(f.train), read(f.test)
			if f.train == f.test {
				cut := min(2<<20, len(train)/2)
				train, hold = train[:cut], hold[cut:]
			} else {
				train = train[:min(2<<20, len(train))]
			}
			batch, data := d325Chunks(t, train)
			source := func(k [32]byte) ([]byte, error) {
				p, ok := data[k]
				if !ok {
					return nil, fmt.Errorf("source absent")
				}
				return p, nil
			}
			maxSize := 32 << 10
			at := time.Now()
			nativeChoice := selectNativeDict(batch, source, maxSize)
			selectedTime := time.Since(at)
			legacy := legacyNativeDict(batch, source)
			cover := coverPackDict(nativeDictSample(batch, source, 4<<20), maxSize)
			opts := []struct {
				name string
				dict *packDict
			}{{"none", nil}, {"selected", nativeChoice}, {"legacy", newNativeDict(legacy, batch)}, {"cover", newNativeDict(cover, batch)}}
			if len(legacy) > 0 && len(cover) > 0 {
				for _, pct := range []int{25, 50, 75} {
					size := min(maxSize, len(legacy)+len(cover))
					a := min(len(legacy), size*pct/100)
					b := min(len(cover), size-a)
					if a+b != size {
						continue
					}
					first := append(bytes.Clone(legacy[:a]), cover[len(cover)-b:]...)
					second := append(bytes.Clone(cover[len(cover)-b:]), legacy[:a]...)
					opts = append(opts, struct {
						name string
						dict *packDict
					}{fmt.Sprintf("legacy%d-first", pct), newNativeDict(first, batch)}, struct {
						name string
						dict *packDict
					}{fmt.Sprintf("legacy%d-last", pct), newNativeDict(second, batch)})
				}
			}
			t.Logf("family=%s train_bytes=%d heldout_bytes=%d training_native_chunk_records=%d legacy=%d cover=%d selected_train_cpu_like_wall=%s", f.name, len(train), len(hold), len(batch), len(legacy), len(cover), selectedTime)
			for _, opt := range opts {
				if opt.dict == nil && opt.name != "none" && opt.name != "selected" {
					continue
				}
				var d []byte
				var model *lzrcModel
				var charge int
				if opt.dict != nil {
					d, model = opt.dict.data, opt.dict.model
					charge = 2*len(opt.dict.stream) + len(nativeDictCopyMagic) + 2*packRecordBytes
				}
				enc := newLZRCEncoder()
				enc.setDict(d, model)
				var coded, raw int
				var et, dt time.Duration
				const block = 64 << 10
				for i := 0; i < 8; i++ {
					o := i * (len(hold) - block) / 7
					b := hold[o : o+block]
					at = time.Now()
					wire, ok := enc.encodeBlock(nil, b, len(b)-1)
					et += time.Since(at)
					if !ok {
						coded += len(b)
						raw++
						continue
					}
					coded += len(wire)
					out := append(bytes.Clone(d), make([]byte, len(b))...)
					var m lzrcModel
					if model != nil {
						m = *model
					} else {
						m.reset()
					}
					at = time.Now()
					e := lzrcDecode(out, len(d), wire, &m)
					dt += time.Since(at)
					if e != nil || !bytes.Equal(out[len(d):], b) {
						t.Fatal("native exact heldout codec", opt.name, e)
					}
				}
				t.Logf("family=%s variant=%s dictionary=%d charge=%d payload=%d total=%d raw_blocks=%d enc=%s dec=%s", f.name, opt.name, len(d), charge, coded, coded+charge, raw, et, dt)
			}
		})
	}
}
