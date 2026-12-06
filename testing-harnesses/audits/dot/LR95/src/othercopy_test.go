package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestLR95OtherVerifiedCopy(t *testing.T) {
	r := newDF22Remote(t)
	target, e := url.Parse(r.url)
	if e != nil {
		t.Fatal(e)
	}
	reverse := httputil.NewSingleHostReverseProxy(target)
	var req, slowBefore atomic.Int64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.Method == "GET" && q.Header.Get("Range") != "" {
			req.Add(1)
			val := strings.TrimPrefix(q.Header.Get("Range"), "bytes=")
			pos, _, _ := strings.Cut(val, "-")
			st, _ := strconv.ParseInt(pos, 10, 64)
			nap := 6 * time.Millisecond
			if x := slowBefore.Load(); x > 0 && st < x {
				nap += 24 * time.Millisecond
			}
			time.Sleep(nap)
		}
		reverse.ServeHTTP(w, q)
	}))
	defer ts.Close()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	dict := want157(t)
	d := newNativeDict(dict, nil)
	if d == nil {
		t.Fatal("fixture dictionary not admitted")
	}
	pc := newPackCompressor()
	pc.native, pc.blockLog, pc.blk = true, nativeBlockLog, d
	b, e := s.newPackBuilder(tierCold, pc, 7)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Abort()
	b.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
	content := dict[25<<10 : 105<<10]
	b.Add(sha256.Sum256(content), content)
	// Deliberately space the native copies on distinct remote pages.
	// These independent, deterministic raw controls are not source data.
	rng := rand.New(rand.NewSource(195))
	for i := 0; i < 4; i++ {
		raw := make([]byte, int(remotePageBytes))
		rng.Read(raw)
		b.Add(sha256.Sum256(raw), raw)
	}
	b.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), append([]byte(nativeDictCopyMagic), d.stream...), packCodecNativeDict)
	path, en, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}

	if _, e = s.publishPack(tierCold, path, en); e != nil {
		t.Fatal(e)
	}
	s.Close()
	s = df23Offload(t, dir, r, ts.URL)
	defer s.Close()
	st := s.packSnap()
	var loc1, loc2 packLoc
	found1, found2 := false, false
	for _, l := range st.appendLocs(nil, d.sha) {
		if l.codec == packCodecNativeDict {
			loc1, found1 = l, true
			break
		}
	}
	for _, l := range st.appendLocs(nil, d.copySHA) {
		if l.codec == packCodecNativeDict {
			loc2, found2 = l, true
			break
		}
	}
	if !found1 || !found2 || loc1.pack != loc2.pack {
		t.Fatal("distinct copies missing")
	}
	rb := remoteBodyAt(st.packs[loc1.pack].path)
	if rb == nil {
		t.Fatal("no offloaded body")
	}
	rb.side.ReadIndexBytes, rb.side.ReadIndexSHA256 = 0, ""
	last1 := (int64(loc1.off) + int64(loc1.stored) - 1) / remotePageBytes
	first2 := (int64(loc2.off) - packRecordHeaderSize) / remotePageBytes
	if last1 >= first2 {
		t.Fatalf("no independent byte range: %d %d", last1, first2)
	}
	for _, skew := range []bool{false, true} {
		if skew {
			slowBefore.Store((last1 + 1) * remotePageBytes)
		} else {
			slowBefore.Store(0)
		}
		for rep := range 5 {
			for j := range 3 {
				k := (j + rep) % 3
				remoteStores.Delete(dir)
				rs, err := remoteStoreFor(dir)
				if err != nil {
					t.Fatal(err)
				}
				remoteBase := rs.snapshot()
				prev := req.Load()
				width := 8 * time.Millisecond
				if k == 0 {
					width = 0
				}
				start := time.Now()
				v, e, done := raceDict195(width, func(which int) (packDictValue, error) {
					if k == 2 && which == 1 {
						x, e := st.readNativeDict(d.copySHA, loc2)
						if e == nil && sha256.Sum256(x.data) != d.sha {
							return packDictValue{}, errors.New("alternate did not cite original digest")
						}
						return x, e
					}
					return st.readNativeDict(d.sha, loc1)
				})
				ns := time.Since(start).Nanoseconds()
				if e != nil || !bytes.Equal(v.data, dict) || v.model == nil {
					t.Fatalf("incorrect proof %v", e)
				}
				n := done()
				fmt.Printf("LR95COPY %t %d %d %d %d %d %d %d %d\n", skew, rep, k, ns, time.Since(start).Nanoseconds(), n, req.Load()-prev, first2-last1, remoteStatsDelta(rs.snapshot(), remoteBase).GetBytes)
			}
		}
	}
}
