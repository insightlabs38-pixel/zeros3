package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeFASTQLong4142(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	lim := FASTQBlockLimits{RawBytes: 4 << 20, WireBytes: 8 << 20, WorkBytes: 16 << 20, Records: 2048, Runs: 8192, LineBytes: 1 << 20}
	a, e := os.ReadFile("/tmp/zs-resume/studies/4144/out/source.sha256")
	must(e)
	for _, line := range strings.Split(strings.TrimSpace(string(a)), "\n") {
		f := strings.Fields(line)
		t.Run(f[1], func(t *testing.T) {
			wire, e := os.ReadFile(filepath.Join(os.Getenv("ZS4144_INPUT"), f[1]))
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(wire)) != f[0] {
				t.Fatal("source proof")
			}
			r, e := gzip.NewReader(bytes.NewReader(wire))
			must(e)
			raw, e := io.ReadAll(r)
			must(e)
			must(r.Close())
			src := bufio.NewReader(bytes.NewReader(raw))
			var block []byte
			blocks, records, selected, encoded, forced, lo, hi := 0, 0, 0, 0, 0, 1<<30, 0
			h := sha256.New()
			started := time.Now()
			flush := func() {
				if len(block) == 0 {
					return
				}
				digest := sha256.Sum256(block)
				w, e := EncodeExactFASTQBlock(ctx, block, lim)
				must(e)
				base, e := fastqFrame(ctx, 0, block, [][]byte{block}, lim)
				must(e)
				if len(w) > len(base) {
					t.Fatal("size-negative selected")
				}
				if w[4] == 1 {
					selected++
				}
				encoded += len(w)
				forced += len(base)
				blocks++
				got, e := DecodeExactFASTQBlock(ctx, w, digest, lim)
				must(e)
				if !bytes.Equal(got, block) {
					t.Fatal("native long read exact")
				}
				h.Write(got)
				block = nil
			}
			for {
				header, e := src.ReadBytes('\n')
				if e == io.EOF && len(header) == 0 {
					break
				}
				must(e)
				seq, e := src.ReadBytes('\n')
				must(e)
				plus, e := src.ReadBytes('\n')
				must(e)
				quality, e := src.ReadBytes('\n')
				must(e)
				if !bytes.HasPrefix(header, []byte("@")) || !bytes.HasPrefix(plus, []byte("+")) || len(seq) != len(quality) {
					t.Fatal("actual fixture geometry")
				}
				n := len(seq) - 1
				lo = min(lo, n)
				hi = max(hi, n)
				size := len(header) + len(seq) + len(plus) + len(quality)
				if len(block) > 0 && (len(block)+size > 2<<20) {
					flush()
				}
				block = append(block, header...)
				block = append(block, seq...)
				block = append(block, plus...)
				block = append(block, quality...)
				records++
			}
			flush()
			expected := sha256.Sum256(raw)
			if !bytes.Equal(h.Sum(nil), expected[:]) {
				t.Fatal("whole long source proof")
			}
			if records < 2 || lo == hi {
				t.Fatal("variable length holdout")
			}
			t.Logf("actual long-read producer=%s records=%d lengthMin=%d lengthMax=%d raw=%d originalGzip=%d blocks=%d selectedColumns=%d selectedWire=%d forcedRawWire=%d elapsedNS=%d", f[1], records, lo, hi, len(raw), len(wire), blocks, selected, encoded, forced, time.Since(started).Nanoseconds())
		})
	}
}
