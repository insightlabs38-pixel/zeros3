package main

// =============================================================================
// 16zz3. Arrays: Zarr hierarchies as generations of a file tree (`zeros3 array`, DF217)
//
// A Zarr store (version 3) is a hierarchy of nodes, each a directory with a zarr.json, and an array's chunks are files
// below it under names that their grid coordinates make. That is a file tree as it is (section 16za): one generation of
// the tree is one version of every array in it, its commitment proves metadata and chunks together, and retention,
// captures, archives, transfers, owners, transactions and collection treat it like any other tree. Readers that know
// Zarr read a generation under its S3 name, s3://tree-UUID-GEN/ (section 16zi), with ranges for the pieces of shards.
// There is no second authority, store feature, root kind or journal record.
//
// What this section adds is knowing what the files mean.
//
//   - Two identities. A chunk's raw identity is that of its bytes, as the tree keeps it. Its logical identity is the
//     SHA-256 of its elements inside the array, decoded, in C order and little endian, as the data type has them bit for
//     bit: NaNs keep their payloads and -0 stays -0. Cells outside the array's shape that an edge chunk carries do not
//     count. So a chunk that is stored again with another codec, level or shard is the same element by element, and a
//     comparison says which of the two changed (`array diff`).
//   - Codecs that are understood: bytes (either order), transpose, gzip, zstd, crc32c and sharding_indexed, in any order
//     that the specification allows, nested shards included. An array with any other codec, data type, chunk grid,
//     key encoding or storage transformer is kept byte for byte and listed with the reason; it is never decoded, and no
//     change touches its chunks. Nothing is converted into anything "equivalent".
//   - Selections read the chunks, and of a shard its index and the inner chunks, that a box needs, and give the elements
//     as they are, or as .npy. A missing chunk, or a missing inner chunk, is the fill value.
//   - Changes are planned on the head while nobody else writes the tree, and are one generation: writes of boxes, a new
//     array or group, a change of layout (chunks into shards, shards of another shape, back to chunks, another codec),
//     and the levels of a pyramid. A chunk whose elements are all the fill value is removed, as Zarr's writers do with
//     empty chunks; an inner chunk so becomes an empty entry of its shard's index.
//   - Inner chunks that a change does not touch keep their bytes, and so do the inner chunks of a new layout: only the
//     index of a shard is new. A shard's file is cut at the boundaries of its inner chunks and index and by content
//     inside them, so a shard rewritten for one inner chunk stores that chunk and the index anew and names the rest.
//   - Pyramids (`array pyramid`): levels below a group, each a factor smaller along chosen axes, by taking every factor-th
//     element (stride: copies, no arithmetic) or the mean of each block (for numbers, with a fixed order and rounding
//     that are stated in the group). The group's attributes are those of OME-NGFF 0.5 (multiscales) and say from which
//     generation of the source the levels are; once the source changed, a refresh computes only the cells of each level
//     that the changed region reaches, level after level.
//
// Writers. gzip is Go's compress/gzip at the array's level; zstd frames are written here (single segment, greedy
// matches, raw literals, predefined tables, the checksum if asked for). Both are standard: any reader decodes them, and
// their bytes are not what another library would write; logical identity is what is kept.
//
// Prior art: Zarr's specifications (core 3.0, sharding_indexed, crc32c) and what zarr-python and TensorStore make and
// accept; OME-NGFF 0.5 for multiscales; the earlier DF172 kerchunk views (section 16ze), which this does not replace.
// =============================================================================

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"math"
	"math/big"
	"math/bits"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

var (
	errArray        = errors.New("array")
	errNoSuchArray  = errors.New("array: no such node")
	errArrayOpaque  = errors.New("array: not understood")
	errArrayDamaged = errors.New("array: damaged chunk")
)

func arrayErr(format string, a ...any) error {
	return fmt.Errorf("%w: %s", errArray, fmt.Sprintf(format, a...))
}

const (
	arrayMaxDims     = 32
	arrayMaxChunk    = 1 << 30 // decoded bytes of one chunk, inner or outer
	arrayMaxMeta     = 4 << 20 // of a zarr.json
	arrayMaxNodes    = 100_000
	arrayZstdWindow  = 1 << 22 // how far back the writer's matches reach
	arrayEmpty       = math.MaxUint64
	arrayMetaName    = "zarr.json"
	arrayIndexEntry  = 16
	arrayCrc32cBytes = 4
)

var arrayCastagnoli = crc32.MakeTable(crc32.Castagnoli)

// ---- data types and fill values ------------------------------------------------

// arrayDType is a data type of the core specification.
type arrayDType struct {
	name string
	size int  // bytes of an element
	kind byte // b bool, i signed, u unsigned, f float, c complex, r raw bits
}

// unit is the size of what byte order applies to.
func (d arrayDType) unit() int {
	switch d.kind {
	case 'c':
		return d.size / 2
	case 'r', 'b':
		return 1
	}
	return d.size
}

func parseArrayDType(raw json.RawMessage) (arrayDType, error) {
	var name string
	if json.Unmarshal(raw, &name) != nil {
		return arrayDType{}, fmt.Errorf("data type %s is an extension", raw)
	}
	switch name {
	case "bool":
		return arrayDType{name, 1, 'b'}, nil
	case "int8", "int16", "int32", "int64":
		n, _ := strconv.Atoi(name[3:])
		return arrayDType{name, n / 8, 'i'}, nil
	case "uint8", "uint16", "uint32", "uint64":
		n, _ := strconv.Atoi(name[4:])
		return arrayDType{name, n / 8, 'u'}, nil
	case "float16", "float32", "float64":
		n, _ := strconv.Atoi(name[5:])
		return arrayDType{name, n / 8, 'f'}, nil
	case "complex64", "complex128":
		n, _ := strconv.Atoi(name[7:])
		return arrayDType{name, n / 8, 'c'}, nil
	}
	if rest, ok := strings.CutPrefix(name, "r"); ok {
		if n, err := strconv.Atoi(rest); err == nil && n > 0 && n%8 == 0 && n <= 1<<16 && rest == strconv.Itoa(n) {
			return arrayDType{name, n / 8, 'r'}, nil
		}
	}
	return arrayDType{}, fmt.Errorf("data type %q is not one of the core specification", name)
}

// arrayFloatBits gives the bits of a float of size bytes, little endian, as JSON says it.
func arrayFloatBits(raw json.RawMessage, size int) ([]byte, error) {
	out := make([]byte, size)
	var s string
	if json.Unmarshal(raw, &s) == nil {
		var f float64
		switch {
		case s == "NaN":
			switch size {
			case 2:
				binary.LittleEndian.PutUint16(out, 0x7e00)
			case 4:
				binary.LittleEndian.PutUint32(out, 0x7fc00000)
			default:
				binary.LittleEndian.PutUint64(out, 0x7ff8000000000000)
			}
			return out, nil
		case s == "Infinity":
			f = math.Inf(1)
		case s == "-Infinity":
			f = math.Inf(-1)
		case strings.HasPrefix(s, "0x"):
			h, err := hex.DecodeString(s[2:])
			if err != nil || len(h) != size {
				return nil, fmt.Errorf("fill value %q is not %d bytes in hexadecimal", s, size)
			}
			slices.Reverse(h)
			return h, nil
		default:
			return nil, fmt.Errorf("fill value %q is no float", s)
		}
		return arrayPutFloat(out, f), nil
	}
	var n json.Number
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if dec.Decode(&n) != nil {
		return nil, fmt.Errorf("fill value %s is no float", raw)
	}
	f, err := strconv.ParseFloat(string(n), 64)
	if err != nil {
		return nil, fmt.Errorf("fill value %s: %v", raw, err)
	}
	if size == 4 && !math.IsInf(f, 0) { // parsed once more at the width, so that no double rounding happens
		f32, err := strconv.ParseFloat(string(n), 32)
		if err != nil && !math.IsInf(f32, 0) {
			return nil, fmt.Errorf("fill value %s: %v", raw, err)
		}
		binary.LittleEndian.PutUint32(out, math.Float32bits(float32(f32)))
		return out, nil
	}
	return arrayPutFloat(out, f), nil
}

func arrayPutFloat(out []byte, f float64) []byte {
	switch len(out) {
	case 2:
		binary.LittleEndian.PutUint16(out, arrayFloat16(f))
	case 4:
		binary.LittleEndian.PutUint32(out, math.Float32bits(float32(f)))
	default:
		binary.LittleEndian.PutUint64(out, math.Float64bits(f))
	}
	return out
}

// arrayFloat16 rounds f to the nearest half precision float, ties to even.
func arrayFloat16(f float64) uint16 {
	b := math.Float64bits(f)
	sign := uint16(b>>48) & 0x8000
	if math.IsNaN(f) {
		return sign | 0x7e00
	}
	a := math.Abs(f)
	if a >= 65520 { // rounds to infinity
		return sign | 0x7c00
	}
	if a < math.Ldexp(1, -14) { // subnormal: units of 2^-24
		q := a * (1 << 24)
		r := math.RoundToEven(q)
		return sign | uint16(r)
	}
	e := math.Ilogb(a)
	m := a/math.Ldexp(1, e) - 1 // [0, 1)
	q := math.RoundToEven(m * 1024)
	if q == 1024 {
		q, e = 0, e+1
	}
	if e > 15 {
		return sign | 0x7c00
	}
	return sign | uint16(e+15)<<10 | uint16(q)
}

// arrayFloat16Value is the value of half precision bits.
func arrayFloat16Value(h uint16) float64 {
	sign := 1.0
	if h&0x8000 != 0 {
		sign = -1
	}
	e, m := int(h>>10&31), float64(h&1023)
	switch e {
	case 0:
		return sign * math.Ldexp(m, -24)
	case 31:
		if m != 0 {
			return math.NaN()
		}
		return sign * math.Inf(1)
	}
	return sign * math.Ldexp(1+m/1024, e-15)
}

// parseArrayFill gives the fill value as an element's bytes, little endian.
func parseArrayFill(raw json.RawMessage, d arrayDType) ([]byte, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, errors.New("fill_value is missing")
	}
	out := make([]byte, d.size)
	switch d.kind {
	case 'b':
		var b bool
		if json.Unmarshal(raw, &b) != nil {
			return nil, fmt.Errorf("fill value %s is no boolean", raw)
		}
		if b {
			out[0] = 1
		}
		return out, nil
	case 'i', 'u':
		var n json.Number
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if dec.Decode(&n) != nil {
			return nil, fmt.Errorf("fill value %s is no integer", raw)
		}
		v, ok := new(big.Int).SetString(string(n), 10)
		lo, hi := new(big.Int), new(big.Int).Lsh(big.NewInt(1), uint(8*d.size))
		if d.kind == 'i' {
			lo.Neg(new(big.Int).Rsh(hi, 1))
			hi.Rsh(hi, 1)
		}
		if !ok || v.Cmp(lo) < 0 || v.Cmp(hi) >= 0 {
			return nil, fmt.Errorf("fill value %s is no %s", raw, d.name)
		}
		u := v.Uint64()
		if v.Sign() < 0 {
			u = uint64(v.Int64())
		}
		var b [8]byte
		binary.LittleEndian.PutUint64(b[:], u)
		copy(out, b[:d.size])
		return out, nil
	case 'f':
		return arrayFloatBits(raw, d.size)
	case 'c':
		var parts []json.RawMessage
		if json.Unmarshal(raw, &parts) != nil || len(parts) != 2 {
			return nil, fmt.Errorf("fill value %s is no pair", raw)
		}
		re, err := arrayFloatBits(parts[0], d.size/2)
		if err != nil {
			return nil, err
		}
		im, err := arrayFloatBits(parts[1], d.size/2)
		return append(re, im...), err
	}
	var l []int
	if json.Unmarshal(raw, &l) != nil || len(l) != d.size {
		return nil, fmt.Errorf("fill value %s is not %d bytes", raw, d.size)
	}
	for i, v := range l {
		if v < 0 || v > 255 {
			return nil, fmt.Errorf("fill value %s is not %d bytes", raw, d.size)
		}
		out[i] = byte(v)
	}
	return out, nil
}

// ---- codecs ----------------------------------------------------------------------

// arrayCodec is a codec of a chain as it was read.
type arrayCodec struct {
	name     string
	big      bool  // bytes
	order    []int // transpose
	level    int   // gzip, zstd
	checksum bool  // zstd
	shard    *arrayShard
}

type arrayShard struct {
	inner   []int64
	chain   *arrayChain
	index   *arrayChain
	atStart bool
}

// arrayChain is what turns a chunk's elements into bytes and back.
type arrayChain struct {
	aa []arrayCodec // array to array, in the order of encoding
	ab arrayCodec   // the array to bytes codec
	bb []arrayCodec // bytes to bytes, in the order of encoding
}

type arrayCodecJSON struct {
	Name           string          `json:"name"`
	Configuration  json.RawMessage `json:"configuration,omitempty"`
	MustUnderstand *bool           `json:"must_understand,omitempty"`
}

// conf reads a configuration that has only the names in known.
func arrayConf(c arrayCodecJSON, v any) error {
	if len(c.Configuration) == 0 || string(c.Configuration) == "null" {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(c.Configuration))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("codec %s: configuration: %v", c.Name, err)
	}
	return nil
}

// parseArrayChain reads a list of codecs for chunks of the given shape and type.
func parseArrayChain(raw json.RawMessage, d arrayDType, shape []int64) (*arrayChain, error) {
	var l []arrayCodecJSON
	if err := json.Unmarshal(raw, &l); err != nil {
		var names []string // a codec may be named alone
		if json.Unmarshal(raw, &names) != nil {
			return nil, fmt.Errorf("codecs: %v", err)
		}
		for _, n := range names {
			l = append(l, arrayCodecJSON{Name: n})
		}
	}
	ch := &arrayChain{}
	stage := 0 // 0: array to array, 1: bytes to bytes
	shape = slices.Clone(shape)
	for _, c := range l {
		x := arrayCodec{name: c.Name}
		switch c.Name {
		case "transpose":
			var conf struct {
				Order json.RawMessage `json:"order"`
			}
			if err := arrayConf(c, &conf); err != nil {
				return nil, err
			}
			if err := json.Unmarshal(conf.Order, &x.order); err != nil || len(x.order) != len(shape) {
				return nil, fmt.Errorf("transpose: order %s is no permutation of %d axes", conf.Order, len(shape))
			}
			seen := make([]bool, len(shape))
			for _, o := range x.order {
				if o < 0 || o >= len(shape) || seen[o] {
					return nil, fmt.Errorf("transpose: order %s is no permutation", conf.Order)
				}
				seen[o] = true
			}
			if stage != 0 {
				return nil, errors.New("transpose after the array to bytes codec")
			}
			next := make([]int64, len(shape))
			for i, o := range x.order {
				next[i] = shape[o]
			}
			shape = next
			ch.aa = append(ch.aa, x)
		case "bytes":
			var conf struct {
				Endian string `json:"endian"`
			}
			if err := arrayConf(c, &conf); err != nil {
				return nil, err
			}
			switch conf.Endian {
			case "big":
				x.big = true
			case "little":
			case "":
				if d.unit() > 1 {
					return nil, errors.New("bytes: endian is missing")
				}
			default:
				return nil, fmt.Errorf("bytes: endian %q", conf.Endian)
			}
			if stage != 0 {
				return nil, errors.New("two array to bytes codecs")
			}
			ch.ab, stage = x, 1
		case "sharding_indexed":
			var conf struct {
				ChunkShape    []int64         `json:"chunk_shape"`
				Codecs        json.RawMessage `json:"codecs"`
				IndexCodecs   json.RawMessage `json:"index_codecs"`
				IndexLocation string          `json:"index_location"`
			}
			if err := arrayConf(c, &conf); err != nil {
				return nil, err
			}
			if stage != 0 {
				return nil, errors.New("two array to bytes codecs")
			}
			if len(conf.ChunkShape) != len(shape) {
				return nil, errors.New("sharding: chunk_shape has another number of axes")
			}
			for i, n := range conf.ChunkShape {
				if n <= 0 || shape[i]%n != 0 {
					return nil, fmt.Errorf("sharding: chunk_shape %v does not divide %v", conf.ChunkShape, shape)
				}
			}
			sh := &arrayShard{inner: conf.ChunkShape}
			switch conf.IndexLocation {
			case "start":
				sh.atStart = true
			case "end", "":
			default:
				return nil, fmt.Errorf("sharding: index_location %q", conf.IndexLocation)
			}
			var err error
			if sh.chain, err = parseArrayChain(conf.Codecs, d, conf.ChunkShape); err != nil {
				return nil, fmt.Errorf("sharding: %w", err)
			}
			per := make([]int64, len(shape)+1)
			for i := range shape {
				per[i] = shape[i] / conf.ChunkShape[i]
			}
			per[len(shape)] = 2
			if sh.index, err = parseArrayChain(conf.IndexCodecs, arrayDType{"uint64", 8, 'u'}, per); err != nil {
				return nil, fmt.Errorf("sharding: index: %w", err)
			}
			for _, b := range sh.index.bb {
				if b.name != "crc32c" {
					return nil, fmt.Errorf("sharding: index codec %s has no fixed size", b.name)
				}
			}
			if sh.index.ab.shard != nil {
				return nil, errors.New("sharding: an index of shards")
			}
			x.shard = sh
			ch.ab, stage = x, 1
		case "gzip", "zstd", "crc32c":
			switch c.Name {
			case "gzip":
				var conf struct {
					Level *int `json:"level"`
				}
				if err := arrayConf(c, &conf); err != nil {
					return nil, err
				}
				if conf.Level == nil || *conf.Level < 0 || *conf.Level > 9 {
					return nil, errors.New("gzip: level is not 0 to 9")
				}
				x.level = *conf.Level
			case "zstd":
				var conf struct {
					Level    *int  `json:"level"`
					Checksum *bool `json:"checksum"`
				}
				if err := arrayConf(c, &conf); err != nil {
					return nil, err
				}
				if conf.Level == nil || conf.Checksum == nil || *conf.Level < -131072 || *conf.Level > 22 {
					return nil, errors.New("zstd: level and checksum are required")
				}
				x.level, x.checksum = *conf.Level, *conf.Checksum
			default:
				if err := arrayConf(c, &struct{}{}); err != nil {
					return nil, err
				}
			}
			if stage != 1 {
				return nil, fmt.Errorf("%s before the array to bytes codec", c.Name)
			}
			ch.bb = append(ch.bb, x)
		default:
			return nil, fmt.Errorf("codec %q is not known here", c.Name)
		}
	}
	if stage != 1 {
		return nil, errors.New("no array to bytes codec")
	}
	return ch, nil
}

// json writes the chain back; jsonOf is the form of one codec.
func (ch *arrayChain) codecs() []arrayCodec { return slices.Concat(ch.aa, []arrayCodec{ch.ab}, ch.bb) }

func (c arrayCodec) jsonOf() any {
	conf := map[string]any{}
	switch c.name {
	case "transpose":
		conf["order"] = c.order
	case "bytes":
		conf["endian"] = map[bool]string{true: "big", false: "little"}[c.big]
	case "gzip":
		conf["level"] = c.level
	case "zstd":
		conf["level"], conf["checksum"] = c.level, c.checksum
	case "sharding_indexed":
		conf["chunk_shape"] = c.shard.inner
		conf["codecs"] = c.shard.chain.jsonOf()
		conf["index_codecs"] = c.shard.index.jsonOf()
		conf["index_location"] = map[bool]string{true: "start", false: "end"}[c.shard.atStart]
	case "crc32c":
		return map[string]any{"name": c.name}
	}
	return map[string]any{"name": c.name, "configuration": conf}
}

func (ch *arrayChain) jsonOf() []any {
	var l []any
	for _, c := range ch.codecs() {
		l = append(l, c.jsonOf())
	}
	return l
}

// names lists the codecs, those of shards in brackets.
func (ch *arrayChain) names() []string {
	var l []string
	for _, c := range ch.codecs() {
		n := c.name
		if c.shard != nil {
			n += "[" + strings.Join(c.shard.chain.names(), ",") + "]"
		}
		l = append(l, n)
	}
	return l
}

