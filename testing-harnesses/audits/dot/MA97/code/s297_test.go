package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func ma97S2(t testing.TB, name string) []byte {
	t.Helper()
	root := os.Getenv("MA97_ASSETS")
	if root == "" {
		t.Skip("set MA97_ASSETS to external producer fixtures")
	}
	p, e := os.ReadFile(filepath.Join(root, name+".snappy"))
	if e != nil {
		t.Fatal(e)
	}
	return p
}
func TestMA97NativeS2(t *testing.T) {
	var files, missed, count int
	h := sha256.New()
	for _, name := range []string{"fare", "mixed", "pressure"} {
		for _, mode := range []string{"s2", "s2better", "s2best"} {
			k := mode + "-" + name
			p := ma97S2(t, k)
			d, cs := ma97Compared(t, p, repSNLimits{})
			if !bytes.Equal(d, ma96Read(t, name+".body")) {
				t.Fatal(k, "body")
			}
			q := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
			plain, r, e := q.Analyze(p, int64(len(d)))
			if e != nil || !bytes.Equal(plain, d) {
				t.Fatal(k, e)
			}
			wire := repSNMarshal(cs)
			if r.ID == repPQCompSnapCmds {
				if !bytes.Equal(wire, r.Cmds) {
					t.Fatal(k, "explicit recipe")
				}
				missed++
			}
			back, e := q.Replay(r, plain)
			if e != nil || !bytes.Equal(back, p) {
				t.Fatal(k, "replay", e)
			}
			h.Write(wire)
			count += len(cs)
			t.Logf("s2 %s id=%d block=%d commands=%d recipe=%d", k, r.ID, len(p), len(cs), len(wire))
			files++
		}
	}
	t.Logf("s2 native files=%d explicit=%d commands=%d exact=%x", files, missed, count, h.Sum(nil))
}
func BenchmarkMA97S2(b *testing.B) {
	for _, name := range []string{"fare", "mixed", "pressure"} {
		p := ma97S2(b, "s2better-"+name)
		d := ma96Read(b, name+".body")
		for _, force := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/forced-%v", name, force), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(d)))
				z := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
				z.NoPredict = force
				for b.Loop() {
					x, r, e := z.Analyze(p, int64(len(d)))
					if e != nil {
						b.Fatal(e)
					}
					ma97Sink += len(x) + len(r.Cmds)
				}
			})
		}
	}
}

func BenchmarkMA97S2Replay(b *testing.B) {
	for _, name := range []string{"fare", "mixed", "pressure"} {
		p := ma97S2(b, "s2best-"+name)
		d := ma96Read(b, name+".body")
		x, cs, e := repSNParse(p, repSNLimits{})
		if e != nil || !bytes.Equal(x, d) {
			b.Fatal(name, e)
		}
		k := repPQCompRec{ID: repPQCompSnapCmds, Cmds: repSNMarshal(cs)}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(d)))
			z := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
			for b.Loop() {
				out, e := z.Replay(k, d)
				if e != nil {
					b.Fatal(e)
				}
				ma97Sink += len(out)
			}
		})
	}
}
