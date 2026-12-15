package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

func lr964PlaneHeader(dst, gray []byte, compress bool, tail bool) []byte {
	if !compress {
		return append(dst, gray...)
	}
	coded := xdDeflate(gray, flate.HuffmanOnly)
	if len(coded) >= len(gray) && tail {
		dst = binary.LittleEndian.AppendUint32(dst, 1<<31|uint32(len(gray)))
		return append(dst, gray...)
	}
	dst = binary.LittleEndian.AppendUint32(dst, uint32(len(coded)))
	return append(dst, coded...)
}

func lr964Unplane(t *testing.T, b *[]byte, want int) []byte {
	t.Helper()
	if len(*b) < 4 {
		t.Fatal("short plane header")
	}
	v := binary.LittleEndian.Uint32(*b)
	n := int(v & 0x7fffffff)
	if n > len(*b)-4 {
		t.Fatal("short plane payload")
	}
	p := (*b)[4 : 4+n]
	*b = (*b)[4+n:]
	if v>>31 != 0 {
		if len(p) != want {
			t.Fatal("raw plane width")
		}
		return p
	}
	out, e := xdInflate(p, int64(want))
	mustOK(t, e)
	if len(out) != want {
		t.Fatal("coded plane width")
	}
	return out
}

func lr964Split(b []byte, word, mode int) []byte {
	if mode == 3 {
		lane := make([]byte, len(b)/word)
		var packed []byte
		for j := range word {
			for i := range lane {
				lane[i] = b[i*word+j]
			}
			packed = lr964PlaneHeader(packed, lane, true, true)
		}
		return packed
	}
	exponent := make([]byte, len(b)/word)
	tail := make([]byte, len(b)-len(exponent))
	for i := range exponent {
		if word == 2 {
			x := binary.LittleEndian.Uint16(b[i*2:])
			exponent[i] = byte(x >> 7)
			tail[i] = byte(x&0x7f) | byte(x>>8)&0x80
		} else {
			x := binary.LittleEndian.Uint32(b[i*4:])
			exponent[i] = byte(x >> 23)
			tail[i*3], tail[i*3+1], tail[i*3+2] = byte(x), byte(x>>8), byte(x>>16)&0x7f|byte(x>>24)&0x80
		}
	}
	code := lr964PlaneHeader(nil, exponent, true, false)
	return lr964PlaneHeader(code, tail, mode == 2, true)
}

func lr964Join(t *testing.T, b []byte, n, word, mode int) []byte {
	out := make([]byte, n)
	if mode == 3 {
		for j := range word {
			p := lr964Unplane(t, &b, n/word)
			for i, x := range p {
				out[i*word+j] = x
			}
		}
		if len(b) != 0 {
			t.Fatal("trailing lane bytes")
		}
		return out
	}
	exponent := lr964Unplane(t, &b, n/word)
	tail := b
	if mode == 2 {
		tail = lr964Unplane(t, &b, n-n/word)
		if len(b) != 0 {
			t.Fatal("trailing tail bytes")
		}
	}
	if len(tail) != n-n/word {
		t.Fatal("wrong raw tail length")
	}
	for i, e := range exponent {
		if word == 2 {
			x := uint16(e)<<7 | uint16(tail[i]&0x7f) | uint16(tail[i]&0x80)<<8
			binary.LittleEndian.PutUint16(out[2*i:], x)
		} else {
			x := uint32(e)<<23 | uint32(tail[i*3]) | uint32(tail[i*3+1])<<8 | uint32(tail[i*3+2]&0x7f)<<16 | uint32(tail[i*3+2]&0x80)<<24
			binary.LittleEndian.PutUint32(out[4*i:], x)
		}
	}
	return out
}

func TestLR964ExternalTensorWindows(t *testing.T) {
	dir := os.Getenv("ZEROS3_LR964_DIR")
	if dir == "" {
		t.Fatal("missing bounded tensor fixtures")
	}
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	mustOK(t, e)
	type sample struct {
		File, Dtype, Sha256 string
		Size                int
	}
	var samples []sample
	mustOK(t, json.Unmarshal(raw, &samples))
	if len(samples) != 9 {
		t.Fatal("expected three independent models x three tensor roles")
	}
	samples = append(samples, sample{File: "uniform-control", Dtype: "BF16", Size: 512 << 10})
	type frame struct {
		wire []byte
		sha  [32]byte
		raw  int
		code byte
		mode int
	}
	for _, s := range samples {
		var input []byte
		if s.Sha256 == "" {
			input = make([]byte, s.Size)
			r := rand.New(rand.NewPCG(964, 964))
			for i := range input {
				input[i] = byte(r.Uint32())
			}
		} else {
			input, e = os.ReadFile(filepath.Join(dir, "data", s.File))
			mustOK(t, e)
			sum := sha256.Sum256(input)
			if len(input) != s.Size || hex.EncodeToString(sum[:]) != s.Sha256 {
				t.Fatal("pinned input digest differs")
			}
		}
		word := 2
		if s.Dtype == "F32" {
			word = 4
		} else if s.Dtype != "BF16" {
			t.Fatalf("not supported: tensor dtype %s", s.Dtype)
		}
		for _, win := range []int{4 << 10, 32 << 10, 256 << 10} {
			t.Run(fmt.Sprintf("%s/%d", s.File, win), func(t *testing.T) {
				var fs [5][]frame
				var arrivals, stored [5]int
				dec := func(x frame) []byte {
					if x.mode != 0 {
						return lr964Join(t, x.wire, x.raw, word, x.mode)
					}
					if x.code == packCodecRaw {
						return x.wire
					}
					v, e := xdInflate(x.wire, int64(x.raw))
					mustOK(t, e)
					return v
				}
				pc := newPackCompressor()
				for off := 0; off < len(input); off += win {
					b := input[off:min(off+win, len(input))]
					digest := sha256.Sum256(b)
					p, codec := pc.encodeIndependent(b)
					best := frame{bytes.Clone(p), digest, len(b), codec, 0}
					fs[0] = append(fs[0], best)
					for arm := 1; arm <= 3; arm++ {
						x := frame{lr964Split(b, word, arm), digest, len(b), 0, arm}
						fs[arm] = append(fs[arm], x)
						if len(x.wire) < len(best.wire) {
							best = x
						}
					}
					fs[4] = append(fs[4], best)
					for i, xs := range fs {
						x := xs[len(xs)-1]
						if !bytes.Equal(dec(x), b) {
							t.Fatalf("window %d arm %d differs", off, i)
						}
						stored[i] += len(x.wire) + 41
					}
				}
				for k := range 61 {
					lo := (k*83971 + 733) % (len(input) - 4096)
					hi := lo + 4096
					for arm, xs := range fs {
						var out []byte
						for j := lo / win; j <= (hi-1)/win; j++ {
							x := xs[j]
							b := dec(x)
							if sha256.Sum256(b) != x.sha {
								t.Fatal("guarded range content differs")
							}
							out = append(out, b[max(0, lo-j*win):min(len(b), hi-j*win)]...)
							arrivals[arm] += len(x.wire) + 41
						}
						if !bytes.Equal(out, input[lo:hi]) {
							t.Fatal("range payload differs")
						}
					}
				}
				t.Logf("LR964 exact: %s dtype=%s window=%d stored=%v touched=%v", s.File, s.Dtype, win, stored, arrivals)
			})
		}
	}
}
