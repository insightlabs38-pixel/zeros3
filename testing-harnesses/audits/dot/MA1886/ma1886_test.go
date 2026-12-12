//go:build linux

package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma1886Sum(t *testing.T, path string) [32]byte {
	f, e := os.Open(path)
	mustOK(t, e)
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	mustOK(t, e)
	return [32]byte(h.Sum(nil))
}
func ma1886CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA1886CaptureHoldout(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if len(source) < 1<<20 {
		t.Fatal("absent source fixture")
	}
	defer func() { ma1886Mode = 0 }()
	for _, shape := range []struct {
		label string
		size  int64
		count int
	}{
		{"footer-cross", (1 << 20) + 17, 5}, {"archive", (96 << 20) + 199, 385},
	} {
		t.Run(shape.label, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			mustOK(t, e)
			defer s.Close()
			b, e := s.newPackBuilder(tierHot, nil, shape.count)
			mustOK(t, e)
			remain := shape.size - int64(packHeaderSize+packFooterSize) - int64(shape.count)*s.newPackRecordBytes()
			for i := range shape.count {
				needed := min(int64(maxPackedChunkBytes), remain-int64(shape.count-1-i)*8)
				if needed < 8 {
					t.Fatal("invalid fixture size", shape, needed)
				}
				p := make([]byte, needed)
				off := (i * 79013) % (len(source) - len(p))
				copy(p, source[off:off+len(p)])
				binary.LittleEndian.PutUint64(p[:8], uint64(i))
				b.Add(sha256.Sum256(p), p)
				remain -= needed
			}
			if remain != 0 {
				t.Fatal("unexpected remainder")
			}
			stage, _, e := b.Finish()
			mustOK(t, e)
			defer os.Remove(stage)
			info, e := os.Stat(stage)
			mustOK(t, e)
			if info.Size() != shape.size {
				t.Fatal("wrong exact pack bytes", shape, info.Size())
			}
			want := ma1886Sum(t, stage)
			var parityDigest [32]byte
			seen := false
			for rep := range 8 {
				for step := range 2 {
					mode := ((step + rep/2) % 2) * 2
					cold := rep%2 == 1
					t.Run(fmt.Sprintf("rep=%d/mode=%d", rep, mode), func(t *testing.T) {
						dir := t.TempDir()
						parity := filepath.Join(dir, "sidecar")
						restored := filepath.Join(dir, "restored")
						ma1886Mode = mode
						if cold {
							f, e := os.Open(stage)
							mustOK(t, e)
							mustOK(t, f.Sync())
							_, _, code := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
							mustOK(t, f.Close())
							if code != 0 {
								t.Fatal("fadvise", code)
							}
						} else if ma1886Sum(t, stage) != want {
							t.Fatal("warm control pack changed")
						}
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						p0, l0 := ma1886IO(t)
						c0 := ma1886CPU(t)
						begin := time.Now()
						made, e := ma1886Make(stage, parity)
						mustOK(t, e)
						eWall := time.Since(begin).Nanoseconds()
						eCPU := ma1886CPU(t) - c0
						p1, l1 := ma1886IO(t)
						runtime.ReadMemStats(&z)
						eAlloc := z.TotalAlloc - a.TotalAlloc
						x := ma1886Sum(t, parity)
						if !seen {
							parityDigest = x
							seen = true
						} else if x != parityDigest {
							t.Fatal("sidecar bytes differed")
						}
						if made.PackID != fmt.Sprintf("%x", b.sum) || made.PackSHA256 != fmt.Sprintf("%x", want) || made.SidecarBytes != packParitySize(shape.size) {
							t.Fatal("sidecar receipt differed")
						}
						runtime.GC()
						runtime.ReadMemStats(&a)
						c0 = ma1886CPU(t)
						got, e := restorePackParity(stage, parity, restored)
						mustOK(t, e)
						rCPU := ma1886CPU(t) - c0
						runtime.ReadMemStats(&z)
						if got.PackID != made.PackID || got.PackSHA256 != made.PackSHA256 || got.RestoredBlocks != 0 || ma1886Sum(t, restored) != want {
							t.Fatal("restored native pack did not match")
						}
						t.Logf("MA1886 row shape=%s rep=%d mode=%d bytes=%d sidecar_bytes=%d encode_alloc=%d restore_alloc=%d encode_cpu_ns=%d restore_cpu_ns=%d cold=%t encode_wall_ns=%d process_read_bytes=%d logical_read_bytes=%d sha=%x", shape.label, rep, mode, shape.size, made.SidecarBytes, eAlloc, z.TotalAlloc-a.TotalAlloc, eCPU, rCPU, cold, eWall, p1-p0, l1-l0, x)
					})
				}
			}
		})
	}
}

