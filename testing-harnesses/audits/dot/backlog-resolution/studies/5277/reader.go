package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type niSource interface {
	Size(string) (int64, error)
	Read(string, int64, int64) ([]byte, error)
}
type niDisk string

func (d niDisk) Size(p string) (int64, error) {
	i, e := os.Stat(filepath.Join(string(d), p))
	if e != nil {
		return 0, e
	}
	if !i.Mode().IsRegular() {
		return 0, niErr("regular file")
	}
	return i.Size(), nil
}
func (d niDisk) Read(p string, o, n int64) ([]byte, error) {
	f, e := os.Open(filepath.Join(string(d), p))
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b := make([]byte, int(n))
	if n == 0 {
		return b, nil
	}
	k, e := f.ReadAt(b, o)
	if k != len(b) || e != nil {
		return nil, errors.Join(e, io.ErrUnexpectedEOF)
	}
	return b, nil
}
func niErr(s string) error { return fmt.Errorf("NIfTI: %s", s) }

type niBudget struct{ Input, Decoded, Output, Metadata, Ranges int64 }
type niStats struct{ Input, Decoded, Reads, Output, Metadata int64 }
type niExtension struct {
	Code   int32
	Size   int64
	Offset int64
}
type niInfo struct {
	Version                  int
	BigEndian, Pair, Gzip    bool
	Shape                    []int64
	DataType, BitPix         int
	Offset                   int64
	Slope, Inter             float64
	QFormCode, SFormCode     int32
	QForm, SForm             [16]float64
	PixDim                   [8]float64
	Extensions               []niExtension
	DataFile                 string
	DataBytes, TrailingBytes int64
}
type niReader struct {
	src    niSource
	lim    niBudget
	stats  niStats
	cached map[string][]byte
}

func niSafe(s string) bool {
	return s != "" && !strings.HasPrefix(s, "/") && !strings.ContainsAny(s, "\\\x00") && path.Clean(s) == s && s != "." && s != ".." && !strings.HasPrefix(s, "../")
}
func (r *niReader) sourceRead(p string, o, n int64) ([]byte, error) {
	if !niSafe(p) || o < 0 || n < 0 || n > math.MaxInt || n > r.lim.Input-r.stats.Input || r.stats.Reads >= r.lim.Ranges {
		return nil, niErr("input budget")
	}
	size, e := r.src.Size(p)
	if e != nil {
		return nil, e
	}
	if o > size || n > size-o {
		return nil, niErr("physical extent")
	}
	b, e := r.src.Read(p, o, n)
	if e != nil || int64(len(b)) != n {
		return nil, errors.Join(e, io.ErrUnexpectedEOF)
	}
	r.stats.Input += n
	r.stats.Reads++
	return b, nil
}
func (r *niReader) logicalSize(p string) (int64, error) {
	if !strings.HasSuffix(p, ".gz") {
		return r.src.Size(p)
	}
	if b, ok := r.cached[p]; ok {
		return int64(len(b)), nil
	}
	n, e := r.src.Size(p)
	if e != nil {
		return 0, e
	}
	raw, e := r.sourceRead(p, 0, n)
	if e != nil {
		return 0, e
	}
	z, e := gzip.NewReader(bytes.NewReader(raw))
	if e != nil {
		return 0, e
	}
	defer z.Close()
	cap := r.lim.Decoded - r.stats.Decoded
	if cap < 0 || cap >= math.MaxInt64 {
		return 0, niErr("decoded budget")
	}
	b, e := io.ReadAll(io.LimitReader(z, cap+1))
	if e != nil || int64(len(b)) > cap {
		return 0, niErr("gzip decoded length or checksum")
	}
	r.stats.Decoded += int64(len(b))
	r.cached[p] = b
	return int64(len(b)), nil
}
func (r *niReader) read(p string, o, n int64) ([]byte, error) {
	if strings.HasSuffix(p, ".gz") {
		size, e := r.logicalSize(p)
		if e != nil {
			return nil, e
		}
		if o < 0 || n < 0 || o > size || n > size-o {
			return nil, niErr("decoded extent")
		}
		return r.cached[p][o : o+n], nil
	}
	return r.sourceRead(p, o, n)
}
func niProd(a []int64) (int64, error) {
	n := int64(1)
	for _, x := range a {
		if x < 0 || x > 0 && n > math.MaxInt64/x {
			return 0, niErr("shape overflow")
		}
		n *= x
	}
	return n, nil
}
func niWidth(code int) int {
	switch code {
	case 2, 256:
		return 1
	case 4, 512:
		return 2
	case 8, 16, 768:
		return 4
	case 64, 1024, 1280, 32:
		return 8
	case 128:
		return 3
	case 2304:
		return 4
	case 1792:
		return 16
	}
	return 0
}

