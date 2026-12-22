// Package sourceproducer writes ordinary producer-owned data and exact ZeroS3
// DF133 public-source recipes. It has no network or credential handling.
package sourceproducer

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
)

type Receipt struct {
	Data   string `json:"data"`
	Recipe string `json:"recipe"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

// The destination directory must not exist. receipt.json is created only
// after data and source.json are complete. An interrupted producer may leave
// an incomplete directory; no pre-existing file is overwritten.
func publish(dir string, n int64, segment any, write func(io.Writer) error) (r Receipt, err error) {
	if n <= 0 {
		return r, fmt.Errorf("source length must be positive")
	}
	if err = os.Mkdir(dir, 0700); err != nil {
		return r, err
	}
	success := false
	defer func() {
		if !success {
			for _, name := range []string{"data.bin", "source.json", ".receipt.tmp"} {
				_ = os.Remove(filepath.Join(dir, name))
			}
			_ = os.Remove(dir)
		}
	}()
	f, err := os.OpenFile(filepath.Join(dir, "data.bin"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return r, err
	}
	h := sha256.New()
	err = write(io.MultiWriter(f, h))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return r, err
	}
	st, err := os.Stat(filepath.Join(dir, "data.bin"))
	if err != nil {
		return r, err
	}
	if st.Size() != n {
		return r, fmt.Errorf("producer length %d differs from %d", st.Size(), n)
	}
	recipe, err := json.Marshal(map[string]any{"segments": []any{segment}})
	if err != nil {
		return r, err
	}
	if err = os.WriteFile(filepath.Join(dir, "source.json"), append(recipe, '\n'), 0600); err != nil {
		return r, err
	}
	r = Receipt{"data.bin", "source.json", hex.EncodeToString(h.Sum(nil)), n}
	b, err := json.Marshal(r)
	if err != nil {
		return r, err
	}
	if err = os.WriteFile(filepath.Join(dir, ".receipt.tmp"), append(b, '\n'), 0600); err != nil {
		return r, err
	}
	if err = os.Rename(filepath.Join(dir, ".receipt.tmp"), filepath.Join(dir, "receipt.json")); err != nil {
		return r, err
	}
	success = true
	return r, nil
}

// WritePCG writes raw little-endian Uint64 words from the caller's ordinary Go
// math/rand/v2 PCG. A final partial word consumes one Uint64. The recipe uses
// MarshalBinary public state, never a guessed seed. Do not use secret PRNG state.
func WritePCG(dir string, p *rand.PCG, n int64) (Receipt, error) {
	if p == nil {
		return Receipt{}, fmt.Errorf("nil PCG")
	}
	state, err := p.MarshalBinary()
	if err != nil {
		return Receipt{}, err
	}
	if len(state) != 20 || string(state[:4]) != "pcg:" {
		return Receipt{}, fmt.Errorf("unsupported Go PCG state representation")
	}
	s := map[string]any{"bytes": n, "random": map[string]any{"generator": "gopcg", "state": []string{"0x" + hex.EncodeToString(state[4:])}}}
	return publish(dir, n, s, func(w io.Writer) error {
		var b [64 << 10]byte
		for left := n; left > 0; {
			k := int(min(left, int64(len(b))))
			for i := 0; i < k; i += 8 {
				binary.LittleEndian.PutUint64(b[i:i+8], p.Uint64())
			}
			if _, e := w.Write(b[:k]); e != nil {
				return e
			}
			left -= int64(k)
		}
		return nil
	})
}

// WriteAffine writes unsigned affine words of width 1,2,4 or 8, wrapping
// modulo the word size, in either endian order. The caller specifies the
// count, start and step, rather than inferring a generator from stored bytes.
func WriteAffine(dir string, count int64, width int, start, step uint64, bigEndian bool) (Receipt, error) {
	if width != 1 && width != 2 && width != 4 && width != 8 {
		return Receipt{}, fmt.Errorf("invalid affine word width")
	}
	if count <= 0 || count > int64(^uint64(0)>>1)/int64(width) {
		return Receipt{}, fmt.Errorf("affine count overflows length")
	}
	typ := "<u" + strconv.Itoa(width)
	if bigEndian {
		typ = ">u" + strconv.Itoa(width)
	}
	n := count * int64(width)
	segment := map[string]any{"bytes": n, "table": map[string]any{"row": width, "fields": []any{map[string]any{"type": typ, "start": strconv.FormatUint(start, 10), "step": strconv.FormatUint(step, 10)}}}}
	return publish(dir, n, segment, func(w io.Writer) error {
		var b [64 << 10]byte
		v := start
		for left := count; left > 0; {
			k := int(min(left, int64(len(b)/width)))
			for i := 0; i < k; i++ {
				for j := 0; j < width; j++ {
					pos := j
					if bigEndian {
						pos = width - j - 1
					}
					b[i*width+pos] = byte(v >> uint(j*8))
				}
				v += step
			}
			if _, e := w.Write(b[:k*width]); e != nil {
				return e
			}
			left -= int64(k)
		}
		return nil
	})
}
