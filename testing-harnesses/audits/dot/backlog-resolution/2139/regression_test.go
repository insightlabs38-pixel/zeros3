package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogMRPairedCoefficientCrossover2139(t *testing.T) {
	a, b := makePair2136(t), makePair2138(t)
	for _, source := range []struct{ path, sha string }{{"/tmp/zs-base219/zeros3.go", "f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890"}, {"/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4"}} {
		raw, e := os.ReadFile(source.path)
		if e != nil {
			t.Fatal(e)
		}
		sh := sha256.Sum256(raw)
		if hex.EncodeToString(sh[:]) != source.sha {
			t.Fatal("source exact")
		}
		d := make([][]byte, 256)
		for i := range d {
			d[i] = raw[i*mrPage2136 : (i+1)*mrPage2136]
		}
		stock := nativeStripe2136(d)
		p51 := pairedImage2136(&a, d, false)
		p85 := pairedImage2138(&b, d, false)
		for pair := 0; pair < 11; pair++ {
			for step := 0; step < 5; step++ {
				arm := (pair + step) % 5
				if pair%2 == 1 {
					arm = 4 - arm
				}
				runtime.GC()
				start := time.Now()
				var p [][]byte
				var want [][]byte
				switch arm {
				case 0:
					p = nativeStripe2136(d)
					want = stock
				case 1:
					p = pairedImage2136(&a, d, true)
					want = p51
				case 2:
					p = recurrenceImage2137(&a, d, 1)
					want = p51
				case 3:
					p = pairedImage2138(&b, d, true)
					want = p85
				case 4:
					p = recurrenceImage2138(&b, d, 1)
					want = p85
				}
				elapsed := time.Since(start)
				if !eqRows2136(p, want) {
					t.Fatal("actual parity identity", arm)
				}
				t.Logf("actual %s pair=%d arm=%d encode-ns=%d parity=%s", source.path, pair, arm, elapsed.Nanoseconds(), flattenHash2136(p))
			}
		}
	}
}
