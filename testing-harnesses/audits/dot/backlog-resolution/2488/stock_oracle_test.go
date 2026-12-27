package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
)

type emitCensus2488 struct {
	calls, duplicates, putCalls     int
	bytes, duplicateBytes, putBytes int64
}

func (b *repBuilder) encodeStructured2488(src io.ReaderAt, size int64, k repKind, st *emitCensus2488) (*repObject, error) {
	if size < 0 || size > repMaxInspect {
		return nil, errRepLimit
	}
	var zstdWork, zstdFrames, headerWork int64
	target := 4 << 10
	if size >= 256<<20 {
		target = 32 << 10
	} // bound large-file group metadata
	sizes := map[[32]byte]int64{}
	emit := func(_ string, id [32]byte, data []byte) error {
		st.calls++
		st.bytes += int64(len(data))
		if len(data) > 32<<20 || len(sizes) >= 1<<18 {
			return errRepLimit
		}
		if _, ok := sizes[id]; ok {
			st.duplicates++
			st.duplicateBytes += int64(len(data))
			return nil
		}
		if sha256.Sum256(data) != id {
			return errRepCorrupt
		}
		st.putCalls++
		st.putBytes += int64(len(data))
		got, err := b.putBlob(data)
		if err != nil {
			return err
		}
		if got != id {
			return errRepCorrupt
		}
		sizes[id] = int64(len(data))
		return nil
	}
	var rec []byte
	var ids [][32]byte
	if k == repKindSST {
		lim := repStructuredSSTLimits()
		lim.Hard = b.s.rep.hardCodecs.Load()
		t, err := repSSOpen(src, size, lim)
		if err != nil {
			return nil, err
		}
		if t.Footer.Family == repSSFamilyLegacy {
			return nil, errRepUnsupported
		}
		if err = t.Reject(); err != nil {
			return nil, err
		}
		if err = b.budget.inspect(size - t.DataEnd); err != nil {
			return nil, err
		}
		for _, h := range t.Blocks {
			rb, e := repSSReadBlock(src, size, h, t.Footer.Checksum, true, lim)
			if e != nil {
				return nil, e
			}
			n := int64(len(rb.Payload))
			switch rb.Comp() {
			case repSSCompNone:
			case repSSCompSnappy, repSSCompZstd, repSSCompLZ4, repSSCompLZ4HC:
				if (rb.Comp() == repSSCompLZ4 || rb.Comp() == repSSCompLZ4HC) && !lim.Hard {
					return nil, errRepUnsupported
				}
				v, z := binary.Uvarint(rb.Payload)
				if z <= 0 || v > uint64(lim.MaxDecoded) {
					return nil, errRepLimit
				}
				n = int64(v)
			default:
				return nil, errRepUnsupported
			}
			if rb.Comp() == repSSCompZstd {
				if !repStructuredReserve(&zstdFrames, 1, 512) {
					return nil, fmt.Errorf("%w: synchronous SST Zstd frame budget", errRepLimit)
				}
				if e = repStructuredZstdInspect(&zstdWork, n, repStructuredSSTZstdBytes); e != nil {
					return nil, e
				}
			}
			if e = b.budget.inspect(n); e != nil {
				return nil, e
			}
		}
		raw, _, _, err := repSSEncode(src, size, repSSOptions{Form: repSSFormUKV, Cutter: &repSSHashCutter{Target: target, Max: 64 << 10}, Limits: lim}, emit)
		if err != nil {
			return nil, err
		}
		pr, err := repSSParseRecipe(raw, lim)
		if err != nil {
			return nil, err
		}
		rec = raw
		ids = pr.Digests
	} else {
		lim := repStructuredParquetLimits()
		lim.Hard = b.s.rep.hardCodecs.Load()
		f, err := repPQOpen(src, size, lim)
		if err != nil {
			return nil, err
		}
		remaining := size
		pages := 0
		for ri := range f.RowGroups {
			for ci := range f.RowGroups[ri].Chunks {
				err = f.Pages(src, &f.RowGroups[ri].Chunks[ci], func(p *repPQPage, hdr []byte) error {
					if !repStructuredReserve(&headerWork, int64(len(hdr)), 16<<20) {
						return fmt.Errorf("%w: cumulative Parquet page headers", errRepLimit)
					}
					pages++
					if pages > lim.MaxPages {
						return errRepLimit
					}
					if f.RowGroups[ri].Chunks[ci].Codec == repPQCodecZstd {
						if !repStructuredReserve(&zstdFrames, 1, 1024) {
							return fmt.Errorf("%w: synchronous Parquet Zstd frame budget", errRepLimit)
						}
						if e := repStructuredZstdInspect(&zstdWork, int64(p.Uncomp), repStructuredParquetZstdBytes); e != nil {
							return e
						}
					}
					remaining -= int64(p.Comp)
					return b.budget.inspect(int64(p.Uncomp))
				})
				if err != nil {
					return nil, err
				}
			}
		}
		if remaining < 0 {
			return nil, errRepCorrupt
		}
		if err = b.budget.inspect(remaining); err != nil {
			return nil, err
		}
		raw, _, _, err := repPQEncode(src, size, repPQOptions{Limits: lim, Target: target}, emit)
		if err != nil {
			return nil, err
		}
		pr, err := repPQParseRecipe(raw, lim)
		if err != nil {
			return nil, err
		}
		rec = raw
		ids = pr.Digests
	}
	head := len(rec) - 32*len(ids)
	if head < 0 || head > 16<<20 || len(ids) > 1<<18 {
		return nil, errRepLimit
	}
	out := &repObject{Kind: k, Size: size, Recipe: rec[:head:head]}
	for _, id := range ids {
		n, ok := sizes[id]
		if !ok {
			return nil, errRepCorrupt
		}
		out.Members = append(out.Members, repMember{Role: repStored, SHA: id, Size: n})
	}
	return out, nil
}
