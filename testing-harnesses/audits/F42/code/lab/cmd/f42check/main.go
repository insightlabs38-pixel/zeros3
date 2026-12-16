// f42check (post-freeze harness addition): re-runs lanes 2 and 3 and, for every adoption, regenerates the whole
// object from the adopted recipe alone (after a Marshal/Unmarshal round trip) and compares its SHA-256 with the
// producer's digest recorded in truth.
//
//	f42check <corpus dir> <truth.json> <window>
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"

	lab "f42lab"
)

func main() {
	var ts []struct {
		Name, Family, Sha256 string
		Size                 int64
		Hint                 *big.Int
	}
	b, _ := os.ReadFile(os.Args[2])
	if err := json.Unmarshal(b, &ts); err != nil {
		panic(err)
	}
	var window int64
	fmt.Sscan(os.Args[3], &window)
	bad, n := 0, 0
	for _, t := range ts {
		f, err := os.Open(filepath.Join(os.Args[1], t.Name))
		if err != nil {
			panic(err)
		}
		hint := []byte{0x39, 0x30}
		if t.Hint != nil {
			h := t.Hint.Bytes()
			for i, j := 0, len(h)-1; i < j; i, j = i+1, j-1 {
				h[i], h[j] = h[j], h[i]
			}
			hint = h
		}
		for _, res := range []lab.Result{lab.Lane2(f, t.Size, hint, window), lab.Lane3(f, t.Size)} {
			if !res.Accept {
				continue
			}
			enc, err := res.Recipe.Marshal()
			if err != nil {
				panic(err)
			}
			r2, err := lab.Unmarshal(enc)
			if err != nil {
				panic(err)
			}
			src, _ := lab.NewSource(r2)
			h := sha256.New()
			buf := make([]byte, 1<<20)
			for off := int64(0); off < t.Size; off += int64(len(buf)) {
				k, _ := src.ReadAt(buf, off)
				h.Write(buf[:k])
			}
			got := hex.EncodeToString(h.Sum(nil))
			n++
			ok := got == t.Sha256
			if !ok {
				bad++
			}
			fmt.Printf("%s\t%s\tlane%d\trecipe_bytes=%d\tkind=%s\tsha_match=%v\n", t.Name, t.Family, res.Lane, len(enc), r2.Kind(), ok)
		}
		f.Close()
	}
	fmt.Printf("adoptions=%d sha_mismatch=%d\n", n, bad)
}
