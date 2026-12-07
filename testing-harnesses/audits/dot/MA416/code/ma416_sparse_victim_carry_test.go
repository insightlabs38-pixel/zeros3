package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"testing"
)

type ma416Fixture struct {
	data   []byte
	frames int
}

func ma416Archive() []ma416Fixture {
	var all []ma416Fixture
	for g := range 14 {
		b := agHeader(uint64(g + 1))
		for j := range 24 {
			data := b7Rand(uint64(g*1000+j+416), 32<<10)
			// Build authentic agreed-length record frames for the native scanner.
			p := append([]byte(authMagic), 1, 0, 0)
			sum := sha256.Sum256(data)
			p = append(p, sum[:]...)
			p = append(p, data...)
			b = append(b, agFrame(agRecordFrame, p)...)
		}
		all = append(all, ma416Fixture{b, 24})
	}
	return all
}
func ma416Carry(t testing.TB, all []ma416Fixture, mod int, newer bool) (out [][]byte, capB, keptB int) {
	t.Helper()
	for g, src := range all {
		b := bytes.Clone(src.data)
		ents, end, _, bad := agScan(b, uint64(g+1), agHeaderLen)
		if len(bad) > 0 || end != int64(len(b)) || len(ents) != src.frames {
			t.Fatal("native group integrity")
		}
		start, kept := len(out), 0
		for k, e := range ents {
			if k%mod != 0 {
				continue
			}
			f := b[e.loc.off : e.loc.off+e.loc.n]
			out = append(out, f)
			kept += len(f)
		}
		keepCap := cap(b)
		if newer {
			agTrimCarry(out[start:], kept, keepCap)
			if kept > 0 && cap(b) > 64<<10 && kept <= keepCap/3 {
				keepCap = kept
			}
		}
		capB += keepCap
		keptB += kept
	}
	return
}
func TestMA416CarryExact(t *testing.T) {
	all := ma416Archive()
	for _, step := range []int{1, 2, 4, 12, 24} {
		a, c, n := ma416Carry(t, all, step, false)
		b, d, o := ma416Carry(t, all, step, true)
		if len(a) != len(b) || n != o {
			t.Fatal("carry set changed")
		}
		for j := range a {
			if !bytes.Equal(a[j], b[j]) {
				t.Fatal("wire mismatch")
			}
		}
		t.Logf("MA416 every %d kept %d original_backing_B %d new_backing_B %d", step, n, c, d)
	}
}
func BenchmarkMA416Carry(b *testing.B) {
	all := ma416Archive()
	for _, step := range []int{1, 4, 24} {
		for _, v := range []bool{false, true} {
			b.Run(fmt.Sprintf("every%d/trim%t", step, v), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					x, _, _ := ma416Carry(b, all, step, v)
					runtime.KeepAlive(x)
				}
			})
		}
	}
}
