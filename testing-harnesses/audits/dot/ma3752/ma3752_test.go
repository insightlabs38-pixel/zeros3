package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMA3752QuietAndPressure(t *testing.T) {
	cache := newRepReadCache(4096)
	first, mid, fresh := &repRoot{ManifestUUID: "A"}, &repRoot{ManifestUUID: "B"}, &repRoot{ManifestUUID: "A"}
	cache.putRoot(first, 0, repFileSignature{ino: 1})
	cache.putRoot(mid, 0, repFileSignature{ino: 2})
	cache.putRoot(fresh, 0, repFileSignature{ino: 3})
	for i := 0; i < 7; i++ {
		cache.putRoot(&repRoot{ManifestUUID: fmt.Sprint(i)}, 0, repFileSignature{ino: uint64(4 + i)})
	}
	if cache.getRoot("A", repFileSignature{ino: 1}) != nil ||
		cache.getRoot("A", repFileSignature{ino: 3}) != fresh ||
		cache.getRoot("B", repFileSignature{ino: 2}) != nil {
		t.Fatal("wrong FIFO incarnation")
	}
	for _, retire := range []bool{false, true} {
		c := newRepReadCache(96 << 20)
		pk, dk := [32]byte{2}, [32]byte{3}
		rep := &repObject{}
		c.putRep(pk, rep, 32)
		c.putDerived(dk, "derived", 1024)
		for i := 0; i < 12288; i++ {
			k := i % 16
			if retire {
				k = i
				if i >= 16 {
					c.dropRoot(fmt.Sprintf("root-%04d", i-16))
				}
			}
			name := fmt.Sprintf("root-%04d", k)
			if !retire && i%3 == 0 {
				c.dropRoot(name)
			}
			c.putRoot(&repRoot{ManifestUUID: name}, 0, repFileSignature{ino: uint64(i + 1)})
		}
		if c.getRep(pk) != rep || c.getDerived(dk) != "derived" || len(c.roots) != 16 || len(c.order) > 292 || cap(c.order) > 608 {
			t.Fatalf("incorrect quiet bound, tickets=%d capacity=%d", len(c.order), cap(c.order))
		}
		if c.cost != 16*512+4*32+256+1024 {
			t.Fatal("charge differs after filtering")
		}
		c.purge()
		if len(c.order) != 0 || c.cost != 0 || c.rootTicket != 0 {
			t.Fatal("purge retained cache state")
		}
	}
	t.Log("MA3752 exact: current FIFO incarnation, quiet mixed-cache bound, and purge")
}

func TestMA3752Signed(t *testing.T) {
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
	t.Log("MA3752 exact: 24 durable root replacements and signed authority reads")
}
