package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestMA94DeepDefinitions(t *testing.T) {
	lim := repPQLimits{Hard: true}.norm()
	for _, f := range []string{"levels-1.0-NONE.parquet", "levels-2.0-SNAPPY.parquet"} {
		n := map[int]int{}
		dig := sha256.New()
		for _, x := range ma92Pages(t, f) {
			w := x.s.levelBW()
			n[w]++
			l := x.level
			if x.p.Type == repPQPageData {
				l = l[4:]
			}
			vals, rs, pad, used, e := repPQhybridDecode(l, w, int(x.p.NumValues))
			if e != nil || len(l) != used {
				t.Fatal(f, x.key, w, e)
			}
			y, ok := repPQhybridEncodeRuns(vals, w, rs, pad)
			if !ok || !bytes.Equal(y, l) {
				t.Fatal(f, x.key, w, "explicit")
			}
			dig.Write(y)
		}
		if len(n) != 3 || n[2] == 0 || n[3] == 0 || n[4] == 0 {
			t.Fatal(f, n)
		}
		x := ma92input(t, f)
		rec, _, st, mem, order := ma92encode(t, x, repPQOptions{ColumnClasses: true, Limits: lim})
		var y bytes.Buffer
		get := func(id repPQID) ([]byte, error) {
			b, ok := mem[id]
			if !ok {
				return nil, io.EOF
			}
			return b, nil
		}
		if e := repPQDecode(&y, rec, get, lim); e != nil || !bytes.Equal(x, y.Bytes()) {
			t.Fatal(f, e)
		}
		t.Logf("depth %s levels=%v wire=%x chunks=%d/%d order=%x physical=%x", f, n, sha256.Sum256(rec), st.LogicalChunks, st.OpaqueChunks, order, dig.Sum(nil))
	}
}
func TestMA94PadBundle(t *testing.T) {
	to := os.Getenv("MA94_PADS_DIR")
	if to == "" {
		t.Skip("standalone historical reader comparison only")
	}
	lim := repPQLimits{Hard: true}.norm()
	read := os.Getenv("MA94_PADS_READ") == "1"
	for _, name := range []string{ma92files[0], ma92files[3], ma92files[4], ma92files[6], "levels-2.0-SNAPPY.parquet"} {
		for _, pred := range []bool{false, true} {
			x := ma92input(t, name)
			p := filepath.Join(to, fmt.Sprintf("%s-%v", name, pred))
			rec, _, _, members, _ := ma92encode(t, x, repPQOptions{NoPredict: pred, Cut: repPQCutContent, ColumnClasses: true, Limits: lim})
			prevLen := len(rec)
			g := func(id repPQID) ([]byte, error) {
				if q, ok := members[id]; ok {
					return q, nil
				}
				return nil, io.EOF
			}
			if read {
				q, e := os.ReadFile(filepath.Join(p, "recipe"))
				if e != nil {
					t.Fatal(e)
				}
				rec = q
				g = func(id repPQID) ([]byte, error) { return os.ReadFile(filepath.Join(p, fmt.Sprintf("%x", id))) }
			} else {
				if e := os.MkdirAll(p, 0700); e != nil {
					t.Fatal(e)
				}
				if e := os.WriteFile(filepath.Join(p, "recipe"), rec, 0600); e != nil {
					t.Fatal(e)
				}
				for id, b := range members {
					if e := os.WriteFile(filepath.Join(p, fmt.Sprintf("%x", id)), b, 0600); e != nil {
						t.Fatal(e)
					}
				}
			}
			var b bytes.Buffer
			if e := repPQDecode(&b, rec, g, lim); e != nil || !bytes.Equal(b.Bytes(), x) {
				t.Fatal(name, pred, e)
			}
			for _, i := range []int{0, 4, len(x) / 2, len(x) - 4096} {
				b.Reset()
				if _, e := repPQDecodeRange(&b, rec, g, int64(i), 4096, lim); e != nil || !bytes.Equal(b.Bytes(), x[i:i+4096]) {
					t.Fatal(name, i, e)
				}
			}
			t.Logf("padtrim %s explicit=%v stock-produced=%d read-recipe=%d difference=%d", name, pred, prevLen, len(rec), prevLen-len(rec))
		}
	}
}
