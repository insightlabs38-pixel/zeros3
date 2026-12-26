package norm

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/big"
	"math/bits"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type fixedNorm struct {
	limbs    [10]uint64
	nan, inf int
}

func (a *fixedNorm) add(k uint32) {
	e := uint(k >> 23 & 255)
	m := uint64(k & 0x7fffff)
	if e == 255 {
		if m == 0 {
			a.inf++
		} else {
			a.nan++
		}
		return
	}
	var shift uint
	if e != 0 {
		m |= 1 << 23
		shift = 2 * (e - 1)
	}
	v := m * m
	i, b := shift/64, shift%64
	lo, hi := v<<b, uint64(0)
	if b != 0 {
		hi = v >> (64 - b)
	}
	var carry uint64
	a.limbs[i], carry = bits.Add64(a.limbs[i], lo, 0)
	a.limbs[i+1], carry = bits.Add64(a.limbs[i+1], hi, carry)
	for j := i + 2; carry != 0; j++ {
		if j >= 10 {
			panic("unreachable finite float32 accumulator bound")
		}
		a.limbs[j], carry = bits.Add64(a.limbs[j], 0, carry)
	}
}
func fixed(b []byte, bigEndian bool) (a fixedNorm) {
	for len(b) > 0 {
		var k uint32
		if bigEndian {
			k = binary.BigEndian.Uint32(b)
		} else {
			k = binary.LittleEndian.Uint32(b)
		}
		a.add(k)
		b = b[4:]
	}
	return
}
func (a fixedNorm) integer() *big.Int {
	var raw [80]byte
	for i, v := range a.limbs {
		binary.BigEndian.PutUint64(raw[(9-i)*8:], v)
	}
	return new(big.Int).SetBytes(raw[:])
}
func bigNorm(b []byte, bigEndian bool) (sum big.Int, nan, inf int) {
	var term big.Int
	for len(b) > 0 {
		var k uint32
		if bigEndian {
			k = binary.BigEndian.Uint32(b)
		} else {
			k = binary.LittleEndian.Uint32(b)
		}
		b = b[4:]
		e := uint(k >> 23 & 255)
		m := uint64(k & 0x7fffff)
		if e == 255 {
			if m == 0 {
				inf++
			} else {
				nan++
			}
			continue
		}
		var shift uint
		if e != 0 {
			m |= 1 << 23
			shift = 2 * (e - 1)
		}
		term.SetUint64(m * m)
		term.Lsh(&term, shift)
		sum.Add(&sum, &term)
	}
	return
}

var sink uint64

func cpuMicros() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Sec*1e6 + r.Utime.Usec + r.Stime.Sec*1e6 + r.Stime.Usec
}
func TestActualFixedNorm1939(t *testing.T) {
	d := "/tmp/zs-resume/studies/1939/data"
	raw, e := os.ReadFile(d + "/manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	var r []struct {
		Group, Endian, SHA256, Acc            string
		Index, Offset, Bytes, Nan, Inf, Count int
	}
	if e = json.Unmarshal(raw, &r); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(d + "/vectors.bin")
	if e != nil {
		t.Fatal(e)
	}
	by := map[string][]int{}
	for i, x := range r {
		p := b[x.Offset : x.Offset+x.Bytes]
		if fmt.Sprintf("%x", sha256.Sum256(p)) != x.SHA256 || len(p) != x.Count*4 {
			t.Fatal("source identity")
		}
		a := fixed(p, x.Endian == "big")
		stock, nan, inf := bigNorm(p, x.Endian == "big")
		if a.integer().Text(16) != x.Acc || stock.Text(16) != x.Acc || a.nan != x.Nan || a.inf != x.Inf || nan != x.Nan || inf != x.Inf {
			t.Fatal("exact norm mismatch", x.Group, x.Index, a.integer().Text(16), x.Acc)
		}
		by[x.Group] = append(by[x.Group], i)
	}
	if len(r) < 300 {
		t.Fatal("actual source roster")
	}
	t.Logf("all%d exact actual producer chunks + controlled extreme; bytes=%d", len(r), len(b))
	for _, name := range []string{"t5-zstd-base", "t5-zstd-edit", "bert-gzip-big", "llama-raw", "bert-shard-control"} {
		ids := by[name]
		if len(ids) == 0 {
			t.Fatal(name)
		}
		for pair := 0; pair < 5; pair++ {
			for j := 0; j < 2; j++ {
				baseline := (pair+j)%2 == 0
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				pc := cpuMicros()
				var sum uint64
				repeats := 8
				if len(ids) < 10 {
					repeats = 64
				}
				for k := 0; k < repeats; k++ {
					for _, i := range ids {
						x := r[i]
						p := b[x.Offset : x.Offset+x.Bytes]
						if baseline {
							v, _, _ := bigNorm(p, x.Endian == "big")
							sum ^= v.Uint64()
						} else {
							v := fixed(p, x.Endian == "big")
							sum ^= v.limbs[0]
						}
					}
				}
				elapsed := time.Since(start)
				cpu := cpuMicros() - pc
				runtime.ReadMemStats(&z)
				sink = sum
				t.Logf("group=%s pair=%d baseline=%t repeats=%d cpu_us=%d wall=%s alloc=%d", name, pair, baseline, repeats, cpu, elapsed, z.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
