package main
import("context";"encoding/binary";"hash/crc32";"io";"math")
func (r *VolumeReader) writeAndroidSparseStock3796(ctx context.Context, w io.Writer, block uint32, checksum bool, memoLimit int) (res AndroidSparseWriteResult, err error) {
	if r == nil || w == nil || ctx == nil || block < 4 || block%4 != 0 || uint64(block) > uint64(math.MaxUint32)-12 || memoLimit < 0 {
		return res, androidSparseBad("writer geometry")
	}
	size := r.Size()
	bs := int64(block)
	if size < 0 || size%bs != 0 || uint64(size/bs) > math.MaxUint32 {
		return res, androidSparseBad("writer volume extent")
	}
	res.LogicalBytes = size
	res.FullCRC = checksum
	total := size / bs
	maxRaw := (int64(math.MaxUint32) - 12) / bs
	scratch := make([]byte, min(int64(64<<10), bs))
	scan := func(withCRC bool, visit func(androidSparseWriteRun) error) error {
		at := int64(0)
		var run androidSparseWriteRun
		flush := func() error {
			if run.blocks == 0 {
				return nil
			}
			e := visit(run)
			run = androidSparseWriteRun{}
			return e
		}
		add := func(k uint16, pat [4]byte, n int64) error {
			for n > 0 {
				capBlocks := int64(math.MaxUint32)
				if k == 0xcac1 {
					capBlocks = maxRaw
				}
				if run.blocks > 0 && (run.kind != k || run.pat != pat || run.blocks == capBlocks) {
					if e := flush(); e != nil {
						return e
					}
				}
				if run.blocks == 0 {
					run = androidSparseWriteRun{kind: k, pat: pat, start: at}
				}
				take := min(n, capBlocks-run.blocks)
				run.blocks += take
				at += take
				n -= take
			}
			return nil
		}
		zero := func(n int64) error {
			if n <= 0 {
				return nil
			}
			if e := ctx.Err(); e != nil {
				return e
			}
			if withCRC {
				res.CRC32 = androidSparseRepeatCRC(res.CRC32, [4]byte{}, uint64(n*bs/4))
			}
			return add(0xcac3, [4]byte{}, n)
		}
		e := r.Extents(func(ext VolumeExtent) error {
			if e := ctx.Err(); e != nil {
				return e
			}
			if ext.Zero || ext.Len <= 0 || ext.Off >= size {
				return nil
			}
			lo := max(at, ext.Off/bs)
			end := min(size, ext.Off+ext.Len)
			hi := (end-1)/bs + 1
			if hi <= lo {
				return nil
			}
			if e := zero(lo - at); e != nil {
				return e
			}
			for at < hi {
				var pat [4]byte
				uniform := true
				off := at * bs
				for n := int64(0); n < bs; {
					if e := ctx.Err(); e != nil {
						return e
					}
					p := scratch[:min(int64(len(scratch)), bs-n)]
					k, e := r.ReadAt(p, off+n)
					if e != nil || k != len(p) {
						if e == nil {
							e = io.ErrUnexpectedEOF
						}
						return e
					}
					res.SourceReadBytes += int64(k)
					if n == 0 {
						copy(pat[:], p[:4])
					}
					if uniform {
						for j := 0; j < len(p); j += 4 {
							if binary.LittleEndian.Uint32(p[j:]) != binary.LittleEndian.Uint32(pat[:]) {
								uniform = false
								break
							}
						}
					}
					if withCRC {
						res.CRC32 = crc32.Update(res.CRC32, crc32.IEEETable, p)
					}
					n += int64(len(p))
				}
				k := uint16(0xcac1)
				if uniform {
					if pat == [4]byte{} {
						k = 0xcac3
					} else {
						k = 0xcac2
					}
				} else {
					pat = [4]byte{}
				}
				if e := add(k, pat, 1); e != nil {
					return e
				}
			}
			return nil
		})
		if e != nil {
			return e
		}
		if e := zero(total - at); e != nil {
			return e
		}
		return flush()
	}
	var memo []androidSparseWriteRun
	var count uint64
	retained := true
	if err = scan(checksum, func(q androidSparseWriteRun) error {
		count++
		if count > math.MaxUint32 {
			return androidSparseBad("writer chunk count")
		}
		n := q.blocks * bs
		switch q.kind {
		case 0xcac1:
			res.RawBytes += n
		case 0xcac2:
			res.FillBytes += n
		case 0xcac3:
			res.ZeroBytes += n
		}
		if retained {
			if len(memo) < memoLimit {
				memo = append(memo, q)
			} else {
				retained = false
				memo = nil
			}
		}
		return nil
	}); err != nil {
		return res, err
	}
	if checksum {
		count++
	}
	if count > math.MaxUint32 {
		return res, androidSparseBad("writer CRC chunk count")
	}
	res.Chunks = uint32(count)
	output := func(p []byte) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		n, e := w.Write(p)
		res.WireBytes += int64(n)
		if e != nil {
			return e
		}
		if n != len(p) {
			return io.ErrShortWrite
		}
		return nil
	}
	var h [28]byte
	binary.LittleEndian.PutUint32(h[:], 0xed26ff3a)
	binary.LittleEndian.PutUint16(h[4:], 1)
	binary.LittleEndian.PutUint16(h[8:], 28)
	binary.LittleEndian.PutUint16(h[10:], 12)
	binary.LittleEndian.PutUint32(h[12:], block)
	binary.LittleEndian.PutUint32(h[16:], uint32(total))
	binary.LittleEndian.PutUint32(h[20:], res.Chunks)
	if err = output(h[:]); err != nil {
		return res, err
	}
	var written uint64
	emit := func(q androidSparseWriteRun) error {
		var h [12]byte
		binary.LittleEndian.PutUint16(h[:], q.kind)
		binary.LittleEndian.PutUint32(h[4:], uint32(q.blocks))
		wire := int64(12)
		if q.kind == 0xcac1 {
			wire += q.blocks * bs
		} else if q.kind == 0xcac2 {
			wire += 4
		}
		binary.LittleEndian.PutUint32(h[8:], uint32(wire))
		if e := output(h[:]); e != nil {
			return e
		}
		written++
		if q.kind == 0xcac2 {
			return output(q.pat[:])
		}
		if q.kind != 0xcac1 {
			return nil
		}
		off, remain := q.start*bs, q.blocks*bs
		for remain > 0 {
			if e := ctx.Err(); e != nil {
				return e
			}
			p := scratch[:min(remain, int64(len(scratch)))]
			n, e := r.ReadAt(p, off)
			if e != nil || n != len(p) {
				if e == nil {
					e = io.ErrUnexpectedEOF
				}
				return e
			}
			res.SourceReadBytes += int64(n)
			if e = output(p); e != nil {
				return e
			}
			off += int64(n)
			remain -= int64(n)
		}
		return nil
	}
	if retained {
		for _, q := range memo {
			if err = emit(q); err != nil {
				return res, err
			}
		}
	} else {
		res.Rescanned = true
		if err = scan(false, emit); err != nil {
			return res, err
		}
	}
	if checksum {
		written++
	}
	if written != count {
		return res, androidSparseBad("writer replay count")
	}
	if checksum {
		var tail [16]byte
		binary.LittleEndian.PutUint16(tail[:], 0xcac4)
		binary.LittleEndian.PutUint32(tail[8:], 16)
		binary.LittleEndian.PutUint32(tail[12:], res.CRC32)
		if err = output(tail[:]); err != nil {
			return res, err
		}
	}
	return res, nil
}

