package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogMRActualArchiveReceipts2140(t *testing.T) {
	m := makePair2138(t)
	for _, src := range []struct{ path, sha string }{{"/tmp/zs-base219/zeros3.go", "f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890"}, {"/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4"}} {
		dir := t.TempDir()
		raw, e := os.ReadFile(src.path)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(raw)
		if hex.EncodeToString(h[:]) != src.sha {
			t.Fatal("exact original source")
		}
		body := raw[:1<<20]
		input := filepath.Join(dir, "original")
		if e = os.WriteFile(input, body, 0600); e != nil {
			t.Fatal(e)
		}
		st, e := protectFile(input, 16, 2, filepath.Join(dir, "stock.zps"), nil, false)
		if e != nil {
			t.Fatal(e)
		}
		r, e := openRecovery([]string{input}, st.Files)
		if e != nil {
			t.Fatal(e)
		}
		if r.g.slice != 4096 || r.g.colLen() != 65536 || r.g.k != 16 || r.g.m != 2 {
			t.Fatal("actual archive geometry", r.g)
		}
		d := make([][]byte, 256)
		for i := range d {
			d[i] = body[i*4096 : (i+1)*4096]
		}
		stock := nativeStripe2136(d)
		for j := range 2 {
			for i := range 16 {
				got := r.slice(16+j, i)
				if !bytes.Equal(got, stock[j*16+i]) {
					t.Fatal("exact authenticated actual parity bytes", j, i)
				}
			}
		}
		r.close()
		paired := recurrenceImage2138(&m, d, 1)
		if !eqRows2136(paired, pairedImage2138(&m, d, false)) {
			t.Fatal("actual paired parity")
		}
		orig := append(slicesClone2140(d), paired...)
		digest := make([][32]byte, len(orig))
		for i, v := range orig {
			digest[i] = sha256.Sum256(v)
		}
		for _, c := range []struct {
			name              string
			dataLoss, parLoss []int
			stock, paired     bool
		}{
			{"single", []int{17}, nil, true, true}, {"same-row3", []int{0, 16, 32}, nil, false, true}, {"three-plus-one", []int{0, 16, 32, 1}, nil, false, true}, {"both-rows3", []int{0, 16, 32, 1, 17, 33}, nil, false, false}, {"two-rows2", []int{0, 16, 1, 17}, nil, true, true}, {"double-column", range2140(32), nil, true, true}, {"data2-parity1", []int{0, 16}, []int{0}, true, true},
		} {
			data := bytes.Clone(body)
			p := bytes.Join(paired, nil)
			for _, i := range c.dataLoss {
				for j := i * 4096; j < (i+1)*4096; j++ {
					data[j] ^= 0xff
				}
			}
			for _, i := range c.parLoss {
				for j := i * 4096; j < (i+1)*4096; j++ {
					p[j] ^= 0xff
				}
			}
			damaged := filepath.Join(dir, c.name+".data")
			par := filepath.Join(dir, c.name+".parity")
			if e = os.WriteFile(damaged, data, 0600); e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(par, p, 0600); e != nil {
				t.Fatal(e)
			}
			// Actual native stock format untouched and verifies its own metadata.
			output := filepath.Join(dir, c.name+".stock-out")
			_, e = recoverFile([]string{damaged}, st.Files, output)
			if (e == nil) != c.stock {
				t.Fatal("actual stock repair", c.name, e)
			}
			if c.stock {
				got, e := os.ReadFile(output)
				if e != nil || !bytes.Equal(got, body) {
					t.Fatal("actual stock output", c.name, e)
				}
			} else if _, e = os.Stat(output); !os.IsNotExist(e) {
				t.Fatal("native failure output", e)
			}
			// Test-only paired sidecar. Original trusted digest inventory is retained separately.
			df, e := os.Open(damaged)
			if e != nil {
				t.Fatal(e)
			}
			pf, e := os.Open(par)
			if e != nil {
				t.Fatal(e)
			}
			code := make([][]byte, 288)
			loss := map[int]bool{}
			physicalReads := 0
			for i := range code {
				v := make([]byte, 4096)
				f, at := df, i
				if i >= 256 {
					f, at = pf, i-256
				}
				n, e := f.ReadAt(v, int64(at*4096))
				physicalReads += n
				if e != nil || n != len(v) || sha256.Sum256(v) != digest[i] {
					loss[i] = true
					clear(v)
				}
				code[i] = v
			}
			df.Close()
			pf.Close()
			if len(loss) != len(c.dataLoss)+len(c.parLoss) {
				t.Fatal("all actual erasures detected", c.name)
			}
			ok := true
			algebraReads := 0
			for j := range 8 {
				idx := mapping2138(j)
				part := make([][]byte, 36)
				var miss []int
				for k, i := range idx {
					part[k] = code[i]
					if loss[i] {
						miss = append(miss, k)
					}
				}
				if len(miss) == 0 {
					continue
				}
				got, reads, pass := repairPair2138(&m, part, miss)
				if !pass {
					ok = false
					break
				}
				algebraReads += reads
				for k, i := range idx {
					code[i] = got[k]
				}
			}
			if ok != c.paired {
				t.Fatal("paired physical erasure outcome", c.name, ok)
			}
			if ok {
				for i, v := range code {
					if sha256.Sum256(v) != digest[i] || !bytes.Equal(v, orig[i]) {
						t.Fatal("full exact authenticated restored page", c.name, i)
					}
				}
			}
			t.Logf("actual %s %s stock=%t paired=%t native-wire=%d paired-payload=%d whole-physical-read=%d additional-algebraic-blocks=%d", src.path, c.name, c.stock, ok, st.Written, len(p), physicalReads, algebraReads)
		}
	}
}
func range2140(n int) []int {
	a := make([]int, n)
	for i := range a {
		a[i] = i
	}
	return a
}
func slicesClone2140(a [][]byte) [][]byte { return append([][]byte(nil), a...) }
