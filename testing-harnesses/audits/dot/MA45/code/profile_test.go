//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"testing"
)

func TestMA45WindowProgramTrace(t *testing.T) {
	g1CDCSpecific(t, "hook")
	for _, uncoded := range []bool{true, false} {
		t.Run(fmt.Sprintf("uncoded=%t", uncoded), func(t *testing.T) {
			l, _, plain := ma45WindowLab(t, uncoded)
			sum := sha256.Sum256(plain)
			for _, shape := range []string{"near", "uniform", "sliding"} {
				c := l.s.newAuthCtx()
				c.ranged = true
				x, _, e := c.body(sum, 0, 1)
				if e != nil {
					c.close()
					t.Fatal(e)
				}
				if _, ok := x.(*authWinBody); !ok {
					c.close()
					t.Fatalf("wrong window body %T", x)
				}
				var miss, dirs, mru, second, deep, maxlive int
				ma45ObserveProgramCache = func(k authProgKey, order []authProgKey, hit bool) {
					maxlive = max(maxlive, len(order))
					if k.seg == -1 {
						dirs++
					}
					if !hit {
						miss++
						return
					}
					switch n := len(order); {
					case n > 0 && order[n-1] == k:
						mru++
					case n > 1 && order[n-2] == k:
						second++
					default:
						deep++
					}
				}
				r := rand.New(rand.NewSource(451631))
				dst := make([]byte, 4096)
				h := sha256.New()
				for i := 0; i < 512; i++ {
					at := 4096 + ((i * 181) % 12288)
					if shape == "uniform" {
						at = r.Intn(len(plain) - len(dst) + 1)
					}
					if shape == "sliding" {
						at = (i * 16384) % (len(plain) - len(dst) + 1)
					}
					n, e := x.ReadAt(dst, int64(at))
					if n != len(dst) || e != nil || !bytes.Equal(dst, plain[at:at+len(dst)]) {
						t.Fatalf("%s: at=%d n=%d %v", shape, at, n, e)
					}
					h.Write(dst)
				}
				ma45ObserveProgramCache = nil
				c.close()
				t.Logf("MA45PROGRAMTRACE %s uncoded=%t maxlive=%d directory=%d miss=%d mru=%d second=%d deep=%d exact=%x", shape, uncoded, maxlive, dirs, miss, mru, second, deep, h.Sum(nil))
			}
		})
	}
}
