package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
)

func main() {
	p, e := os.ReadFile(os.Args[2])
	if e != nil {
		panic(e)
	}
	var rows []struct {
		File           string
		Width, NonNull int
		WireSHA        string `json:"wire_sha"`
		DecodedSHA     string `json:"decoded_sha"`
	}
	if e = json.Unmarshal(p, &rows); e != nil {
		panic(e)
	}
	total := 0
	recipeBytes := 0
	for _, x := range rows {
		b, e := os.ReadFile(filepath.Join(os.Args[1], x.File))
		if e != nil {
			panic(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
			panic("source")
		}
		raw, r, e := alpReplayRecipe(b, x.Width, x.NonNull, 1<<20, 1<<20)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.DecodedSHA {
			panic(fmt.Sprintf("actual recipe %s %v", x.File, e))
		}
		v, e := alpReplayFromRecipe(r, raw, x.Width, x.NonNull, 1<<20, len(b))
		if e != nil || !bytes.Equal(v, b) {
			panic(fmt.Sprintf("actual replay %s %v", x.File, e))
		}
		if _, e = alpReplayFromRecipe(r, raw, x.Width, x.NonNull, 1<<20, len(b)-1); e == nil {
			panic("output budget")
		}
		recipeBytes += len(r)
		total += x.NonNull
	}
	rng := rand.New(rand.NewSource(2353180))
	synthetic := 0
	for _, w := range []int{4, 8} {
		for it := 0; it < 512; it++ {
			n := 1 + rng.Intn(64)
			bw := rng.Intn(8*w + 1)
			eMax := 18
			if w == 4 {
				eMax = 10
			}
			ex := rng.Intn(eMax + 1)
			f := rng.Intn(ex + 1)
			ne := rng.Intn(min(n, 8) + 1)
			frame := int64(rng.Uint64())
			mx := int64(math.MaxInt64)
			if w == 4 {
				frame = int64(int32(frame))
				mx = math.MaxInt32
			}
			lim := uint64(mx) - uint64(frame)
			if bw < 64 {
				lim = min(lim, (uint64(1)<<uint(bw))-1)
			}
			p := []byte{0, 0, 6}
			p = binary.LittleEndian.AppendUint32(p, uint32(n))
			p = binary.LittleEndian.AppendUint32(p, 4)
			p = append(p, byte(ex), byte(f))
			p = binary.LittleEndian.AppendUint16(p, uint16(ne))
			if w == 4 {
				p = binary.LittleEndian.AppendUint32(p, uint32(frame))
			} else {
				p = binary.LittleEndian.AppendUint64(p, uint64(frame))
			}
			p = append(p, byte(bw))
			z := len(p)
			p = append(p, make([]byte, (n*bw+7)/8)...)
			for j := 0; j < n; j++ {
				d := rng.Uint64()
				if lim < math.MaxUint64 {
					d %= lim + 1
				}
				alpReplayPutBits(p[z:], j, bw, d)
			}
			ix := rng.Perm(n)[:ne]
			for _, j := range ix {
				p = binary.LittleEndian.AppendUint16(p, uint16(j))
			}
			for range ix {
				if w == 4 {
					p = binary.LittleEndian.AppendUint32(p, rng.Uint32())
				} else {
					p = binary.LittleEndian.AppendUint64(p, rng.Uint64())
				}
			}
			raw, r, e := alpReplayRecipe(p, w, n, 1024, 1<<20)
			if e != nil {
				panic(e)
			}
			v, e := alpReplayFromRecipe(r, raw, w, n, 1024, len(p))
			if e != nil || !bytes.Equal(p, v) {
				panic(fmt.Sprintf("synthetic %d %d %v", w, it, e))
			}
			synthetic++
		}
	}
	fmt.Printf("actual pages=%d values=%d recipe=%d bytes, synthetic normative vectors=%d, exact byte replay\n", len(rows), total, recipeBytes, synthetic)
}
