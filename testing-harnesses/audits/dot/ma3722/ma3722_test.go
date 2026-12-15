package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
	"time"
)

var ma3722On bool

func TestMA3722Queue(t *testing.T) {
	defer func() { ma3722On = false }()
	c := newRepReadCache(4096)
	for _, on := range []bool{false, true} {
		ma3722On = on
		c.purge()
		old, middle, replacement := &repRoot{ManifestUUID: "A"}, &repRoot{ManifestUUID: "B"}, &repRoot{ManifestUUID: "A"}
		c.putRoot(old, 0, repFileSignature{ino: 1})
		c.putRoot(middle, 0, repFileSignature{ino: 2})
		c.putRoot(replacement, 0, repFileSignature{ino: 3})
		for i := range 7 {
			c.putRoot(&repRoot{ManifestUUID: fmt.Sprint(i)}, 0, repFileSignature{ino: 4 + uint64(i)})
		}
		if c.getRoot("A", repFileSignature{ino: 1}) != nil || len(c.roots) != 8 || c.cost != 4096 {
			t.Fatal("stale lookup or broken accounting")
		}
		recent, older := c.getRoot("A", repFileSignature{ino: 3}), c.getRoot("B", repFileSignature{ino: 2})
		if on && (recent != replacement || older != nil) || !on && (recent != nil || older != middle) {
			t.Fatal("stock/candidate FIFO control did not separate")
		}
	}
	rounds, n := 5, 65536
	if os.Getenv("MA3722_RACE") == "1" {
		rounds, n = 1, 8192
	}
	for _, idle := range []bool{false, true} {
		for r := 0; r < rounds; r++ {
			arms := []int{0, 1, 2}
			if r%2 == 1 {
				arms = []int{2, 1, 0}
			}
			for _, a := range arms {
				ma3722On = a == 1
				c := newRepReadCache(96 << 20)
				names := make([]*repRoot, n)
				for i := range names {
					key := i
					if !idle {
						key = i % 16
					}
					names[i] = &repRoot{ManifestUUID: fmt.Sprintf("man-%010d", key)}
				}
				pr, dd := [32]byte{2}, [32]byte{3}
				c.putRep(pr, &repObject{}, 32)
				c.putDerived(dd, "keep", 1024)
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				start := time.Now()
				for i, name := range names {
					if idle && i >= 16 {
						c.dropRoot(names[i-16].ManifestUUID)
					}
					if !idle && i%5 == 0 {
						c.dropRoot(name.ManifestUUID)
					}
					c.putRoot(name, 0, repFileSignature{ino: uint64(i + 1)})
				}
				dur := time.Since(start)
				runtime.ReadMemStats(&y)
				if len(c.roots) != 16 || c.cost != 16*512+4*32+256+1024 || c.getRep(pr) == nil || c.getDerived(dd) != "keep" {
					t.Fatal("quiet cache contents or accounting changed")
				}
				if ma3722On && (len(c.order) > 292 || cap(c.order) > 608) {
					t.Fatalf("retained queue high: %d %d", len(c.order), cap(c.order))
				}
				if !ma3722On && len(c.order) != n+2 {
					t.Fatal("stock ticket buildup was not observed")
				}
				t.Logf("MA3722 price retire=%t r=%d arm=%d ns=%d bytes=%d len=%d cap=%d", idle, r, a, dur.Nanoseconds(), y.TotalAlloc-x.TotalAlloc, len(c.order), cap(c.order))
			}
		}
	}
	t.Log("MA3722 exact: newest root and quiet mixed-cache accounting")
}

func TestMA3722Signed(t *testing.T) {
	defer func() { ma3722On = false }()
	ma3722On = true
	l := newAuthLab(t)
	tree := b8Tree(7, 18)
	raw := b8Zip(t, tree)
	l.put("rel/a.zip", raw)
	l.put("rel/a.tar", b8Tar(t, tree, 1700000000))
	l.put("rel/b.zip", b8Zip(t, b8Edit(b8Tree(7, 18), 3)))
	p := OptimizePolicy{}
	p.noLZRCFrames = true
	if b8Optimize(t, l, p).Failed != 0 {
		t.Fatal("optimizer did not publish fixture")
	}
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	ts := httptest.NewServer(NewServer(l.s, creds, "us-east-1"))
	defer ts.Close()
	sign := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	forms := b8Forms(t, l)
	var key string
	var form *authRecord
	for _, name := range []string{"rel/a.zip", "rel/b.zip"} {
		f := forms[name]
		if f == nil || f.Root == nil || f.Form != authFormRep {
			continue
		}
		w, e := l.s.repRootReplay(f.Root)
		mustOK(t, e)
		if w.zipSeek {
			key, form = name, f
			break
		}
	}
	if form == nil {
		t.Fatal("fixture did not publish an authoritative indexed ZIP")
	}
	raw = l.want[key]
	root := form.Root
	beforeReads := l.s.auth.rangeReads.Load()
	beforeFalls := l.s.auth.fallbacks.Load()
	for i := range 24 {
		mustOK(t, l.s.publishRepRoot(root))
		lo := i * 17
		fi, e := os.Stat(l.s.repRootPath(root.ManifestUUID))
		mustOK(t, e)
		sig := repFileSig(fi)
		cache := l.s.repCache()
		if cache.getRoot(root.ManifestUUID, sig) != nil {
			t.Fatal("publication didn't drop old cache entry")
		}
		read, e := l.s.loadRepRoot(root.ManifestUUID)
		mustOK(t, e)
		if read.Rep != root.Rep || read.ObjSHA != root.ObjSHA {
			t.Fatal("published root bytes changed")
		}
		cache.putRoot(read, fi.Size(), sig)
		if cache.getRoot(root.ManifestUUID, sig) != read {
			t.Fatal("current incarnation not cached")
		}
		h := mustSignedRequest(t, sign, http.MethodGet, ts.URL+"/b/"+key, nil)
		h.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, lo+4095))
		resp, e := ts.Client().Do(h)
		mustOK(t, e)
		got, e := io.ReadAll(resp.Body)
		mustOK(t, e)
		mustOK(t, resp.Body.Close())
		if resp.StatusCode != http.StatusPartialContent || !bytes.Equal(got, raw[lo:lo+4096]) {
			t.Fatal("signed replacement bytes changed")
		}
	}
	if l.s.auth.rangeReads.Load()-beforeReads != 24 || l.s.auth.fallbacks.Load() != beforeFalls {
		t.Fatal("signed reads did not use the authority route")
	}
	t.Log("MA3722 exact: 24 durable root replacements and signed authority reads")
}
