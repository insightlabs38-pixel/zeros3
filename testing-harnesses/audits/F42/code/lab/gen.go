// Package f42lab: F42 lab generators, typed recipes and recognizers (stdlib only; not a runtime dependency).
package f42lab

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/bits"
)

// ---------------------------------------------------------------------------
// Typed recipe "ZG42" v1: one bounded deterministic operation over [Off, Off+Size) of its stream.
// No code, no imports, no fetched programs: Op is a closed enum, every parameter has fixed width.
//
//	"ZG42" | ver(1) | op(1) | flags(1) | size uvarint | off uvarint | params (op specific, fixed layout)
//
// Byte semantics are part of the op: every word stream is little-endian unless flags&FlagBE.
// ---------------------------------------------------------------------------

type Op byte

const (
	OpConst    Op = 1  // params: 1 byte value
	OpPeriod   Op = 2  // params: uvarint len, pattern (<= MaxPattern)
	OpIRamp    Op = 3  // params: width(1) 1|2|4|8, start u64, step u64 (mod 2^(8*width)); flags: BE
	OpFRamp    Op = 4  // params: width(1) 4|8, start, step as f64 bits: v_i = fl(start + fl(fl(i)*step)) in the element type (numpy arange)
	OpRecord   Op = 5  // params: uvarint tlen, template, nfields(1), fields{at uvarint, width(1), start u64, step u64}; flags: BE
	OpPhilox32 Op = 16 // Random123 philox4x32-10: key 2x32, ctr0 4x32; block b = philox(ctr0+b, key), words LE
	OpPhilox64 Op = 17 // NumPy Philox (philox4x64-10): key 2x64, ctr0 4x64; raw u64 outputs LE (numpy Generator.bytes)
	OpSplitMix Op = 18 // SplitMix64: seed u64; out_i = mix(seed + (i+1)*gamma), LE
	OpPCG64    Op = 19 // NumPy PCG64 XSL-RR: state u128, inc u128 (state BEFORE the first output), raw u64 LE
	OpMT19937  Op = 20 // CPython random.Random(int seed): seed bytes (uvarint len, LE magnitude), LE u32 words; flags: PyTail
)

const (
	FlagBE     = 1
	FlagPyTail = 2 // CPython randbytes(n), n%4 != 0: the last word is shifted right (keeps its high bytes)

	MaxPattern = 4096
	MaxFields  = 8
	MaxSeed    = 2496
	MaxRecipe  = 8192
)

type Field struct {
	At    int
	Width int
	Start uint64
	Step  uint64
}

type Recipe struct {
	Op     Op
	Flags  byte
	Size   int64
	Off    int64 // stream position in bytes (counter/word ops); element index * width for ramps is folded in by Off too
	B      byte
	Pat    []byte
	Width  int
	Start  uint64
	Step   uint64
	FStart float64
	FStep  float64
	Fields []Field
	Key    [2]uint64
	Ctr    [4]uint64
	Seed   []byte
	Hi, Lo uint64 // PCG64 state
	IHi    uint64 // PCG64 inc
	ILo    uint64
}

var ErrRecipe = errors.New("zg42: invalid recipe")

func (r *Recipe) Marshal() ([]byte, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	b := []byte("ZG42")
	b = append(b, 1, byte(r.Op), r.Flags)
	b = binary.AppendUvarint(b, uint64(r.Size))
	b = binary.AppendUvarint(b, uint64(r.Off))
	u64 := func(v uint64) { b = binary.LittleEndian.AppendUint64(b, v) }
	switch r.Op {
	case OpConst:
		b = append(b, r.B)
	case OpPeriod:
		b = binary.AppendUvarint(b, uint64(len(r.Pat)))
		b = append(b, r.Pat...)
	case OpIRamp:
		b = append(b, byte(r.Width))
		u64(r.Start)
		u64(r.Step)
	case OpFRamp:
		b = append(b, byte(r.Width))
		u64(math.Float64bits(r.FStart))
		u64(math.Float64bits(r.FStep))
	case OpRecord:
		b = binary.AppendUvarint(b, uint64(len(r.Pat)))
		b = append(b, r.Pat...)
		b = append(b, byte(len(r.Fields)))
		for _, f := range r.Fields {
			b = binary.AppendUvarint(b, uint64(f.At))
			b = append(b, byte(f.Width))
			u64(f.Start)
			u64(f.Step)
		}
	case OpPhilox32:
		u64(r.Key[0])
		u64(r.Ctr[0])
		u64(r.Ctr[1])
	case OpPhilox64:
		u64(r.Key[0])
		u64(r.Key[1])
		for _, c := range r.Ctr {
			u64(c)
		}
	case OpSplitMix:
		u64(r.Start)
	case OpPCG64:
		u64(r.Hi)
		u64(r.Lo)
		u64(r.IHi)
		u64(r.ILo)
	case OpMT19937:
		b = binary.AppendUvarint(b, uint64(len(r.Seed)))
		b = append(b, r.Seed...)
	}
	return b, nil
}

