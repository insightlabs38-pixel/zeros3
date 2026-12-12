// gran: MODELED dedup-granularity frontier (F29). For a family manifest (all versions), gear CDC at each average
// size (min avg/4, max avg*4); prints unique bytes, unique chunks, refs, unique chunks compressed one by one with
// raw DEFLATE level 9 (the engine's hot codec family), and metadata priced at 92 B per unique chunk plus 8 B per
// reference. Exact counts; no engine code.
package main

import (
	"bufio"
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func main() {
	f, _ := os.Open(os.Args[1])
	var paths []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) >= 6 {
			paths = append(paths, strings.TrimSpace(p[5]))
		}
	}
	var gear [256]uint64
	r := rand.New(rand.NewSource(29))
	for i := range gear {
		gear[i] = r.Uint64()
	}
	fam := os.Args[1]
	for _, a := range os.Args[2:] {
		kib, _ := strconv.Atoi(a)
		avg := kib << 10
		mn, mx := avg/4, avg*4
		bits := 0
		for 1<<(bits+1) <= avg {
			bits++
		}
		mask := uint64(1<<bits-1) << (64 - bits)
		seen := map[[32]byte]bool{}
		var refs, uniq, comp, logical int64
		var buf bytes.Buffer
		fw, _ := flate.NewWriter(&buf, 9)
		for _, p := range paths {
			b, err := os.ReadFile(p)
			if err != nil {
				panic(err)
			}
			logical += int64(len(b))
			for s := 0; s < len(b); {
				e := min(len(b), s+mx)
				i := min(len(b), s+mn)
				var h uint64
				for i < e {
					h = h<<1 + gear[b[i]]
					i++
					if h&mask == 0 {
						break
					}
				}
				refs++
				sum := sha256.Sum256(b[s:i])
				if !seen[sum] {
					seen[sum] = true
					uniq += int64(i - s)
					buf.Reset()
					fw.Reset(&buf)
					fw.Write(b[s:i])
					fw.Close()
					comp += int64(min(buf.Len(), i-s))
				}
				s = i
			}
		}
		meta := 92*int64(len(seen)) + 8*refs
		fmt.Printf("F29GRAN\t%s\tavg_kib=%d\tlogical=%d\tunique=%d\tchunks=%d\trefs=%d\tcomp_deflate9=%d\tmeta=%d\ttotal=%d\n", fam, kib, logical, uniq, len(seen), refs, comp, meta, comp+meta)
	}
}
