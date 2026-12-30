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

func TestBacklogNativeFASTQPairReference4146(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	lim := FASTQBlockLimits{RawBytes: 4 << 20, WireBytes: 8 << 20, WorkBytes: 16 << 20, Records: 4096, Runs: 16384, LineBytes: 1 << 20}
	incumbent := func(raw []byte) []byte {
		base, e := fastqFrame(ctx, 0, raw, [][]byte{raw}, lim)
		must(e)
		c, e := fastqColumns(ctx, raw, lim)
		if e != nil {
			return base
		}
		split, e := fastqFrame(ctx, 1, raw, [][]byte{c.meta, c.headers, c.seq, c.qual}, lim)
		must(e)
		if len(split) < len(base) {
			return split
		}
		return base
	}
	for _, src := range []struct {
		manifest, dir string
		long          bool
	}{{"/tmp/zs-resume/studies/4141/out/source.sha256", os.Getenv("ZS4142_INPUT"), false}, {"/tmp/zs-resume/studies/4144/out/source.sha256", os.Getenv("ZS4144_INPUT"), true}} {
		a, e := os.ReadFile(src.manifest)
		must(e)
		for _, line := range strings.Split(strings.TrimSpace(string(a)), "\n") {
			f := strings.Fields(line)
			if !strings.HasSuffix(f[1], ".gz") {
				continue
			}
			t.Run(f[1], func(t *testing.T) {
				wire, e := os.ReadFile(filepath.Join(src.dir, f[1]))
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(wire)) != f[0] {
					t.Fatal("source proof")
				}
				r, e := gzip.NewReader(bytes.NewReader(wire))
				must(e)
				raw, e := io.ReadAll(r)
				must(e)
				must(r.Close())
				p := bufio.NewReader(bytes.NewReader(raw))
				var block []byte
				records, blocks, blockRecords, pairs, oldBytes, newBytes := 0, 0, 0, 0, 0, 0
				var oldNS, newNS int64
				forcedPairBytes, eligible := 0, 0
				var sizes []string
				h := sha256.New()
				flush := func() {
					if len(block) == 0 {
						return
					}
					var a, b []byte
					var e error
					// Alternate paired execution order, no parallel compression contention.
					if blocks%2 == 0 {
						now := time.Now()
						a = incumbent(block)
						oldNS += time.Since(now).Nanoseconds()
						now = time.Now()
						b, e = EncodeExactFASTQBlock(ctx, block, lim)
						newNS += time.Since(now).Nanoseconds()
						must(e)
					} else {
						now := time.Now()
						b, e = EncodeExactFASTQBlock(ctx, block, lim)
						newNS += time.Since(now).Nanoseconds()
						must(e)
						now = time.Now()
						a = incumbent(block)
						oldNS += time.Since(now).Nanoseconds()
					}
					if len(b) > len(a) {
						t.Fatal("candidate larger than exact incumbent")
					}
					if src.long {
						c, e := fastqColumns(ctx, block, lim)
						must(e)
						if streams, ok := fastqPairStreams(c, lim); ok {
							forced, e := fastqFrame(ctx, 2, block, streams, lim)
							must(e)
							decoded, e := DecodeExactFASTQBlock(ctx, forced, sha256.Sum256(block), lim)
							must(e)
							if !bytes.Equal(decoded, block) {
								t.Fatal("forced pair exact")
							}
							eligible++
							forcedPairBytes += len(forced)
							sizes = append(sizes, fmt.Sprintf("%d/%d", len(a), len(forced)))
						}
					}
					if b[4] == 2 {
						pairs++
					}
					if !src.long && !bytes.Equal(a, b) {
						t.Fatal("short-record wire changed")
					}
					oldBytes += len(a)
					newBytes += len(b)
					blocks++
					want := sha256.Sum256(block)
					oldDecoded, e := DecodeExactFASTQBlock(ctx, a, want, lim)
					must(e)
					if !bytes.Equal(oldDecoded, block) {
						t.Fatal("old wire compatibility")
					}
					got, e := DecodeExactFASTQBlock(ctx, b, want, lim)
					must(e)
					if !bytes.Equal(got, block) {
						t.Fatal("pair source proof")
					}
					h.Write(got)
					if b[4] == 2 {
						bad := lim
						bad.WorkBytes = int64(len(block)) / 2
						if _, e := DecodeExactFASTQBlock(ctx, b, want, bad); e == nil {
							t.Fatal("expanded work bound")
						}
					}
					block = nil
					blockRecords = 0
				}
				for {
					h, e := p.ReadBytes('\n')
					if e == io.EOF && len(h) == 0 {
						break
					}
					must(e)
					s, e := p.ReadBytes('\n')
					must(e)
					plus, e := p.ReadBytes('\n')
					must(e)
					q, e := p.ReadBytes('\n')
					must(e)
					if !bytes.HasPrefix(h, []byte("@")) || !bytes.HasPrefix(plus, []byte("+")) || len(s) != len(q) {
						t.Fatal("actual read geometry")
					}
					n := len(h) + len(s) + len(plus) + len(q)
					if len(block) > 0 && (blockRecords >= 1024 || len(block)+n > 2<<20) {
						flush()
					}
					block = append(block, h...)
					block = append(block, s...)
					block = append(block, plus...)
					block = append(block, q...)
					blockRecords++
					records++
				}
				flush()
				expected := sha256.Sum256(raw)
				if !bytes.Equal(h.Sum(nil), expected[:]) {
					t.Fatal("whole exact")
				}

				if strings.Contains(f[1], "pacbio") && pairs != 0 {
					t.Fatal("unsupported alphabet should fall back")
				}
				t.Logf("forced pair eligible=%d total=%d perBlockIncumbentForced=%v", eligible, forcedPairBytes, sizes)
				t.Logf("actual %s records=%d blocks=%d pairBlocks=%d baselineBytes=%d selectedBytes=%d baselineEncodeNS=%d selectedEncodeNS=%d", f[1], records, blocks, pairs, oldBytes, newBytes, oldNS, newNS)
			})
		}
	}
	// Explicit decoder controls (no authority/format changes).
	for _, q := range [][][]byte{{nil, nil, []byte{1, 2, 1, 2}, []byte{0}}, {nil, nil, []byte{1, 2}, []byte{1}}, {nil, nil, []byte{1}, []byte{0}}} {
		if e := fastqUnpair(q, 4, 0, lim); e == nil {
			t.Fatal("invalid dictionary/code accepted")
		}
	}
}