func Unmarshal(b []byte) (*Recipe, error) {
	if len(b) < 7 || len(b) > MaxRecipe || string(b[:4]) != "ZG42" || b[4] != 1 {
		return nil, ErrRecipe
	}
	r := &Recipe{Op: Op(b[5]), Flags: b[6]}
	p := 7
	fail := false
	uv := func() uint64 {
		v, n := binary.Uvarint(b[p:])
		if n <= 0 {
			fail = true
			return 0
		}
		p += n
		return v
	}
	take := func(n int) []byte {
		if n < 0 || len(b)-p < n {
			fail = true
			return nil
		}
		x := b[p : p+n]
		p += n
		return x
	}
	u64 := func() uint64 {
		x := take(8)
		if x == nil {
			return 0
		}
		return binary.LittleEndian.Uint64(x)
	}
	r.Size, r.Off = int64(uv()), int64(uv())
	switch r.Op {
	case OpConst:
		if x := take(1); x != nil {
			r.B = x[0]
		}
	case OpPeriod:
		n := uv()
		if n > MaxPattern {
			return nil, ErrRecipe
		}
		r.Pat = append([]byte(nil), take(int(n))...)
	case OpIRamp:
		if x := take(1); x != nil {
			r.Width = int(x[0])
		}
		r.Start, r.Step = u64(), u64()
	case OpFRamp:
		if x := take(1); x != nil {
			r.Width = int(x[0])
		}
		r.FStart, r.FStep = math.Float64frombits(u64()), math.Float64frombits(u64())
	case OpRecord:
		n := uv()
		if n > MaxPattern {
			return nil, ErrRecipe
		}
		r.Pat = append([]byte(nil), take(int(n))...)
		nf := take(1)
		if nf == nil || int(nf[0]) > MaxFields {
			return nil, ErrRecipe
		}
		for i := 0; i < int(nf[0]) && !fail; i++ {
			var f Field
			f.At = int(uv())
			if x := take(1); x != nil {
				f.Width = int(x[0])
			}
			f.Start, f.Step = u64(), u64()
			r.Fields = append(r.Fields, f)
		}
	case OpPhilox32:
		r.Key[0], r.Ctr[0], r.Ctr[1] = u64(), u64(), u64()
	case OpPhilox64:
		r.Key[0], r.Key[1] = u64(), u64()
		for i := range r.Ctr {
			r.Ctr[i] = u64()
		}
	case OpSplitMix:
		r.Start = u64()
	case OpPCG64:
		r.Hi, r.Lo, r.IHi, r.ILo = u64(), u64(), u64(), u64()
	case OpMT19937:
		n := uv()
		if n > MaxSeed {
			return nil, ErrRecipe
		}
		r.Seed = append([]byte(nil), take(int(n))...)
	default:
		return nil, ErrRecipe
	}
	if fail || p != len(b) {
		return nil, ErrRecipe
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Recipe) Validate() error {
	if r.Size < 0 || r.Off < 0 || r.Off > math.MaxInt64-r.Size {
		return ErrRecipe
	}
	switch r.Op {
	case OpConst, OpPhilox32, OpPhilox64, OpSplitMix, OpPCG64:
	case OpPeriod:
		if len(r.Pat) < 1 || len(r.Pat) > MaxPattern {
			return ErrRecipe
		}
	case OpIRamp:
		if r.Width != 1 && r.Width != 2 && r.Width != 4 && r.Width != 8 {
			return ErrRecipe
		}
	case OpFRamp:
		if r.Width != 4 && r.Width != 8 {
			return ErrRecipe
		}
		if r.Width == 4 && (float64(float32(r.FStart)) != r.FStart || float64(float32(r.FStep)) != r.FStep) {
			return ErrRecipe // f32 ramps carry exact f32 parameters
		}
	case OpRecord:
		if len(r.Pat) < 1 || len(r.Pat) > MaxPattern || len(r.Fields) > MaxFields {
			return ErrRecipe
		}
		for _, f := range r.Fields {
			if (f.Width != 1 && f.Width != 2 && f.Width != 4 && f.Width != 8) || f.At < 0 || f.At+f.Width > len(r.Pat) {
				return ErrRecipe
			}
		}
	case OpMT19937:
		if len(r.Seed) > MaxSeed {
			return ErrRecipe
		}
	default:
		return ErrRecipe
	}
	if r.Flags&^(FlagBE|FlagPyTail) != 0 || (r.Flags&FlagPyTail != 0 && r.Op != OpMT19937) {
		return ErrRecipe
	}
	return nil
}

// Kind classifies the forward source by seek cost.
func (r *Recipe) Kind() string {
	switch r.Op {
	case OpPhilox32, OpPhilox64, OpSplitMix:
		return "counter"
	case OpPCG64:
		return "jump"
	case OpMT19937:
		return "sequential"
	}
	return "procedural"
}

// ---------------------------------------------------------------------------
// Forward source: ReadAt over the recipe's logical extent [0, Size).
// ---------------------------------------------------------------------------

type Source struct {
	R  *Recipe
	mt *mtCursor // sequential generators keep a forward cursor
	// Checkpoints (sequential only): every CkEvery words a full state copy, built lazily on demand.
	CkEvery int64
	cks     map[int64]*mt19937
	Stats   struct{ Words, Seeks, Restores int64 }
}

func NewSource(r *Recipe) (*Source, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return &Source{R: r}, nil
}

func (s *Source) Size() int64 { return s.R.Size }

func (s *Source) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, fmt.Errorf("negative offset")
	}
	if off >= s.R.Size {
		return 0, ioEOF
	}
	n := len(p)
	short := false
	if int64(n) > s.R.Size-off {
		n, short = int(s.R.Size-off), true
	}
	s.fill(p[:n], s.R.Off+off)
	if short {
		return n, ioEOF
	}
	return n, nil
}

