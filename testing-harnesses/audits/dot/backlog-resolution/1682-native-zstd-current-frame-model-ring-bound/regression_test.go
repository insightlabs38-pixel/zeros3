package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type countedBody1682 struct {
	r io.ReaderAt
	n int64
}

func (c *countedBody1682) ReadAt(p []byte, off int64) (int, error) {
	n, e := c.r.ReadAt(p, off)
	c.n += int64(n)
	return n, e
}

func TestBacklogZstdRangeScope1682(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := os.Getenv("ZEROS3_1682_FIXTURES")
	raw, e := os.ReadFile(filepath.Join(dir, "multiframe.zst"))
	ok(e)
	plain, e := os.ReadFile(filepath.Join(dir, "multiframe.plain"))
	ok(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "fba518cf94d570e564964362446d7e264f2eca9e8199f8f86d3c19b927d7fa79" || fmt.Sprintf("%x", sha256.Sum256(plain)) != "bc9bc8fd2460e02b1afc39c7325207c6c0b2b1778b0d833ec1543bc4dd8381fb" {
		t.Fatal("actual streaming fixture identity")
	}

	for _, f := range []struct {
		name              string
		compressed, plain []byte
	}{{"streaming-multiframe", raw, plain}} {
		t.Run(f.name, func(t *testing.T) {
			rootdir := t.TempDir()
			plainSHA, rawSHA := sha256.Sum256(f.plain), sha256.Sum256(f.compressed)
			receiptDir := t.TempDir()
			s, e := OpenStore(rootdir)
			ok(e)
			ok(s.CreateBucket("proof"))
			_, e = s.PutObject("proof", "original", f.compressed, "", nil)
			ok(e)
			_, e = s.PutObject("proof", "plain", f.plain, "", nil)
			ok(e)
			_, man, e := s.HeadObject("proof", "original")
			ok(e)
			var roots []string
			var labels []string
			for _, explicit := range []bool{false, true} {
				canon := &repCanon{}
				begin := time.Now()
				rr, _, e := s.repConstructOpt(man, nil, nil, 0, true, nil, canon, explicit)
				if e != nil {
					canon.close()
					t.Logf("seek1655 family=%s explicit=%v not admitted: %v", f.name, explicit, e)
					continue
				}
				if canon.File == nil || canon.SHA != plainSHA || canon.Size != int64(len(f.plain)) {
					t.Fatal("actual canonical body")
				}
				wire, e := rr.marshal()
				ok(e)
				receipt := filepath.Join(receiptDir, fmt.Sprintf("root-%v", explicit))
				ok(os.WriteFile(receipt, wire, 0600))
				roots = append(roots, receipt)
				labels = append(labels, fmt.Sprint(explicit))
				t.Logf("seek1655 family=%s explicit=%v root_wire=%d build_proof_ns=%d", f.name, explicit, len(wire), time.Since(begin).Nanoseconds())
				canon.close()
			}
			if len(roots) == 0 {
				t.Fatal("neither bounded native builder admitted")
			}
			s.sealSegments()
			ok(s.Close())
			s, e = OpenStore(rootdir)
			ok(e)
			defer s.Close()
			_, orig, e := s.HeadObject("proof", "original")
			ok(e)
			if orig.ObjectSHA256 != fmt.Sprintf("%x", sha256.Sum256(f.compressed)) || orig.TotalLength != int64(len(f.compressed)) {
				t.Fatal("persisted original identity")
			}
			_, pm, e := s.HeadObject("proof", "plain")
			ok(e)
			for i, receipt := range roots {
				wire, e := os.ReadFile(receipt)
				ok(e)
				root, e := unmarshalRepRoot(wire)
				ok(e)
				checkFull := func() {
					sr := s.newRepSource(root.Descs, nil)
					defer sr.close()
					pr := s.newManifestReaderAt(pm)
					defer pr.close()
					env := &repEnv{Src: sr, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
						if id != plainSHA || size != int64(len(f.plain)) {
							return nil, fmt.Errorf("canonical identity")
						}
						return pr, nil
					}}
					n, sum, e := env.reconstruct(root.Rep, io.Discard)
					ok(e)
					if n != int64(len(f.compressed)) || sum != rawSHA {
						t.Fatal("persisted exact native proof")
					}
				}
				checkFull()
				// Separate parsed authenticated seeker from request-local source.
				// Both arms call the exact same underlying native decoder except
				// for candidate range scoping. Keep its table source live.
				ps := s.newRepSource(root.Descs, nil)
				pr := s.newManifestReaderAt(pm)
				pe := &repEnv{Src: ps, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
					if id != plainSHA || size != int64(len(f.plain)) {
						return nil, fmt.Errorf("identity")
					}
					return pr, nil
				}}
				pc, e := pe.open(root.Rep)
				ok(e)
				sk, e := repSeekerOf(pc)
				ok(e)
				z, yes := sk.(*zsSeek)
				if !yes {
					t.Fatal("native zstd seeker", sk)
				}
				type request struct {
					off, n int64
					kind   string
				}
				var firstFrameEnd int64
				var stockSlots, nativeSlots int64
				var modelFrames int
				if len(z.s.Frames) != 8 {
					t.Fatal("actual frame count", len(z.s.Frames))
				}
				c := pe.call(root.Rep, pc.Rep, 1, nil, nil)
				pw, e := c.plainWin(z.nTable, z.plain, c.codecTrace())
				ok(e)
				for i, g := range z.segs {
					if g.frame == 1 && firstFrameEnd == 0 {
						firstFrameEnd = g.off
					}
					if g.block != 0 {
						continue
					}
					if z.hdrs[g.frame].window != 8<<20 {
						t.Fatal("actual declared frame window")
					}
					before, e := z.enterStock1682(c, pw, g, i, len(z.segs))
					ok(e)
					after, e := z.enter(c, pw, g, i, len(z.segs))
					ok(e)
					if before.model != nil {
						if after.model == nil {
							t.Fatal("model lost")
						}
						modelFrames++
						stockSlots += int64(len(before.model.prev))
						nativeSlots += int64(len(after.model.prev))
						if len(after.model.prev) > len(before.model.prev) {
							t.Fatal("frame ring grew")
						}
					}
				}
				t.Logf("scope1682 explicit=%s frames=%d model_frames=%d stock_ring_slots=%d native_ring_slots=%d", labels[i], len(z.s.Frames), modelFrames, stockSlots, nativeSlots)
				if labels[i] == "false" && (modelFrames < 2 || nativeSlots >= stockSlots) {
					t.Fatal("actual ordinary cross-frame model ring signal")
				}
				if firstFrameEnd <= 0 {
					t.Fatal("first frame bound")
				}
				reqs := []request{{0, firstFrameEnd, "first-frame"}, {0, int64(len(f.compressed)) / 2, "cross-half"}, {0, int64(len(f.compressed)), "whole-cross-frame"}, {firstFrameEnd - 2048, 4096, "cross-boundary"}}

				for _, q := range reqs {
					if q.off < 0 || q.off+q.n > int64(len(f.compressed)) {
						continue
					}
					for trial, stock := range []bool{true, false, false, true} {
						sr := s.newRepSource(root.Descs, nil)
						br := s.newManifestReaderAt(pm)
						counted := &countedBody1682{r: br}
						env := &repEnv{Src: sr, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
							if id != plainSHA || size != int64(len(f.plain)) {
								return nil, fmt.Errorf("canonical identity")
							}
							return counted, nil
						}}
						call := env.call(root.Rep, pc.Rep, 1, nil, nil)
						var out bytes.Buffer
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start := time.Now()
						if stock {
							e = z.readRangeStock1682(call, q.off, q.n, &out)
						} else {
							e = z.readRange(call, q.off, q.n, &out)
						}
						ok(e)
						elapsed := time.Since(start)
						runtime.ReadMemStats(&after)
						if !bytes.Equal(out.Bytes(), f.compressed[q.off:q.off+q.n]) {
							t.Fatal("exact range", q, stock)
						}
						t.Logf("scope1682 family=%s explicit=%s kind=%s off=%d n=%d trial=%d stock=%v ns=%d alloc=%d plain=%d units=%d out=%d", f.name, labels[i], q.kind, q.off, q.n, trial, stock, elapsed.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, counted.n, sr.codec.Units, sr.codec.OutBytes)
						sr.close()
						br.close()
					}
				}
				ps.close()
				pr.close()
			}
			deep, e := s.Verify(true)
			ok(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
		})
	}
}
