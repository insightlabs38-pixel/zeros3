package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func batch193(recs [][]byte) ([]compactCandidate, map[[32]byte][]byte) {
	var c []compactCandidate
	m := make(map[[32]byte][]byte)
	for _, r := range recs {
		sha := sha256.Sum256(r)
		if _, ok := m[sha]; ok {
			continue
		}
		m[sha] = r
		c = append(c, compactCandidate{sum: sha, size: int64(len(r))})
	}
	return c, m
}

// stage193 uses the unmodified native pack writer and picker. No-size-
// dictionary control is explicit. Every result is verified end to end.
func stage193(t *testing.T, s *Store, c []compactCandidate, m map[[32]byte][]byte, d *packDict) []byte {
	t.Helper()
	comp := newPackCompressor()
	comp.native, comp.blockLog, comp.blk = true, nativeBlockLog, d
	b, e := s.newPackBuilder(tierCold, comp, len(c))
	if e != nil {
		t.Fatal(e)
	}
	defer b.Abort()
	if d != nil {
		b.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
	}
	for _, r := range c {
		b.Add(r.sum, m[r.sum])
	}
	if d != nil {
		cp := append([]byte(nativeDictCopyMagic), d.stream...)
		b.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), cp, packCodecNativeDict)
	}
	p, _, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(p)
	if _, _, e = verifyPackFile(p); e != nil {
		t.Fatal(e)
	}
	out, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return out
}

func TestLR93Holdout(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, d := range corpora193(t) {
		training, tm := batch193(d.train)
		held, hm := batch193(d.test)
		read := func(k [32]byte) ([]byte, error) { return tm[k], nil }
		var baseTrain, baseHeld []byte
		for _, v := range append(models193, model193{"selected", coverPackDict, selectNativeDict}) {
			if os.Getenv("LR93_NATIVE_ONLY") != "" && v.name != "base" && v.name != "selected" {
				continue
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			now := time.Now()
			winning := v.choose(training, read, d.budget)
			ns := time.Since(now).Nanoseconds()
			runtime.ReadMemStats(&b)
			tr := stage193(t, s, training, tm, winning)
			h := stage193(t, s, held, hm, winning)
			if v.name == "base" {
				baseTrain, baseHeld = tr, h
			}
			if v.name == "compact" || v.name == "sparse" || v.name == "middle" || v.name == "selected" {
				if !bytes.Equal(tr, baseTrain) || !bytes.Equal(h, baseHeld) {
					t.Fatalf("%s changed actual stored bytes on %s", v.name, d.name)
				}
			}
			n, l := 0, 0
			if winning != nil {
				n, l = len(winning.data), len(winning.stream)
			}
			fmt.Printf("LR93PACK %s %s %d %d %d %d %d %d %x %x\n", d.name, v.name, ns, b.TotalAlloc-a.TotalAlloc, n, l, len(tr), len(h), sha256.Sum256(tr), sha256.Sum256(h))
		}
		tr := stage193(t, s, training, tm, nil)
		h := stage193(t, s, held, hm, nil)
		fmt.Printf("LR93PACK %s nodict 0 0 0 0 %d %d %x %x\n", d.name, len(tr), len(h), sha256.Sum256(tr), sha256.Sum256(h))
	}
}
