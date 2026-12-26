package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"io"
)

func (s *Store) stockVolumeVerifiedChanges1814(ctx context.Context, vol string, from, gen uint64, limit int) (res VolumeVerifiedDiff, err error) {
	if from == 0 || limit < 0 {
		return res, fmt.Errorf("%w: verified changes need a source generation and nonnegative limit", errVolumeArgument)
	}
	if err = ctx.Err(); err != nil {
		return res, err
	}
	a, e := s.VolumeOpenReader(vol, from)
	if e != nil {
		return res, e
	}
	defer a.Close()
	b, e := s.VolumeOpenReader(vol, gen)
	if e != nil {
		return res, e
	}
	defer b.Close()
	defer s.beginRead()()
	if a.root.geo != b.root.geo {
		return res, errVolumeConflict
	}
	res = VolumeVerifiedDiff{Volume: vol, From: a.root.Gen, To: b.root.Gen, FromCommitment: hex.EncodeToString(a.root.commit[:]), ToCommitment: hex.EncodeToString(b.root.commit[:]), FromBytes: a.root.Size, ToBytes: b.root.Size, NoteChanged: !bytes.Equal(a.root.Note, b.root.Note)}
	block := a.root.geo.block()
	end := max(a.root.Size, b.root.Size)
	common := min(a.root.Size, b.root.Size)
	bufA, bufB := make([]byte, block), make([]byte, block)
	data, alloc := verifiedRangeCount{limit: limit}, verifiedRangeCount{limit: limit}
	kind := func(r *VolumeReader, off int64) (uint8, error) {
		if off >= r.root.Size {
			return 255, nil
		}
		x, e := r.view.lookup(uint64(off) >> r.root.geo.blockLog)
		return x.kind, e
	}
	read := func(r *VolumeReader, v []byte, k uint8, off int64) error {
		clear(v)
		if k != volData {
			return nil
		}
		n, e := r.ReadAt(v, off)
		if e != nil && e != io.EOF {
			return e
		}
		if n != len(v) {
			return io.ErrUnexpectedEOF
		}
		res.ReadDataBytes += int64(n)
		return nil
	}
	var cursor int64
	last := int64(-1)
	for {
		page, next, e := s.VolumeChanges(vol, a.root.Gen, b.root.Gen, cursor, 1024)
		if e != nil {
			return res, e
		}
		for _, r := range page {
			res.MappingCandidateBytes += r.Len
			for off := r.Off / block * block; off < r.Off+r.Len; off += block {
				if e = ctx.Err(); e != nil {
					return res, e
				}
				if off <= last {
					continue
				}
				last = off
				n := min(block, end-off)
				if n <= 0 {
					continue
				}
				cn := max(0, min(n, common-off))
				if cn > 0 {
					ka, e := kind(a, off)
					if e != nil {
						return res, e
					}
					kb, e := kind(b, off)
					if e != nil {
						return res, e
					}
					if ka != kb {
						alloc.add(off, off+cn)
					}
					if e = read(a, bufA[:cn], ka, off); e != nil {
						return res, e
					}
					if e = read(b, bufB[:cn], kb, off); e != nil {
						return res, e
					}
					if !bytes.Equal(bufA[:cn], bufB[:cn]) {
						data.add(off, off+cn)
						for i := int64(0); i < cn; i++ {
							if bufA[i] != bufB[i] {
								res.DifferentBytes++
							}
						}
					}
				}
				if n > cn {
					data.add(off+cn, off+n)
					alloc.add(off+cn, off+n)
					res.DifferentBytes += n - cn
				}
			}
		}
		if next == 0 {
			break
		}
		if next <= cursor {
			return res, fmt.Errorf("volume: verified changes cursor did not advance")
		}
		cursor = next
	}
	data.flush()
	alloc.flush()
	res.Data, res.Allocation = data.out, alloc.out
	return res, nil
}