// sameBytes says whether two chains make the same bytes of the same elements.
func (ch *arrayChain) sameBytes(o *arrayChain) bool {
	a, b := ch.jsonOf(), o.jsonOf()
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

func arrayProd(shape []int64) int64 {
	n := int64(1)
	for _, v := range shape {
		n *= v
	}
	return n
}

// arrayStrides are the C order strides of shape, in elements.
func arrayStrides(shape []int64) []int64 {
	st := make([]int64, len(shape))
	n := int64(1)
	for i := len(shape) - 1; i >= 0; i-- {
		st[i] = n
		n *= shape[i]
	}
	return st
}

// arrayTranspose returns the elements of src (shape, C order) as dst with axis i of dst axis order[i] of src.
func arrayTranspose(src []byte, shape []int64, order []int, size int) []byte {
	nd := len(shape)
	out := make([]byte, len(src))
	if nd == 0 || len(src) == 0 {
		copy(out, src)
		return out
	}
	sst := arrayStrides(shape)
	dshape := make([]int64, nd)
	dst := make([]int64, nd) // strides of src in the order of dst's axes
	for i, o := range order {
		dshape[i], dst[i] = shape[o], sst[o]
	}
	idx := make([]int64, nd)
	n := arrayProd(dshape)
	last := nd - 1
	for k := int64(0); k < n; {
		base := int64(0)
		for i := 0; i < last; i++ {
			base += idx[i] * dst[i]
		}
		run := dshape[last]
		step := dst[last] * int64(size)
		so := base * int64(size)
		do := k * int64(size)
		if step == int64(size) {
			copy(out[do:do+run*int64(size)], src[so:so+run*int64(size)])
		} else {
			for j := int64(0); j < run; j++ {
				copy(out[do+j*int64(size):do+(j+1)*int64(size)], src[so+j*step:so+j*step+int64(size)])
			}
		}
		k += run
		for i := last - 1; i >= 0; i-- {
			if idx[i]++; idx[i] < dshape[i] {
				break
			}
			idx[i] = 0
		}
	}
	return out
}

func arrayInverse(order []int) []int {
	inv := make([]int, len(order))
	for i, o := range order {
		inv[o] = i
	}
	return inv
}

func arraySwap(b []byte, unit int) {
	if unit <= 1 {
		return
	}
	for i := 0; i+unit <= len(b); i += unit {
		slices.Reverse(b[i : i+unit])
	}
}

// encode turns elements (C order, little endian, of shape) into the bytes of a chunk. Sharding goes through encodeShard.
func (ch *arrayChain) encode(elems []byte, shape []int64, d arrayDType) ([]byte, error) {
	if ch.ab.shard != nil {
		return nil, errors.New("array: a shard is encoded by its inner chunks")
	}
	b := elems
	shape = slices.Clone(shape)
	for _, c := range ch.aa {
		b = arrayTranspose(b, shape, c.order, d.size)
		next := make([]int64, len(shape))
		for i, o := range c.order {
			next[i] = shape[o]
		}
		shape = next
	}
	if ch.ab.big && d.unit() > 1 {
		if len(ch.aa) == 0 {
			b = slices.Clone(b)
		}
		arraySwap(b, d.unit())
	}
	return ch.encodeBytes(b)
}

func (ch *arrayChain) encodeBytes(b []byte) ([]byte, error) {
	for _, c := range ch.bb {
		switch c.name {
		case "gzip":
			var buf bytes.Buffer
			w, err := gzip.NewWriterLevel(&buf, c.level)
			if err != nil {
				return nil, err
			}
			w.Write(b)
			if err := w.Close(); err != nil {
				return nil, err
			}
			b = buf.Bytes()
		case "zstd":
			b = arrayZstd(b, c.checksum)
		case "crc32c":
			b = binary.LittleEndian.AppendUint32(slices.Clip(b), crc32.Checksum(b, arrayCastagnoli))
		}
	}
	return b, nil
}

// decodeBytes undoes the bytes to bytes codecs; want is the size that comes out of the last one, if known (else -1).
func (ch *arrayChain) decodeBytes(b []byte, want int64) ([]byte, error) {
	for i := len(ch.bb) - 1; i >= 0; i-- {
		c := ch.bb[i]
		w := int64(-1)
		if i == 0 {
			w = want
		}
		switch c.name {
		case "crc32c":
			if len(b) < arrayCrc32cBytes {
				return nil, fmt.Errorf("%w: shorter than its checksum", errArrayDamaged)
			}
			n := len(b) - arrayCrc32cBytes
			if crc32.Checksum(b[:n], arrayCastagnoli) != binary.LittleEndian.Uint32(b[n:]) {
				return nil, fmt.Errorf("%w: crc32c does not match", errArrayDamaged)
			}
			b = b[:n]
		case "gzip":
			r, err := gzip.NewReader(bytes.NewReader(b))
			if err != nil {
				return nil, fmt.Errorf("%w: gzip: %v", errArrayDamaged, err)
			}
			lim := int64(arrayMaxChunk)
			if w >= 0 {
				lim = w
			}
			out, err := io.ReadAll(io.LimitReader(r, lim+1))
			if err == nil {
				_, err = io.Copy(io.Discard, r) // the trailer is checked
			}
			if err != nil || int64(len(out)) > lim {
				return nil, fmt.Errorf("%w: gzip: %v", errArrayDamaged, cmp.Or(err, errors.New("too long")))
			}
			b = out
		case "zstd":
			out, err := arrayUnzstd(b, w)
			if err != nil {
				return nil, fmt.Errorf("%w: zstd: %v", errArrayDamaged, err)
			}
			b = out
		}
	}
	return b, nil
}

// decode turns the bytes of a chunk (not a shard) into elements in C order, little endian.
func (ch *arrayChain) decode(raw []byte, shape []int64, d arrayDType) ([]byte, error) {
	n := arrayProd(shape) * int64(d.size)
	if n > arrayMaxChunk {
		return nil, arrayErr("a chunk of %d bytes is larger than %d", n, arrayMaxChunk)
	}
	b, err := ch.decodeBytes(raw, n)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) != n {
		return nil, fmt.Errorf("%w: %d bytes where %d were expected", errArrayDamaged, len(b), n)
	}
	if ch.ab.big && d.unit() > 1 {
		if &b[0] == &raw[0] {
			b = slices.Clone(b)
		}
		arraySwap(b, d.unit())
	}
	shapes := [][]int64{slices.Clone(shape)}
	for _, c := range ch.aa {
		s := shapes[len(shapes)-1]
		next := make([]int64, len(s))
		for i, o := range c.order {
			next[i] = s[o]
		}
		shapes = append(shapes, next)
	}
	for i := len(ch.aa) - 1; i >= 0; i-- {
		b = arrayTranspose(b, shapes[i+1], arrayInverse(ch.aa[i].order), d.size)
	}
	if len(b) > 0 && len(raw) > 0 && &b[0] == &raw[0] {
		b = slices.Clone(b)
	}
	return b, nil
}

// ---- shards -----------------------------------------------------------------------

// indexSize is the length of a shard's index for per inner chunks.
func (sh *arrayShard) indexSize(per int64) int64 {
	n := per * arrayIndexEntry
	for range sh.index.bb {
		n += arrayCrc32cBytes
	}
	return n
}

// readIndex reads an index's entries: offset and length of each inner chunk in C order.
func (sh *arrayShard) readIndex(b []byte, per []int64) ([]uint64, error) {
	n := arrayProd(per)
	shape := append(slices.Clone(per), 2)
	elems, err := sh.index.decode(b, shape, arrayDType{"uint64", 8, 'u'})
	if err != nil {
		return nil, err
	}
	out := make([]uint64, 2*n)
	for i := range out {
		out[i] = binary.LittleEndian.Uint64(elems[8*i:])
	}
	return out, nil
}

func (sh *arrayShard) writeIndex(ix []uint64, per []int64) ([]byte, error) {
	elems := make([]byte, 8*len(ix))
	for i, v := range ix {
		binary.LittleEndian.PutUint64(elems[8*i:], v)
	}
	return sh.index.encode(elems, append(slices.Clone(per), 2), arrayDType{"uint64", 8, 'u'})
}

// ---- zstd ---------------------------------------------------------------------------

// arrayUnzstd decodes zstd frames and checks the content checksum of each that has one.
func arrayUnzstd(b []byte, want int64) ([]byte, error) {
	if want < 0 { // the frame says how long, or the chunk is limited
		want = arrayMaxChunk
		if len(b) >= 6 && binary.LittleEndian.Uint32(b) == repZSmagicStd {
			if n := repZSfhdLen(b[4]); len(b) >= 4+n {
				if fh, err := repZSparseFrameHeader(b[4:4+n], repZSDefaultLimits()); err == nil && fh.hasFCS && int64(fh.fcs) <= arrayMaxChunk {
					want = int64(fh.fcs)
				}
			}
		}
	}
	return pqUnzstdCheck(b, int(want), nil, true)
}

// arrayZstd writes p as one zstd frame. Matches are found greedily by a hash of four bytes; literals stay raw and the
// sequences use the predefined tables, so the frame needs no table of its own. A block that this does not shorten is raw.
func arrayZstd(p []byte, checksum bool) []byte {
	out := binary.LittleEndian.AppendUint32(make([]byte, 0, len(p)/2+32), repZSmagicStd)
	n := uint64(len(p))
	var fcs []byte
	var code byte
	switch {
	case n < 256:
		fcs = []byte{byte(n)}
	case n < 65536+256:
		code, fcs = 1, binary.LittleEndian.AppendUint16(nil, uint16(n-256))
	case n < 1<<32:
		code, fcs = 2, binary.LittleEndian.AppendUint32(nil, uint32(n))
	default:
		code, fcs = 3, binary.LittleEndian.AppendUint64(nil, n)
	}
	fhd := code<<6 | 1<<5
	if checksum {
		fhd |= 1 << 2
	}
	out = append(append(out, fhd), fcs...)
	m := newArrayMatcher(p)
	rep := [3]int{1, 4, 8} // the decoder's repeated offsets, which stay from block to block
	if len(p) == 0 {
		out = append(out, repZSblockHeader(true, repZSBlockRaw, 0)...)
	}
	for start := 0; start < len(p); {
		end := min(len(p), start+repZSmaxBlock)
		last := end == len(p)
		block := p[start:end]
		if same := bytes.Count(block, block[:1]) == len(block); same {
			out = append(append(out, repZSblockHeader(last, repZSBlockRLE, len(block))...), block[0])
			for i := start; i+4 <= end; i += 64 {
				m.insert(i)
			}
			start = end
			continue
		}
		before := rep
		var trip []repZSseqRec
		var lits []byte
		lit := start
		for i := start; i+4 <= end; {
			c, n := m.find(i, end, lit, rep[0])
			if n == 0 {
				m.insert(i)
				i += 1 + (i-lit)>>8 // faster over what does not repeat
				continue
			}
			for c > 0 && i > lit && p[c-1] == p[i-1] && n < arrayZstdMaxMatch { // back over literals
				c, i, n = c-1, i-1, n+1
			}
			off := i - c
			r := repZSseqRec{ll: uint32(i - lit), ml: uint32(n), of: uint32(off) + 3}
			if r.ll > 0 && off == rep[0] {
				r.of = 1
			} else {
				rep = [3]int{off, rep[0], rep[1]}
			}
			trip = append(trip, r)
			lits = append(lits, p[lit:i]...)
			for k := i; k < i+n && k+4 <= end; k += max(1, n/32) {
				m.insert(k)
			}
			i += n
			lit = i
		}
		lits = append(lits, p[lit:end]...)
		var comp []byte
		if body, err := arrayZstdBlock(lits, trip); err == nil && len(body) < len(block) && (len(trip) > 0 || len(lits) >= 64) {
			comp = body
		}
		if comp != nil {
			out = append(append(out, repZSblockHeader(last, repZSBlockCompressed, len(comp))...), comp...)
		} else {
			out = append(append(out, repZSblockHeader(last, repZSBlockRaw, len(block))...), block...)
			rep = before // a raw block leaves the decoder's offsets as they were
		}
		start = end
	}
	if checksum {
		x := repZSnewXXH64()
		x.write(p)
		out = binary.LittleEndian.AppendUint32(out, uint32(x.sum()))
	}
	return out
}

func arrayZstdBlock(lits []byte, trip []repZSseqRec) ([]byte, error) {
	l, ok := arrayHuffLiterals(lits)
	if !ok {
		form := uint8(0)
		switch {
		case len(lits) > 4095:
			form = 3
		case len(lits) > 31:
			form = 1
		}
		h, err := repZSlitHeader(repZSlitRaw, form, len(lits), 0)
		if err != nil {
			return nil, err
		}
		l = append(h, lits...)
	}
	out := append(l, repZSseqCountHeader(len(trip))...)
	if len(trip) == 0 {
		return out, nil
	}
	seqs, err := arrayZstdSeqs(trip)
	if err != nil {
		return nil, err
	}
	return append(out, seqs...), nil
}

const arrayZstdMaxMatch = 131074

// arrayZstdSeqs codes the sequences of a block with the predefined tables or with tables of their own, whichever is shorter.
func arrayZstdSeqs(trip []repZSseqRec) ([]byte, error) {
	var best []byte
	if len(trip) < 64 { // with more, tables of their own always paid in the development set
		pre, err := repZSencodeSeqs(repZSpredTables, trip, [3]uint32{})
		if err != nil {
			return nil, err
		}
		best = append([]byte{0}, pre...)
	}
	fallback := func() ([]byte, error) {
		if best != nil {
			return best, nil
		}
		pre, err := repZSencodeSeqs(repZSpredTables, trip, [3]uint32{})
		return append([]byte{0}, pre...), err
	}
	var hist [3][64]int
	for _, t := range trip {
		hist[repZSiLL][repZSllCode(t.ll)]++
		hist[repZSiOF][repZSofCode(t.of)]++
		hist[repZSiML][repZSmlCode(t.ml)]++
	}
	var tabs [3]*repZSfseTable
	var modes byte
	var desc []byte
	for k := 0; k < 3; k++ {
		h := hist[k][:repZSmaxSym[k]+1]
		top, distinct := 0, 0
		for s, c := range h {
			if c > 0 {
				top, distinct = s, distinct+1
			}
		}
		if distinct == 1 {
			tabs[k] = repZSrleTable(uint8(top))
			modes |= 1 << uint(6-2*k)
			desc = append(desc, byte(top))
			continue
		}
		acc := min(repZSmaxAcc[k], max(5, bits.Len(uint(len(trip)))))
		for 1<<acc < distinct {
			acc++
		}
		if acc > repZSmaxAcc[k] {
			return fallback()
		}
		norm := arrayNormalize(h[:top+1], len(trip), acc)
		t, err := repZSbuildFSE(norm, acc)
		if err != nil {
			return fallback()
		}
		t.initEnc()
		tabs[k] = t
		modes |= 2 << uint(6-2*k)
		desc = append(desc, arrayFSEDesc(norm, acc)...)
	}
	own, err := repZSencodeSeqs(tabs, trip, [3]uint32{})
	if err != nil {
		return fallback()
	}
	if best == nil || 1+len(desc)+len(own) < len(best) {
		best = append(append([]byte{modes}, desc...), own...)
	}
	return best, nil
}

// arrayNormalize scales counts (of total) to sum to 2^acc, every one that is there at least 1.
func arrayNormalize(h []int, total, acc int) []int16 {
	norm := make([]int16, len(h))
	sum, big := 0, -1
	for s, c := range h {
		if c == 0 {
			continue
		}
		norm[s] = int16(max(1, c*(1<<acc)/total))
		sum += int(norm[s])
		if big < 0 || norm[s] > norm[big] {
			big = s
		}
	}
	for d := 1<<acc - sum; d != 0; { // the rest goes to (or comes from) the most frequent, keeping each above 0
		if d > 0 {
			norm[big] += int16(d)
			break
		}
		take := min(-d, int(norm[big])-1)
		norm[big] -= int16(take)
		d += take
		if d != 0 {
			big = -1
			for s := range norm {
				if norm[s] > 1 && (big < 0 || norm[s] > norm[big]) {
					big = s
				}
			}
			if big < 0 {
				break
			}
		}
	}
	return norm
}

// arrayMatcher finds earlier occurrences of four bytes by chains of a hash, over a window that is a power of two.
type arrayMatcher struct {
	p    []byte
	head []int32
	prev []int32
	mask int
}

const (
	arrayZstdHashBits = 16
	arrayZstdDepth    = 8
)

func newArrayMatcher(p []byte) *arrayMatcher {
	w := 1 << bits.Len(uint(max(len(p), 1)))
	w = min(w, arrayZstdWindow)
	m := &arrayMatcher{p: p, head: make([]int32, 1<<arrayZstdHashBits), prev: make([]int32, w), mask: w - 1}
	for i := range m.head {
		m.head[i] = -1
	}
	return m
}

func (m *arrayMatcher) hash(i int) uint32 {
	return binary.LittleEndian.Uint32(m.p[i:]) * 2654435761 >> (32 - arrayZstdHashBits)
}

func (m *arrayMatcher) insert(i int) {
	if i+4 > len(m.p) {
		return
	}
	h := m.hash(i)
	m.prev[i&m.mask] = m.head[h]
	m.head[h] = int32(i)
}

// find gives the source and length of the best match at i that ends by end, preferring the repeated offset rep while
// literals come before it; length 0: none of at least four bytes.
func (m *arrayMatcher) find(i, end, lit, rep int) (src, n int) {
	p := m.p
	limit := min(end-i, arrayZstdMaxMatch)
	length := func(c int) int {
		k := 0
		for k+8 <= limit {
			if x := binary.LittleEndian.Uint64(p[c+k:]) ^ binary.LittleEndian.Uint64(p[i+k:]); x != 0 {
				return k + bits.TrailingZeros64(x)/8
			}
			k += 8
		}
		for k < limit && p[c+k] == p[i+k] {
			k++
		}
		return k
	}
	if i > lit && rep <= i && binary.LittleEndian.Uint32(p[i-rep:]) == binary.LittleEndian.Uint32(p[i:]) {
		src, n = i-rep, length(i-rep)
	}
	want := binary.LittleEndian.Uint32(p[i:])
	c := int(m.head[m.hash(i)])
	for d := 0; d < arrayZstdDepth && c >= 0 && i-c <= m.mask && c < i; d++ {
		if binary.LittleEndian.Uint32(p[c:]) == want {
			if k := length(c); k > n+2 || n == 0 && k >= 4 {
				src, n = c, k
			}
		}
		next := int(m.prev[c&m.mask])
		if next >= c {
			break
		}
		c = next
	}
	if n < 4 {
		return 0, 0
	}
	return src, n
}

// ---- metadata --------------------------------------------------------------------

// arrayNode is a node of a hierarchy: its metadata as it was read, and for an array what it means.
type arrayNode struct {
	path  string // "" is the root
	group bool
	doc   map[string]json.RawMessage
	raw   []byte

	dtype  arrayDType
	shape  []int64
	chunk  []int64 // of the grid
	sep    string
	v2     bool
	fill   []byte
	chain  *arrayChain
	opaque string // why it is not understood
}

// keyOf is the name of a grid cell below the array.
func (a *arrayNode) keyOf(c []int64) string {
	parts := make([]string, len(c))
	for i, v := range c {
		parts[i] = strconv.FormatInt(v, 10)
	}
	if a.v2 {
		if len(c) == 0 {
			return "0"
		}
		return strings.Join(parts, a.sep)
	}
	return strings.Join(append([]string{"c"}, parts...), a.sep)
}

// fileOf is the path of a cell in the tree.
func (a *arrayNode) fileOf(c []int64) string { return path.Join(a.path, a.keyOf(c)) }

