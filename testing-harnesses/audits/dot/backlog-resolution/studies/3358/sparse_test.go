package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func readTF3358(path, pin string) ([][]tfTerm, int, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, 0, e
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != pin || len(b) < 12 {
		return nil, 0, fmt.Errorf("actual sparse physical source pin")
	}
	n, d, w := int(binary.LittleEndian.Uint32(b)), int(binary.LittleEndian.Uint32(b[4:])), int(binary.LittleEndian.Uint32(b[8:]))
	if w != 4 && w != 8 {
		return nil, 0, fmt.Errorf("physical width")
	}
	at := 12
	rows := make([][]tfTerm, n)
	for i := range rows {
		if at+4 > len(b) {
			return nil, 0, fmt.Errorf("row extent")
		}
		k := int(binary.LittleEndian.Uint32(b[at:]))
		at += 4
		if k > (len(b)-at)/(4+w) {
			return nil, 0, fmt.Errorf("physical value extent")
		}
		for j := 0; j < k; j++ {
			c := binary.LittleEndian.Uint32(b[at:])
			at += 4
			var x sourceDyad3327
			var ok bool
			if w == 4 {
				x, ok = decodeDyad3327(uint64(binary.LittleEndian.Uint32(b[at:])), 23, 8, 127)
			} else {
				x, ok = decodeDyad3327(binary.LittleEndian.Uint64(b[at:]), 52, 11, 1023)
			}
			at += w
			if !ok || int(c) >= d || j > 0 && rows[i][j-1].col >= c {
				return nil, 0, fmt.Errorf("canonical finite sparse bits")
			}
			rows[i] = append(rows[i], tfTerm{c, x})
		}
	}
	if at != len(b) {
		return nil, 0, fmt.Errorf("source trailing bytes")
	}
	return rows, d, nil
}
func TestActualSparseTFIDF3358(t *testing.T) {
	var files []struct {
		Corpus, Mode string
		Files        []struct{ Name, File, SHA string }
	}
	b, e := os.ReadFile("out/source.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &files); e != nil {
		t.Fatal(e)
	}
	var oracle struct {
		Results []struct {
			Corpus, Mode string
			Exp          int `json:"common_binary_exponent"`
			Oracle       [][][2]json.RawMessage
		}
	}
	b, e = os.ReadFile("../3357/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &oracle); e != nil {
		t.Fatal(e)
	}
	for _, f := range files {
		src, d, e := readTF3358(filepath.Join("/workspace/scratch/59970b1bf780/zs-tfidf3358", f.Files[0].File), f.Files[0].SHA)
		if e != nil {
			t.Fatal(e)
		}
		q, qd, e := readTF3358(filepath.Join("/workspace/scratch/59970b1bf780/zs-tfidf3358", f.Files[1].File), f.Files[1].SHA)
		if e != nil || d != qd {
			t.Fatal("actual query geometry", e)
		}
		var o struct {
			Corpus, Mode string
			Exp          int `json:"common_binary_exponent"`
			Oracle       [][][2]json.RawMessage
		}
		found := false
		for _, x := range oracle.Results {
			if x.Corpus == f.Corpus && x.Mode == f.Mode {
				o = x
				found = true
			}
		}
		if !found {
			t.Fatal("oracle mode")
		}
		norms := make([]exactDyad3327, len(src))
		posts := map[uint32][]tfPosting{}
		for i, row := range src {
			norms[i] = norm3358(row)
			for _, x := range row {
				posts[x.col] = append(posts[x.col], tfPosting{i, x.value})
			}
		}
		start := time.Now()
		promote := 0
		for i, x := range q {
			h, p, e := search3358(norms, posts, x)
			if e != nil {
				t.Fatal(e)
			}
			promote += p
			for j, y := range h[:10] {
				var s string
				var row int
				if e = json.Unmarshal(o.Oracle[i][j][0], &s); e != nil {
					t.Fatal(e)
				}
				if e = json.Unmarshal(o.Oracle[i][j][1], &row); e != nil {
					t.Fatal(e)
				}
				want, ok := new(big.Int).SetString(s, 10)
				if !ok || y.row != row {
					t.Fatal("actual independent rank", f.Corpus, f.Mode, i, j)
				}
				got := y.d.mantissa()
				ex := min(y.d.exp, 2*o.Exp)
				got.Lsh(got, uint(y.d.exp-ex))
				want.Lsh(want, uint(2*o.Exp-ex))
				if got.Cmp(want) != 0 {
					t.Fatal("actual exact signed sparse distance", f.Corpus, f.Mode, i, j)
				}
			}
		}
		t.Logf("actual %s %s queries=%d exact scores=%d promotions=%d wall=%v", f.Corpus, f.Mode, len(q), len(q)*10, promote, time.Since(start))
	}
}
func TestSignedSparseExtreme3358(t *testing.T) {
	r := rand.New(rand.NewSource(3358))
	for i := 0; i < 1200; i++ {
		var a, b []tfTerm
		var dot tfDot
		want := new(big.Rat)
		for j := 0; j < 12; j++ {
			x, y := r.Uint64(), r.Uint64()
			u, ok := decodeDyad3327(x, 52, 11, 1023)
			v, ok2 := decodeDyad3327(y, 52, 11, 1023)
			if !ok || !ok2 {
				continue
			}
			a = append(a, tfTerm{uint32(j), u})
			b = append(b, tfTerm{uint32(j), v})
			dot.add(u, v)
			xx := new(big.Rat).SetFloat64(math.Float64frombits(x))
			yy := new(big.Rat).SetFloat64(math.Float64frombits(y))
			xx.Sub(xx, yy)
			xx.Mul(xx, xx)
			want.Add(want, xx)
		}
		d, e := distance3358(norm3358(a), norm3358(b), dot)
		if e != nil {
			t.Fatal(e)
		}
		got := new(big.Rat).SetInt(d.mantissa())
		if d.exp < 0 {
			got.Quo(got, new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(-d.exp))))
		} else {
			got.Mul(got, new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(d.exp))))
		}
		if got.Cmp(want) != 0 {
			t.Fatal("exact signed dot cancellation", i)
		}
	}
}
