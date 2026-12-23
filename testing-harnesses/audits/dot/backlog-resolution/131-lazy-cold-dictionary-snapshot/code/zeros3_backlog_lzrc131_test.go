package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func lzrc131One(t *testing.T, e *lzrcEncoder, b, dict []byte, m *lzrcModel) []byte {
	t.Helper()
	out, ok := e.encodeBlock(nil, b, len(b)-1)
	if !ok {
		if len(out) != 0 {
			t.Fatal("partial raw fallback")
		}
		return nil
	}
	w := make([]byte, len(dict)+len(b))
	copy(w, dict)
	var model lzrcModel
	if m != nil {
		model = *m
	} else {
		model.reset()
	}
	if err := lzrcDecode(w, len(dict), out, &model); err != nil || !bytes.Equal(w[len(dict):], b) {
		t.Fatalf("exact cold decode %v", err)
	}
	return out
}
func TestBacklogLZRC131(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	if root == "" {
		t.Fatal("root")
	}
	wheel, e := filepath.Glob(filepath.Join(root, "reference51", "holdout", "*", "*.whl"))
	if e != nil || len(wheel) < 1 {
		t.Fatal(e)
	}
	for _, c := range []struct{ name, file string }{
		{"real-json", filepath.Join(root, "ingest84", "corpus", "real-cldr-crd-concat")},
		{"real-source", filepath.Join(root, "wholetrace47", "corpus", "6a8f18084021014b79f5b379c56c77554baa746e.go.txt")},
		{"scientific", filepath.Join(root, "arrays108", "fixtures", "ersst-sst-hold-4-180.bin")},
		{"compressed-wheel", wheel[0]},
	} {
		t.Run(c.name, func(t *testing.T) {
			b, e := os.ReadFile(c.file)
			if e != nil || len(b) < 128<<10 {
				t.Fatal(e)
			}
			dict := b[:32<<10]
			var blocks [][]byte
			for i := 0; i < 6; i++ {
				start := int64(i) * int64(len(b)-(64<<10)) / 5
				blocks = append(blocks, b[start:start+(64<<10)])
			}
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			at, cpu := time.Now(), heat93CPU()
			h := sha256.New()
			var lens int64
			var raw int
			for _, q := range blocks {
				enc := newLZRCEncoder()
				out := lzrc131One(t, enc, q, nil, nil)
				if out == nil {
					raw++
					h.Write([]byte{0})
				} else {
					h.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(out))))
					h.Write(out)
					lens += int64(len(out))
				}
			}
			runtime.ReadMemStats(&z)
			t.Logf("fresh_no_dict records=%d bytes=%d raw=%d output=%x alloc=%d allocations=%d CPU=%s wall=%s", len(blocks), lens, raw, h.Sum(nil), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, heat93CPU()-cpu, time.Since(at))
			// Repeated actual blocks through real primed/unprimed/model-only transitions
			// with a forced generation rollover. All compared to a fresh exact encoder.
			enc := newLZRCEncoder()
			h.Reset()
			var model lzrcModel
			model.reset()
			for i, mode := range []string{"no-dict", "dictionary", "dictionary-rollover", "drop-dict", "model-only-rollover", "dictionary-again"} {
				var d []byte
				var m *lzrcModel
				switch mode {
				case "dictionary", "dictionary-rollover", "dictionary-again":
					d = dict
				case "model-only-rollover":
					m = &model
				}
				enc.setDict(d, m)
				if mode == "dictionary-rollover" || mode == "model-only-rollover" {
					enc.gen = math.MaxInt32 - 1
				}
				q := blocks[i]
				ref := newLZRCEncoder()
				ref.setDict(d, m)
				want := lzrc131One(t, ref, q, d, m)
				got := lzrc131One(t, enc, q, d, m)
				if (want == nil) != (got == nil) || !bytes.Equal(want, got) {
					t.Fatalf("reused native encoder changed stream %s", mode)
				}
				h.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(got))))
				h.Write(got)
			}
			t.Logf("transition_and_rollover output=%x exact=true", h.Sum(nil))
		})
	}
}

// Qualify the native cold pack path including real dictionary selection and
// exact verified framing, not only the standalone block coder.
func TestBacklogLZRC131ColdPack(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	b, e := os.ReadFile(filepath.Join(root, "ingest84", "corpus", "real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	previous := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = previous }()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	all := map[[32]byte][]byte{}
	var batch []compactCandidate
	for i := 0; i < 96; i++ {
		off := i * (64 << 10)
		v := b[off : off+(64<<10)]
		h := sha256.Sum256(v)
		if all[h] == nil {
			all[h] = v
			batch = append(batch, compactCandidate{sum: h, size: int64(len(v))})
		}
	}
	read := func(h [32]byte) ([]byte, error) {
		v := all[h]
		if v == nil {
			return nil, fmt.Errorf("missing source")
		}
		return v, nil
	}
	at, cpu := time.Now(), heat93CPU()
	p, _, e := s.stagePack(tierCold, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(p)
	info, entries, e := verifyPackFile(p)
	if e != nil {
		t.Fatal(e)
	}
	var modes [256]int
	seen := map[[32]byte]bool{}
	for _, e := range entries {
		modes[e.codec]++
		if isPackDict(e.codec) {
			continue
		}
		if all[e.sha] == nil || seen[e.sha] {
			t.Fatal("native cold record identity")
		}
		seen[e.sha] = true
	}
	if len(seen) != len(batch) {
		t.Fatal("native cold pack absent record")
	}
	t.Logf("native cold=%d raw=%d native-dict=%d numeric=%d pack=%d identity=%s CPU=%s wall=%s", modes[packCodecNative], modes[packCodecRaw], modes[packCodecNativeDict], modes[packCodecNum], info.size, info.id, heat93CPU()-cpu, time.Since(at))
}