// cellOf reads a key below the array; false: it is no key of a cell in the grid.
func (a *arrayNode) cellOf(key string) ([]int64, bool) {
	var parts []string
	if a.v2 {
		if len(a.shape) == 0 {
			return nil, key == "0"
		}
		parts = strings.Split(key, a.sep)
	} else {
		rest, ok := strings.CutPrefix(key, "c")
		if !ok {
			return nil, false
		}
		if len(a.shape) == 0 {
			return nil, rest == ""
		}
		rest, ok = strings.CutPrefix(rest, a.sep)
		if !ok {
			return nil, false
		}
		parts = strings.Split(rest, a.sep)
	}
	if len(parts) != len(a.shape) {
		return nil, false
	}
	c := make([]int64, len(parts))
	grid := a.grid()
	for i, p := range parts {
		v, err := strconv.ParseInt(p, 10, 64)
		if err != nil || v < 0 || v >= max(grid[i], 1) || p != strconv.FormatInt(v, 10) {
			return nil, false
		}
		c[i] = v
	}
	return c, true
}

// grid is the number of cells along each axis.
func (a *arrayNode) grid() []int64 {
	g := make([]int64, len(a.shape))
	for i := range g {
		g[i] = (a.shape[i] + a.chunk[i] - 1) / a.chunk[i]
	}
	return g
}

func parseArrayNode(p string, b []byte) (*arrayNode, error) {
	n := &arrayNode{path: p, raw: b}
	if len(b) > arrayMaxMeta {
		return nil, arrayErr("%s: metadata of %d bytes", p, len(b))
	}
	if err := json.Unmarshal(b, &n.doc); err != nil {
		return nil, arrayErr("%s/%s: %v", p, arrayMetaName, err)
	}
	var format int
	var typ string
	json.Unmarshal(n.doc["zarr_format"], &format)
	json.Unmarshal(n.doc["node_type"], &typ)
	if format != 3 {
		n.opaque = fmt.Sprintf("zarr_format %s", n.doc["zarr_format"])
		return n, nil
	}
	switch typ {
	case "group":
		n.group = true
		for k := range n.doc {
			if !slices.Contains([]string{"zarr_format", "node_type", "attributes"}, k) && !arrayLenient(n.doc[k]) {
				n.opaque = fmt.Sprintf("field %q", k)
			}
		}
		return n, nil
	case "array":
	default:
		return nil, arrayErr("%s: node_type %q", p, typ)
	}
	n.opaque = n.understand()
	return n, nil
}

// arrayLenient says whether an unknown field may be passed over.
func arrayLenient(raw json.RawMessage) bool {
	var x struct {
		MustUnderstand *bool `json:"must_understand"`
	}
	return json.Unmarshal(raw, &x) == nil && x.MustUnderstand != nil && !*x.MustUnderstand
}

// understand reads what an array's metadata say; the answer is why they are not understood, or "".
func (n *arrayNode) understand() string {
	known := []string{"zarr_format", "node_type", "shape", "data_type", "chunk_grid", "chunk_key_encoding", "fill_value", "codecs", "attributes", "storage_transformers", "dimension_names"}
	for k, v := range n.doc {
		if !slices.Contains(known, k) && !arrayLenient(v) {
			return fmt.Sprintf("field %q", k)
		}
	}
	if st := n.doc["storage_transformers"]; len(st) > 0 && string(st) != "null" && string(st) != "[]" {
		return "storage transformers"
	}
	if err := json.Unmarshal(n.doc["shape"], &n.shape); err != nil || len(n.shape) > arrayMaxDims {
		return "shape"
	}
	for _, v := range n.shape {
		if v < 0 {
			return "shape"
		}
	}
	var err error
	if n.dtype, err = parseArrayDType(n.doc["data_type"]); err != nil {
		return err.Error()
	}
	var grid struct {
		Name          string `json:"name"`
		Configuration struct {
			ChunkShape []int64 `json:"chunk_shape"`
		} `json:"configuration"`
	}
	if json.Unmarshal(n.doc["chunk_grid"], &grid) != nil || grid.Name != "regular" || len(grid.Configuration.ChunkShape) != len(n.shape) {
		return "chunk grid is not regular"
	}
	n.chunk = grid.Configuration.ChunkShape
	for _, c := range n.chunk {
		if c <= 0 {
			return "chunk shape"
		}
	}
	if arrayProd(n.chunk)*int64(n.dtype.size) > arrayMaxChunk {
		return fmt.Sprintf("chunks of more than %d bytes", arrayMaxChunk)
	}
	var keys struct {
		Name          string `json:"name"`
		Configuration struct {
			Separator *string `json:"separator"`
		} `json:"configuration"`
	}
	if json.Unmarshal(n.doc["chunk_key_encoding"], &keys) != nil {
		return "chunk key encoding"
	}
	switch keys.Name {
	case "default":
		n.sep = "/"
	case "v2":
		n.sep, n.v2 = ".", true
	default:
		return fmt.Sprintf("chunk key encoding %q", keys.Name)
	}
	if s := keys.Configuration.Separator; s != nil {
		if *s != "/" && *s != "." {
			return fmt.Sprintf("separator %q", *s)
		}
		n.sep = *s
	}
	if n.fill, err = parseArrayFill(n.doc["fill_value"], n.dtype); err != nil {
		return err.Error()
	}
	if n.chain, err = parseArrayChain(n.doc["codecs"], n.dtype, n.chunk); err != nil {
		return err.Error()
	}
	if dn := n.doc["dimension_names"]; len(dn) > 0 && string(dn) != "null" {
		var names []*string
		if json.Unmarshal(dn, &names) != nil || len(names) != len(n.shape) {
			return "dimension_names"
		}
	}
	return ""
}

// metaJSON writes an array's metadata with chain and grid as given, keeping its other fields.
func (n *arrayNode) metaJSON(chunk []int64, chain *arrayChain) ([]byte, error) {
	doc := map[string]any{}
	for k, v := range n.doc {
		doc[k] = v
	}
	doc["chunk_grid"] = map[string]any{"name": "regular", "configuration": map[string]any{"chunk_shape": chunk}}
	doc["codecs"] = chain.jsonOf()
	return json.MarshalIndent(doc, "", "  ")
}

// arrayNewMeta checks the metadata of a new array or group.
func arrayNewMeta(p string, b []byte) (*arrayNode, error) {
	n, err := parseArrayNode(p, b)
	if err != nil {
		return nil, err
	}
	if n.opaque != "" {
		return nil, arrayErr("%s: %s is not understood here", cmp.Or(p, "/"), n.opaque)
	}
	return n, nil
}

// ---- boxes and selections ------------------------------------------------------------

// arraySel is a box of an array with a step along each axis: the elements start + k*step for k below count.
type arraySel struct {
	start, step, count []int64
}

// parseArraySel reads "0:10,5:20:2,:,3" for an array of shape; "" is all of it. A single index is a box of one.
func parseArraySel(x string, shape []int64, steps bool) (arraySel, error) {
	nd := len(shape)
	s := arraySel{make([]int64, nd), make([]int64, nd), make([]int64, nd)}
	parts := []string{}
	if x = strings.TrimSpace(x); x != "" {
		parts = strings.Split(x, ",")
	}
	if len(parts) > nd {
		return s, arrayErr("region %q has %d axes, the array %d", x, len(parts), nd)
	}
	for i := range nd {
		lo, hi, st := int64(0), shape[i], int64(1)
		if i < len(parts) {
			f := strings.Split(strings.TrimSpace(parts[i]), ":")
			num := func(t string, def int64) (int64, error) {
				if t = strings.TrimSpace(t); t == "" {
					return def, nil
				}
				return strconv.ParseInt(t, 10, 64)
			}
			var err error
			switch len(f) {
			case 1:
				if lo, err = num(f[0], -1); err == nil {
					hi = lo + 1
				}
			case 2, 3:
				lo, err = num(f[0], 0)
				var e2, e3 error
				hi, e2 = num(f[1], shape[i])
				if len(f) == 3 {
					st, e3 = num(f[2], 1)
				}
				err = cmp.Or(err, e2, e3)
			default:
				err = errors.New("too many colons")
			}
			if err != nil || lo < 0 || hi > shape[i] || lo > hi || st < 1 || st > 1 && !steps {
				return s, arrayErr("region %q: axis %d of %d elements: %q", x, i, shape[i], parts[i])
			}
		}
		s.start[i], s.step[i], s.count[i] = lo, st, (hi-lo+st-1)/st
	}
	return s, nil
}

func (s arraySel) String() string {
	var l []string
	for i := range s.start {
		x := fmt.Sprintf("%d:%d", s.start[i], s.start[i]+s.count[i]*s.step[i]-s.step[i]+1)
		if s.count[i] == 0 {
			x = fmt.Sprintf("%d:%d", s.start[i], s.start[i])
		}
		if s.step[i] > 1 {
			x += ":" + strconv.FormatInt(s.step[i], 10)
		}
		l = append(l, x)
	}
	return strings.Join(l, ",")
}

// arrayBox is a box of an array without steps: lo <= x < hi.
type arrayBox struct{ lo, hi []int64 }

func (b arrayBox) empty() bool {
	for i := range b.lo {
		if b.lo[i] >= b.hi[i] {
			return true
		}
	}
	return false
}

func (b arrayBox) sel() arraySel {
	s := arraySel{slices.Clone(b.lo), make([]int64, len(b.lo)), make([]int64, len(b.lo))}
	for i := range b.lo {
		s.step[i], s.count[i] = 1, max(0, b.hi[i]-b.lo[i])
	}
	return s
}

// arrayCopy copies count elements along each axis from src (shape ss, C order) at sStart with steps sStep to dst
// (shape ds) at dStart with steps dStep.
func arrayCopy(dst []byte, ds, dStart, dStep []int64, src []byte, ss, sStart, sStep []int64, count []int64, size int) {
	nd := len(count)
	for _, c := range count {
		if c <= 0 {
			return
		}
	}
	z := int64(size)
	if nd == 0 {
		copy(dst[:z], src[:z])
		return
	}
	dst_, sst := arrayStrides(ds), arrayStrides(ss)
	idx := make([]int64, nd)
	last := nd - 1
	run := count[last]
	for {
		d, s := int64(0), int64(0)
		for i := 0; i < last; i++ {
			d += (dStart[i] + idx[i]*dStep[i]) * dst_[i]
			s += (sStart[i] + idx[i]*sStep[i]) * sst[i]
		}
		d, s = d+dStart[last], s+sStart[last]
		if dStep[last] == 1 && sStep[last] == 1 {
			copy(dst[d*z:(d+run)*z], src[s*z:(s+run)*z])
		} else {
			for j := int64(0); j < run; j++ {
				dd, so := (d+j*dStep[last])*z, (s+j*sStep[last])*z
				copy(dst[dd:dd+z], src[so:so+z])
			}
		}
		i := last - 1
		for ; i >= 0; i-- {
			if idx[i]++; idx[i] < count[i] {
				break
			}
			idx[i] = 0
		}
		if i < 0 {
			return
		}
	}
}

// arrayFillOf is n elements of the fill value.
func arrayFillOf(fill []byte, n int64) []byte {
	if volIsZero(fill) {
		return make([]byte, n*int64(len(fill)))
	}
	return bytes.Repeat(fill, int(n))
}

// arrayPart is where a chunk at origin (of shape cs) meets a selection: the steps k of the selection from k0 on, n of
// them along each axis, and where they are in the chunk. false: they do not meet.
func arrayPart(s arraySel, origin, cs, shape []int64) (k0, n, at, step []int64, ok bool) {
	nd := len(origin)
	k0, n, at, step = make([]int64, nd), make([]int64, nd), make([]int64, nd), make([]int64, nd)
	for i := range nd {
		lo, hi := origin[i], min(origin[i]+cs[i], shape[i])
		if s.count[i] == 0 || hi <= lo {
			return k0, n, at, step, false
		}
		first := s.start[i]
		if first < lo {
			first += (lo - first + s.step[i] - 1) / s.step[i] * s.step[i]
		}
		lastSel := s.start[i] + (s.count[i]-1)*s.step[i]
		if first >= hi || first > lastSel {
			return k0, n, at, step, false
		}
		end := min(hi-1, lastSel)
		k0[i] = (first - s.start[i]) / s.step[i]
		n[i] = (end-first)/s.step[i] + 1
		at[i], step[i] = first-origin[i], s.step[i]
	}
	return k0, n, at, step, true
}

// arrayAllFill says whether the elements of a chunk at origin that lie inside the array are all the fill value.
func arrayAllFill(elems []byte, cs, origin, shape []int64, fill []byte) bool {
	box := arrayBox{origin, make([]int64, len(cs))}
	for i := range cs {
		box.hi[i] = min(origin[i]+cs[i], shape[i])
	}
	s := box.sel()
	n := arrayProd(s.count)
	if n == 0 {
		return true
	}
	if n == arrayProd(cs) {
		return arrayIsFill(elems, fill)
	}
	part := make([]byte, n*int64(len(fill)))
	zero := make([]int64, len(cs))
	ones := slices.Repeat([]int64{1}, len(cs))
	rel := make([]int64, len(cs))
	arrayCopy(part, s.count, zero, ones, elems, cs, rel, ones, s.count, len(fill))
	return arrayIsFill(part, fill)
}

func arrayIsFill(b, fill []byte) bool {
	if volIsZero(fill) {
		return volIsZero(b)
	}
	for i := 0; i < len(b); i += len(fill) {
		if !bytes.Equal(b[i:i+len(fill)], fill) {
			return false
		}
	}
	return true
}

// arrayInside is the part of a chunk inside the array, as elements in C order.
func arrayInside(elems []byte, cs, origin, shape []int64, size int) []byte {
	box := arrayBox{make([]int64, len(cs)), make([]int64, len(cs))}
	full := true
	for i := range cs {
		box.hi[i] = min(cs[i], shape[i]-origin[i])
		full = full && box.hi[i] == cs[i]
	}
	if full {
		return elems
	}
	s := box.sel()
	out := make([]byte, arrayProd(s.count)*int64(size))
	ones := slices.Repeat([]int64{1}, len(cs))
	arrayCopy(out, s.count, make([]int64, len(cs)), ones, elems, cs, box.lo, ones, s.count, size)
	return out
}

// ---- files of a generation, and what a change puts over them ---------------------------------

// arrayFiles reads the files of one generation, with the files that a change has made so far laid over them.
type arrayFiles struct {
	rd    *FileTreeReader // nil: a new tree
	over  map[string]*arrayFile
	nodes map[string]*arrayNode
	ix    map[string][]uint64 // shard indexes read, by file
}

// arrayFile is a file as a change makes it: its bytes and where its chunks must end (nil: removed).
type arrayFile struct {
	b    []byte
	cuts []int64
	gone bool
}

type arraySrc interface {
	size() int64
	readAt(off, n int64) ([]byte, error)
}

type arrayBytes []byte

func (b arrayBytes) size() int64 { return int64(len(b)) }
func (b arrayBytes) readAt(off, n int64) ([]byte, error) {
	if off < 0 || n < 0 || off > int64(len(b)) || n > int64(len(b))-off {
		return nil, fmt.Errorf("%w: a range of %d bytes at %d past the end at %d", errArrayDamaged, n, off, len(b))
	}
	return b[off : off+n], nil
}

type arrayTreeFile struct {
	f *FileTreeFileReader
}

func (t arrayTreeFile) size() int64 { return t.f.Info.Size }
func (t arrayTreeFile) readAt(off, n int64) ([]byte, error) {
	if off < 0 || n < 0 || off > t.f.Info.Size || n > t.f.Info.Size-off {
		return nil, fmt.Errorf("%w: %s: a range of %d bytes at %d past the end at %d", errArrayDamaged, t.f.Info.Path, n, off, t.f.Info.Size)
	}
	if n > arrayMaxChunk+1<<20 {
		return nil, arrayErr("%s: a range of %d bytes", t.f.Info.Path, n)
	}
	b := make([]byte, n)
	_, err := t.f.ReadAt(b, off)
	if err == io.EOF && n == 0 {
		err = nil
	}
	return b, err
}

// open gives a file's source; nil: there is none.
func (f *arrayFiles) open(p string) (arraySrc, error) {
	if x := f.over[p]; x != nil {
		if x.gone {
			return nil, nil
		}
		return arrayBytes(x.b), nil
	}
	if f.rd == nil {
		return nil, nil
	}
	h, err := f.rd.Open(p)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return arrayTreeFile{h}, nil
}

func (f *arrayFiles) read(p string) ([]byte, error) {
	src, err := f.open(p)
	if err != nil || src == nil {
		return nil, err
	}
	return src.readAt(0, src.size())
}

func (f *arrayFiles) put(p string, b []byte, cuts []int64) {
	delete(f.ix, p)
	if f.over == nil {
		f.over = map[string]*arrayFile{}
	}
	f.over[p] = &arrayFile{b: b, cuts: cuts}
}

func (f *arrayFiles) remove(p string) {
	delete(f.ix, p)
	if f.over == nil {
		f.over = map[string]*arrayFile{}
	}
	f.over[p] = &arrayFile{gone: true}
}

// node reads the node at p; nil: there is none.
func (f *arrayFiles) node(p string) (*arrayNode, error) {
	p = arrayClean(p)
	if n := f.nodes[p]; n != nil {
		return n, nil
	}
	b, err := f.read(path.Join(p, arrayMetaName))
	if err != nil || b == nil {
		return nil, err
	}
	n, err := parseArrayNode(p, b)
	if err != nil {
		return nil, err
	}
	if f.nodes == nil {
		f.nodes = map[string]*arrayNode{}
	}
	f.nodes[p] = n
	return n, nil
}

func (f *arrayFiles) setNode(n *arrayNode) {
	if f.nodes == nil {
		f.nodes = map[string]*arrayNode{}
	}
	f.nodes[n.path] = n
	f.put(path.Join(n.path, arrayMetaName), n.raw, nil)
}

// array reads an array that is understood.
func (f *arrayFiles) array(p string) (*arrayNode, error) {
	n, err := f.node(p)
	switch {
	case err != nil:
		return nil, err
	case n == nil:
		return nil, fmt.Errorf("%w: %q", errNoSuchArray, p)
	case n.group:
		return nil, arrayErr("%q is a group", p)
	case n.opaque != "":
		return nil, fmt.Errorf("%w: %q: %s", errArrayOpaque, p, n.opaque)
	}
	return n, nil
}

func arrayClean(p string) string {
	p = path.Clean("/" + strings.Trim(p, "/"))
	return strings.TrimPrefix(p, "/")
}

// ---- reading ---------------------------------------------------------------------------

// gather puts the elements of a chunk at origin (shape cs) that a selection has into out, which has the selection's
// shape. src holds the chunk's bytes as chain made them.
func (a *arrayNode) gather(src arraySrc, chain *arrayChain, cs, origin []int64, s arraySel, out []byte, st *arrayReadStats) error {
	if chain.ab.shard == nil {
		raw, err := src.readAt(0, src.size())
		if err != nil {
			return err
		}
		st.Bytes += int64(len(raw))
		st.Chunks++
		elems, err := chain.decode(raw, cs, a.dtype)
		if err != nil {
			return err
		}
		k0, n, at, step, ok := arrayPart(s, origin, cs, a.shape)
		if ok {
			arrayCopy(out, s.count, k0, slices.Repeat([]int64{1}, len(cs)), elems, cs, at, step, n, a.dtype.size)
		}
		return nil
	}
	sh := chain.ab.shard
	per := make([]int64, len(cs))
	for i := range cs {
		per[i] = cs[i] / sh.inner[i]
	}
	ix, err := a.readShardIndex(src, sh, per, st)
	if err != nil {
		return err
	}
	return arrayEach(per, func(j int64, ic []int64) error {
		at := make([]int64, len(ic))
		for i := range ic {
			at[i] = origin[i] + ic[i]*sh.inner[i]
		}
		if _, _, _, _, ok := arrayPart(s, at, sh.inner, a.shape); !ok || ix[2*j] == arrayEmpty && ix[2*j+1] == arrayEmpty {
			return nil
		}
		off, n := ix[2*j], ix[2*j+1]
		if off > uint64(src.size()) || n > uint64(src.size())-off {
			return fmt.Errorf("%w: inner chunk %v lies outside its shard", errArrayDamaged, ic)
		}
		b, err := src.readAt(int64(off), int64(n))
		if err != nil {
			return err
		}
		return a.gather(arrayBytes(b), sh.chain, sh.inner, at, s, out, st)
	})
}

