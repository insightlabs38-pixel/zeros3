package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

type frame5341 struct {
	raw, encoded [32]byte
	off          int64
	n, size      int
	check        uint32
}
type reuse5341 struct {
	reused  int
	oldRead int64
}

func proofWriter5341(ctx context.Context, in io.Reader, out io.Writer, o ZstdSeekableWriteOptions, prior io.ReaderAt, old map[[32]byte]frame5341, next map[[32]byte]frame5341, limit int, stats *reuse5341) (ZstdSeekableWriteInfo, error) {
	var zero ZstdSeekableWriteInfo
	err := func(s string) error { return fmt.Errorf("seekable zstd writer: %s", s) }
	if ctx == nil || in == nil || out == nil {
		return zero, err("arguments")
	}
	if e := ctx.Err(); e != nil {
		return zero, e
	}
	if o.MaxTableBytes == 0 {
		o.MaxTableBytes = 64 << 20
	}
	if o.MaxTableBytes < 17 || o.MaxTableBytes > int64(math.MaxInt) || o.MaxTableBytes > int64(math.MaxUint32)+8 {
		return zero, err("table budget")
	}
	frameCap := cdcMaxChunkSize
	if o.Fixed {
		frameCap = cdcTargetChunkSize
	}
	buf := make([]byte, frameCap)
	n := 0
	final := false
	var table []byte
	var count, plainBytes, written int64
	ph, wh := sha256.New(), sha256.New()
	emit := func(b []byte) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		if int64(len(b)) > math.MaxInt64-written {
			return err("output size overflow")
		}
		k, e := out.Write(b)
		if e != nil {
			return e
		}
		if k != len(b) {
			return io.ErrShortWrite
		}
		written += int64(k)
		wh.Write(b)
		return nil
	}
	for {
		if e := ctx.Err(); e != nil {
			return zero, e
		}
		if !final && n < frameCap {
			// Unlike io.ReadFull, observe cancellation between short source reads and
			// fail a persistently non-progressing reader without changing valid streams.
			idle := 0
			for n < frameCap {
				if e := ctx.Err(); e != nil {
					return zero, e
				}
				k, e := in.Read(buf[n:])
				if k < 0 || k > frameCap-n {
					return zero, err("reader count")
				}
				n += k
				if e == io.EOF {
					final = true
					break
				}
				if e != nil {
					return zero, e
				}
				if k == 0 {
					idle++
					if idle == 100 {
						return zero, io.ErrNoProgress
					}
				} else {
					idle = 0
				}
			}
		}
		if n == 0 {
			if final {
				break
			}
			continue
		}
		cut := n
		if !o.Fixed {
			cut = findCDCBoundary(buf[:n])
		}
		if cut < 1 || cut > n {
			return zero, err("frame boundary")
		}
		if int64(len(table))+12+17 > o.MaxTableBytes || count >= math.MaxUint32 {
			return zero, err("seek table capacity")
		}
		if int64(cut) > math.MaxInt64-plainBytes {
			return zero, err("plain size overflow")
		}
		raw := buf[:cut]
		h := sha256.Sum256(raw)
		p, reused := old[h]
		var wire []byte
		var eh [32]byte
		var check uint32
		if reused {
			if prior == nil || p.raw != h || p.n != cut || p.size <= 0 || p.size > 2*cut+1024 || p.off < 0 {
				return zero, err("prior frame receipt")
			}
			wire = make([]byte, p.size)
			n, e := prior.ReadAt(wire, p.off)
			if e != nil || n != len(wire) || sha256.Sum256(wire) != p.encoded {
				return zero, err("prior frame mismatch")
			}
			eh = p.encoded
			check = p.check
			stats.reused++
			stats.oldRead += int64(n)
		} else {
			wire = arrayZstd(raw, true)
			eh = sha256.Sum256(wire)
			sum := repZSnewXXH64()
			sum.write(raw)
			check = uint32(sum.sum())
		}
		if len(next) < limit {
			if _, ok := next[h]; !ok {
				next[h] = frame5341{h, eh, written, cut, len(wire), check}
			}
		}
		if len(wire) == 0 || uint64(len(wire)) > math.MaxUint32 {
			return zero, err("encoded frame extent")
		}
		if e := emit(wire); e != nil {
			return zero, e
		}
		ph.Write(raw)
		plainBytes += int64(cut)
		table = binary.LittleEndian.AppendUint32(table, uint32(len(wire)))
		table = binary.LittleEndian.AppendUint32(table, uint32(cut))
		table = binary.LittleEndian.AppendUint32(table, check)
		count++
		copy(buf, buf[cut:n])
		n -= cut
	}
	footer := binary.LittleEndian.AppendUint32(nil, uint32(count))
	footer = append(footer, 128)
	footer = binary.LittleEndian.AppendUint32(footer, 0x8f92eab1)
	if uint64(len(table))+uint64(len(footer)) > math.MaxUint32 {
		return zero, err("seek table extent")
	}
	header := binary.LittleEndian.AppendUint32(nil, 0x184d2a5e)
	header = binary.LittleEndian.AppendUint32(header, uint32(len(table)+len(footer)))
	for _, b := range [][]byte{header, table, footer} {
		if e := emit(b); e != nil {
			return zero, e
		}
	}
	return ZstdSeekableWriteInfo{PlainBytes: plainBytes, EncodedBytes: written, Frames: count, TableBytes: int64(len(table) + 17), PlainSHA256: fmt.Sprintf("%x", ph.Sum(nil)), EncodedSHA256: fmt.Sprintf("%x", wh.Sum(nil)), Fixed: o.Fixed}, nil
}
