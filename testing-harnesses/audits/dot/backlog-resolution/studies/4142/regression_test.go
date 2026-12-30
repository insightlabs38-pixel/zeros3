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

func TestBacklogNativeExactFASTQBlock4142(t *testing.T) {
	ctx := context.Background()
	lim := FASTQBlockLimits{RawBytes: 32 << 20, WireBytes: 40 << 20, WorkBytes: 96 << 20, Records: 4096, Runs: 1 << 18, LineBytes: 4 << 20}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source := os.Getenv("ZS4142_INPUT")
	a, e := os.ReadFile("/tmp/zs-resume/studies/4141/out/source.sha256")
	must(e)
	for _, line := range strings.Split(strings.TrimSpace(string(a)), "\n") {
		parts := strings.Fields(line)
		t.Run(parts[1], func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(source, parts[1]))
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(b)) != parts[0] {
				t.Fatal("actual input identity")
			}
			sourceBytes := len(b)
			actual := strings.HasSuffix(parts[1], ".gz")
			if actual {
				r, e := gzip.NewReader(bytes.NewReader(b))
				must(e)
				b, e = io.ReadAll(r)
				must(e)
				must(r.Close())
			}
			var blocks [][]byte
			if actual {
				// Each genuine large producer file uses four LF lines per read. Verify
				// that fixture-specific framing independently before using block cuts.
				p := 0
				sc := bufio.NewScanner(bytes.NewReader(b))
				sc.Buffer(make([]byte, 65536), 4<<20)
				lines := 0
				start := 0
				for sc.Scan() {
					r := sc.Bytes()
					if lines%4 == 0 && (!bytes.HasPrefix(r, []byte{'@'})) || lines%4 == 2 && (!bytes.HasPrefix(r, []byte{'+'})) {
						t.Fatal("fixture geometry")
					}
					p += len(r) + 1
					lines++
					if lines%4096 == 0 {
						blocks = append(blocks, b[start:p])
						start = p
					}
				}
				must(sc.Err())
				if lines%4 != 0 || p != len(b) {
					t.Fatal("fixture exact LF")
				}
				if start < p {
					blocks = append(blocks, b[start:p])
				}
			} else {
				blocks = [][]byte{b}
			}
			h := sha256.New()
			column, total, rawTotal := 0, 0, 0
			start := time.Now()
			for i, raw := range blocks {
				expected := sha256.Sum256(raw)
				wire, e := EncodeExactFASTQBlock(ctx, raw, lim)
				must(e)
				total += len(wire)
				if wire[4] == 1 {
					column++
				}
				ctrl, e := fastqFrame(ctx, 0, raw, [][]byte{raw}, lim)
				must(e)
				rawTotal += len(ctrl)
				if len(wire) > len(ctrl) {
					t.Fatal("selected larger lane")
				}
				if strings.HasPrefix(parts[1], "error_") && wire[4] != 0 {
					t.Fatal("unsupported syntax claimed as structured")
				}
				got, e := DecodeExactFASTQBlock(ctx, wire, expected, lim)
				must(e)
				if !bytes.Equal(got, raw) {
					t.Fatal("roundtrip")
				}
				h.Write(got)
				if i == 0 {
					if wire[4] == 1 {
						bounded := lim
						bounded.WireBytes = int64(len(wire))
						constrained, e := EncodeExactFASTQBlock(ctx, raw, bounded)
						must(e)
						if !bytes.Equal(constrained, wire) {
							t.Fatal("column fits although raw lane exceeds wire cap")
						}
					}
					wrong := expected
					wrong[0] ^= 1
					if _, e := DecodeExactFASTQBlock(ctx, wire, wrong, lim); e == nil {
						t.Fatal("wrong source accepted")
					}
					if _, e := DecodeExactFASTQBlock(ctx, append(bytes.Clone(wire), 0), expected, lim); e == nil {
						t.Fatal("wire tail accepted")
					}
					if _, e := DecodeExactFASTQBlock(ctx, wire[:len(wire)-1], expected, lim); e == nil {
						t.Fatal("truncation accepted")
					}
					bad := lim
					bad.WorkBytes = 1
					if len(raw) > 1 {
						if _, e := DecodeExactFASTQBlock(ctx, wire, expected, bad); e == nil {
							t.Fatal("work bound")
						}
					}
					c, cancel := context.WithCancel(ctx)
					cancel()
					if _, e := DecodeExactFASTQBlock(c, wire, expected, lim); e == nil {
						t.Fatal("canceled proof")
					}
				}
			}
			expected := sha256.Sum256(b)
			if !bytes.Equal(h.Sum(nil), expected[:]) {
				t.Fatal("whole source proof")
			}
			t.Logf("actual file=%s raw=%d originalWire=%d blocks=%d selectedColumn=%d totalWire=%d forcedRawWire=%d elapsedNS=%d", parts[1], len(b), sourceBytes, len(blocks), column, total, rawTotal, time.Since(start).Nanoseconds())
			if actual && column == 0 {
				t.Fatal("no field transform admitted on actual producer")
			}
		})
	}
	// Directly exercise typed lane, including short fixtures for which encoder
	// quite reasonably prefers raw, and arbitrary qualities with @/+ prefixes.
	for _, raw := range [][]byte{[]byte("@A\r\nAC\r\nGT\r\n+A\r\n@+\r\nAB"), []byte("@e\n\n+\n\n"), []byte("@x\rACGT\r+\r@+AB\r"), []byte("@x\nNNag\n+\n!~@+"), []byte("@x\nA\n+\n!\n@y\nT\n+\n~")} {
		cols, e := fastqColumns(ctx, raw, lim)
		must(e)
		wire, e := fastqFrame(ctx, 1, raw, [][]byte{cols.meta, cols.headers, cols.seq, cols.qual}, lim)
		must(e)
		got, e := DecodeExactFASTQBlock(ctx, wire, sha256.Sum256(raw), lim)
		must(e)
		if !bytes.Equal(got, raw) {
			t.Fatal("direct typed exact")
		}
	}
}