func (a *arrayNode) readShardIndex(src arraySrc, sh *arrayShard, per []int64, st *arrayReadStats) ([]uint64, error) {
	isz := sh.indexSize(arrayProd(per))
	if src.size() < isz {
		return nil, fmt.Errorf("%w: a shard of %d bytes has no index of %d", errArrayDamaged, src.size(), isz)
	}
	at := src.size() - isz
	if sh.atStart {
		at = 0
	}
	b, err := src.readAt(at, isz)
	if err != nil {
		return nil, err
	}
	st.Bytes += isz
	st.Indexes++
	return sh.readIndex(b, per)
}

// arrayEach calls fn for each cell of a grid of shape g in C order, with its number.
func arrayEach(g []int64, fn func(j int64, c []int64) error) error {
	n := arrayProd(g)
	c := make([]int64, len(g))
	for j := int64(0); j < n; j++ {
		if err := fn(j, c); err != nil {
			return err
		}
		for i := len(g) - 1; i >= 0; i-- {
			if c[i]++; c[i] < g[i] {
				break
			}
			c[i] = 0
		}
	}
	return nil
}

// cellsOf calls fn for each cell of the grid that a selection meets.
func (a *arrayNode) cellsOf(s arraySel, fn func(c []int64) error) error {
	nd := len(a.shape)
	lo, hi := make([]int64, nd), make([]int64, nd)
	for i := range nd {
		if s.count[i] == 0 {
			return nil
		}
		lo[i] = s.start[i] / a.chunk[i]
		hi[i] = (s.start[i]+(s.count[i]-1)*s.step[i])/a.chunk[i] + 1
	}
	g := make([]int64, nd)
	for i := range g {
		g[i] = hi[i] - lo[i]
	}
	c := make([]int64, nd)
	return arrayEach(g, func(_ int64, r []int64) error {
		for i := range r {
			c[i] = lo[i] + r[i]
		}
		if s.step != nil {
			origin := make([]int64, nd)
			for i := range c {
				origin[i] = c[i] * a.chunk[i]
			}
			if _, _, _, _, ok := arrayPart(s, origin, a.chunk, a.shape); !ok {
				return nil
			}
		}
		return fn(c)
	})
}

// ArrayReadStats says what a selection read.
type ArrayReadStats struct {
	Shape   []int64 `json:"shape"`
	Region  string  `json:"region"`
	Cells   int     `json:"cells"`          // files of the grid that the selection meets and that are there
	Missing int     `json:"cells_missing"`  // ... that are not: the fill value
	Chunks  int     `json:"chunks_decoded"` // chunks or inner chunks decoded
	Indexes int     `json:"shard_indexes"`  // indexes of shards read
	Bytes   int64   `json:"bytes_read"`     // of files
	Out     int64   `json:"bytes"`          // of elements
}

type arrayReadStats = ArrayReadStats

// read gives the elements of a selection in C order, little endian.
func (f *arrayFiles) readSel(a *arrayNode, s arraySel) ([]byte, ArrayReadStats, error) {
	st := ArrayReadStats{Shape: s.count, Region: s.String()}
	n := arrayProd(s.count) * int64(a.dtype.size)
	if n > arrayMaxRead {
		return nil, st, arrayErr("a selection of %d bytes is larger than %d", n, arrayMaxRead)
	}
	out := arrayFillOf(a.fill, arrayProd(s.count))
	err := a.cellsOf(s, func(c []int64) error {
		src, err := f.open(a.fileOf(c))
		if err != nil || src == nil {
			st.Missing++
			return err
		}
		st.Cells++
		origin := make([]int64, len(c))
		for i := range c {
			origin[i] = c[i] * a.chunk[i]
		}
		if err := a.gather(src, a.chain, a.chunk, origin, s, out, &st); err != nil {
			return fmt.Errorf("%s: %w", a.fileOf(c), err)
		}
		return nil
	})
	st.Out = int64(len(out))
	return out, st, err
}

const arrayMaxRead = 2 << 30

// ---- .npy ----------------------------------------------------------------------------

func (d arrayDType) npyDescr() string {
	switch d.kind {
	case 'b':
		return "|b1"
	case 'r':
		return fmt.Sprintf("|V%d", d.size)
	}
	if d.size == 1 {
		return "|" + string(d.kind) + "1"
	}
	return "<" + string(d.kind) + strconv.Itoa(d.size)
}

func arrayNpyHeader(d arrayDType, shape []int64) []byte {
	dims := make([]string, len(shape))
	for i, v := range shape {
		dims[i] = strconv.FormatInt(v, 10)
	}
	t := strings.Join(dims, ", ")
	if len(shape) == 1 {
		t += ","
	}
	h := fmt.Sprintf("{'descr': '%s', 'fortran_order': False, 'shape': (%s), }", d.npyDescr(), t)
	pad := 64 - (10+len(h)+1)%64
	h += strings.Repeat(" ", pad%64) + "\n"
	out := append([]byte("\x93NUMPY\x01\x00"), byte(len(h)), byte(len(h)>>8))
	return append(out, h...)
}

// arrayNpyBody checks the header of a .npy file against what is to be written and returns its elements.
func arrayNpyBody(b []byte, d arrayDType, count []int64) ([]byte, error) {
	if len(b) < 10 || string(b[:6]) != "\x93NUMPY" {
		return nil, arrayErr(".npy: no header")
	}
	var hl, at int
	switch b[6] {
	case 1:
		hl, at = int(binary.LittleEndian.Uint16(b[8:])), 10
	case 2, 3:
		if len(b) < 12 {
			return nil, arrayErr(".npy: no header")
		}
		hl, at = int(binary.LittleEndian.Uint32(b[8:])), 12
	default:
		return nil, arrayErr(".npy: version %d", b[6])
	}
	if len(b) < at+hl {
		return nil, arrayErr(".npy: header past the end")
	}
	h := strings.ReplaceAll(string(b[at:at+hl]), " ", "")
	descr := d.npyDescr()
	if d.size == 1 && d.kind != 'r' {
		descr = descr[1:] // "|u1" or "<u1"
	}
	if !strings.Contains(h, "'descr':'"+d.npyDescr()+"'") && !strings.Contains(h, "'descr':'<"+descr+"'") && !strings.Contains(h, "'descr':'|"+descr+"'") {
		return nil, arrayErr(".npy: the elements are not %s in little endian: %s", d.npyDescr(), h)
	}
	if !strings.Contains(h, "'fortran_order':False") {
		return nil, arrayErr(".npy: Fortran order")
	}
	i := strings.Index(h, "'shape':(")
	if i < 0 {
		return nil, arrayErr(".npy: no shape")
	}
	rest := h[i+len("'shape':("):]
	j := strings.Index(rest, ")")
	if j < 0 {
		return nil, arrayErr(".npy: no shape")
	}
	n := int64(1)
	for _, x := range strings.Split(strings.TrimSuffix(rest[:j], ","), ",") {
		if x == "" {
			continue
		}
		v, err := strconv.ParseInt(x, 10, 64)
		if err != nil || v < 0 {
			return nil, arrayErr(".npy: shape %q", rest[:j])
		}
		n *= v
	}
	if n != arrayProd(count) {
		return nil, arrayErr(".npy: %d elements for a region of %d", n, arrayProd(count))
	}
	return b[at+hl:], nil
}

// ---- changes -----------------------------------------------------------------------------

// ArrayChange is one change of the arrays of a tree: its next generation, or nothing.
type ArrayChange struct {
	Tree   string `json:"tree,omitempty"`
	Create bool   `json:"create,omitempty"` // the tree is new
	Expect uint64 `json:"expect,omitempty"` // refuse unless the head is this generation
	Keep   int    `json:"keep_generations,omitempty"`
	Path   string `json:"path"` // the node

	Define  json.RawMessage `json:"define,omitempty"`  // a new array or group: its zarr.json
	Write   *ArrayWrite     `json:"write,omitempty"`   // elements of a box
	Layout  *ArrayLayout    `json:"layout,omitempty"`  // other chunks, shards or codecs, the same elements
	Pyramid *ArrayPyramid   `json:"pyramid,omitempty"` // levels below a group
	Remove  bool            `json:"remove,omitempty"`  // the node and everything below it

	data []byte // write: the elements, C order, little endian
}

// ArrayWrite writes a box.
type ArrayWrite struct {
	Region string `json:"region"`         // as `array read` takes it, without steps
	Fill   bool   `json:"fill,omitempty"` // the box becomes the fill value; no elements are sent
	Npy    bool   `json:"npy,omitempty"`  // the elements are a .npy file
	Data   []byte `json:"data,omitempty"` // base64; or the body of the request
}

// ArrayLayout says how the same elements are to be stored.
type ArrayLayout struct {
	Shape        []int64         `json:"shape,omitempty"`        // a new shape; what is new is the fill value, what is no longer there goes
	Chunks       []int64         `json:"chunks,omitempty"`       // cells of the grid (files); none: as they are
	Inner        []int64         `json:"inner_chunks,omitempty"` // shards of inner chunks of this shape; none with Unshard: none
	Unshard      bool            `json:"unshard,omitempty"`
	Codecs       json.RawMessage `json:"codecs,omitempty"` // codecs of a chunk, the inner ones of a shard; none: as they are
	IndexAtStart *bool           `json:"index_at_start,omitempty"`
}

// ArrayCommit is the answer to a change.
type ArrayCommit struct {
	Status     string       `json:"status"` // committed, unchanged
	Tree       string       `json:"tree"`
	Generation uint64       `json:"generation"`
	Commitment string       `json:"commitment"`
	Path       string       `json:"path"`
	Files      int          `json:"files_written"`
	Removed    int          `json:"files_removed"`
	Encoded    int          `json:"chunks_encoded"`   // chunks and inner chunks encoded anew
	Kept       int          `json:"chunks_kept"`      // inner chunks of rewritten shards whose bytes stayed
	Emptied    int          `json:"chunks_emptied"`   // that became the fill value and so are not stored
	FileBytes  int64        `json:"file_bytes"`       // of the files written
	StoredNew  int64        `json:"stored_bytes_new"` // of chunks the store did not have
	Levels     []ArrayLevel `json:"levels,omitempty"`
	Old        int          `json:"generations_deleted,omitempty"`
}

// arrayPlan is a change being planned on the head.
type arrayPlan struct {
	s     *Store
	files *arrayFiles
	res   *ArrayCommit
	gen   uint64 // of the head

	pending      []*arrayPending
	pendingBytes int64
}

func arrayOrigin(c, chunk []int64) []int64 {
	o := make([]int64, len(c))
	for i := range c {
		o[i] = c[i] * chunk[i]
	}
	return o
}

// unitShape is the shape of what is encoded by itself: an inner chunk, or the chunk.
func (a *arrayNode) unitShape() []int64 {
	if sh := a.chain.ab.shard; sh != nil {
		return sh.inner
	}
	return a.chunk
}

func (a *arrayNode) unitChain() *arrayChain {
	if sh := a.chain.ab.shard; sh != nil {
		return sh.chain
	}
	return a.chain
}

// arrayUnit is what an edit gives for an inner chunk or chunk: elements, or bytes as they are (raw), or nothing (empty).
type arrayUnit struct {
	elems, raw []byte
	keep       bool // leave it as it is
}

// editCell makes the file of cell c anew. edit is called for each unit (the chunk, or each inner chunk of a shard) with its
// origin and a way to its elements as they are; a unit that it keeps stays byte for byte. The encoding waits until the
// plan flushes its cells, which encodes the units of many cells at once.
func (p *arrayPlan) editCell(a *arrayNode, c []int64, edit func(origin []int64, old func() ([]byte, error)) (arrayUnit, error)) error {
	return p.editCellFrom(a, c, false, edit)
}

// arrayPending is a cell whose units are known and not yet encoded.
type arrayPending struct {
	a     *arrayNode
	file  string
	was   bool
	per   []int64 // shards: inner chunks along each axis
	units []arrayPendingUnit
}

type arrayPendingUnit struct {
	at   []int64
	u    arrayUnit
	raw  []byte
	kept bool
}

const arrayFlushBytes = 256 << 20 // of elements waiting to be encoded