// Complex voxels contain two independent IEEE components. RGB/RGBA are byte lanes.
func niUnit(code int) int {
	switch code {
	case 32:
		return 4
	case 1792:
		return 8
	case 128, 2304:
		return 1
	}
	return niWidth(code)
}
func niFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func (r *niReader) open(p string) (niInfo, error) {
	var m niInfo
	if !niSafe(p) {
		return m, niErr("source path")
	}
	size, e := r.logicalSize(p)
	if e != nil {
		return m, e
	}
	if size < 348 || r.lim.Metadata < 348 {
		return m, niErr("header size")
	}
	h, e := r.read(p, 0, 348)
	if e != nil {
		return m, e
	}
	var order binary.ByteOrder = binary.LittleEndian
	header := int64(order.Uint32(h))
	if header != 348 && header != 540 {
		order = binary.BigEndian
		header = int64(order.Uint32(h))
		m.BigEndian = true
	}
	if header != 348 && header != 540 || header > size || header > r.lim.Metadata {
		return m, niErr("header version")
	}
	if header == 540 {
		tail, e := r.read(p, 348, 192)
		if e != nil {
			return m, e
		}
		h = append(append([]byte(nil), h...), tail...)
	}
	r.stats.Metadata = header
	var dim [8]int64
	var q [3]float64
	var origin [3]float64
	if header == 348 {
		m.Version = 1
		magic := string(h[344:348])
		if magic != "n+1\x00" && magic != "ni1\x00" {
			return m, niErr("magic")
		}
		m.Pair = magic == "ni1\x00"
		for i := range 8 {
			dim[i] = int64(int16(order.Uint16(h[40+2*i:])))
			m.PixDim[i] = float64(math.Float32frombits(order.Uint32(h[76+4*i:])))
		}
		m.DataType = int(int16(order.Uint16(h[70:])))
		m.BitPix = int(int16(order.Uint16(h[72:])))
		o := float64(math.Float32frombits(order.Uint32(h[108:])))
		if !niFinite(o) || o < 0 || o >= math.MaxInt64 || math.Trunc(o) != o {
			return m, niErr("v1 data offset")
		}
		m.Offset = int64(o)
		m.Slope = float64(math.Float32frombits(order.Uint32(h[112:])))
		m.Inter = float64(math.Float32frombits(order.Uint32(h[116:])))
		m.QFormCode = int32(int16(order.Uint16(h[252:])))
		m.SFormCode = int32(int16(order.Uint16(h[254:])))
		for i := range 3 {
			q[i] = float64(math.Float32frombits(order.Uint32(h[256+4*i:])))
			origin[i] = float64(math.Float32frombits(order.Uint32(h[268+4*i:])))
		}
		if m.SFormCode != 0 {
			for i := range 12 {
				m.SForm[i] = float64(math.Float32frombits(order.Uint32(h[280+4*i:])))
			}
			m.SForm[15] = 1
		}
	} else {
		m.Version = 2
		magic := string(h[4:12])
		if magic != "n+2\x00\r\n\x1a\n" && magic != "ni2\x00\r\n\x1a\n" {
			return m, niErr("magic")
		}
		m.Pair = magic[1] == 'i'
		for i := range 8 {
			dim[i] = int64(order.Uint64(h[16+8*i:]))
			m.PixDim[i] = math.Float64frombits(order.Uint64(h[104+8*i:]))
		}
		m.DataType = int(int16(order.Uint16(h[12:])))
		m.BitPix = int(int16(order.Uint16(h[14:])))
		m.Offset = int64(order.Uint64(h[168:]))
		m.Slope = math.Float64frombits(order.Uint64(h[176:]))
		m.Inter = math.Float64frombits(order.Uint64(h[184:]))
		m.QFormCode = int32(order.Uint32(h[344:]))
		m.SFormCode = int32(order.Uint32(h[348:]))
		for i := range 3 {
			q[i] = math.Float64frombits(order.Uint64(h[352+8*i:]))
			origin[i] = math.Float64frombits(order.Uint64(h[376+8*i:]))
		}
		if m.SFormCode != 0 {
			for i := range 12 {
				m.SForm[i] = math.Float64frombits(order.Uint64(h[400+8*i:]))
			}
			m.SForm[15] = 1
		}
	}
	w := niWidth(m.DataType)
	if dim[0] < 1 || dim[0] > 7 || w == 0 || m.BitPix != w*8 || m.Offset < 0 || !m.Pair && m.Offset < header+4 {
		return m, niErr("numeric shape or data offset")
	}
	m.Shape = append([]int64(nil), dim[1:dim[0]+1]...)
	for _, n := range m.Shape {
		if n <= 0 {
			return m, niErr("shape")
		}
	}
	n, e := niProd(m.Shape)
	if e != nil || n > math.MaxInt64/int64(w) {
		return m, niErr("voxel extent")
	}
	m.DataBytes = n * int64(w)
	if !niFinite(m.Slope) || m.Slope == 0 {
		m.Slope = 1
		m.Inter = 0
	}
	if !niFinite(m.Inter) {
		return m, niErr("scale intercept")
	}
	if m.QFormCode != 0 {
		a2 := 1 - q[0]*q[0] - q[1]*q[1] - q[2]*q[2]
		threshold := 3 * (math.Nextafter(1, 2) - 1)
		if m.Version == 1 {
			threshold = float64(3 * (math.Nextafter32(1, 2) - 1))
		}
		if !niFinite(a2) || a2 < -threshold {
			return m, niErr("qform quaternion")
		}
		a := 0.
		if math.Abs(a2) >= threshold {
			a = math.Sqrt(max(0, a2))
		}
		b, c, d := q[0], q[1], q[2]
		norm := a*a + b*b + c*c + d*d
		if norm == 0 {
			return m, niErr("qform norm")
		}
		R := [9]float64{a*a + b*b - c*c - d*d, 2 * (b*c - a*d), 2 * (b*d + a*c), 2 * (b*c + a*d), a*a + c*c - b*b - d*d, 2 * (c*d - a*b), 2 * (b*d - a*c), 2 * (c*d + a*b), a*a + d*d - b*b - c*c}
		for i := range 3 {
			for j := range 3 {
				v := m.PixDim[j+1]
				if v <= 0 || !niFinite(v) || !niFinite(origin[i]) {
					return m, niErr("qform geometry")
				}
				if j == 2 && m.PixDim[0] < 0 {
					v = -v
				}
				m.QForm[4*i+j] = R[3*i+j] * v / norm
			}
			m.QForm[4*i+3] = origin[i]
		}
		m.QForm[15] = 1
	}
	if m.SFormCode != 0 {
		for _, x := range m.SForm {
			if !niFinite(x) {
				return m, niErr("sform value")
			}
		}
	}
	stop := m.Offset
	if m.Pair {
		stop = size
	}
	if stop > size {
		return m, niErr("header extent")
	}
	if stop > header {
		if stop < header+4 || r.lim.Metadata-r.stats.Metadata < 4 {
			return m, niErr("extension flag")
		}
		flag, e := r.read(p, header, 4)
		if e != nil {
			return m, e
		}
		r.stats.Metadata += 4
		if flag[0] != 0 {
			for at := header + 4; at < stop; {
				if stop-at < 8 || r.lim.Metadata-r.stats.Metadata < 8 {
					return m, niErr("extension prefix")
				}
				b, e := r.read(p, at, 8)
				if e != nil {
					return m, e
				}
				n := int64(int32(order.Uint32(b)))
				code := int32(order.Uint32(b[4:]))
				if n < 16 || n%16 != 0 || n > stop-at || n > r.lim.Metadata-r.stats.Metadata {
					return m, niErr("extension size")
				}
				if _, e = r.read(p, at+8, n-8); e != nil {
					return m, e
				}
				r.stats.Metadata += n
				m.Extensions = append(m.Extensions, niExtension{code, n, at})
				at += n
			}
		}
	}
	m.DataFile = p
	if m.Pair {
		switch {
		case strings.HasSuffix(p, ".hdr.gz"):
			m.DataFile = strings.TrimSuffix(p, ".hdr.gz") + ".img.gz"
		case strings.HasSuffix(p, ".hdr"):
			m.DataFile = strings.TrimSuffix(p, ".hdr") + ".img"
		default:
			return m, niErr("explicit pair header path")
		}
	}
	m.Gzip = strings.HasSuffix(m.DataFile, ".gz")
	payloadSize, e := r.logicalSize(m.DataFile)
	if e != nil || m.Offset > payloadSize || m.DataBytes > payloadSize-m.Offset {
		return m, niErr("data extent")
	}
	m.TrailingBytes = payloadSize - m.Offset - m.DataBytes
	return m, nil
}
func niNext(at, lo, hi []int64) bool {
	for i := len(at) - 1; i >= 0; i-- {
		at[i]++
		if at[i] < hi[i] {
			return true
		}
		at[i] = lo[i]
	}
	return false
}
func (r *niReader) selection(m niInfo, lo, hi []int64) ([]byte, error) {
	rank := len(m.Shape)
	if lo == nil && hi == nil {
		lo = make([]int64, rank)
		hi = m.Shape
	}
	if len(lo) != rank || len(hi) != rank {
		return nil, niErr("rank")
	}
	shape := make([]int64, rank)
	empty := false
	for i := range rank {
		if lo[i] < 0 || hi[i] < lo[i] || hi[i] > m.Shape[i] {
			return nil, niErr("selection bounds")
		}
		shape[i] = hi[i] - lo[i]
		if shape[i] == 0 {
			empty = true
		}
	}
	if empty {
		return []byte{}, nil
	}
	w := int64(niWidth(m.DataType))
	n, e := niProd(shape)
	if e != nil || n > math.MaxInt/w || n > r.lim.Output/w {
		return nil, niErr("output limit")
	}
	strides := make([]int64, rank)
	s := int64(1)
	var start, end int64
	for i, d := range m.Shape {
		strides[i] = s
		start += lo[i] * s
		end += (hi[i] - 1) * s
		s *= d
	}
	span := (end - start + 1) * w
	rows := n / shape[0]
	var bound []byte
	// Dense selection or bounded-call fallback; every read still obeys the same source input budget.
	if span/2+span%2 <= n*w || !m.Gzip && rows > r.lim.Ranges-r.stats.Reads {
		bound, e = r.read(m.DataFile, m.Offset+start*w, span)
		if e != nil {
			return nil, e
		}
	}
	out := make([]byte, n*w)
	at := append([]int64(nil), lo...)
	at[0] = hi[0] - 1
	for {
		off := lo[0]
		for i := 1; i < rank; i++ {
			off += at[i] * strides[i]
		}
		size := shape[0] * w
		var wire []byte
		if bound != nil {
			p := (off - start) * w
			wire = bound[p : p+size]
		} else {
			wire, e = r.read(m.DataFile, m.Offset+off*w, size)
			if e != nil {
				return nil, e
			}
		}
		for x := int64(0); x < shape[0]; x++ {
			dst := x
			for i := 1; i < rank; i++ {
				dst = dst*shape[i] + at[i] - lo[i]
			}
			for j := int64(0); j < w; j++ {
				k := j
				if m.BigEndian {
					unit := int64(niUnit(m.DataType))
					k = (j/unit)*unit + (unit - 1 - j%unit)
				}
				out[dst*w+j] = wire[x*w+k]
			}
		}
		if !niNext(at, lo, hi) {
			break
		}
		at[0] = hi[0] - 1
	}
	r.stats.Output = int64(len(out))
	return out, nil
}
