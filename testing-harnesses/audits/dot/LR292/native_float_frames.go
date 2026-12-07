// Standalone exact typed-stream feasibility probe, not a ZeroS3 format.
package floatprobe

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"math"
)

const MaxItems = 512
const headerBytes = 7
const endBytes = 4

var ErrFrame = errors.New("invalid exact numeric frame")
var scale = [2]float64{100, 1_000_000}

func shuffled(dst, b []byte) []byte {
	n := len(b) / 8
	for j := 0; j < 8; j++ {
		for i := 0; i < n; i++ {
			dst[j*n+i] = b[8*i+j]
		}
	}
	return dst
}
func unshuffled(dst, b []byte) {
	n := len(b) / 8
	for j := 0; j < 8; j++ {
		for i := 0; i < n; i++ {
			dst[i*8+j] = b[j*n+i]
		}
	}
}

// deltaExact builds byte-authoritative residuals; out-of-domain,
// exceptional or nonrecoverable values preserve their original IEEE bits.
func deltaExact(b []byte, s float64) []byte {
	n := len(b) / 8
	bitmapBytes := (n + 7) / 8
	out := make([]byte, bitmapBytes, bitmapBytes+len(b))
	ex := make([]byte, 0, 64)
	var prior int64
	for i := 0; i < n; i++ {
		u := binary.LittleEndian.Uint64(b[i*8:])
		x := math.Float64frombits(u)
		if math.Abs(x) <= float64(1<<53)/s {
			q := int64(math.RoundToEven(x * s))
			if q >= -(1<<53) && q <= 1<<53 && math.Float64bits(float64(q)/s) == u {
				out = binary.AppendVarint(out, q-prior)
				prior = q
				continue
			}
		}
		out[i>>3] |= 1 << uint(i&7)
		ex = binary.LittleEndian.AppendUint64(ex, u)
	}
	return append(out, ex...)
}

func undoDelta(dst, p []byte, s float64) error {
	n := len(dst) / 8
	bitsN := (n + 7) / 8
	if len(p) < bitsN {
		return ErrFrame
	}
	bitmap := p[:bitsN]
	p = p[bitsN:]
	exceptions := 0
	for i := 0; i < n; i++ {
		if bitmap[i>>3]&(1<<uint(i&7)) != 0 {
			exceptions++
		}
	}
	rawN := exceptions * 8
	if len(p) < rawN {
		return ErrFrame
	}
	diff, raw := p[:len(p)-rawN], p[len(p)-rawN:]
	var prior int64
	for i := 0; i < n; i++ {
		var u uint64
		if bitmap[i>>3]&(1<<uint(i&7)) != 0 {
			u = binary.LittleEndian.Uint64(raw)
			raw = raw[8:]
		} else {
			j, used := binary.Varint(diff)
			if used <= 0 || j < -(1<<54) || j > (1<<54) {
				return ErrFrame
			}
			diff = diff[used:]
			prior += j
			if prior < -(1<<53) || prior > (1<<53) {
				return ErrFrame
			}
			u = math.Float64bits(float64(prior) / s)
		}
		binary.LittleEndian.PutUint64(dst[i*8:], u)
	}
	if len(diff) != 0 || len(raw) != 0 {
		return ErrFrame
	}
	return nil
}

type Encoder struct {
	stream *zlib.Writer
}

func Encode(raw []byte, mode byte) ([]byte, error) {
	return new(Encoder).Encode(raw, mode)
}

// Encode reuses compressor scratch, never encoded frame buffers. An encoder
// belongs to one writer and is not safe for concurrent use.
func (c *Encoder) Encode(raw []byte, mode byte) ([]byte, error) {
	n := len(raw) / 8
	if len(raw)%8 != 0 || n == 0 || n > MaxItems || mode > 4 {
		return nil, ErrFrame
	}
	p := raw
	switch mode {
	case 1:
		p = shuffled(make([]byte, len(raw)), raw)
	case 2:
		b := make([]byte, len(raw))
		var prior uint64
		for i := 0; i < n; i++ {
			u := binary.LittleEndian.Uint64(raw[8*i:])
			binary.LittleEndian.PutUint64(b[8*i:], u^prior)
			prior = u
		}
		p = shuffled(make([]byte, len(raw)), b)
	case 3, 4:
		p = deltaExact(raw, scale[mode-3])
	}
	var z bytes.Buffer
	z.Write(make([]byte, headerBytes))
	if c.stream == nil {
		var err error
		c.stream, err = zlib.NewWriterLevel(&z, 6)
		if err != nil {
			return nil, err
		}
	} else {
		c.stream.Reset(&z)
	}
	if _, err := c.stream.Write(p); err != nil {
		return nil, err
	}
	if err := c.stream.Close(); err != nil {
		return nil, err
	}
	frame := z.Bytes()
	frame[0] = mode
	binary.LittleEndian.PutUint16(frame[1:], uint16(n))
	binary.LittleEndian.PutUint32(frame[3:], uint32(len(frame)-headerBytes))
	return binary.LittleEndian.AppendUint32(frame, crc32.ChecksumIEEE(raw)), nil
}

type Decoder struct {
	stream io.ReadCloser
}

func Decode(frame []byte) ([]byte, error) {
	return new(Decoder).Decode(frame)
}

// Decode bounds expansion to the typed frame and validates CRC and all
// original reconstructed bits. Reader scratch is private to the caller.
func (d *Decoder) Decode(frame []byte) ([]byte, error) {
	if len(frame) < headerBytes+endBytes {
		return nil, ErrFrame
	}
	mode := frame[0]
	n := int(binary.LittleEndian.Uint16(frame[1:]))
	declared := binary.LittleEndian.Uint32(frame[3:])
	if mode > 4 || n == 0 || n > MaxItems || uint64(declared) != uint64(len(frame)-headerBytes-endBytes) {
		return nil, ErrFrame
	}
	raw := bytes.NewReader(frame[headerBytes : len(frame)-endBytes])
	if d.stream == nil {
		var err error
		d.stream, err = zlib.NewReader(raw)
		if err != nil {
			return nil, err
		}
	} else if err := d.stream.(zlib.Resetter).Reset(raw, nil); err != nil {
		return nil, err
	}
	lim := n * 8
	if mode >= 3 {
		lim = (n+7)/8 + n*8 + 64
	}
	p, e := io.ReadAll(io.LimitReader(d.stream, int64(lim+1)))
	d.stream.Close()
	if e != nil {
		return nil, e
	}
	if len(p) > lim || mode < 3 && len(p) != lim {
		return nil, ErrFrame
	}
	out := p
	switch mode {
	case 1, 2:
		out = make([]byte, 8*n)
		unshuffled(out, p)
		if mode == 2 {
			var prior uint64
			for i := 0; i < n; i++ {
				prior ^= binary.LittleEndian.Uint64(out[8*i:])
				binary.LittleEndian.PutUint64(out[8*i:], prior)
			}
		}
	case 3, 4:
		out = make([]byte, 8*n)
		if e = undoDelta(out, p, scale[mode-3]); e != nil {
			return nil, e
		}
	}
	if crc32.ChecksumIEEE(out) != binary.LittleEndian.Uint32(frame[len(frame)-endBytes:]) {
		return nil, ErrFrame
	}
	return out, nil
}