// editCellFrom is editCell; with fresh the file that is there is not read: every unit comes from edit.
func (p *arrayPlan) editCellFrom(a *arrayNode, c []int64, fresh bool, edit func(origin []int64, old func() ([]byte, error)) (arrayUnit, error)) error {
	file := a.fileOf(c)
	src, err := p.files.open(file)
	if err != nil {
		return err
	}
	was := src != nil
	if fresh {
		src = nil
	}
	origin := arrayOrigin(c, a.chunk)
	if a.unitChain().ab.shard != nil {
		return arrayErr("%s: shards inside shards are read, not written", file)
	}
	pc := &arrayPending{a: a, file: file, was: was}
	sh := a.chain.ab.shard
	if sh == nil {
		old := func() ([]byte, error) {
			if src == nil {
				return arrayFillOf(a.fill, arrayProd(a.chunk)), nil
			}
			raw, err := src.readAt(0, src.size())
			if err != nil {
				return nil, err
			}
			return a.chain.decode(raw, a.chunk, a.dtype)
		}
		u, err := edit(origin, old)
		if err != nil || u.keep {
			return err
		}
		pc.units = []arrayPendingUnit{{at: origin, u: u}}
		return p.pend(pc)
	}
	var st arrayReadStats
	pc.per = make([]int64, len(c))
	for i := range pc.per {
		pc.per[i] = a.chunk[i] / sh.inner[i]
	}
	var ix []uint64
	if src != nil {
		if ix, err = a.readShardIndex(src, sh, pc.per, &st); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	inner := func(j int64) ([]byte, error) {
		if ix == nil || ix[2*j] == arrayEmpty && ix[2*j+1] == arrayEmpty {
			return nil, nil
		}
		off, n := ix[2*j], ix[2*j+1]
		if off > uint64(src.size()) || n > uint64(src.size())-off {
			return nil, fmt.Errorf("%w: %s: an inner chunk lies outside the shard", errArrayDamaged, file)
		}
		return src.readAt(int64(off), int64(n))
	}
	changed := false
	err = arrayEach(pc.per, func(j int64, ic []int64) error {
		at := make([]int64, len(ic))
		for i := range ic {
			at[i] = origin[i] + ic[i]*sh.inner[i]
		}
		old := func() ([]byte, error) {
			raw, err := inner(j)
			if err != nil || raw == nil {
				return arrayFillOf(a.fill, arrayProd(sh.inner)), err
			}
			return sh.chain.decode(raw, sh.inner, a.dtype)
		}
		u, err := edit(at, old)
		if err != nil {
			return err
		}
		x := arrayPendingUnit{at: at, u: u}
		if u.keep {
			x.raw, err = inner(j)
			x.kept = x.raw != nil
		} else {
			changed = true
		}
		pc.units = append(pc.units, x)
		return err
	})
	if err != nil || !changed && src != nil {
		return err
	}
	return p.pend(pc)
}

func (p *arrayPlan) pend(pc *arrayPending) error {
	p.pending = append(p.pending, pc)
	for _, u := range pc.units {
		p.pendingBytes += int64(len(u.u.elems))
	}
	if p.pendingBytes >= arrayFlushBytes {
		return p.flushCells()
	}
	return nil
}

// flushCells encodes the units of the pending cells, on several cores, and puts the files in the change.
func (p *arrayPlan) flushCells() error {
	type job struct{ c, u int }
	var jobs []job
	for i, pc := range p.pending {
		for k := range pc.units {
			if x := &pc.units[k]; !x.u.keep && x.u.raw == nil && x.u.elems != nil {
				jobs = append(jobs, job{i, k})
			}
		}
	}
	errs := make([]error, len(jobs))
	parallelFor(len(jobs), maintWorkers(), 1, func(i int) {
		pc := p.pending[jobs[i].c]
		x := &pc.units[jobs[i].u]
		a := pc.a
		unit := a.unitShape()
		if arrayAllFill(x.u.elems, unit, x.at, a.shape, a.fill) {
			x.u.elems = nil
			x.kept = true // counted as emptied below
			return
		}
		x.raw, errs[i] = a.unitChain().encode(x.u.elems, unit, a.dtype)
		x.u.elems = nil
	})
	if err := errors.Join(errs...); err != nil {
		return err
	}
	for _, pc := range p.pending {
		raws := make([][]byte, len(pc.units))
		for k := range pc.units {
			x := &pc.units[k]
			switch {
			case x.u.keep:
				if x.kept {
					p.res.Kept++
				}
			case x.u.raw != nil:
				x.raw = x.u.raw
			case x.raw == nil && x.kept:
				p.res.Emptied++
			case x.raw != nil:
				p.res.Encoded++
			}
			raws[k] = x.raw
		}
		if sh := pc.a.chain.ab.shard; sh != nil {
			b, cuts, err := sh.assemble(pc.per, raws)
			if err != nil {
				return err
			}
			p.place(pc.file, pc.was, b, cuts)
		} else {
			p.place(pc.file, pc.was, raws[0], nil)
		}
	}
	p.pending, p.pendingBytes = nil, 0
	return nil
}

// place puts a file in the change, or removes it (b nil).
func (p *arrayPlan) place(file string, was bool, b []byte, cuts []int64) {
	if b == nil {
		if was {
			p.files.remove(file)
			p.res.Removed++
		}
		return
	}
	p.files.put(file, b, cuts)
	p.res.Files++
	p.res.FileBytes += int64(len(b))
}

// assemble writes a shard of the inner chunks raws (nil: empty), in C order, and says where each ends.
func (sh *arrayShard) assemble(per []int64, raws [][]byte) ([]byte, []int64, error) {
	isz := sh.indexSize(arrayProd(per))
	ix := make([]uint64, 2*len(raws))
	at := int64(0)
	if sh.atStart {
		at = isz
	}
	empty := true
	var data []byte
	var cuts []int64
	if sh.atStart {
		cuts = append(cuts, isz)
	}
	for j, r := range raws {
		if r == nil {
			ix[2*j], ix[2*j+1] = arrayEmpty, arrayEmpty
			continue
		}
		empty = false
		ix[2*j], ix[2*j+1] = uint64(at), uint64(len(r))
		data = append(data, r...)
		at += int64(len(r))
		cuts = append(cuts, at)
	}
	if empty {
		return nil, nil, nil
	}
	idx, err := sh.writeIndex(ix, per)
	if err != nil {
		return nil, nil, err
	}
	if int64(len(idx)) != isz {
		return nil, nil, fmt.Errorf("array: index of %d bytes, expected %d", len(idx), isz)
	}
	if sh.atStart {
		return append(idx, data...), cuts, nil
	}
	return append(data, idx...), cuts, nil
}

// write puts elements (C order, of the box's shape) into a box; nil: the fill value.
func (p *arrayPlan) write(a *arrayNode, box arrayBox, data []byte) error {
	s := box.sel()
	if data != nil && int64(len(data)) != arrayProd(s.count)*int64(a.dtype.size) {
		return arrayErr("%d bytes for %d elements of %d bytes", len(data), arrayProd(s.count), a.dtype.size)
	}
	unit := a.unitShape()
	ones := slices.Repeat([]int64{1}, len(unit))
	err := a.cellsOf(s, func(c []int64) error {
		return p.editCell(a, c, func(at []int64, old func() ([]byte, error)) (arrayUnit, error) {
			k0, n, in, _, ok := arrayPart(s, at, unit, a.shape)
			if !ok {
				return arrayUnit{keep: true}, nil
			}
			covered := true
			for i := range unit {
				covered = covered && n[i] == min(unit[i], a.shape[i]-at[i])
			}
			var elems []byte
			var err error
			if covered {
				elems = arrayFillOf(a.fill, arrayProd(unit))
			} else if elems, err = old(); err != nil {
				return arrayUnit{}, err
			}
			if data == nil {
				fill := arrayFillOf(a.fill, arrayProd(n))
				arrayCopy(elems, unit, in, ones, fill, n, make([]int64, len(n)), ones, n, a.dtype.size)
			} else {
				arrayCopy(elems, unit, in, ones, data, s.count, k0, ones, n, a.dtype.size)
			}
			return arrayUnit{elems: elems}, nil
		})
	})
	if err != nil {
		return err
	}
	return p.flushCells()
}

// cells lists the cells of an array whose files are there.
func (f *arrayFiles) cells(a *arrayNode) ([][]int64, error) {
	if f.rd == nil {
		return nil, nil
	}
	var out [][]int64
	seen := map[string]bool{}
	add := func(key string) {
		if c, ok := a.cellOf(key); ok && !seen[key] {
			seen[key] = true
			out = append(out, c)
		}
	}
	dir := a.path
	err := f.rd.Walk(dir, func(i FileTreeInfo) error {
		if i.Type == 0 && i.Path != "" && i.Path != arrayMetaName {
			add(i.Path)
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	for p, x := range f.over { // what the change added
		if rest, ok := strings.CutPrefix(p, dir+"/"); ok || dir == "" {
			if dir == "" {
				rest = p
			}
			if !x.gone {
				add(rest)
			}
		}
	}
	out = slices.DeleteFunc(out, func(c []int64) bool { x := f.over[a.fileOf(c)]; return x != nil && x.gone })
	slices.SortFunc(out, slices.Compare)
	return out, err
}

// define makes a new node.
func (p *arrayPlan) define(at string, meta []byte) error {
	n, err := arrayNewMeta(at, meta)
	if err != nil {
		return err
	}
	if old, err := p.files.node(at); err != nil {
		return err
	} else if old != nil {
		return arrayErr("there is a node at %q already", cmp.Or(at, "/"))
	}
	for q := at; q != ""; { // a node does not lie inside an array
		q = path.Dir(q)
		if q == "." {
			q = ""
		}
		if x, err := p.files.node(q); err != nil {
			return err
		} else if x != nil && !x.group {
			return arrayErr("%q lies inside the array %q", at, q)
		}
		if q == "" {
			break
		}
	}
	p.files.setNode(n)
	p.res.Files++
	return nil
}

// layout stores an array's elements anew with other chunks, shards or codecs. Units that stay the same box with the
// same codecs keep their bytes.
func (p *arrayPlan) layout(a *arrayNode, l *ArrayLayout) error {
	chunk := a.chunk
	if l.Chunks != nil {
		chunk = l.Chunks
	}
	if len(chunk) != len(a.shape) {
		return arrayErr("chunks have %d axes, the array %d", len(chunk), len(a.shape))
	}
	unitCodecs := l.Codecs
	if len(unitCodecs) == 0 {
		b, _ := json.Marshal(a.unitChain().jsonOf())
		unitCodecs = b
	}
	inner := l.Inner
	if inner == nil && !l.Unshard && a.chain.ab.shard != nil {
		inner = a.chain.ab.shard.inner
	}
	var codecs any
	if inner != nil {
		var c []any
		if err := json.Unmarshal(unitCodecs, &c); err != nil {
			return arrayErr("codecs: %v", err)
		}
		index := []any{map[string]any{"name": "bytes", "configuration": map[string]any{"endian": "little"}}, map[string]any{"name": "crc32c"}}
		atStart := false
		if sh := a.chain.ab.shard; sh != nil {
			index, atStart = sh.index.jsonOf(), sh.atStart
		}
		if l.IndexAtStart != nil {
			atStart = *l.IndexAtStart
		}
		codecs = []any{map[string]any{"name": "sharding_indexed", "configuration": map[string]any{"chunk_shape": inner, "codecs": c,
			"index_codecs": index, "index_location": map[bool]string{true: "start", false: "end"}[atStart]}}}
	} else {
		codecs = json.RawMessage(unitCodecs)
	}
	doc := map[string]any{}
	for k, v := range a.doc {
		doc[k] = v
	}
	doc["chunk_grid"] = map[string]any{"name": "regular", "configuration": map[string]any{"chunk_shape": chunk}}
	doc["codecs"] = codecs
	if l.Shape != nil {
		if len(l.Shape) != len(a.shape) {
			return arrayErr("the new shape has %d axes, the array %d", len(l.Shape), len(a.shape))
		}
		doc["shape"] = l.Shape
	}
	meta, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	b, err := arrayNewMeta(a.path, meta)
	if err != nil {
		return err
	}
	src := &arrayFiles{rd: p.files.rd}
	old, err := src.cells(a)
	if err != nil {
		return err
	}
	srcUnit, srcChain := a.unitShape(), a.unitChain()
	same := slices.Equal(srcUnit, b.unitShape()) && srcChain.sameBytes(b.unitChain())
	written := map[string]bool{}
	whole := arraySel{make([]int64, len(b.shape)), slices.Repeat([]int64{1}, len(b.shape)), b.shape}
	p.files.setNode(b)
	err = b.cellsOf(whole, func(c []int64) error {
		written[b.fileOf(c)] = true
		return p.editCellFrom(b, c, true, func(at []int64, _ func() ([]byte, error)) (arrayUnit, error) {
			inside := true // what the unit holds of the new shape lay inside the old one, so its other cells may be anything
			for i := range at {
				inside = inside && min(at[i]+srcUnit[i], b.shape[i]) <= a.shape[i]
			}
			if same && inside && arrayAligned(at, srcUnit, a) {
				raw, err := src.unitRaw(a, at)
				if raw != nil {
					p.res.Kept++
				}
				return arrayUnit{raw: raw}, err
			}
			box := arrayBox{at, make([]int64, len(at))}
			unit := b.unitShape()
			for i := range at {
				box.hi[i] = max(at[i], min(at[i]+unit[i], a.shape[i], b.shape[i]))
			}
			sel := box.sel()
			elems, _, err := src.readSel(a, sel)
			if err != nil {
				return arrayUnit{}, err
			}
			full := arrayFillOf(a.fill, arrayProd(unit))
			ones := slices.Repeat([]int64{1}, len(unit))
			arrayCopy(full, unit, make([]int64, len(unit)), ones, elems, sel.count, make([]int64, len(unit)), ones, sel.count, a.dtype.size)
			return arrayUnit{elems: full}, nil
		})
	})
	if err == nil {
		err = p.flushCells()
	}
	if err != nil {
		return err
	}
	for _, c := range old {
		if f := a.fileOf(c); !written[f] {
			p.place(f, true, nil, nil)
		}
	}
	return nil
}

func arrayAligned(at, unit []int64, a *arrayNode) bool {
	for i := range at {
		if at[i]%unit[i] != 0 {
			return false
		}
	}
	return true
}

// unitRaw gives the bytes of the unit at origin as stored; nil: it is not stored.
func (f *arrayFiles) unitRaw(a *arrayNode, at []int64) ([]byte, error) {
	c := make([]int64, len(at))
	for i := range at {
		c[i] = at[i] / a.chunk[i]
	}
	src, err := f.open(a.fileOf(c))
	if err != nil || src == nil {
		return nil, err
	}
	sh := a.chain.ab.shard
	if sh == nil {
		return src.readAt(0, src.size())
	}
	per, j := make([]int64, len(c)), int64(0)
	strides := make([]int64, len(c))
	for i := range c {
		per[i] = a.chunk[i] / sh.inner[i]
	}
	copy(strides, arrayStrides(per))
	for i := range c {
		j += (at[i] - c[i]*a.chunk[i]) / sh.inner[i] * strides[i]
	}
	file := a.fileOf(c)
	ix := f.ix[file]
	if ix == nil {
		var st arrayReadStats
		if ix, err = a.readShardIndex(src, sh, per, &st); err != nil {
			return nil, err
		}
		if f.ix == nil {
			f.ix = map[string][]uint64{}
		}
		f.ix[file] = ix
	}
	if ix[2*j] == arrayEmpty && ix[2*j+1] == arrayEmpty {
		return nil, nil
	}
	off, n := ix[2*j], ix[2*j+1]
	if off > uint64(src.size()) || n > uint64(src.size())-off {
		return nil, fmt.Errorf("%w: an inner chunk lies outside its shard", errArrayDamaged)
	}
	return src.readAt(int64(off), int64(n))
}

// removeNode removes a node and everything below it.
func (p *arrayPlan) removeNode(at string) error {
	n, err := p.files.node(at)
	if err != nil {
		return err
	}
	if n == nil {
		return fmt.Errorf("%w: %q", errNoSuchArray, at)
	}
	if at == "" {
		return arrayErr("the root is removed with its tree")
	}
	p.files.remove(at)
	p.res.Removed++
	return nil
}

// ---- committing ---------------------------------------------------------------------------

const arrayInlineData = 64 << 10 // a shorter file without cuts goes into the batch as it is

// ops turns what the change made into operations of the tree, after the chunks of its files are stored.
func (p *arrayPlan) ops() ([]FileTreeOp, error) {
	if err := p.flushCells(); err != nil {
		return nil, err
	}
	var ops []FileTreeOp
	dirs := map[string]bool{}
	var st VolumeCommitStats
	var total int64
	for _, x := range p.files.over {
		total += int64(len(x.b))
	}
	k := p.s.newVolSink(total, &st)
	defer k.abort()
	for _, name := range slices.Sorted(maps2Keys(p.files.over)) {
		x := p.files.over[name]
		if x.gone {
			if p.files.rd != nil {
				if _, err := p.files.rd.Stat(name); err == nil {
					ops = append(ops, FileTreeOp{Op: "remove", Path: name, All: true})
				}
			}
			continue
		}
		if d := path.Dir(name); d != "." && !dirs[d] {
			dirs[d] = true
			ops = append(ops, FileTreeOp{Op: "mkdir", Path: d, All: true})
		}
		if len(x.b) <= arrayInlineData && x.cuts == nil {
			ops = append(ops, FileTreeOp{Op: "put", Path: name, Data: x.b})
			continue
		}
		pieces, err := arrayPieces(x.b, x.cuts, func(sum [32]byte, b []byte) error { return k.put(sum, b, false) })
		if err != nil {
			return nil, err
		}
		size := int64(len(x.b))
		ops = append(ops, FileTreeOp{Op: "put", Path: name, Chunks: pieces, Size: &size})
	}
	if err := k.flush(); err != nil {
		return nil, err
	}
	p.res.StoredNew = st.BlockBytes
	return ops, nil
}

func maps2Keys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// arrayPieces cuts b into chunks that end at every cut, and by content between them; blocks of zeros become holes. A short
// inner chunk is a short chunk: joined to the next one, it would change the chunks of that one too.
func arrayPieces(b []byte, cuts []int64, put func([32]byte, []byte) error) ([]FileTreePiece, error) {
	var out []FileTreePiece
	at := int64(0)
	ends := append(slices.Clone(cuts), int64(len(b)))
	for _, end := range ends {
		if end <= at || end > int64(len(b)) {
			continue
		}
		seg := b[at:end]
		for len(seg) > 0 {
			n, _, _ := cdcCut(seg[:min(len(seg), cdcMaxChunkSize)], 0, 0)
			if n == 0 {
				n = min(len(seg), cdcMaxChunkSize)
			}
			c := seg[:n:n]
			if volIsZero(c) {
				if k := len(out); k > 0 && out[k-1].SHA256 == "" {
					out[k-1].Length += int64(n)
				} else {
					out = append(out, FileTreePiece{Length: int64(n)})
				}
			} else {
				sum := sha256.Sum256(c)
				if err := put(sum, c); err != nil {
					return nil, err
				}
				out = append(out, FileTreePiece{SHA256: hex.EncodeToString(sum[:]), Length: int64(n)})
			}
			seg = seg[n:]
		}
		at = end
	}
	return out, nil
}

// ---- comparing ---------------------------------------------------------------------------

// ArrayDiff says how an array of one generation differs from the same in another.
type ArrayDiff struct {
	Path      string         `json:"path"`
	Metadata  bool           `json:"metadata_changed,omitempty"`
	Layout    bool           `json:"layout_changed,omitempty"` // grid, shards or codecs: compared element by element
	Shape     bool           `json:"shape_changed,omitempty"`  // or data type, or fill value: nothing more is compared
	Units     int            `json:"units_compared"`
	Same      int            `json:"units_same_bytes"`
	Encoding  int            `json:"units_other_bytes_same_elements"`
	Elements  int            `json:"units_other_elements"`
	Changed   []ArrayDiffBox `json:"changed,omitempty"`
	Truncated bool           `json:"truncated,omitempty"`
	BytesRead int64          `json:"bytes_read"`
}

type ArrayDiffBox struct {
	Region string `json:"region"`
	Kind   string `json:"kind"` // elements, or encoding (the bytes differ, the elements do not)
	box    arrayBox
}

const arrayDiffMax = 10_000

// arraySameFile says whether a file is the same bytes in two generations, by the chunks that hold it.
func arraySameFile(fa, fb *arrayFiles, p string) bool {
	if fa.rd == nil || fb.rd == nil || fa.over[p] != nil || fb.over[p] != nil {
		return false
	}
	ha, ea := fa.rd.Open(p)
	hb, eb := fb.rd.Open(p)
	if ea != nil || eb != nil || ha.Info.Size != hb.Info.Size {
		return false
	}
	id := func(e ftExt) ftExt { return e }
	xa, ea := ha.extents(0, ha.Info.Size, id)
	xb, eb := hb.extents(0, hb.Info.Size, id)
	if ea != nil || eb != nil || len(xa) != len(xb) {
		return false
	}
	for i := range xa {
		a, b := xa[i], xb[i]
		if a.flags == ftInline || b.flags == ftInline { // the bytes of a short file are in its row, which this does not show
			return false
		}
		if a.end != b.end || a.n != b.n || a.flags != b.flags || a.sum != b.sum || a.off != b.off || a.weave != nil || b.weave != nil {
			return false
		}
	}
	return true
}

// arrayCompare compares array a of fa with b of fb, unit by unit of a's layout.
func arrayCompare(fa, fb *arrayFiles, a, b *arrayNode) (*ArrayDiff, error) {
	d := &ArrayDiff{Path: a.path, Metadata: !bytes.Equal(a.raw, b.raw)}
	if !slices.Equal(a.shape, b.shape) || a.dtype != b.dtype || !bytes.Equal(a.fill, b.fill) {
		d.Shape = true
		return d, nil
	}
	d.Layout = !slices.Equal(a.chunk, b.chunk) || !a.chain.sameBytes(b.chain)
	add := func(box arrayBox, kind string) {
		switch kind {
		case "elements":
			d.Elements++
		default:
			d.Encoding++
		}
		if len(d.Changed) >= arrayDiffMax {
			d.Truncated = true
			return
		}
		d.Changed = append(d.Changed, ArrayDiffBox{box.sel().String(), kind, box})
	}
	unit := a.unitShape()
	compareElems := func(box arrayBox) (bool, error) {
		ea, sa, err := fa.readSel(a, box.sel())
		if err != nil {
			return false, err
		}
		eb, sb, err := fb.readSel(b, box.sel())
		d.BytesRead += sa.Bytes + sb.Bytes
		return err == nil && bytes.Equal(ea, eb), err
	}
	unitBox := func(at []int64) arrayBox {
		box := arrayBox{slices.Clone(at), make([]int64, len(at))}
		for i := range at {
			box.hi[i] = min(at[i]+unit[i], a.shape[i])
		}
		return box
	}
	if d.Layout {
		whole := arrayBox{make([]int64, len(a.shape)), a.shape}.sel()
		g := make([]int64, len(a.shape))
		for i := range g {
			g[i] = (a.shape[i] + unit[i] - 1) / unit[i]
		}
		if arrayProd(whole.count) == 0 {
			return d, nil
		}
		return d, arrayEach(g, func(_ int64, u []int64) error {
			box := unitBox(arrayOrigin(u, unit))
			d.Units++
			same, err := compareElems(box)
			if err == nil && !same {
				add(box, "elements")
			}
			return err
		})
	}
	ca, err := fa.cells(a)
	if err != nil {
		return nil, err
	}
	cb, err := fb.cells(b)
	if err != nil {
		return nil, err
	}
	all := slices.Concat(ca, cb)
	slices.SortFunc(all, slices.Compare)
	all = slices.CompactFunc(all, slices.Equal)
	sh := a.chain.ab.shard
	for _, c := range all {
		file := a.fileOf(c)
		if arraySameFile(fa, fb, file) {
			n := 1
			if sh != nil {
				n = int(arrayProd(a.chunk) / arrayProd(sh.inner))
			}
			d.Units += n
			d.Same += n
			continue
		}
		origin := arrayOrigin(c, a.chunk)
		per := slices.Repeat([]int64{1}, len(c))
		if sh != nil {
			for i := range per {
				per[i] = a.chunk[i] / sh.inner[i]
			}
		}
		err := arrayEach(per, func(_ int64, ic []int64) error {
			at := make([]int64, len(ic))
			for i := range ic {
				at[i] = origin[i] + ic[i]*unit[i]
			}
			box := unitBox(at)
			if box.empty() {
				return nil
			}
			ra, err := fa.unitRaw(a, at)
			if err != nil {
				return err
			}
			rb, err := fb.unitRaw(b, at)
			if err != nil {
				return err
			}
			d.BytesRead += int64(len(ra) + len(rb))
			d.Units++
			if bytes.Equal(ra, rb) && (ra == nil) == (rb == nil) {
				d.Same++
				return nil
			}
			same, err := compareElems(box)
			if err != nil {
				return err
			}
			add(box, map[bool]string{true: "encoding", false: "elements"}[same])
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return d, nil
}

// ---- pyramids ---------------------------------------------------------------------------

// ArrayPyramid makes or refreshes the levels of a multiscale group.
type ArrayPyramid struct {
	Source  string  `json:"source"`            // the array of level 0, a child of the group
	Levels  int     `json:"levels"`            // below level 0
	Factors []int64 `json:"factors,omitempty"` // along each axis; none: 2 on every axis but those named t or c
	Method  string  `json:"method,omitempty"`  // stride (default) or mean
	Full    bool    `json:"full,omitempty"`    // compute every cell again
}

// ArrayLevel says what a change did to one level.
type ArrayLevel struct {
	Path  string  `json:"path"`
	Shape []int64 `json:"shape"`
	Cells int     `json:"cells_computed"`
	Full  bool    `json:"full"`
	Why   string  `json:"why,omitempty"`
}

type arrayPyramidRecord struct {
	SourceGeneration uint64  `json:"source_generation"`
	Source           string  `json:"source"`
	Method           string  `json:"method"`
	Factors          []int64 `json:"factors"`
	Levels           int     `json:"levels"`
	SourceShape      []int64 `json:"source_shape"`
}

// downsample computes the elements of a box of a level (shape lshape at origin lo) from those of the level above, src,
// which is the box [lo*f, min(hi*f, prev)) of it.
func arrayDownsample(src []byte, sshape []int64, n []int64, f []int64, d arrayDType, method string) ([]byte, error) {
	nd := len(n)
	out := make([]byte, arrayProd(n)*int64(d.size))
	ones := slices.Repeat([]int64{1}, nd)
	zero := make([]int64, nd)
	if method == "stride" {
		arrayCopy(out, n, zero, ones, src, sshape, zero, f, n, d.size)
		return out, nil
	}
	sst := arrayStrides(sshape)
	idx := make([]int64, nd)
	block := make([]int64, nd)
	k := 0
	return out, arrayEach(n, func(_ int64, o []int64) error {
		for i := range o {
			idx[i] = o[i] * f[i]
			block[i] = min(f[i], sshape[i]-idx[i])
		}
		var fs float64
		var nan []byte
		var is, us big.Int
		var i64 int64
		count := int64(0)
		arrayEach(block, func(_ int64, b []int64) error {
			off := int64(0)
			for i := range b {
				off += (idx[i] + b[i]) * sst[i]
			}
			e := src[off*int64(d.size) : (off+1)*int64(d.size)]
			count++
			switch d.kind {
			case 'f':
				var v float64
				switch d.size {
				case 2:
					v = arrayFloat16Value(binary.LittleEndian.Uint16(e))
				case 4:
					v = float64(math.Float32frombits(binary.LittleEndian.Uint32(e)))
				default:
					v = math.Float64frombits(binary.LittleEndian.Uint64(e))
				}
				if math.IsNaN(v) && nan == nil {
					nan = e
				}
				fs += v
			case 'i':
				var b [8]byte
				copy(b[:], e)
				v := int64(binary.LittleEndian.Uint64(b[:])<<(64-8*d.size)) >> (64 - 8*d.size)
				if d.size < 8 {
					i64 += v
				} else {
					is.Add(&is, big.NewInt(v))
				}
			case 'u':
				var b [8]byte
				copy(b[:], e)
				us.Add(&us, new(big.Int).SetUint64(binary.LittleEndian.Uint64(b[:])))
			}
			return nil
		})
		at := out[k*d.size : (k+1)*d.size]
		k++
		switch d.kind {
		case 'f': // a NaN of the block is taken as it is; the sum of infinities of both signs is the quiet NaN of the type
			switch m := fs / float64(count); {
			case nan != nil:
				copy(at, nan)
			case math.IsNaN(m):
				canon := map[int]json.RawMessage{2: json.RawMessage(`"NaN"`), 4: json.RawMessage(`"NaN"`), 8: json.RawMessage(`"NaN"`)}[d.size]
				b, _ := arrayFloatBits(canon, d.size)
				copy(at, b)
			default:
				arrayPutFloat(at, m)
			}
		case 'i', 'u':
			sum := &us
			if d.kind == 'i' {
				sum = is.Add(&is, big.NewInt(i64))
			}
			q := arrayRoundDiv(sum, big.NewInt(count))
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], uint64(q.Int64()))
			if q.Sign() >= 0 {
				binary.LittleEndian.PutUint64(b[:], q.Uint64())
			}
			copy(at, b[:d.size])
		}
		return nil
	})
}

// arrayRoundDiv is a/b rounded to the nearest integer, ties to even.
func arrayRoundDiv(a, b *big.Int) *big.Int {
	q, r := new(big.Int).QuoRem(a, b, new(big.Int))
	r2 := new(big.Int).Abs(r)
	r2.Lsh(r2, 1)
	switch c := r2.Cmp(b); {
	case c > 0 || c == 0 && q.Bit(0) == 1:
		if a.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return q
}

// pyramid makes the levels of group g.
func (p *arrayPlan) pyramid(ctx context.Context, g string, x *ArrayPyramid, tree string) error {
	method := cmp.Or(x.Method, "stride")
	if method != "stride" && method != "mean" {
		return arrayErr("method %q: stride or mean", x.Method)
	}
	if x.Levels < 1 || x.Levels > 30 {
		return arrayErr("levels: 1 to 30")
	}
	src := path.Join(g, x.Source)
	if x.Source == "" || strings.Contains(x.Source, "/") || src == g {
		return arrayErr("the source is a child of the group")
	}
	a, err := p.files.array(src)
	if err != nil {
		return err
	}
	if method == "mean" && (a.dtype.kind == 'b' || a.dtype.kind == 'c' || a.dtype.kind == 'r') {
		return arrayErr("the mean of %s is not defined here; stride is", a.dtype.name)
	}
	f := slices.Clone(x.Factors)
	if f == nil {
		var names []*string
		json.Unmarshal(a.doc["dimension_names"], &names)
		for i := range a.shape {
			v := int64(2)
			if i < len(names) && names[i] != nil && (*names[i] == "t" || *names[i] == "c") {
				v = 1
			}
			f = append(f, v)
		}
	}
	if len(f) != len(a.shape) {
		return arrayErr("factors have %d axes, the source %d", len(f), len(a.shape))
	}
	for _, v := range f {
		if v < 1 || v > 1<<20 {
			return arrayErr("factor %d", v)
		}
	}
	group, err := p.files.node(g)
	if err != nil {
		return err
	}
	if group != nil && !group.group {
		return arrayErr("%q is an array", g)
	}
	attrs := map[string]any{}
	if group != nil {
		json.Unmarshal(group.doc["attributes"], &attrs)
	}
	rec := arrayPyramidRecord{SourceGeneration: p.gen, Source: x.Source, Method: method, Factors: f, Levels: x.Levels, SourceShape: a.shape}
	var old *arrayPyramidRecord
	if ome, ok := attrs["ome"].(map[string]any); ok {
		if ms, ok := ome["multiscales"].([]any); ok && len(ms) > 0 {
			if m, ok := ms[0].(map[string]any); ok {
				if md, ok := m["metadata"].(map[string]any); ok {
					if z, ok := md["zeros3"]; ok {
						b, _ := json.Marshal(z)
						old = &arrayPyramidRecord{}
						if json.Unmarshal(b, old) != nil {
							old = nil
						}
					}
				}
			}
		}
	}
	// What changed in the source since the levels were made; nil: everything.
	var changed []arrayBox
	why := ""
	switch {
	case x.Full:
		why = "asked for"
	case old == nil:
		why = "no levels yet"
	case old.Source != rec.Source || old.Method != rec.Method || !slices.Equal(old.Factors, rec.Factors) || old.Levels != rec.Levels || !slices.Equal(old.SourceShape, rec.SourceShape):
		why = "other levels than before"
	case p.files.rd == nil:
		why = "new tree"
	default:
		before, err := p.s.FileTreeOpenReader(tree, old.SourceGeneration)
		if err != nil {
			why = fmt.Sprintf("generation %d is gone", old.SourceGeneration)
			break
		}
		defer before.Close()
		bf := &arrayFiles{rd: before}
		b, err := bf.node(src)
		if err != nil || b == nil || b.opaque != "" || b.group {
			why = "the source was not an array then"
			break
		}
		d, err := arrayCompare(bf, &arrayFiles{rd: p.files.rd}, b, a)
		if err != nil {
			return err
		}
		if d.Shape || d.Truncated {
			why = "the source changed too much to follow"
			break
		}
		for _, c := range d.Changed {
			if c.Kind == "elements" {
				changed = append(changed, c.box)
			}
		}
		changed = slices.Clip(changed)
		if changed == nil {
			changed = []arrayBox{}
		}
	}
	prev, prevShape := a, a.shape
	scale := slices.Repeat([]float64{1}, len(f))
	datasets := []any{map[string]any{"path": x.Source, "coordinateTransformations": []any{map[string]any{"type": "scale", "scale": slices.Clone(scale)}}}}
	for lvl := 1; lvl <= x.Levels; lvl++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := strconv.Itoa(lvl)
		if name == x.Source {
			return arrayErr("level %d would be the source", lvl)
		}
		lp := path.Join(g, name)
		shape := make([]int64, len(f))
		for i := range f {
			shape[i] = (prevShape[i] + f[i] - 1) / f[i]
			scale[i] *= float64(f[i])
		}
		datasets = append(datasets, map[string]any{"path": name, "coordinateTransformations": []any{map[string]any{"type": "scale", "scale": slices.Clone(scale)}}})
		lv, err := p.files.node(lp)
		if err != nil {
			return err
		}
		full := changed == nil || lv == nil || lv.opaque != "" || lv.group || !slices.Equal(lv.shape, shape) || lv.dtype != a.dtype
		if full {
			doc := map[string]any{}
			for k, v := range a.doc {
				doc[k] = v
			}
			doc["shape"] = shape
			delete(doc, "attributes")
			meta, err := json.MarshalIndent(doc, "", "  ")
			if err != nil {
				return err
			}
			if lv, err = arrayNewMeta(lp, meta); err != nil {
				return err
			}
			if old, _ := p.files.node(lp); old != nil {
				olds, err := p.files.cells(old)
				if err != nil {
					return err
				}
				for _, c := range olds {
					p.place(old.fileOf(c), true, nil, nil)
				}
			}
			p.files.setNode(lv)
		}
		level := ArrayLevel{Path: lp, Shape: shape, Full: full}
		if full {
			level.Why = why
		}
		var boxes []arrayBox // of this level that are computed
		if full {
			boxes = []arrayBox{{make([]int64, len(shape)), shape}}
		} else {
			for _, b := range changed {
				nb := arrayBox{make([]int64, len(f)), make([]int64, len(f))}
				for i := range f {
					nb.lo[i], nb.hi[i] = b.lo[i]/f[i], min((b.hi[i]+f[i]-1)/f[i], shape[i])
				}
				boxes = append(boxes, nb)
			}
		}
		var cells [][]int64 // that the boxes meet, each once
		seen := map[string]bool{}
		for _, box := range boxes {
			if box.empty() {
				continue
			}
			err := lv.cellsOf(box.sel(), func(c []int64) error {
				if k := lv.fileOf(c); !seen[k] {
					seen[k] = true
					cells = append(cells, slices.Clone(c))
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		// down computes a box of the level from the level above it.
		down := func(box arrayBox) ([]byte, []int64, error) {
			sbox := arrayBox{make([]int64, len(f)), make([]int64, len(f))}
			for i := range f {
				sbox.lo[i], sbox.hi[i] = box.lo[i]*f[i], min(box.hi[i]*f[i], prevShape[i])
			}
			in, _, err := p.files.readSel(prev, sbox.sel())
			if err != nil {
				return nil, nil, err
			}
			n := box.sel().count
			elems, err := arrayDownsample(in, sbox.sel().count, n, f, a.dtype, method)
			return elems, n, err
		}
		for _, c := range cells {
			o := arrayOrigin(c, lv.chunk)
			cbox := arrayBox{o, make([]int64, len(o))}
			for i := range o {
				cbox.hi[i] = min(o[i]+lv.chunk[i], shape[i])
			}
			var whole []byte // of the cell, when every unit is computed
			var wn []int64
			if full {
				var err error
				if whole, wn, err = down(cbox); err != nil {
					return err
				}
			}
			level.Cells++
			err := p.editCell(lv, c, func(at []int64, old func() ([]byte, error)) (arrayUnit, error) {
				unit := lv.unitShape()
				ubox := arrayBox{at, make([]int64, len(at))}
				for i := range at {
					ubox.hi[i] = min(at[i]+unit[i], shape[i])
				}
				if !full {
					meet := false
					for _, b := range boxes {
						in := true
						for i := range at {
							in = in && ubox.lo[i] < b.hi[i] && b.lo[i] < ubox.hi[i]
						}
						meet = meet || in
					}
					if !meet {
						return arrayUnit{keep: true}, nil
					}
				}
				u := arrayFillOf(a.fill, arrayProd(unit))
				us := ubox.sel()
				if arrayProd(us.count) == 0 {
					return arrayUnit{elems: u}, nil
				}
				ones := slices.Repeat([]int64{1}, len(at))
				zero := make([]int64, len(at))
				if full {
					rel := make([]int64, len(at))
					for i := range at {
						rel[i] = at[i] - o[i]
					}
					arrayCopy(u, unit, zero, ones, whole, wn, rel, ones, us.count, a.dtype.size)
					return arrayUnit{elems: u}, nil
				}
				elems, n, err := down(ubox)
				if err != nil {
					return arrayUnit{}, err
				}
				arrayCopy(u, unit, zero, ones, elems, n, zero, ones, us.count, a.dtype.size)
				return arrayUnit{elems: u}, nil
			})
			if err != nil {
				return err
			}
		}
		if err := p.flushCells(); err != nil { // the next level reads this one
			return err
		}
		p.res.Levels = append(p.res.Levels, level)
		changed = boxes
		prev, prevShape = lv, shape
	}
	var names []*string
	json.Unmarshal(a.doc["dimension_names"], &names)
	var axes []any
	for i := range a.shape {
		n := fmt.Sprintf("dim_%d", i)
		if i < len(names) && names[i] != nil {
			n = *names[i]
		}
		ax := map[string]any{"name": n}
		switch n {
		case "x", "y", "z":
			ax["type"] = "space"
		case "t":
			ax["type"] = "time"
		case "c":
			ax["type"] = "channel"
		}
		axes = append(axes, ax)
	}
	ms := map[string]any{"axes": axes, "datasets": datasets, "type": method,
		"metadata": map[string]any{"zeros3": rec, "description": map[string]string{
			"stride": "level n+1 is every factor-th element of level n",
			"mean": "level n+1 is the mean of each block of level n: floats summed in float64 in C order and rounded to the type, the first NaN of a block as it is, " +
				"infinities of both signs the quiet NaN; integers rounded to the nearest, ties to even"}[method]}}
	attrs["ome"] = map[string]any{"version": "0.5", "multiscales": []any{ms}}
	doc := map[string]any{"zarr_format": 3, "node_type": "group", "attributes": attrs}
	meta, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	n, err := arrayNewMeta(g, meta)
	if err != nil {
		return err
	}
	if group == nil {
		if err := p.define(g, meta); err != nil {
			return err
		}
		return nil
	}
	p.files.setNode(n)
	return nil
}

// ---- the store's operations ----------------------------------------------------------------

// ArrayInfo describes a node of a hierarchy.
type ArrayInfo struct {
	Path           string          `json:"path"`
	Node           string          `json:"node"` // array or group
	Shape          []int64         `json:"shape,omitempty"`
	DataType       string          `json:"data_type,omitempty"`
	Chunks         []int64         `json:"chunks,omitempty"`       // a cell of the grid, a file
	Inner          []int64         `json:"inner_chunks,omitempty"` // of a shard
	Codecs         []string        `json:"codecs,omitempty"`
	Fill           json.RawMessage `json:"fill_value,omitempty"`
	DimensionNames json.RawMessage `json:"dimension_names,omitempty"`
	Understood     bool            `json:"understood"`
	Why            string          `json:"why,omitempty"`
	Cells          int64           `json:"cells,omitempty"` // of the grid
	Files          int             `json:"files,omitempty"` // cells that are stored
	Bytes          int64           `json:"bytes,omitempty"` // of their files
	Multiscale     bool            `json:"multiscale,omitempty"`
}

// ArrayHierarchy is what a generation of a tree holds as Zarr.
type ArrayHierarchy struct {
	Tree       string      `json:"tree"`
	Generation uint64      `json:"generation"`
	Commitment string      `json:"commitment"`
	Nodes      []ArrayInfo `json:"nodes"`
	Truncated  bool        `json:"truncated,omitempty"`
}

func (n *arrayNode) info(f *arrayFiles) (ArrayInfo, error) {
	i := ArrayInfo{Path: n.path, Node: "array", Understood: n.opaque == "", Why: n.opaque}
	if n.group {
		i.Node = "group"
		var attrs map[string]json.RawMessage
		json.Unmarshal(n.doc["attributes"], &attrs)
		var ome struct {
			Multiscales []json.RawMessage `json:"multiscales"`
		}
		_, i.Multiscale = attrs["multiscales"]
		if json.Unmarshal(attrs["ome"], &ome) == nil && len(ome.Multiscales) > 0 {
			i.Multiscale = true
		}
		return i, nil
	}
	if n.opaque != "" {
		json.Unmarshal(n.doc["shape"], &i.Shape)
		return i, nil
	}
	i.Shape, i.DataType, i.Chunks, i.Codecs = n.shape, n.dtype.name, n.chunk, n.chain.names()
	i.Fill, i.DimensionNames, i.Cells = n.doc["fill_value"], n.doc["dimension_names"], arrayProd(n.grid())
	if sh := n.chain.ab.shard; sh != nil {
		i.Inner = sh.inner
	}
	cells, err := f.cells(n)
	if err != nil {
		return i, err
	}
	i.Files = len(cells)
	for _, c := range cells {
		if src, err := f.open(n.fileOf(c)); err == nil && src != nil {
			i.Bytes += src.size()
		}
	}
	return i, nil
}

// hierarchy finds the nodes at and below root. An array has no nodes below it; a directory without zarr.json is looked into.
func (f *arrayFiles) hierarchy(root string, each func(*arrayNode) error) (truncated bool, err error) {
	count := 0
	var walk func(dir string) error
	walk = func(dir string) error {
		n, err := f.node(dir)
		if err != nil {
			return err
		}
		if n != nil {
			if count++; count > arrayMaxNodes {
				truncated = true
				return nil
			}
			if err := each(n); err != nil {
				return err
			}
			if !n.group && n.opaque == "" {
				return nil
			}
			if !n.group && n.opaque != "" { // what it holds is not known: its files are kept, not looked into
				return nil
			}
		}
		l, err := f.rd.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range l {
			if e.Type == fs.ModeDir && !truncated {
				if err := walk(path.Join(dir, e.Path)); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return truncated, walk(arrayClean(root))
}

func (s *Store) arrayOpen(tree string, gen uint64) (*arrayFiles, error) {
	rd, err := s.FileTreeOpenReader(tree, gen)
	if err != nil {
		return nil, err
	}
	return &arrayFiles{rd: rd}, nil
}

func (f *arrayFiles) close() {
	if f.rd != nil {
		f.rd.Close()
	}
}

// ArrayShow lists the nodes of a generation at and below a path.
func (s *Store) ArrayShow(tree string, gen uint64, root string) (*ArrayHierarchy, error) {
	f, err := s.arrayOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer f.close()
	h := &ArrayHierarchy{Tree: tree, Generation: f.rd.root.Gen, Commitment: hex.EncodeToString(f.rd.root.commit[:]), Nodes: []ArrayInfo{}}
	h.Truncated, err = f.hierarchy(root, func(n *arrayNode) error {
		i, err := n.info(f)
		h.Nodes = append(h.Nodes, i)
		return err
	})
	return h, err
}

// ArrayRead gives the elements of a selection of an array, C order, little endian; with npy as a .npy file.
func (s *Store) ArrayRead(tree string, gen uint64, at, region string, npy bool) ([]byte, ArrayReadStats, error) {
	f, err := s.arrayOpen(tree, gen)
	if err != nil {
		return nil, ArrayReadStats{}, err
	}
	defer f.close()
	a, err := f.array(at)
	if err != nil {
		return nil, ArrayReadStats{}, err
	}
	sel, err := parseArraySel(region, a.shape, true)
	if err != nil {
		return nil, ArrayReadStats{}, err
	}
	b, st, err := f.readSel(a, sel)
	if err == nil && npy {
		b = append(arrayNpyHeader(a.dtype, sel.count), b...)
	}
	return b, st, err
}

// ArrayChange carries out a change as the tree's next generation, or nothing; it is planned while nobody else writes the tree.
func (s *Store) ArrayChange(ctx context.Context, x ArrayChange) (res ArrayCommit, err error) {
	switch {
	case x.Create && x.Tree == "":
		x.Tree = newUUIDv7()
	case !validSnapshotUUID(x.Tree) || isOwnerID(x.Tree):
		return res, arrayErr("a tree is named by its ID")
	}
	n := 0
	for _, b := range []bool{len(x.Define) > 0, x.Write != nil, x.Layout != nil, x.Pyramid != nil, x.Remove} {
		if b {
			n++
		}
	}
	if n != 1 {
		return res, arrayErr("a change does one of define, write, layout, pyramid and remove")
	}
	if x.Keep < 0 {
		return res, arrayErr("keep_generations is a number")
	}
	x.Path = arrayClean(x.Path)
	defer s.beginOp()()
	adm, err := s.space.admit(s.root, int64(len(x.data))+1<<20)
	if err != nil {
		return res, err
	}
	defer adm.release()
	var ops []FileTreeOp
	res = ArrayCommit{Tree: x.Tree, Path: x.Path}
	a, err := s.FileTreeApply(x.Tree, FileTreeApplyOptions{Create: x.Create, Expect: x.Expect, Keep: x.Keep, plan: func(head *FileTreeRoot) (bool, error) {
		p := &arrayPlan{s: s, files: &arrayFiles{}, res: &res}
		if head != nil && head.Gen > 0 {
			rd, err := s.FileTreeOpenReader(x.Tree, head.Gen)
			if err != nil {
				return false, err
			}
			defer rd.Close()
			p.files.rd, p.gen = rd, head.Gen
		}
		if err := p.do(ctx, &x); err != nil {
			return false, err
		}
		var err error
		ops, err = p.ops()
		fireTestHook(hookArrayPlanned)
		return false, err
	}}, func(fn func(n int, op *FileTreeOp) error) error {
		for i := range ops {
			if err := cmp.Or(ctx.Err(), fn(i+1, &ops[i])); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ArrayCommit{}, err
	}
	res.Status, res.Generation, res.Commitment, res.Old = a.Status, a.Root.Gen, hex.EncodeToString(a.Root.commit[:]), a.Dropped
	return res, nil
}

const hookArrayPlanned = "array-planned"

func (p *arrayPlan) do(ctx context.Context, x *ArrayChange) error {
	switch {
	case len(x.Define) > 0:
		return p.define(x.Path, x.Define)
	case x.Remove:
		return p.removeNode(x.Path)
	case x.Pyramid != nil:
		return p.pyramid(ctx, x.Path, x.Pyramid, x.Tree)
	}
	a, err := p.files.array(x.Path)
	if err != nil {
		return err
	}
	if x.Layout != nil {
		return p.layout(a, x.Layout)
	}
	w := x.Write
	sel, err := parseArraySel(w.Region, a.shape, false)
	if err != nil {
		return err
	}
	box := arrayBox{sel.start, make([]int64, len(sel.start))}
	for i := range box.hi {
		box.hi[i] = sel.start[i] + sel.count[i]
	}
	data := x.data
	if data == nil {
		data = w.Data
	}
	switch {
	case w.Fill:
		if len(data) > 0 {
			return arrayErr("a write of the fill value has no elements")
		}
		data = nil
	case w.Npy:
		if data, err = arrayNpyBody(data, a.dtype, sel.count); err != nil {
			return err
		}
	case data == nil:
		data = []byte{}
	}
	return p.write(a, box, data)
}

// ArrayImportDir makes a host directory that holds a Zarr store into a tree, at a path of a new one or of tree. Shards
// are cut at their inner chunks.
func (s *Store) ArrayImportDir(ctx context.Context, dir, tree, at string) (res ArrayCommit, err error) {
	files := map[string][]byte{}
	var names []string
	nodes := map[string]*arrayNode{}
	err = arrayWalkHost(dir, func(rel string) error {
		if len(names) > 10_000_000 {
			return arrayErr("too many files")
		}
		names = append(names, rel)
		if path.Base(rel) == arrayMetaName {
			b, err := readHostFile(dir, rel)
			if err != nil {
				return err
			}
			n, err := parseArrayNode(path.Dir(rel), b)
			if err != nil {
				return err
			}
			nodes[arrayClean(path.Dir(rel))] = n
			files[rel] = b
		}
		return nil
	})
	if err != nil {
		return res, err
	}
	at = arrayClean(at)
	x := ArrayChange{Tree: tree, Create: tree == "", Path: at}
	if x.Create {
		x.Tree = newUUIDv7()
	}
	res = ArrayCommit{Tree: x.Tree, Path: at}
	defer s.beginOp()()
	var ops []FileTreeOp
	a, err := s.FileTreeApply(x.Tree, FileTreeApplyOptions{Create: x.Create, plan: func(head *FileTreeRoot) (bool, error) {
		p := &arrayPlan{s: s, files: &arrayFiles{}, res: &res}
		if head != nil && head.Gen > 0 {
			rd, err := s.FileTreeOpenReader(x.Tree, head.Gen)
			if err != nil {
				return false, err
			}
			defer rd.Close()
			if _, err := rd.Stat(at); err == nil {
				return false, arrayErr("%q is there already", at)
			}
			p.files.rd = rd
		}
		for _, rel := range names {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			b, err := readHostFile(dir, rel)
			if err != nil {
				return false, err
			}
			var cuts []int64
			for d := path.Dir(rel); ; d = path.Dir(d) {
				d = arrayClean(d)
				if n := nodes[d]; n != nil && !n.group {
					key := strings.TrimPrefix(strings.TrimPrefix(rel, d), "/")
					if c, ok := n.cellOf(key); ok && n.opaque == "" && n.chain.ab.shard != nil {
						cuts = arrayShardCuts(n, c, b)
					}
					break
				}
				if d == "" {
					break
				}
			}
			p.files.put(path.Join(at, rel), b, cuts)
			p.res.Files++
			p.res.FileBytes += int64(len(b))
		}
		var err error
		ops, err = p.ops()
		return false, err
	}}, func(fn func(n int, op *FileTreeOp) error) error {
		for i := range ops {
			if err := fn(i+1, &ops[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ArrayCommit{}, err
	}
	res.Status, res.Generation, res.Commitment = a.Status, a.Root.Gen, hex.EncodeToString(a.Root.commit[:])
	return res, nil
}

// arrayShardCuts says where a shard's pieces end: its index, and each inner chunk; nil if the index cannot be read.
func arrayShardCuts(a *arrayNode, c []int64, b []byte) []int64 {
	sh := a.chain.ab.shard
	per := make([]int64, len(c))
	for i := range per {
		per[i] = a.chunk[i] / sh.inner[i]
	}
	var st arrayReadStats
	ix, err := a.readShardIndex(arrayBytes(b), sh, per, &st)
	if err != nil {
		return nil
	}
	isz := sh.indexSize(arrayProd(per))
	var cuts []int64
	if sh.atStart {
		cuts = append(cuts, isz)
	} else {
		cuts = append(cuts, int64(len(b))-isz)
	}
	for j := 0; j < len(ix); j += 2 {
		if ix[j] == arrayEmpty && ix[j+1] == arrayEmpty || ix[j] > uint64(len(b)) || ix[j+1] > uint64(len(b))-ix[j] {
			continue
		}
		cuts = append(cuts, int64(ix[j]), int64(ix[j]+ix[j+1]))
	}
	slices.Sort(cuts)
	return slices.Compact(cuts)
}

// ArrayImportFrom makes the objects below a prefix into a new tree, by reference: no byte is copied.
func (s *Store) ArrayImportFrom(ctx context.Context, id string, from ComposeSource, at string) (ArrayCommit, error) {
	if from.Bucket == "" || from.Key != "" || from.Tree != "" || from.Volume != "" || from.Snapshot != "" {
		return ArrayCommit{}, arrayErr("an import takes the objects below a prefix of a bucket")
	}
	at = arrayClean(at)
	if id == "" {
		id = newUUIDv7()
	}
	defer s.beginOp()()
	op := FileTreeOp{Op: "compose", Path: cmp.Or(at, "."), From: &from}
	if at == "" {
		op.All = true
	}
	a, err := s.FileTreeApply(id, FileTreeApplyOptions{Create: true}, func(fn func(n int, op *FileTreeOp) error) error { return fn(1, &op) })
	if err != nil {
		return ArrayCommit{}, err
	}
	return ArrayCommit{Status: a.Status, Tree: id, Path: at, Generation: a.Root.Gen, Commitment: hex.EncodeToString(a.Root.commit[:])}, nil
}

// ArrayDiffResult compares the arrays of two generations.
type ArrayDiffResult struct {
	Arrays  []*ArrayDiff `json:"arrays"`
	Added   []string     `json:"added,omitempty"`
	Removed []string     `json:"removed,omitempty"`
	Other   []string     `json:"not_compared,omitempty"` // groups and what is not understood, whose metadata differ
}

// ArrayDiffs compares every array at and below root in generation a with the same in generation b.
func (s *Store) ArrayDiffs(treeA string, genA uint64, treeB string, genB uint64, root string) (*ArrayDiffResult, error) {
	fa, err := s.arrayOpen(treeA, genA)
	if err != nil {
		return nil, err
	}
	defer fa.close()
	fb, err := s.arrayOpen(treeB, genB)
	if err != nil {
		return nil, err
	}
	defer fb.close()
	res := &ArrayDiffResult{Arrays: []*ArrayDiff{}}
	seen := map[string]bool{}
	_, err = fa.hierarchy(root, func(a *arrayNode) error {
		seen[a.path] = true
		b, err := fb.node(a.path)
		switch {
		case err != nil:
			return err
		case b == nil:
			res.Removed = append(res.Removed, a.path)
		case a.group || b.group || a.opaque != "" || b.opaque != "":
			if !bytes.Equal(a.raw, b.raw) {
				res.Other = append(res.Other, a.path)
			}
		default:
			d, err := arrayCompare(fa, fb, a, b)
			if err != nil {
				return err
			}
			res.Arrays = append(res.Arrays, d)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	_, err = fb.hierarchy(root, func(b *arrayNode) error {
		if !seen[b.path] {
			res.Added = append(res.Added, b.path)
		}
		return nil
	})
	return res, err
}

// ArrayCheckResult says what reading every stored chunk found.
type ArrayCheckResult struct {
	Tree       string           `json:"tree"`
	Generation uint64           `json:"generation"`
	Arrays     []ArrayCheckItem `json:"arrays"`
	Damaged    int              `json:"damaged"`
}

type ArrayCheckItem struct {
	Path     string   `json:"path"`
	Files    int      `json:"files"`
	Units    int      `json:"chunks_decoded"`
	Digest   string   `json:"elements_sha256,omitempty"` // of all elements in C order, little endian, as numpy's tobytes() gives them
	Problems []string `json:"problems,omitempty"`
	Opaque   string   `json:"not_understood,omitempty"`
}

// ArrayCheck decodes every stored chunk of the arrays at and below root; digest also hashes all their elements in order.
func (s *Store) ArrayCheck(tree string, gen uint64, root string, digest bool) (*ArrayCheckResult, error) {
	f, err := s.arrayOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer f.close()
	res := &ArrayCheckResult{Tree: tree, Generation: f.rd.root.Gen, Arrays: []ArrayCheckItem{}}
	_, err = f.hierarchy(root, func(a *arrayNode) error {
		if a.group {
			return nil
		}
		it := ArrayCheckItem{Path: a.path, Opaque: a.opaque}
		defer func() { res.Arrays = append(res.Arrays, it) }()
		if a.opaque != "" {
			return nil
		}
		cells, err := f.cells(a)
		if err != nil {
			return err
		}
		it.Files = len(cells)
		for _, c := range cells {
			src, err := f.open(a.fileOf(c))
			if err == nil && src != nil {
				var st arrayReadStats
				out := make([]byte, 0)
				whole := arraySel{make([]int64, len(c)), make([]int64, len(c)), make([]int64, len(c))} // meets nothing
				err = a.checkUnits(src, a.chain, a.chunk, arrayOrigin(c, a.chunk), whole, out, &st)
				it.Units += st.Chunks
			}
			if err != nil {
				res.Damaged++
				if len(it.Problems) < 20 {
					it.Problems = append(it.Problems, fmt.Sprintf("%s: %v", a.fileOf(c), err))
				}
			}
		}
		if digest && len(it.Problems) == 0 {
			h := sha256.New()
			rows := int64(1)
			if len(a.shape) > 0 {
				rows = max(a.chunk[0], 1)
			} else {
				b, _, err := f.readSel(a, arraySel{})
				if err != nil {
					return err
				}
				h.Write(b)
			}
			for lo := int64(0); len(a.shape) > 0 && lo < a.shape[0]; lo += rows {
				box := arrayBox{make([]int64, len(a.shape)), slices.Clone(a.shape)}
				box.lo[0], box.hi[0] = lo, min(lo+rows, a.shape[0])
				b, _, err := f.readSel(a, box.sel())
				if err != nil {
					return err
				}
				h.Write(b)
			}
			it.Digest = hex.EncodeToString(h.Sum(nil))
		}
		return nil
	})
	return res, err
}

// checkUnits decodes every unit of a chunk's bytes.
func (a *arrayNode) checkUnits(src arraySrc, chain *arrayChain, cs, origin []int64, s arraySel, out []byte, st *arrayReadStats) error {
	if chain.ab.shard == nil {
		raw, err := src.readAt(0, src.size())
		if err != nil {
			return err
		}
		st.Chunks++
		_, err = chain.decode(raw, cs, a.dtype)
		return err
	}
	sh := chain.ab.shard
	per := make([]int64, len(cs))
	for i := range cs {
		per[i] = cs[i] / sh.inner[i]
	}
	ix, err := a.readShardIndex(src, sh, per, st)
	if err != nil {
		return err
	}
	type span struct{ off, n uint64 }
	var spans []span
	err = arrayEach(per, func(j int64, ic []int64) error {
		if ix[2*j] == arrayEmpty && ix[2*j+1] == arrayEmpty {
			return nil
		}
		off, n := ix[2*j], ix[2*j+1]
		if off > uint64(src.size()) || n > uint64(src.size())-off {
			return fmt.Errorf("%w: inner chunk %v lies outside its shard", errArrayDamaged, ic)
		}
		spans = append(spans, span{off, n})
		b, err := src.readAt(int64(off), int64(n))
		if err != nil {
			return err
		}
		at := make([]int64, len(ic))
		for i := range ic {
			at[i] = origin[i] + ic[i]*sh.inner[i]
		}
		return a.checkUnits(arrayBytes(b), sh.chain, sh.inner, at, s, out, st)
	})
	if err != nil {
		return err
	}
	slices.SortFunc(spans, func(x, y span) int { return cmp.Compare(x.off, y.off) })
	isz := uint64(sh.indexSize(arrayProd(per)))
	for i := range spans {
		if i > 0 && spans[i].off < spans[i-1].off+spans[i-1].n {
			return fmt.Errorf("%w: inner chunks overlap", errArrayDamaged)
		}
		if sh.atStart && spans[i].off < isz || !sh.atStart && spans[i].off+spans[i].n > uint64(src.size())-isz {
			return fmt.Errorf("%w: an inner chunk overlaps the index", errArrayDamaged)
		}
	}
	return nil
}

// arrayWalkHost calls fn with the slash path of every regular file below dir; anything else but directories is refused.
func arrayWalkHost(dir string, fn func(rel string) error) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return nil
		case !d.Type().IsRegular():
			return arrayErr("%s is not a regular file", p)
		}
		return fn(filepath.ToSlash(rel))
	})
}

func readHostFile(dir, rel string) ([]byte, error) {
	return os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
}

// ---- service ---------------------------------------------------------------------------------
//
//	GET  /_zeros3/v1/array/show?tree=[&generation=][&path=]
//	GET  /_zeros3/v1/array/read?tree=[&generation=]&path=[&region=][&npy=1]   the elements; X-Zeros3-Array says what was read
//	GET  /_zeros3/v1/array/diff?tree=[&generation=]&with=[&with_generation=][&path=]
//	GET  /_zeros3/v1/array/check?tree=[&generation=][&path=][&digest=1]
//	POST /_zeros3/v1/array/change               an ArrayChange
//	POST /_zeros3/v1/array/write?tree=&path=&region=[&expect=][&keep=][&npy=1][&fill=1]   the body is the elements
//	POST /_zeros3/v1/array/import?bucket=[&prefix=][&path=]   the objects below a prefix as a new tree, by reference

const (
	zeros3ArrayPrefix = "/_zeros3/v1/array/"
	arrayAPIVersion   = 1
	arrayMaxBody      = 512 << 20
)

func writeArrayError(w http.ResponseWriter, err error) {
	for _, c := range []struct {
		err    error
		status int
		code   string
	}{
		{errNoSuchArray, http.StatusNotFound, "NoSuchArray"},
		{errArrayOpaque, http.StatusBadRequest, "ArrayNotUnderstood"},
		{errArrayDamaged, http.StatusInternalServerError, "DamagedArray"},
		{errArray, http.StatusBadRequest, "InvalidArgument"},
	} {
		if errors.Is(err, c.err) {
			writeSyncError(w, c.status, c.code, err.Error())
			return
		}
	}
	writeTreeError(w, err)
}

// arrayElements is an answer that is bytes.
type arrayElements struct {
	b  []byte
	st ArrayReadStats
}

func (srv *Server) handleArray(w http.ResponseWriter, r *http.Request, rawPath, rawQuery string, check payloadCheck) {
	body, ok := readBufferedBodyLimit(w, r, rawPath, check, arrayMaxBody)
	if !ok {
		return
	}
	reply, err := srv.store.arrayOp(r.Context(), ownScope(r), r.Method+" "+strings.TrimPrefix(rawPath, zeros3ArrayPrefix), rawQuery, body)
	if err != nil {
		writeArrayError(w, err)
		return
	}
	if e, ok := reply.(*arrayElements); ok {
		st, _ := json.Marshal(e.st)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Zeros3-Array", string(st))
		w.Header().Set("Content-Length", strconv.Itoa(len(e.b)))
		w.Write(e.b)
		return
	}
	writeSyncJSON(w, http.StatusOK, reply)
}

func (s *Store) arrayOp(ctx context.Context, o *owner, op, rawQuery string, body []byte) (any, error) {
	var q *volQuery
	id, gen, at := "", uint64(0), ""
	query := func(allowed ...string) error {
		q = parseVolQuery(rawQuery, append(allowed, "tree", "generation", "path")...)
		id, gen, at = q.q.Get("tree"), uint64(q.num("generation", false)), q.q.Get("path")
		if q.err != nil {
			return q.err
		}
		return s.ownHas(o, "tree", id, fmt.Errorf("%w: %s", errNoSuchFileTree, id))
	}
	switch op {
	case "GET show":
		if err := query(); err != nil {
			return nil, err
		}
		return volReply(s.ArrayShow(id, gen, at))
	case "GET read":
		if err := query("region", "npy"); err != nil {
			return nil, err
		}
		npy := q.flag("npy")
		if q.err != nil {
			return nil, q.err
		}
		b, st, err := s.ArrayRead(id, gen, at, q.q.Get("region"), npy)
		if err != nil {
			return nil, err
		}
		return &arrayElements{b, st}, nil
	case "GET diff":
		if err := query("with", "with_generation"); err != nil {
			return nil, err
		}
		with, wgen := q.q.Get("with"), uint64(q.num("with_generation", false))
		if q.err != nil {
			return nil, q.err
		}
		if err := s.ownHas(o, "tree", cmp.Or(with, id), fmt.Errorf("%w: %s", errNoSuchFileTree, with)); err != nil {
			return nil, err
		}
		return volReply(s.ArrayDiffs(id, gen, cmp.Or(with, id), wgen, at))
	case "GET check":
		if err := query("digest"); err != nil {
			return nil, err
		}
		digest := q.flag("digest")
		if q.err != nil {
			return nil, q.err
		}
		return volReply(s.ArrayCheck(id, gen, at, digest))
	case "POST change", "POST write":
		var x ArrayChange
		if op == "POST change" {
			if q = parseVolQuery(rawQuery); q.err != nil {
				return nil, q.err
			}
			if err := volJSON(body, &x); err != nil {
				return nil, err
			}
		} else {
			q = parseVolQuery(rawQuery, "tree", "path", "region", "expect", "keep", "npy", "fill")
			x = ArrayChange{Tree: q.q.Get("tree"), Path: q.q.Get("path"), Expect: uint64(q.num("expect", false)), Keep: int(q.num("keep", false)),
				Write: &ArrayWrite{Region: q.q.Get("region"), Npy: q.flag("npy"), Fill: q.flag("fill")}, data: body}
			if q.err != nil {
				return nil, q.err
			}
		}
		if x.Create {
			if x.Tree == "" {
				x.Tree = newUUIDv7()
			}
			if o != nil {
				if err := s.ownClaims([]ownClaim{{o, ownKey{"tree", x.Tree}}}); err != nil {
					return nil, err
				}
			}
		} else if err := s.ownHas(o, "tree", x.Tree, fmt.Errorf("%w: %s", errNoSuchFileTree, x.Tree)); err != nil {
			return nil, err
		}
		return volReply(s.ArrayChange(ctx, x))
	case "POST import":
		q = parseVolQuery(rawQuery, "bucket", "prefix", "path")
		if q.err != nil {
			return nil, q.err
		}
		from := ComposeSource{Bucket: q.q.Get("bucket"), Prefix: q.q.Get("prefix")}
		if err := s.ownSources(o, []ComposeSource{from}); err != nil {
			return nil, err
		}
		id := newUUIDv7()
		if o != nil {
			if err := s.ownClaims([]ownClaim{{o, ownKey{"tree", id}}}); err != nil {
				return nil, err
			}
		}
		return volReply(s.ArrayImportFrom(ctx, id, from, q.q.Get("path")))
	}
	return nil, arrayErr("%s is not an operation on arrays", op)
}

// ---- CLI --------------------------------------------------------------------------------------

const arrayUsage = `usage: zeros3 array COMMAND [flags] [ARGUMENTS]
Zarr arrays (format 3) as generations of a file tree, on an offline store (-store DIR) or a running server (-endpoint URL).
TREE is the tree's ID, PATH a node below its root ("" or / is the root). Readers of Zarr find a generation at s3://tree-TREE-GEN/.
  import DIR | import s3://BUCKET/PREFIX/  a Zarr store as a new tree: the files of a host directory, or objects by reference
  show TREE [PATH]                       the nodes: shapes, types, chunks, shards, codecs, what is stored and what is not understood
  read [-box B] [-npy] [-out FILE] TREE PATH
                                         elements of a box, C order and little endian, or as .npy; B as in 0:10,5:20:2,:,3
  write [-box B] [-npy] [-fill] TREE PATH [FILE]
                                         elements (stdin, or FILE) into a box, as the next generation; -fill: the fill value
  define [-new] TREE PATH META.json      a new array or group with this zarr.json; -new: in a new tree (TREE is "-")
  layout [-shape 10,512] [-chunks 64,64] [-inner 16,16 | -unshard] [-codecs JSON] [-index-start] TREE PATH
                                         the same elements in other files, shards or codecs, or in another shape (what is new is
                                         the fill value); inner chunks that stay keep their bytes
  pyramid [-source 0] [-levels N] [-factors 1,2,2] [-method stride|mean] [-full] TREE GROUP
                                         levels 1..N of a multiscale group; again later, only what changed in the source
  diff TREE[@GEN] TREE[@GEN] [PATH]      chunks whose elements differ, and those whose bytes alone do
  check [-digest] TREE [PATH]            decode every stored chunk; -digest: SHA-256 of all elements in C order
  rm TREE PATH
-gen N reads generation N (show, read, check); -expect N refuses a change unless the head is generation N; -keep N then deletes
all generations but the newest N. Flags come before the arguments.`

func arrayFail(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "zeros3: array: %s\n", strings.TrimPrefix(err.Error(), "array: "))
		os.Exit(1)
	}
}

func arrayInts(x string) ([]int64, error) {
	if x == "" {
		return nil, nil
	}
	var out []int64
	for _, p := range strings.Split(x, ",") {
		v, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is no list of numbers", x)
		}
		out = append(out, v)
	}
	return out, nil
}

var arrayCommands = map[string]struct {
	min, max int
	writes   bool
}{
	"import": {1, 1, true}, "show": {1, 2, false}, "read": {2, 2, false}, "write": {2, 3, true}, "define": {3, 3, true},
	"layout": {2, 2, true}, "pyramid": {2, 2, true}, "diff": {2, 3, false}, "check": {1, 2, false}, "rm": {2, 2, true},
}

func runArray(args []string) {
	usage := func() {
		fmt.Fprintln(os.Stderr, arrayUsage)
		os.Exit(2)
	}
	if len(args) == 0 {
		usage()
	}
	cmd := args[0]
	c, ok := arrayCommands[cmd]
	if !ok {
		fmt.Fprintf(os.Stderr, "zeros3: array: unknown command %q\n", cmd)
		usage()
	}
	f := flag.NewFlagSet("array "+cmd, flag.ExitOnError)
	f.Usage = func() { fmt.Fprintln(f.Output(), arrayUsage) }
	dir := f.String("store", "./zeros3-data", "path to an offline store")
	online := snapshotExportFlags(f)
	f.Lookup("endpoint").Usage = "work on this running server instead of -store"
	gen := f.Uint64("gen", 0, "generation to read (0: the head)")
	expect := f.Uint64("expect", 0, "refuse a change unless the head is this generation")
	keep := f.Int("keep", 0, "after a change delete generations but the newest so many")
	box := f.String("box", "", "read, write: the box, as 0:10,5:20:2,:,3")
	npy := f.Bool("npy", false, "read, write: elements as a .npy file")
	out := f.String("out", "", "read: write the elements here instead of to stdout")
	fill := f.Bool("fill", false, "write: the box becomes the fill value")
	newTree := f.Bool("new", false, "define: in a new tree")
	chunks := f.String("chunks", "", "layout: cells of the grid")
	newShape := f.String("shape", "", "layout: another shape; what is new is the fill value")
	inner := f.String("inner", "", "layout: shards with inner chunks of this shape")
	unshard := f.Bool("unshard", false, "layout: no shards")
	codecs := f.String("codecs", "", "layout: codecs of a chunk (of an inner one with shards), JSON")
	indexStart := f.Bool("index-start", false, "layout: shards with the index at their start")
	source := f.String("source", "0", "pyramid: the array of level 0, below the group")
	levels := f.Int("levels", 3, "pyramid: levels below level 0")
	factors := f.String("factors", "", "pyramid: factor along each axis (default 2, 1 for axes named t and c)")
	method := f.String("method", "stride", "pyramid: stride or mean")
	full := f.Bool("full", false, "pyramid: compute every level whole")
	digest := f.Bool("digest", false, "check: SHA-256 of all elements")
	treeFlag := f.String("tree", "", "import DIR: into this tree, at -path, instead of a new one")
	pathFlag := f.String("path", "", "import: below this path")
	workers := f.Int("workers", 4, "import DIR to a server: files read and sent at once")
	f.Parse(args[1:])
	arg := f.Args()
	if len(arg) < c.min || len(arg) > c.max {
		usage()
	}
	argAt := func(i int) string {
		if i < len(arg) {
			return arg[i]
		}
		return ""
	}
	type call func(op string, q url.Values, body []byte) ([]byte, http.Header, error)
	var do call
	var s *Store
	cfg, isOnline := online()
	if isOnline {
		do = func(op string, q url.Values, body []byte) ([]byte, http.Header, error) {
			method, name, _ := strings.Cut(op, " ")
			p := zeros3ArrayPrefix + name
			if len(q) > 0 {
				p += "?" + q.Encode()
			}
			resp, data, err := cfg.signAndDo(context.Background(), method, p, body, nil)
			if err == nil {
				err = volReplyError(name, resp, data)
			}
			if err != nil {
				return nil, nil, err
			}
			return data, resp.Header, nil
		}
	} else {
		if _, err := os.Stat(filepath.Join(*dir, "FORMAT.json")); err != nil && !(cmd == "import" && !strings.HasPrefix(arg[0], "s3://")) {
			arrayFail(err)
		}
		lock, err := acquireStoreLock(*dir, c.writes)
		arrayFail(err)
		defer lock.release()
		open := OpenStoreShared
		if c.writes {
			open = OpenStore
		}
		s, err = open(*dir)
		arrayFail(err)
		defer s.Close()
		do = func(op string, q url.Values, body []byte) ([]byte, http.Header, error) {
			v, err := s.arrayOp(context.Background(), nil, op, q.Encode(), body)
			if err != nil {
				return nil, nil, err
			}
			if e, ok := v.(*arrayElements); ok {
				st, _ := json.Marshal(e.st)
				return e.b, http.Header{"X-Zeros3-Array": {string(st)}}, nil
			}
			b, err := json.MarshalIndent(v, "", "  ")
			return append(b, '\n'), nil, err
		}
	}
	print := func(b []byte, _ http.Header, err error) {
		arrayFail(err)
		os.Stdout.Write(b)
		if len(b) > 0 && b[len(b)-1] != '\n' {
			fmt.Println()
		}
	}
	tg := func(x string) (string, uint64) {
		id, g, ok := strings.Cut(x, "@")
		if !ok {
			return id, *gen
		}
		n, err := strconv.ParseUint(g, 10, 64)
		arrayFail(err)
		return id, n
	}
	q := func(kv ...any) url.Values {
		v := url.Values{}
		for i := 0; i+1 < len(kv); i += 2 {
			switch x := kv[i+1].(type) {
			case string:
				if x != "" {
					v.Set(kv[i].(string), x)
				}
			case uint64:
				if x != 0 {
					v.Set(kv[i].(string), strconv.FormatUint(x, 10))
				}
			case bool:
				if x {
					v.Set(kv[i].(string), "1")
				}
			}
		}
		return v
	}
	change := func(x ArrayChange) {
		x.Expect, x.Keep = *expect, *keep
		b, err := json.Marshal(x)
		arrayFail(err)
		print(do("POST change", nil, b))
	}
	switch cmd {
	case "import":
		if rest, ok := strings.CutPrefix(arg[0], "s3://"); ok {
			bucket, prefix, _ := strings.Cut(rest, "/")
			print(do("POST import", q("bucket", bucket, "prefix", prefix, "path", *pathFlag), nil))
			return
		}
		if isOnline {
			res, err := syncTreeTo(treeSyncConfig{Peer: cfg, Dir: arg[0], Tree: *treeFlag, Path: *pathFlag, Workers: *workers})
			arrayFail(err)
			b, _ := json.MarshalIndent(res, "", "  ")
			fmt.Println(string(b))
			return
		}
		res, err := s.ArrayImportDir(context.Background(), arg[0], *treeFlag, *pathFlag)
		arrayFail(err)
		b, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(b))
	case "show":
		id, g := tg(arg[0])
		print(do("GET show", q("tree", id, "generation", g, "path", argAt(1)), nil))
	case "check":
		id, g := tg(arg[0])
		print(do("GET check", q("tree", id, "generation", g, "path", argAt(1), "digest", *digest), nil))
	case "diff":
		a, ga := tg(arg[0])
		b, gb := tg(arg[1])
		print(do("GET diff", q("tree", a, "generation", ga, "with", b, "with_generation", gb, "path", argAt(2)), nil))
	case "read":
		id, g := tg(arg[0])
		b, h, err := do("GET read", q("tree", id, "generation", g, "path", arg[1], "region", *box, "npy", *npy), nil)
		arrayFail(err)
		if *out != "" {
			arrayFail(os.WriteFile(*out, b, 0o644))
			fmt.Println(h.Get("X-Zeros3-Array"))
			return
		}
		os.Stdout.Write(b)
	case "write":
		var body []byte
		var err error
		if !*fill {
			if p := argAt(2); p != "" && p != "-" {
				body, err = os.ReadFile(p)
			} else {
				body, err = io.ReadAll(os.Stdin)
			}
			arrayFail(err)
		}
		print(do("POST write", q("tree", arg[0], "path", arg[1], "region", *box, "npy", *npy, "fill", *fill, "expect", *expect, "keep", uint64(*keep)), body))
	case "define":
		meta, err := os.ReadFile(arg[2])
		arrayFail(err)
		x := ArrayChange{Tree: arg[0], Path: arg[1], Define: meta, Create: *newTree}
		if *newTree {
			x.Tree = ""
		}
		change(x)
	case "layout":
		l := &ArrayLayout{Unshard: *unshard}
		var err error
		if l.Chunks, err = arrayInts(*chunks); err == nil {
			l.Inner, err = arrayInts(*inner)
		}
		if err == nil {
			l.Shape, err = arrayInts(*newShape)
		}
		arrayFail(err)
		if *codecs != "" {
			l.Codecs = json.RawMessage(*codecs)
		}
		if *indexStart {
			l.IndexAtStart = indexStart
		}
		change(ArrayChange{Tree: arg[0], Path: arg[1], Layout: l})
	case "pyramid":
		fs, err := arrayInts(*factors)
		arrayFail(err)
		change(ArrayChange{Tree: arg[0], Path: arg[1], Pyramid: &ArrayPyramid{Source: *source, Levels: *levels, Factors: fs, Method: *method, Full: *full}})
	case "rm":
		change(ArrayChange{Tree: arg[0], Path: arg[1], Remove: true})
	}
}

// ---- zstd literals with a Huffman code ------------------------------------------------------------

// arrayHuffLengths gives code lengths for symbols of counts, at most limit bits, as a complete prefix code; nil for fewer
// than two symbols.
func arrayHuffLengths(counts *[256]int, limit int) []int {
	type node struct {
		w    int
		sym  int
		l, r int
	}
	var nodes []node
	var live []int
	for s, c := range counts {
		if c > 0 {
			nodes = append(nodes, node{c, s, -1, -1})
			live = append(live, len(nodes)-1)
		}
	}
	if len(live) < 2 {
		return nil
	}
	for len(live) > 1 { // two lightest; n is at most 256, so a sort each time is cheap enough
		slices.SortFunc(live, func(a, b int) int { return cmp.Or(cmp.Compare(nodes[a].w, nodes[b].w), cmp.Compare(a, b)) })
		a, b := live[0], live[1]
		nodes = append(nodes, node{nodes[a].w + nodes[b].w, -1, a, b})
		live = append(live[2:], len(nodes)-1)
	}
	lens := make([]int, 256)
	var depth func(i, d int)
	depth = func(i, d int) {
		if nodes[i].sym >= 0 {
			lens[nodes[i].sym] = max(d, 1)
			return
		}
		depth(nodes[i].l, d+1)
		depth(nodes[i].r, d+1)
	}
	depth(live[0], 0)
	// Limit, then make the code complete again: Kraft's sum in units of 2^-limit.
	kraft := 0
	for s := range lens {
		if lens[s] > limit {
			lens[s] = limit
		}
		if lens[s] > 0 {
			kraft += 1 << (limit - lens[s])
		}
	}
	syms := []int{}
	for s := range lens {
		if lens[s] > 0 {
			syms = append(syms, s)
		}
	}
	slices.SortFunc(syms, func(a, b int) int { return cmp.Or(cmp.Compare(counts[a], counts[b]), cmp.Compare(a, b)) }) // rarest first
	for kraft > 1<<limit {                                                                                            // longer codes for the rarest symbols
		for _, s := range syms {
			if lens[s] < limit {
				kraft -= 1 << (limit - lens[s] - 1)
				lens[s]++
				break
			}
		}
	}
	for kraft < 1<<limit { // shorter ones for the most frequent, where it fits
		done := false
		for i := len(syms) - 1; i >= 0 && !done; i-- {
			s := syms[i]
			if lens[s] > 1 && kraft+(1<<(limit-lens[s])) <= 1<<limit {
				kraft += 1 << (limit - lens[s])
				lens[s]--
				done = true
			}
		}
		if !done {
			return nil
		}
	}
	return lens
}

// arrayFSEDesc writes a normalized distribution as zstd's FSE table description.
func arrayFSEDesc(norm []int16, acc int) []byte {
	var w repZSrevWriter
	w.write(uint32(acc-5), 4)
	remaining := 1<<acc + 1
	threshold := 1 << acc
	nbBits := acc + 1
	for i := 0; i < len(norm) && remaining > 1; i++ {
		c := int(norm[i])
		v := c + 1
		max := 2*threshold - 1 - remaining
		switch {
		case v < max:
			w.write(uint32(v), nbBits-1)
		case v < threshold:
			w.write(uint32(v), nbBits)
		default:
			w.write(uint32(v+max), nbBits)
		}
		if c < 0 {
			remaining--
		} else {
			remaining -= c
		}
		if c == 0 { // a run of zeros follows, in groups of three
			j := i + 1
			for j < len(norm) && norm[j] == 0 {
				j++
			}
			run := j - i - 1
			for run >= 3 {
				w.write(3, 2)
				run -= 3
			}
			w.write(uint32(run), 2)
			i = j - 1
		}
		for remaining < threshold && threshold > 1 {
			nbBits--
			threshold >>= 1
		}
	}
	if w.n > 0 {
		w.buf = append(w.buf, byte(w.acc))
	}
	return w.buf
}

// arrayHuffWeights writes the tree description of listed weights, compressed by FSE; nil if that does not work out.
func arrayHuffWeights(listed []uint8) []byte {
	if len(listed) < 2 {
		return nil
	}
	var hist [16]int
	top := 0
	for _, x := range listed {
		hist[x]++
		top = max(top, int(x))
	}
	const acc = 6
	norm := make([]int16, top+1)
	total, sum, big := len(listed), 0, 0
	for s := 0; s <= top; s++ {
		if hist[s] > 0 {
			norm[s] = int16(max(1, hist[s]*(1<<acc)/total))
			sum += int(norm[s])
			if norm[s] > norm[big] {
				big = s
			}
		}
	}
	norm[big] += int16(1<<acc - sum)
	if norm[big] < 1 {
		return nil
	}
	t, err := repZSbuildFSE(norm, acc)
	if err != nil {
		return nil
	}
	t.initEnc()
	desc := arrayFSEDesc(norm, acc)
	// States: the decoder reads A then B, emits A, B, A, ... and stops when the update after the next to last symbol
	// would read past the end; that state must read at least one bit.
	n := len(listed)
	st := make([]int, n)
	pick := func(sym int, needBits bool) (int, bool) {
		for rank := uint32(0); ; rank++ {
			s, ok := t.stateAt(sym, rank)
			if !ok {
				return 0, false
			}
			if !needBits || t.dec[s].nb > 0 {
				return s, true
			}
		}
	}
	var ok bool
	if st[n-1], ok = pick(int(listed[n-1]), false); !ok {
		return nil
	}
	if st[n-2], ok = pick(int(listed[n-2]), true); !ok {
		return nil
	}
	var w repZSrevWriter
	for k := n - 3; k >= 0; k-- {
		ps, bits, nb, ok := t.prev(int(listed[k]), st[k+2])
		if !ok {
			return nil
		}
		w.write(bits, nb)
		st[k] = ps
	}
	w.write(uint32(st[1]), acc)
	w.write(uint32(st[0]), acc)
	out := append(desc, w.finish()...)
	if len(out) >= 128 {
		return nil
	}
	return append([]byte{byte(len(out))}, out...)
}

// arrayHuffLiterals codes the literals of a block with a Huffman tree of their own; ok false: they stay raw.
func arrayHuffLiterals(lits []byte) ([]byte, bool) {
	if len(lits) < 64 {
		return nil, false
	}
	var counts [256]int
	for _, b := range lits {
		counts[b]++
	}
	lens := arrayHuffLengths(&counts, repZSmaxHuffBits)
	if lens == nil {
		return nil, false
	}
	mb, last := 0, 0
	for s, l := range lens {
		mb = max(mb, l)
		if l > 0 {
			last = s
		}
	}
	weights := make([]uint8, last)
	for s := 0; s < last; s++ {
		if lens[s] > 0 {
			weights[s] = uint8(mb + 1 - lens[s])
		}
	}
	desc := arrayHuffWeights(weights)
	if desc == nil {
		if last > 128 {
			return nil, false
		}
		desc = []byte{byte(127 + len(weights))}
		for i := 0; i < len(weights); i += 2 {
			x := weights[i] << 4
			if i+1 < len(weights) {
				x |= weights[i+1]
			}
			desc = append(desc, x)
		}
	}
	tree, n, err := repZSreadHuffTree(desc)
	if err != nil || n != len(desc) {
		return nil, false
	}
	body := slices.Clone(desc)
	form := uint8(0)
	switch {
	case len(lits) >= 16384:
		form = 3
	case len(lits) >= 1024:
		form = 2
	}
	if form == 0 {
		var ok bool
		if body, ok = tree.encodeStream(body, lits); !ok {
			return nil, false
		}
	} else {
		seg := (len(lits) + 3) / 4
		var sizes [3]int
		var streams []byte
		for i := 0; i < 4; i++ {
			lo, hi := min(i*seg, len(lits)), min((i+1)*seg, len(lits))
			if i == 3 {
				hi = len(lits)
			}
			before := len(streams)
			var ok bool
			if streams, ok = tree.encodeStream(streams, lits[lo:hi]); !ok {
				return nil, false
			}
			if i < 3 {
				if sizes[i] = len(streams) - before; sizes[i] > 65535 {
					return nil, false
				}
			}
		}
		for _, s := range sizes {
			body = binary.LittleEndian.AppendUint16(body, uint16(s))
		}
		body = append(body, streams...)
	}
	h, err := repZSlitHeader(repZSlitComp, form, len(lits), len(body))
	if err != nil || len(h)+len(body) >= len(lits) {
		return nil, false
	}
	return append(h, body...), true
}