var ioEOF = errors.New("EOF")

// fill writes stream bytes [pos, pos+len(p)) (stream coordinates, i.e. recipe Off already added).
func (s *Source) fill(p []byte, pos int64) {
	r := s.R
	switch r.Op {
	case OpConst:
		for i := range p {
			p[i] = r.B
		}
	case OpPeriod:
		L := int64(len(r.Pat))
		i := 0
		k := int(pos % L)
		for i < len(p) {
			c := copy(p[i:], r.Pat[k:])
			i += c
			k = 0
		}
	case OpIRamp:
		fillWords(p, pos, r.Width, func(i int64, w []byte) {
			v := r.Start + uint64(i)*r.Step
			putW(w, r.Width, v, r.Flags&FlagBE != 0)
		})
	case OpFRamp:
		fillWords(p, pos, r.Width, func(i int64, w []byte) {
			// numpy arange semantics in the element type, every operation rounded (explicit conversions forbid FMA fusion)
			if r.Width == 4 {
				m := float32(float32(i) * float32(r.FStep))
				v := float32(float32(r.FStart) + m)
				putW(w, 4, uint64(math.Float32bits(v)), r.Flags&FlagBE != 0)
			} else {
				m := float64(float64(i) * r.FStep)
				v := float64(r.FStart + m)
				putW(w, 8, math.Float64bits(v), r.Flags&FlagBE != 0)
			}
		})
	case OpRecord:
		L := len(r.Pat)
		fillWords(p, pos, L, func(i int64, w []byte) {
			copy(w, r.Pat)
			for _, f := range r.Fields {
				putW(w[f.At:f.At+f.Width], f.Width, f.Start+uint64(i)*f.Step, r.Flags&FlagBE != 0)
			}
		})
	case OpPhilox32:
		fillWords(p, pos, 16, func(i int64, w []byte) {
			c := [4]uint32{uint32(r.Ctr[0]), uint32(r.Ctr[0] >> 32), uint32(r.Ctr[1]), uint32(r.Ctr[1] >> 32)}
			add128x32(&c, uint64(i))
			o := Philox4x32(c, [2]uint32{uint32(r.Key[0]), uint32(r.Key[0] >> 32)}, 10)
			for j := 0; j < 4; j++ {
				binary.LittleEndian.PutUint32(w[4*j:], o[j])
			}
		})
	case OpPhilox64:
		fillWords(p, pos, 32, func(i int64, w []byte) {
			c := r.Ctr
			add256(&c, uint64(i)+1) // numpy increments the counter before each block
			o := Philox4x64(c, r.Key, 10)
			for j := 0; j < 4; j++ {
				binary.LittleEndian.PutUint64(w[8*j:], o[j])
			}
		})
	case OpSplitMix:
		fillWords(p, pos, 8, func(i int64, w []byte) {
			binary.LittleEndian.PutUint64(w, splitmix(r.Start+uint64(i+1)*0x9e3779b97f4a7c15))
		})
	case OpPCG64:
		// Seek by Brown's O(log n) LCG advance from the recipe state, then step forward.
		w0 := pos / 8
		hi, lo := pcgAdvance(r.Hi, r.Lo, r.IHi, r.ILo, uint64(w0))
		s.Stats.Seeks++
		fillWordsSeq(p, pos, 8, func(w []byte) {
			hi, lo = pcgStep(hi, lo, r.IHi, r.ILo)
			binary.LittleEndian.PutUint64(w, pcgXSLRR(hi, lo))
		})
	case OpMT19937:
		s.fillMT(p, pos)
	}
}