var ma1886Mode int

// ma1886Make is a test-only local-file experiment. The complete physical
// verifier still validates headers, decoded payloads, and the body digest.
// The independent encoder still validates the body digest and emits the
// original format. Neither can publish before both return success.
func ma1886Make(pack, sidecar string) (packParityReport, error) {
	if ma1886Mode == 0 {
		return makePackParity(pack, sidecar)
	}
	info, _, err := statPackFile(pack)
	if err != nil {
		return packParityReport{}, err
	}
	return stagePackParityOutput(sidecar, func(dst *os.File) (packParityReport, error) {
		if ma1886Mode == 2 {
			return ma1886Fused(pack, info, dst)
		}
		r, w := io.Pipe()
		done := make(chan error, 1)
		go func() {
			verified, _, err := ma1886VerifyPackWithCapture(pack, nil, nil, false, w)
			if err == nil && (verified.id != info.id || verified.size != info.size) {
				err = fmt.Errorf("test input changed during capture")
			}
			w.CloseWithError(err)
			done <- err
		}()
		report, err := encodePackParity(r, info.size, info.id, dst)
		r.CloseWithError(err)
		verifyErr := <-done
		if err != nil {
			return report, err
		}
		return report, verifyErr
	}, false)
}

// ma1886Capture consumes the verifier's exact body and footer stream.
// XOR and member SHA-256 work directly on incoming spans, not a second
// source pass or a buffered copy. The verifier still computes the body
// hash and checks every decoded record against the exact layout.
type ma1886Capture struct {
	out                               io.Writer
	full, member                      hash.Hash
	parity                            []byte
	checksums                         [packParityMembers * sha256.Size]byte
	used                              int
	size, left, position, stripeStart int64
}

func (c *ma1886Capture) Write(p []byte) (int, error) {
	if int64(len(p)) > c.left {
		return 0, fmt.Errorf("test parity capture beyond declared pack length")
	}
	n := len(p)
	c.full.Write(p)
	for len(p) > 0 {
		part := min(int64(len(p)), packParityBlock-c.position)
		off := c.position
		chunk := p[:part]
		c.member.Write(chunk)
		xor := c.parity[off : off+part]
		subtle.XORBytes(xor, xor, chunk)
		c.position += part
		c.left -= part
		p = p[part:]
		if c.position == packParityBlock || c.left == 0 {
			c.used = len(c.member.Sum(c.checksums[:c.used]))
			c.member.Reset()
			c.position = 0
			if c.used == len(c.checksums) || c.left == 0 {
				if _, err := c.out.Write(c.checksums[:c.used]); err != nil {
					return n - len(p), err
				}
				span := min(packParityStripe, c.size-c.stripeStart)
				c.stripeStart += span
				if _, err := c.out.Write(c.parity[:min(span, packParityBlock)]); err != nil {
					return n - len(p), err
				}
				clear(c.parity)
				c.used = 0
			}
		}
	}
	return n, nil
}

func ma1886Fused(pack string, info packInfo, dst io.Writer) (packParityReport, error) {
	var empty packParityReport
	side := sha256.New()
	out := io.MultiWriter(dst, side)
	c := &ma1886Capture{out: out, full: sha256.New(), member: sha256.New(), parity: make([]byte, min(info.size, packParityBlock)), size: info.size, left: info.size}
	header := binary.LittleEndian.AppendUint64([]byte(packParityMagic), uint64(info.size))
	if _, err := out.Write(header); err != nil {
		return empty, err
	}
	verified, _, err := ma1886VerifyPackWithCapture(pack, nil, nil, false, c)
	if err != nil {
		return empty, err
	}
	if verified.id != info.id || verified.size != info.size || c.left != 0 || c.used != 0 {
		return empty, fmt.Errorf("test parity capture differs from verified input")
	}
	digest := c.full.Sum(nil)
	if _, err := out.Write(digest); err != nil {
		return empty, err
	}
	if _, err := dst.Write(side.Sum(nil)); err != nil {
		return empty, err
	}
	return packParityReport{PackBytes: info.size, SidecarBytes: packParitySize(info.size), PackSHA256: fmt.Sprintf("%x", digest), PackID: info.id}, nil
}

func ma1886IO(t *testing.T) (disk, logical int64) {
	b, e := os.ReadFile("/proc/self/io")
	mustOK(t, e)
	for _, l := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(l, ":")
		if !ok || (k != "read_bytes" && k != "rchar") {
			continue
		}
		n, e := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		mustOK(t, e)
		if k == "read_bytes" {
			disk = n
		} else {
			logical = n
		}
	}
	return
}
