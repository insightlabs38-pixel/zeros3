package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

func ma3772Archive(t *testing.T, wheel []byte) []byte {
	t.Helper()
	r, e := zip.NewReader(bytes.NewReader(wheel), int64(len(wheel)))
	mustOK(t, e)
	var dst bytes.Buffer
	w := zip.NewWriter(&dst)
	for _, f := range r.File {
		mustOK(t, w.Copy(f))
	}
	comment := strings.Repeat("legal metadata pressure ", 2000)
	for i := range 600 {
		out, e := w.CreateHeader(&zip.FileHeader{Name: fmt.Sprintf("fixture-metadata/%06d.txt", i), Method: zip.Store, Comment: comment})
		mustOK(t, e)
		_, e = out.Write([]byte("generated metadata-only pressure payload"))
		mustOK(t, e)
	}
	mustOK(t, w.Close())
	return dst.Bytes()
}
func ma3772SeekKey(c *repCall, k int) [32]byte {
	var b [37]byte
	copy(b[:], c.ID[:])
	b[32] = 'Z'
	binary.LittleEndian.PutUint32(b[33:], uint32(k))
	return sha256.Sum256(b[:])
}
func TestMA3772DefaultPressure(t *testing.T) {
	wheel, e := os.ReadFile(filepath.Join("..", "..", "lr934", "fixtures", "pydantic-core.whl"))
	mustOK(t, e)
	raw := ma3772Archive(t, wheel)
	env, c, _, done := f34ZipCall(t, newAuthLab(t), "wheel-with-extra-legal-metadata", raw)
	defer done()
	pick := func() (int, int64, int64, int) {
		env.Cache = newRepReadCache(repReadCacheBytes)
		var hint int
		segs, e := zipParseRejectedBacking(c, &hint)
		mustOK(t, e)
		if hint <= int(repReadCacheBytes/4) {
			t.Fatalf("table did not cross default admission: %d", hint)
		}
		key := -1
		for i, s := range segs {
			if len(s.index) == 0 || len(s.units) < 2 || s.outLen < 256 {
				continue
			}
			sk, e := repIRParseSkeleton(s.skel, int(max(s.plainLen, 1)))
			mustOK(t, e)
			if sk.Codec != repIRPred {
				continue
			}
			bytes := 0
			for _, u := range s.units {
				bytes += len(u)
			}
			seekQuote := int64(len(s.skel)) + 224*int64(len(sk.Blocks)) + 80*int64(len(sk.Units)) + 4096
			if bytes == 0 || bytes+len(s.units)*int(unsafe.Sizeof([]byte(nil))) > 4096 || seekQuote > repReadCacheBytes/4 {
				continue
			}
			if key < 0 || s.outLen > segs[key].outLen {
				key = i
			}
		}
		if key < 0 {
			t.Fatal("default-pressure archive lacks a qualifying genuine tiny seeker")
		}
		s := segs[key]
		return key, s.out + s.outLen/5, min(4096, s.outLen/5), hint
	}
	k, lo, n, hint := pick()
	t.Logf("MA3772 fixture SHA=%x archive=%d tableBacking=%d cap=%d", sha256.Sum256(raw), len(raw), hint, repReadCacheBytes)
	hook := func(detach bool) *repReadCache {
		env.Cache = newRepReadCache(repReadCacheBytes)
		var h int
		s, e := zipParseRejectedBacking(c, &h)
		mustOK(t, e)
		if h != hint {
			t.Fatal("proof of table rejection changed")
		}
		if !detach {
			h = 0
		}
		z, e := zipSeekRejectedBacking(c, k, &s[k], h)
		mustOK(t, e)
		if z == nil {
			t.Fatal("no verified seeker")
		}
		for i, u := range s[k].units {
			v, e := z.unit(c, i)
			mustOK(t, e)
			if !bytes.Equal(v, u) || len(u) > 0 && (unsafe.SliceData(v) != unsafe.SliceData(u)) != detach {
				t.Fatal("unit ownership/canonical bytes changed")
			}
		}
		if _, ok := env.Cache.derived[c.ID]; ok {
			t.Fatal("oversize table must be absent")
		}
		if _, ok := env.Cache.derived[ma3772SeekKey(c, k)]; !ok {
			t.Fatal("selected seeker did not remain admitted")
		}
		f34Range(t, c, raw, lo, n)
		return env.Cache
	}
	for _, a := range []int{0, 1, 2} {
		env.Cache = nil
		runtime.GC()
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		cache := hook(a == 1)
		runtime.GC()
		runtime.GC()
		runtime.ReadMemStats(&after)
		t.Logf("MA3772 price arm=%d retained=%d backing=%d", a, int64(after.HeapAlloc)-int64(before.HeapAlloc), hint)
		runtime.KeepAlive(cache)
	}
	env.Cache = newRepReadCache(repReadCacheBytes)
	f34Range(t, c, raw, lo, n)
	t.Log("MA3772 exact: default admission, owned units and authentic compressed source agree")
}
