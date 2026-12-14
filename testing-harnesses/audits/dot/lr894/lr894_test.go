package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"runtime"
	"testing"
	"time"
)

type lr894Proof struct {
	sha    [32]byte
	reader authBody
	ctx    *authCtx
	h      hash.Hash
	off    int64
	err    error
}

func lr894ID(s string) ([32]byte, error) { return decodeHexSHA256(s) }

// Sequential within this test-only pass. Each proof owns an independent
// cryptographic hash and context, but all use the same transient read buffer.
func lr894Stripe(s *Store, list []string, cap int64, width int) ([]error, int64) {
	pool := newAuthPiecePool(cap)
	scratch := make([]byte, xdPieceSize)
	errs := make([]error, len(list))
	for first := 0; first < len(list); first += width {
		block := make([]lr894Proof, min(width, len(list)-first))
		for i := range block {
			p := &block[i]
			p.sha, p.err = lr894ID(list[first+i])
			if p.err != nil {
				continue
			}
			p.ctx = s.newAuthScanCtx()
			p.ctx.vp, p.ctx.fp = pool, pool
			p.ctx.pieceCap = xdPieceSize
			p.reader, _, p.err = p.ctx.body(p.sha, 0, 1)
			if p.err != nil {
				continue
			}
			if _, ok := p.reader.(*authPinBody); !ok {
				p.err = fmt.Errorf("non-pin in stripe fixture")
				continue
			}
			p.h = sha256.New()
		}
		for {
			progress := false
			for i := range block {
				p := &block[i]
				if p.err != nil || p.off >= p.reader.Size() {
					continue
				}
				progress = true
				want := int(min(int64(len(scratch)), p.reader.Size()-p.off))
				n, e := p.reader.ReadAt(scratch[:want], p.off)
				if n == want {
					e = nil
				}
				if n == 0 && e == nil {
					e = io.ErrNoProgress
				}
				_, _ = p.h.Write(scratch[:n])
				p.off += int64(n)
				p.err = e
			}
			if !progress {
				break
			}
		}
		for i := range block {
			p := &block[i]
			if p.err == nil && (p.off != p.reader.Size() || [32]byte(p.h.Sum(nil)) != p.sha) {
				p.err = errAuthMismatch
			}
			errs[first+i] = p.err
			if p.ctx != nil {
				p.ctx.close()
			}
		}
	}
	return errs, pool.peak
}

func lr894Ordinary(s *Store, list []string, cap int64) ([]error, int64) {
	p := newAuthPiecePool(cap)
	errs := make([]error, len(list))
	buf := make([]byte, authReadPiece)
	for i, hx := range list {
		sha, e := lr894ID(hx)
		if e != nil {
			errs[i] = e
			continue
		}
		c := s.newAuthScanCtx()
		c.vp, c.fp = p, p
		c.pieceCap = authScanPieceBytes
		errs[i] = s.verifyBodyIn(c, sha, buf)
		c.close()
	}
	return errs, p.peak
}

func lr894Fixture(t *testing.T, form string) (*Store, []string) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	t.Cleanup(func() { s.Close() })
	var hashes []string
	for j := range 8 {
		body := make([]byte, 16*xdPieceSize+4096)
		for i := range 16 {
			k := i
			if form == "disjoint" {
				k = i + 16*j
			}
			if form == "shifted" {
				k = (i + j) % 16
			}
			if form == "reverse" && j%2 != 0 {
				k = 15 - i
			}
			b := body[i*xdPieceSize : (i+1)*xdPieceSize]
			for off := 0; off < len(b); off += 8 {
				binary.LittleEndian.PutUint64(b[off:], uint64(k)*0x9e3779b97f4a7c15+uint64(off))
			}
		}
		copy(body[16*xdPieceSize:], bytes.Repeat([]byte{byte(j + 1)}, 4096))
		h := sha256.Sum256(body)
		if form == "damaged" && j == 5 {
			body[len(body)-1] ^= 1
		}
		pieces, e := s.authWritePieces(context.Background(), body)
		mustOK(t, e)
		mustOK(t, s.authPublish(&authRecord{Form: authFormPin, Gen: 1, SHA: h, Size: int64(len(body)), Pieces: pieces}))
		hashes = append(hashes, hex.EncodeToString(h[:]))
		if form == "damaged" && j == 2 {
			authDropRecord(t, s, h)
			s.authInvalidate()
		}
	}
	return s, hashes
}

func TestLR894PieceStripedCompleteProof(t *testing.T) {
	for _, shape := range []string{"shared", "disjoint", "shifted", "reverse", "damaged"} {
		t.Run(shape, func(t *testing.T) {
			s, list := lr894Fixture(t, shape)
			for _, budget := range []int64{128 << 10, 1 << 20} {
				var ref []error
				for _, width := range []int{0, 1, 2, 4, 8, 0} {
					var reads, claimed int64 // both passes are sequential
					ma3264BeforePieceStorage = func(_ *authCtx, p authPiece) { reads++; claimed += p.Len }
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var out []error
					var peak int64
					if width == 0 {
						out, peak = lr894Ordinary(s, list, budget)
					} else {
						out, peak = lr894Stripe(s, list, budget, width)
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&z)
					ma3264BeforePieceStorage = nil
					if peak > budget || len(out) != len(list) {
						t.Fatal("proof pool/coverage invariant", peak, len(out))
					}
					if ref == nil {
						ref = out
					}
					good := 0
					for i, e := range out {
						if e == nil {
							good++
						}
						if (e == nil) != (ref[i] == nil) || fmt.Sprint(e) != fmt.Sprint(ref[i]) {
							t.Fatalf("shape=%s width=%d index=%d changed diagnosis: %v / %v", shape, width, i, e, ref[i])
						}
					}
					if shape == "damaged" {
						if good != 6 || !errors.Is(out[2], errAuthMissing) || !errors.Is(out[5], errAuthMismatch) {
							t.Fatal("bad adverse fixture", out)
						}
					} else if good != 8 {
						t.Fatal("bad healthy fixture", out)
					}
					t.Logf("LR894 exact shape=%s cap=%d width=%d verified=%d reads=%d bytes=%d pool_peak=%d elapsed_ns=%d alloc=%d",
						shape, budget, width, good, reads, claimed, peak, elapsed.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