func putW(w []byte, width int, v uint64, be bool) {
	switch width {
	case 1:
		w[0] = byte(v)
	case 2:
		if be {
			binary.BigEndian.PutUint16(w, uint16(v))
		} else {
			binary.LittleEndian.PutUint16(w, uint16(v))
		}
	case 4:
		if be {
			binary.BigEndian.PutUint32(w, uint32(v))
		} else {
			binary.LittleEndian.PutUint32(w, uint32(v))
		}
	case 8:
		if be {
			binary.BigEndian.PutUint64(w, v)
		} else {
			binary.LittleEndian.PutUint64(w, v)
		}
	}
}

// fillWords fills p with stream bytes starting at pos for a stream of W-byte elements computed independently by index.
func fillWords(p []byte, pos int64, W int, elem func(i int64, w []byte)) {
	var tmp [MaxPattern]byte
	i := pos / int64(W)
	skip := int(pos % int64(W))
	k := 0
	for k < len(p) {
		if skip == 0 && len(p)-k >= W {
			elem(i, p[k:k+W])
			k += W
		} else {
			elem(i, tmp[:W])
			k += copy(p[k:], tmp[skip:W])
			skip = 0
		}
		i++
	}
}

// fillWordsSeq is fillWords for a generator that must be stepped (the first call yields element pos/W).
func fillWordsSeq(p []byte, pos int64, W int, next func(w []byte)) {
	var tmp [64]byte
	skip := int(pos % int64(W))
	k := 0
	for k < len(p) {
		if skip == 0 && len(p)-k >= W {
			next(p[k : k+W])
			k += W
		} else {
			next(tmp[:W])
			k += copy(p[k:], tmp[skip:W])
			skip = 0
		}
	}
}

// ---------------------------------------------------------------------------
// Philox (Salmon et al. 2011; constants and round function from Random123 include/Random123/philox.h)
// ---------------------------------------------------------------------------

func Philox4x32(c [4]uint32, k [2]uint32, rounds int) [4]uint32 {
	for r := 0; r < rounds; r++ {
		if r > 0 {
			k[0] += 0x9E3779B9
			k[1] += 0xBB67AE85
		}
		p0 := uint64(0xD2511F53) * uint64(c[0])
		p1 := uint64(0xCD9E8D57) * uint64(c[2])
		hi0, lo0 := uint32(p0>>32), uint32(p0)
		hi1, lo1 := uint32(p1>>32), uint32(p1)
		c = [4]uint32{hi1 ^ c[1] ^ k[0], lo1, hi0 ^ c[3] ^ k[1], lo0}
	}
	return c
}

