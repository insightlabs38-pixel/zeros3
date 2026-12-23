package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogDictionary87Selection(t *testing.T) {
	root := os.Getenv("ZEROS3_DICT87_ROOT")
	files, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(files)
	if len(files) < 5 {
		t.Fatal("missing source histories")
	}
	for _, kind := range []string{"compressed", "mixed"} {
		t.Run(kind, func(t *testing.T) {
			var batch []compactCandidate
			table := map[[32]byte][]byte{}
			var logical int64
			for _, f := range files[:2] {
				b, e := os.ReadFile(f)
				if e != nil {
					t.Fatal(e)
				}
				for i, p := range dictionary87Records(dictionary87Members(b), 128<<10) {
					if kind == "mixed" && i%2 == 0 {
						off := i * 8192 % (len(b) - 8192)
						p = append(bytes.Clone(b[off:off+8192]), p...)
					}
					sum := sha256.Sum256(p)
					if _, ok := table[sum]; ok {
						continue
					}
					table[sum] = p
					batch = append(batch, compactCandidate{sum: sum, size: int64(len(p))})
					logical += int64(len(p))
				}
			}
			read := func(id [32]byte) ([]byte, error) { return table[id], nil }
			at, cpu := time.Now(), dictionary87CPU()
			sample := nativeDictSample(batch, read, 8<<20)
			count := 0
			for _, v := range batch {
				b := table[v.sum]
				if lzrcWorthTrying(b[:min(len(b), 1<<nativeBlockLog)]) {
					count++
				}
			}
			dict := selectNativeDict(batch, read, nativeDictMaxBytes)
			var n, size int
			if dict != nil {
				n = len(dict.data)
				size = len(dict.stream)
			}
			t.Logf("records=%d bytes=%d selection_samples=%d worth_first_blocks=%d dict_bytes=%d stream_bytes=%d selection_elapsed=%s cpu=%s", len(batch), logical, len(sample), count, n, size, time.Since(at), dictionary87CPU()-cpu)
		})
	}
}
