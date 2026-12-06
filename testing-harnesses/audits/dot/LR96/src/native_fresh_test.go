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

func TestMA158NativeRange(t *testing.T) {
	ddir := os.Getenv("MA158_CORPUS")
	src, e := os.ReadFile(ddir + "/OpenStack.bin")
	if e != nil {
		t.Fatal(e)
	}
	dat, e := os.ReadFile(ddir + "/go-exec.bin")
	if e != nil {
		t.Fatal(e)
	}
	l, e := os.ReadFile(ddir + "/held-sqlite.bin")
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, x := range []struct {
		name string
		d, b []byte
	}{
		{"native-spark", src[:64<<10], src[32<<10 : 182<<10]},
		{"native-elf", dat[:128<<10], dat[31<<10 : 231<<10]},
		{"native-zookeeper", l[:128<<10], l[45<<10 : 245<<10]},
	} {
		dict := newNativeDict(x.d, nil)
		if dict == nil {
			t.Fatal("no native model")
		}
		c := newPackCompressor()
		c.native, c.blockLog, c.blk = true, nativeBlockLog, dict
		b, e := s.newPackBuilder(tierCold, c, 3)
		if e != nil {
			t.Fatal(e)
		}
		sum := sha256.Sum256(x.b)
		b.addEncoded(dict.sha, len(dict.data), dict.stream, packCodecNativeDict)
		b.Add(sum, x.b)
		b.addEncoded(dict.copySHA, len(nativeDictCopyMagic)+len(dict.data), append([]byte(nativeDictCopyMagic), dict.stream...), packCodecNativeDict)
		p, es, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { _ = os.Remove(p) })
		info, _, e := verifyPackFile(p)
		if e != nil {
			t.Fatal(e)
		}
		info.id, info.path, info.tier = p, p, tierCold
		st, e := (&packState{}).withPack(info, es)
		if e != nil {
			t.Fatal(e)
		}
		ee := es[1]
		if ee.codec != packCodecNative {
			fmt.Printf("LR96OUT %s not a native record: %d\n",x.name,ee.codec); continue
		}
		loc := packLoc{stored: ee.stored, logical: ee.logical, off: ee.off, codec: ee.codec, tier: tierCold}
		// Cold cache warmup verifies a complete actual pack record first.
		if v, e := st.readPacked(sum, loc); e != nil || !bytes.Equal(v, x.b) {
			t.Fatalf("verified full: %v", e)
		}
		for _, n := range []int{4096, 65536, 0} {
			for rep := 0; rep < 4; rep++ {
				var a, z runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				t0 := time.Now()
				var out []byte
				var at int64
				loops := 12
				if n == 4096 {
					loops = 42
				}
				for i := 0; i < loops; i++ {
					if n == 0 {
						out, e = st.readPacked(sum, loc)
						if e != nil || !bytes.Equal(out, x.b) {
							t.Fatalf("full: %v", e)
						}
					} else {
						offset := int64((i * 17189) % (len(x.b) - n))
						out, at, e = st.readPackedSpan(sum, loc, offset, int64(n), nil, nil)
						if e != nil || at > offset || int64(len(out))+at < offset+int64(n) || !bytes.Equal(out[offset-at:offset-at+int64(n)], x.b[offset:offset+int64(n)]) {
							t.Fatalf("%s span %d: %v (at %d, size %d)", x.name, offset, e, at, len(out))
						}
					}
				}
				ns := time.Since(t0).Nanoseconds()
				runtime.ReadMemStats(&z)
				fmt.Printf("MA158NATIVE %s %d %d %d %d %d %d\n", x.name, n, rep, loops, ns, z.TotalAlloc-a.TotalAlloc, ee.stored)
			}
		}
	}
}