func Philox4x64(c [4]uint64, k [2]uint64, rounds int) [4]uint64 {
	for r := 0; r < rounds; r++ {
		if r > 0 {
			k[0] += 0x9E3779B97F4A7C15
			k[1] += 0xBB67AE8584CAA73B
		}
		hi0, lo0 := bits.Mul64(0xD2E7470EE14C6C93, c[0])
		hi1, lo1 := bits.Mul64(0xCA5A826395121157, c[2])
		c = [4]uint64{hi1 ^ c[1] ^ k[0], lo1, hi0 ^ c[3] ^ k[1], lo0}
	}
	return c
}

func add128x32(c *[4]uint32, v uint64) {
	s := uint64(c[0]) + uint64(uint32(v))
	c[0] = uint32(s)
	s = uint64(c[1]) + (v >> 32) + (s >> 32)
	c[1] = uint32(s)
	s = uint64(c[2]) + (s >> 32)
	c[2] = uint32(s)
	c[3] += uint32(s >> 32)
}

func add256(c *[4]uint64, v uint64) {
	var carry uint64
	c[0], carry = bits.Add64(c[0], v, 0)
	c[1], carry = bits.Add64(c[1], 0, carry)
	c[2], carry = bits.Add64(c[2], 0, carry)
	c[3], _ = bits.Add64(c[3], 0, carry)
}

