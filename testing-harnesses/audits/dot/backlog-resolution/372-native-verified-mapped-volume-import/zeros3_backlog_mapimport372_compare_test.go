package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func (s *Store) volumeImportMapped372Plain(image io.ReaderAt, size int64, g VolumeGeometry, hints []VolumeObjectExtent) (res VolumeMappedImport, err error) {
	if size <= 0 || size > volMaxSize {
		return res, fmt.Errorf("volume: size %d is outside 1..%d bytes", size, volMaxSize)
	}
	last := int64(0)
	for _, h := range hints {
		if h.ImageOffset < last || h.ImageOffset > size || h.Length <= 0 || h.Length > size-h.ImageOffset ||
			h.ObjectOffset < 0 || h.ObjectOffset > math.MaxInt64-h.Length {
			return res, fmt.Errorf("%w: invalid or overlapping image extent", errVolumeRange)
		}
		last = h.ImageOffset + h.Length
	}
	defer s.beginOp()()
	w, err := s.volumeCreateWriter(size, g)
	if err != nil {
		return res, err
	}
	defer w.Close()
	geo := w.view.geo
	bs := geo.block()
	buf := make([]byte, max(1<<20, cdcMaxChunkSize))
	at := int64(0)
	read := func(p []byte, off int64) error {
		n, e := image.ReadAt(p, off)
		if n != len(p) {
			if e == nil || e == io.EOF {
				e = io.ErrUnexpectedEOF
			}
		} else if e == io.EOF {
			e = nil
		}
		if e != nil {
			return fmt.Errorf("volume import: reading at %d of %d: %w", off, size, e)
		}
		return nil
	}
	copyGap := func(to int64) error {
		if to < at {
			return fmt.Errorf("%w: overlapping mapped blocks", errVolumeRange)
		}
		for at < to {
			p := buf[:min(int64(len(buf)), to-at)]
			if e := read(p, at); e != nil {
				return e
			}
			if _, e := w.WriteAt(p, at); e != nil {
				return e
			}
			at += int64(len(p))
		}
		return nil
	}
	var bucket, key string
	var sm *servedManifest
	cached := false
	for _, h := range hints {
		if !cached || bucket != h.Bucket || key != h.Key {
			cached, bucket, key, sm = true, h.Bucket, h.Key, nil
			obj, e := s.lookupObject(bucket, key)
			if errors.Is(e, errNoSuchBucket) || errors.Is(e, errNoSuchKey) {
				continue
			}
			if e != nil {
				return res, e
			}
			man, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
			if e != nil {
				return res, e
			}
			sm, e = newServedManifest(man, obj.manifestSHA256)
			if e != nil {
				return res, e
			}
		}
		if sm == nil {
			continue
		}
		end := min(h.ObjectOffset+h.Length, sm.man.TotalLength)
		for i := sm.locate(h.ObjectOffset); i < sm.chunkCount(); i++ {
			lo, hi := sm.start(i), sm.start(i+1)
			if lo >= end {
				break
			}
			a, b := max(lo, h.ObjectOffset), min(hi, end)
			if a >= b || hi-lo > cdcMaxChunkSize {
				continue
			}
			p0, p1 := h.ImageOffset+(a-h.ObjectOffset), h.ImageOffset+(b-h.ObjectOffset)
			b0, b1 := geo.blocks(p0), uint64(p1)>>geo.blockLog
			if b0 >= b1 {
				continue
			}
			sum := sm.sum(i)
			if !s.knownPresent(sum, int(hi-lo)) {
				continue
			}
			raw, e := s.casRead(sum)
			if e != nil {
				return res, e
			}
			if int64(len(raw)) != hi-lo {
				return res, fmt.Errorf("%w: object chunk length", errVolumeRoot)
			}
			pos, n := int64(b0)*bs, int64(b1-b0)*bs
			off := pos - h.ImageOffset + h.ObjectOffset - lo
			if e = copyGap(pos); e != nil {
				return res, e
			}
			p := buf[:n]
			if e = read(p, pos); e != nil {
				return res, e
			}
			res.ComparedBytes += n
			if bytes.Equal(p, raw[off:off+n]) {
				row := volRow{start: b0, n: b1 - b0, kind: volData, sum: sum, clen: uint32(hi - lo), off: uint32(off), log: geo.blockLog}
				if sum == volZeroChunk() && hi-lo == cdcMaxChunkSize {
					row = volRow{start: b0, n: b1 - b0, kind: volZero}
				}
				w.mu.Lock()
				e = w.splice(row)
				w.mu.Unlock()
				if e != nil {
					return res, e
				}
				res.MappedBytes += n
				res.MappedRows++
			} else if _, e = w.WriteAt(p, pos); e != nil {
				return res, e
			}
			at = pos + n
		}
	}
	if err = copyGap(size); err != nil {
		return res, err
	}
	if res.Root, err = w.Commit(); err != nil {
		return res, err
	}
	res.CopiedBytes = size - res.MappedBytes
	return res, nil
}

func TestBacklogMappedImport372ProofHandles(t *testing.T) {
	root := filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ext94")
	for _, tag := range []string{"A", "B"} {
		img, files, ext := en370Load(t, root, tag)
		tree := filepath.Join(root, "tree"+tag)
		want := sha256.Sum256(img)
		hints := make([]VolumeObjectExtent, len(ext))
		for i, x := range ext {
			hints[i] = VolumeObjectExtent{Bucket: "files", Key: x.file, ImageOffset: x.phys, ObjectOffset: x.off, Length: x.size}
		}
		for rep := range 3 {
			for _, handles := range []bool{rep%2 != 0, rep%2 == 0} {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				en370Seed(t, s, tree, files)
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				start := time.Now()
				var res VolumeMappedImport
				if handles {
					res, e = s.VolumeImportMapped(bytes.NewReader(img), int64(len(img)), VolumeGeometry{Block: 4096, Fanout: 64}, hints)
				} else {
					res, e = s.volumeImportMapped372Plain(bytes.NewReader(img), int64(len(img)), VolumeGeometry{Block: 4096, Fanout: 64}, hints)
				}
				wall := time.Since(start)
				runtime.ReadMemStats(&m1)
				if e != nil || res.Root == nil {
					t.Fatal(e)
				}
				sum, _, e := s.VolumeDigest(res.Root.Volume, res.Root.Gen)
				if e != nil || sum != want {
					t.Fatal("exact proof comparison", e)
				}
				t.Logf("image=%s rotation=%d handles=%v mapped=%d wall=%s alloc=%d", tag, rep, handles, res.MappedBytes, wall, m1.TotalAlloc-m0.TotalAlloc)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				if e = os.RemoveAll(dir); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
}
