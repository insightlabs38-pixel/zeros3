package main

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"runtime"
)

func (s *Store) ingestStreamBase273(r io.Reader, withMD5 bool, opt ingestOptions) (ingestResult, error) {
	if opt.size >= ingestAblate.pipeMin() && !ingestAblate.noPipe && runtime.GOMAXPROCS(0) > 1 {
		// Concurrent ingests already keep the cores busy, and a pipeline then
		// only adds hand-off cost: beyond a few at once, run serially.
		if release, ok := acquirePipeSlot(); ok {
			defer release()
			return s.ingestPipelined(r, withMD5, opt)
		}
	}
	c := newCDCChunker(r)
	defer c.release()
	res := ingestResult{chunks: []chunkRef{}}
	objSum := sha256.New()
	var etagSum hash.Hash
	if withMD5 {
		etagSum = md5.New() //nolint:gosec // S3-compatible single-part ETag, not a security use of MD5.
	}
	var sink chunkSink
	switch {
	case s.segFor(opt):
		sink = s.newSegSink()
	case s.packFor(opt):
		pack := s.newPackSink(opt.size)
		pack.hold = opt.expected != nil
		sink = pack
	default:
		sink = looseSink{s.newCASBatch()}
	}
	overlapped := false
	defer func() {
		if !overlapped {
			sink.Abort()
		}
	}()
	for {
		chunk, err := c.nextView()
		if err == io.EOF {
			break
		}
		if err != nil {
			return ingestResult{}, fmt.Errorf("chunking failed: %w", err)
		}
		fireTestHook(hookBeforeChunkWrite)
		sum, verified := [32]byte{}, false
		if opt.known != nil {
			sum, verified = opt.known(res.size, int64(len(chunk)))
		}
		if !verified {
			sum = sha256.Sum256(chunk)
		}
		if !verified || !s.knownPresent(sum, len(chunk)) {
			if err := sink.Put(sum, chunk); err != nil {
				return ingestResult{}, fmt.Errorf("cas write failed: %w", err)
			}
		}
		res.chunks = append(res.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(chunk))})
		res.size += int64(len(chunk))
		objSum.Write(chunk)
		if etagSum != nil {
			etagSum.Write(chunk)
		}
	}
	objSum.Sum(res.objSHA256[:0])
	if opt.expected != nil && (res.size != opt.expected.Size || res.objSHA256 != opt.expected.SHA) {
		return ingestResult{}, errAuthMismatch
	}
	if etagSum != nil {
		etagSum.Sum(res.etagMD5[:0])
	}
	if ss, ok := sink.(*segSink); ok && opt.overlapFlush && !pubAblate.noOverlap {
		// Nothing has been written yet: the manifest commit adds its record to
		// the same segment commit (one fsync for chunks and manifest).
		overlapped = true
		res.seg = ss
		res.finish = ss.Flush
		return res, nil
	}
	if ls, ok := sink.(looseSink); ok && opt.overlapFlush && !pubAblate.noOverlap {
		overlapped = true
		type flushResult struct {
			err error
			pan any
		}
		done := make(chan flushResult, 1)
		go func() {
			var fr flushResult
			defer func() {
				if p := recover(); p != nil {
					fr.pan = p
				}
				done <- fr
			}()
			if err := ls.Flush(); err != nil {
				ls.Abort()
				fr.err = fmt.Errorf("cas write failed: %w", err)
				return
			}
			fireTestHook(hookAfterChunksPublished)
		}()
		res.finish = func() error {
			fr := <-done
			if fr.pan != nil {
				panic(fr.pan)
			}
			return fr.err
		}
		return res, nil
	}
	if err := sink.Flush(); err != nil {
		return ingestResult{}, fmt.Errorf("cas write failed: %w", err)
	}
	fireTestHook(hookAfterChunksPublished)
	return res, nil
}
