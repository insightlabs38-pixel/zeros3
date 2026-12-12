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
	"syscall"
	"testing"
)

func ma1882Sum(t *testing.T, path string) [32]byte {
	f, e := os.Open(path)
	mustOK(t, e)
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	mustOK(t, e)
	return [32]byte(h.Sum(nil))
}
func ma1882CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA1882VerifyParityCapture(t *testing.T) {
	source, e := os.ReadFile(os.Getenv("LR596_CORPUS"))
	mustOK(t, e)
	if len(source) < 1<<20 {
		t.Fatal("absent source fixture")
	}
	defer func() { ma1882Mode = 0 }()
	for _, shape := range []struct {
		label string
		size  int64
		count int
	}{
		{"two-stripe", 9 << 20, 37}, {"many-stripe", 33 << 20, 133},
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
			want := ma1882Sum(t, stage)
			var parityDigest [32]byte
			seen := false
			for rep := range 4 {
				for step := range 3 {
					mode := (step + rep) % 3
					t.Run(fmt.Sprintf("rep=%d/mode=%d", rep, mode), func(t *testing.T) {
						dir := t.TempDir()
						parity := filepath.Join(dir, "sidecar")
						restored := filepath.Join(dir, "restored")
						ma1882Mode = mode
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						c0 := ma1882CPU(t)
						made, e := ma1882Make(stage, parity)
						mustOK(t, e)
						eCPU := ma1882CPU(t) - c0
						runtime.ReadMemStats(&z)
						eAlloc := z.TotalAlloc - a.TotalAlloc
						x := ma1882Sum(t, parity)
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
						c0 = ma1882CPU(t)
						got, e := restorePackParity(stage, parity, restored)
						mustOK(t, e)
						rCPU := ma1882CPU(t) - c0
						runtime.ReadMemStats(&z)
						if got.PackID != made.PackID || got.PackSHA256 != made.PackSHA256 || got.RestoredBlocks != 0 || ma1882Sum(t, restored) != want {
							t.Fatal("restored native pack did not match")
						}
						t.Logf("MA1882 row shape=%s rep=%d mode=%d bytes=%d sidecar_bytes=%d encode_alloc=%d restore_alloc=%d encode_cpu_ns=%d restore_cpu_ns=%d sha=%x", shape.label, rep, mode, shape.size, made.SidecarBytes, eAlloc, z.TotalAlloc-a.TotalAlloc, eCPU, rCPU, x)
					})
				}
			}
		})
	}
}

var ma1882Mode int

// ma1882Make is a test-only local-file experiment. The complete physical
// verifier still validates headers, decoded payloads, and the body digest.
// The independent encoder still validates the body digest and emits the
// original format. Neither can publish before both return success.
func ma1882Make(pack, sidecar string) (packParityReport, error) {
	if ma1882Mode == 0 {
		return makePackParity(pack, sidecar)
	}
	info, _, err := statPackFile(pack)
	if err != nil {
		return packParityReport{}, err
	}
	return stagePackParityOutput(sidecar, func(dst *os.File) (packParityReport, error) {
		if ma1882Mode == 2 {
			return ma1882Fused(pack, info, dst)
		}
		r, w := io.Pipe()
		done := make(chan error, 1)
		go func() {
			verified, _, err := ma1882VerifyPackWithCapture(pack, nil, nil, false, w)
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

// ma1882Capture consumes the verifier's exact body and footer stream.
// XOR and member SHA-256 work directly on incoming spans, not a second
// source pass or a buffered copy. The verifier still computes the body
// hash and checks every decoded record against the exact layout.
type ma1882Capture struct {
	out                  io.Writer
	full, member         hash.Hash
	parity               []byte
	checksums            [packParityMembers * sha256.Size]byte
	used                 int
	size, left, position int64
}

func (c *ma1882Capture) Write(p []byte) (int, error) {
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
			c.member.Sum(c.checksums[:c.used])
			c.used += sha256.Size
			c.member.Reset()
			c.position = 0
			if c.used == len(c.checksums) || c.left == 0 {
				if _, err := c.out.Write(c.checksums[:c.used]); err != nil {
					return n - len(p), err
				}
				span := min(packParityStripe, c.size-(c.size-c.left-1)/packParityStripe*packParityStripe)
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

func ma1882Fused(pack string, info packInfo, dst io.Writer) (packParityReport, error) {
	var empty packParityReport
	side := sha256.New()
	out := io.MultiWriter(dst, side)
	c := &ma1882Capture{out: out, full: sha256.New(), member: sha256.New(), parity: make([]byte, min(info.size, packParityBlock)), size: info.size, left: info.size}
	header := binary.LittleEndian.AppendUint64([]byte(packParityMagic), uint64(info.size))
	if _, err := out.Write(header); err != nil {
		return empty, err
	}
	verified, _, err := ma1882VerifyPackWithCapture(pack, nil, nil, false, c)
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