func splitmix(z uint64) uint64 {
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// ---------------------------------------------------------------------------
// PCG64 (O'Neill 2014; NumPy pcg64.h: setseq 128-bit LCG, XSL-RR 128/64 output after the step)
// ---------------------------------------------------------------------------

const pcgMulHi, pcgMulLo = 0x2360ed051fc65da4, 0x4385df649fccf645

func mul128(ah, al, bh, bl uint64) (uint64, uint64) {
	hi, lo := bits.Mul64(al, bl)
	hi += ah*bl + al*bh
	return hi, lo
}

func add128(ah, al, bh, bl uint64) (uint64, uint64) {
	lo, c := bits.Add64(al, bl, 0)
	hi, _ := bits.Add64(ah, bh, c)
	return hi, lo
}

func pcgStep(hi, lo, ih, il uint64) (uint64, uint64) {
	h, l := mul128(hi, lo, pcgMulHi, pcgMulLo)
	return add128(h, l, ih, il)
}

func pcgXSLRR(hi, lo uint64) uint64 { return bits.RotateLeft64(hi^lo, -int(hi>>58)) }

// pcgAdvance: Brown (1994) arbitrary-stride ascent, O(log n) multiplications (pcg_advance_lcg_128).
func pcgAdvance(hi, lo, ih, il uint64, delta uint64) (uint64, uint64) {
	accMh, accMl := uint64(0), uint64(1)
	accPh, accPl := uint64(0), uint64(0)
	curMh, curMl := uint64(pcgMulHi), uint64(pcgMulLo)
	curPh, curPl := ih, il
	for delta > 0 {
		if delta&1 != 0 {
			accMh, accMl = mul128(accMh, accMl, curMh, curMl)
			accPh, accPl = mul128(accPh, accPl, curMh, curMl)
			accPh, accPl = add128(accPh, accPl, curPh, curPl)
		}
		t1h, t1l := add128(curMh, curMl, 0, 1)
		curPh, curPl = mul128(t1h, t1l, curPh, curPl)
		curMh, curMl = mul128(curMh, curMl, curMh, curMl)
		delta >>= 1
	}
	h, l := mul128(accMh, accMl, hi, lo)
	return add128(h, l, accPh, accPl)
}

// ---------------------------------------------------------------------------
// MT19937 with CPython's init_by_array seeding from an int (random_seed: abs value as 32-bit LE words).
// ---------------------------------------------------------------------------

type mt19937 struct {
	mt  [624]uint32
	idx int
}

func (m *mt19937) initGenrand(s uint32) {
	m.mt[0] = s
	for i := 1; i < 624; i++ {
		m.mt[i] = 1812433253*(m.mt[i-1]^(m.mt[i-1]>>30)) + uint32(i)
	}
	m.idx = 624
}

func (m *mt19937) initByArray(key []uint32) {
	m.initGenrand(19650218)
	i, j := 1, 0
	k := max(624, len(key))
	for ; k > 0; k-- {
		m.mt[i] = (m.mt[i] ^ ((m.mt[i-1] ^ (m.mt[i-1] >> 30)) * 1664525)) + key[j] + uint32(j)
		i++
		j++
		if i >= 624 {
			m.mt[0] = m.mt[623]
			i = 1
		}
		if j >= len(key) {
			j = 0
		}
	}
	for k = 623; k > 0; k-- {
		m.mt[i] = (m.mt[i] ^ ((m.mt[i-1] ^ (m.mt[i-1] >> 30)) * 1566083941)) - uint32(i)
		i++
		if i >= 624 {
			m.mt[0] = m.mt[623]
			i = 1
		}
	}
	m.mt[0] = 0x80000000
	m.idx = 624
}

func (m *mt19937) twist() {
	for i := 0; i < 624; i++ {
		y := (m.mt[i] & 0x80000000) | (m.mt[(i+1)%624] & 0x7fffffff)
		v := m.mt[(i+397)%624] ^ (y >> 1)
		if y&1 != 0 {
			v ^= 0x9908b0df
		}
		m.mt[i] = v
	}
	m.idx = 0
}

func (m *mt19937) next() uint32 {
	if m.idx >= 624 {
		m.twist()
	}
	y := m.mt[m.idx]
	m.idx++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	return y
}

// newPyMT seeds like CPython random.Random(n) for a non-negative int n given as LE magnitude bytes.
func newPyMT(seed []byte) *mt19937 {
	var key []uint32
	b := append([]byte(nil), seed...)
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	for i := 0; i < len(b); i += 4 {
		key = append(key, binary.LittleEndian.Uint32(b[i:]))
	}
	for len(key) > 1 && key[len(key)-1] == 0 {
		key = key[:len(key)-1]
	}
	if len(key) == 0 {
		key = []uint32{0}
	}
	m := &mt19937{}
	m.initByArray(key)
	return m
}

// SeedBytes encodes a non-negative int seed as minimal LE magnitude bytes.
func SeedBytes(n uint64) []byte {
	var b []byte
	for n > 0 {
		b = append(b, byte(n))
		n >>= 8
	}
	return b
}

type mtCursor struct {
	m      *mt19937
	word   int64  // index of the next word m.next() returns
	last   uint32 // raw value of word-1 (a read ending mid-word leaves the next read starting on it)
	lastOK bool
}

const mtStateBytes = 624*4 + 2

func (s *Source) fillMT(p []byte, pos int64) {
	r := s.R
	w0 := pos / 4
	// position the cursor at word w0: reuse it when behind w0, else restore the nearest checkpoint or reseed.
	replay := s.mt != nil && s.mt.lastOK && s.mt.word == w0+1
	if !replay && (s.mt == nil || s.mt.word > w0) {
		s.Stats.Restores++
		s.mt = &mtCursor{m: newPyMT(r.Seed)}
		if s.CkEvery > 0 {
			if s.cks == nil {
				s.cks = map[int64]*mt19937{}
			}
			best := int64(-1)
			for k := range s.cks {
				if k <= w0 && k > best {
					best = k
				}
			}
			if best >= 0 {
				c := *s.cks[best]
				s.mt = &mtCursor{m: &c, word: best}
			}
		}
	}
	for s.mt.word < w0 {
		if s.CkEvery > 0 && s.mt.word%s.CkEvery == 0 {
			if _, ok := s.cks[s.mt.word]; !ok {
				c := *s.mt.m
				s.cks[s.mt.word] = &c
			}
		}
		s.mt.m.next()
		s.mt.word++
		s.Stats.Words++
	}
	end := r.Off + r.Size // stream end in bytes
	lastWord := (end - 1) / 4
	tail := r.Flags&FlagPyTail != 0 && end%4 != 0
	fillWordsSeq(p, pos, 4, func(w []byte) {
		var v uint32
		if replay {
			v, replay = s.mt.last, false
		} else {
			v = s.mt.m.next()
			s.mt.last, s.mt.lastOK = v, true
			s.mt.word++
			s.Stats.Words++
		}
		if tail && s.mt.word-1 == lastWord {
			k := uint(end % 4)
			v >>= 32 - 8*k
		}
		binary.LittleEndian.PutUint32(w, v)
	})
}

// CheckpointBytes is the persistent cost of the MT checkpoints a source would ship (state + index per checkpoint).
func (s *Source) CheckpointBytes() int64 { return int64(len(s.cks)) * mtStateBytes }
