package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type zstdPlainStats2180 struct {
	frames, blocks int
	written, read  int64
	peakHist       int
}

func zstdPlain2180(r io.Reader, w io.Writer, lim repZSLimits) (stats zstdPlainStats2180, err error) {
	lim = lim.fill()
	br := bufio.NewReaderSize(r, 1<<20)
	var hist repZShistory
	var cb, lb []byte
	var literals, seqs int64
	read := func(p []byte) error { n, e := io.ReadFull(br, p); stats.read += int64(n); return e }
	stdFrames := 0
	for {
		var magic [4]byte
		e := read(magic[:])
		if e == io.EOF && stats.frames > 0 && stdFrames > 0 {
			return stats, nil
		}
		if e != nil {
			return stats, e
		}
		stats.frames++
		if stats.frames > lim.MaxFrames {
			return stats, repZSlimit("frames")
		}
		m := binary.LittleEndian.Uint32(magic[:])
		if m&repZSmagicSkipM == repZSmagicSkip {
			var sz [4]byte
			if e = read(sz[:]); e != nil {
				return stats, e
			}
			n := int64(binary.LittleEndian.Uint32(sz[:]))
			if n > lim.MaxSkippable {
				return stats, repZSlimit("skippable size")
			}
			got, e := io.CopyN(io.Discard, br, n)
			stats.read += got
			if e != nil {
				return stats, e
			}
			continue
		}
		if m != repZSmagicStd {
			return stats, repZScorrupt("not a standard frame")
		}
		stdFrames++
		b, e := br.Peek(1)
		if e != nil {
			return stats, e
		}
		raw := make([]byte, repZSfhdLen(b[0]))
		if e = read(raw); e != nil {
			return stats, e
		}
		fh, e := repZSparseFrameHeader(raw, lim)
		if e != nil {
			return stats, e
		}
		hist.window = fh.window
		hist.buf = hist.buf[:0]
		hist.total = 0
		hist.shortFrame = 0
		var st repZScodingState
		rep := [3]uint32{1, 4, 8}
		sum := repZSnewXXH64()
		bmax := fh.blockMax()
		var total int64
		for last := false; !last; {
			stats.blocks++
			if stats.blocks > lim.MaxBlocks {
				return stats, repZSlimit("blocks")
			}
			var bh [3]byte
			if e = read(bh[:]); e != nil {
				return stats, e
			}
			v := uint32(bh[0]) | uint32(bh[1])<<8 | uint32(bh[2])<<16
			last = v&1 == 1
			typ := repZSBlockType(v >> 1 & 3)
			size := int(v >> 3)
			if typ == 3 || size > bmax {
				return stats, repZScorrupt("block size")
			}
			clen := size
			if typ == repZSBlockRLE {
				clen = 1
			}
			cb = repZSfitBuf(cb, clen)
			if e = read(cb); e != nil {
				return stats, e
			}
			hist.reserve(bmax)
			start := len(hist.buf)
			switch typ {
			case repZSBlockRaw:
				hist.buf = append(hist.buf, cb...)
			case repZSBlockRLE:
				for range size {
					hist.buf = append(hist.buf, cb[0])
				}
			default:
				h, e := repZSscanBlock(&st, cb, bmax)
				if e != nil {
					return stats, e
				}
				literals += int64(h.lit.regen)
				seqs += int64(h.seq.n)
				if literals > lim.MaxLiterals || seqs > lim.MaxSequences {
					return stats, repZSlimit("literal or sequence budget")
				}
				lits, e := repZSdecodeLiterals(&h.lit, lb)
				if e != nil {
					return stats, e
				}
				if h.lit.mode != repZSlitRaw {
					lb = lits
				}
				var trip []repZSseqRec
				if h.seq.n > 0 {
					trip, _, e = repZSdecodeSeqs(&h.seq)
					if e != nil {
						return stats, e
					}
				}
				if e = hist.exec(trip, lits, &rep, bmax); e != nil {
					return stats, e
				}
			}
			out := hist.buf[start:]
			total += int64(len(out))
			if total > lim.MaxFrameDecoded || stats.written+int64(len(out)) > lim.MaxTotalDecoded {
				return stats, repZSlimit("decoded size")
			}
			if fh.hasFCS && total > int64(fh.fcs) {
				return stats, repZScorrupt("declared size")
			}
			if stats.read < 1<<40 && stats.written+int64(len(out)) > lim.MaxRatio*stats.read+repZSratioSlack {
				return stats, repZSlimit("expansion ratio")
			}
			sum.write(out)
			n, e := w.Write(out)
			if e != nil {
				return stats, e
			}
			if n != len(out) {
				return stats, io.ErrShortWrite
			}
			stats.written += int64(n)
			hist.total += int64(n)
			stats.peakHist = max(stats.peakHist, cap(hist.buf))
		}
		if fh.hasFCS && uint64(total) != fh.fcs {
			return stats, repZScorrupt("declared size")
		}
		if fh.checksum {
			var x [4]byte
			if e = read(x[:]); e != nil {
				return stats, e
			}
			if uint32(sum.sum()) != binary.LittleEndian.Uint32(x[:]) {
				return stats, repZScorrupt("checksum")
			}
		}
	}
}
func TestBacklogStreamingDecodeOnlyZstd2180(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	fixtures := []string{"/tmp/zs-base223/zeros3.go", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go", "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "/tmp/zs-resume/studies/2117/actual.h5"}
	for _, p := range fixtures {
		t.Run(filepath.Base(p), func(t *testing.T) {
			raw, e := os.ReadFile(p)
			must(e)
			raw = raw[:min(len(raw), 4<<20)]
			for _, level := range []string{"-1", "-9"} {
				comp := func(p []byte) []byte {
					c := exec.Command("zstd", "-q", level, "-c")
					c.Stdin = bytes.NewReader(p)
					b, e := c.Output()
					must(e)
					return b
				}
				for _, multi := range []bool{false, true} {
					var wire []byte
					if multi {
						wire = append(comp(raw[:len(raw)/2]), comp(raw[len(raw)/2:])...)
					} else {
						wire = comp(raw)
					}
					want := sha256.Sum256(raw)
					lim := repZSDefaultLimits()
					lim.MaxFrameDecoded = int64(len(raw))
					lim.MaxTotalDecoded = int64(len(raw))
					for pair := 0; pair < 3; pair++ {
						for _, candidate := range []bool{pair%2 == 1, pair%2 == 0} {
							h := sha256.New()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start := time.Now()
							var st zstdPlainStats2180
							if candidate {
								st, e = zstdPlain2180(bytes.NewReader(wire), h, lim)
								must(e)
								if st.written != int64(len(raw)) || st.read != int64(len(wire)) {
									t.Fatal("stream accounting", st)
								}
							} else {
								v, e := repZSParse(bytes.NewReader(wire), h, nil, repZSOptions{repZSLimits: lim, NoSeqModel: true})
								must(e)
								if v.Stats.PlainBytes != int64(len(raw)) {
									t.Fatal("stock length")
								}
							}
							wall := time.Since(start)
							runtime.ReadMemStats(&b)
							if !bytes.Equal(h.Sum(nil), want[:]) {
								t.Fatal("actual whole decode SHA")
							}
							t.Logf("actual level=%s multi=%t pair=%d candidate=%t wire=%d raw=%d wall=%v alloc=%d peak-history-cap=%d", level, multi, pair, candidate, len(wire), len(raw), wall, b.TotalAlloc-a.TotalAlloc, st.peakHist)
						}
					}
				}
			}
		})
	}
}
