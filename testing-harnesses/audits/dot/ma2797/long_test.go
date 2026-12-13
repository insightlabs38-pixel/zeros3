package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

const ma2797Parts = 128

func TestMA2797Seed(t *testing.T) {
	src, dst := os.Getenv("MA2788_FIXTURE"), os.Getenv("MA2797_SEED")
	if src == "" || dst == "" {
		t.Skip("native long-object fixture only")
	}
	mustOK(t, exec.Command("cp", "-a", src, dst).Run())
	s, e := OpenStore(dst)
	mustOK(t, e)
	defer s.Close()
	raw := ma2788Bytes(t)
	for j := 0; j < 2; j++ {
		body := raw[j*ma2797Parts*ma2788Piece : (j+1)*ma2797Parts*ma2788Piece]
		refs := make([]chunkRef, ma2797Parts)
		ps := make([]authPiece, ma2797Parts)
		for i := range ps {
			h := sha256.Sum256(body[i*ma2788Piece : (i+1)*ma2788Piece])
			refs[i] = chunkRef{SHA256: fmt.Sprintf("%x", h), Length: ma2788Piece}
			ps[i] = authPiece{SHA: h, Len: ma2788Piece}
		}
		sum := sha256.Sum256(body)
		man := buildManifestV1FromRefs(refs, int64(len(body)), sum, fmt.Sprintf("%x", md5.Sum(body)), "application/octet-stream", nil)
		id, d, e := s.publishManifest(man)
		mustOK(t, e)
		_, e = s.commitObjectRootChecked("audit", fmt.Sprintf("long%d", j), id, d, man, nil)
		mustOK(t, e)
		rec := authRecord{SHA: sum, Size: int64(len(body)), Gen: 1, Form: authFormPin, Pieces: ps}
		mustOK(t, s.authPublish(&rec))
	}
	mustOK(t, s.Close())
	re, e := OpenStore(dst)
	mustOK(t, e)
	defer re.Close()
	v, e := re.Verify(true)
	mustOK(t, e)
	if !v.OK() || v.AuthoritiesVerified != 38 {
		t.Fatal("long fixture deep verification", v.AuthoritiesVerified, v.Issues)
	}
	t.Log("MA2797 long roots=2 parts=128 valid")
}
func TestMA2797Geometry(t *testing.T) {
	c := &authCtx{}
	for _, n := range []int{0, 1, 64, 127, 128, 129, 1024} {
		for _, shape := range []string{"uniform", "tail", "irregular", "nearuniform", "zero"} {
			p := make([]authPiece, n)
			o := make([]int64, n)
			var sum int64
			for i := range p {
				o[i] = sum
				w := int64(64)
				if shape == "tail" && i == n-1 {
					w = 31
				}
				if shape == "nearuniform" && i == n-2 {
					w = 65
				}
				if shape == "irregular" {
					w = 1 + int64((i*37)%87)
				}
				if shape == "zero" && i%5 == 0 {
					w = 0
				}
				p[i].Len = w
				sum += w
			}
			q := newPieceSeq(c, p)
			if q.size != sum {
				t.Fatal("wrong size", n, shape, q.size, sum)
			}
			for i, start := range o {
				if q.pieceStart(i) != start {
					t.Fatal("wrong start", n, shape, i, start)
				}
			}
			for i := -1; i < int(sum)+3; i++ {
				j := -1
				for k, start := range o {
					if start > int64(i) {
						break
					}
					j = k
				}
				if got := q.findPiece(int64(i)); got != j {
					t.Fatal("wrong index", n, shape, i, j, got)
				}
			}
		}
	}
}
func TestMA2797Signed(t *testing.T) {
	dir := os.Getenv("MA2797_FIXTURE")
	if dir == "" {
		t.Skip("pinned native signed requests only")
	}
	s, e := OpenStoreShared(dir)
	mustOK(t, e)
	defer s.Close()
	s.SetAuthorityCache(0)
	srv, signer := newTestServerAndSignerFor(t, s)
	corpus := ma2788Bytes(t)
	long := os.Getenv("MA2797_SHAPE") == "long"
	rounds := 96
	for _, lane := range []string{"range", "whole"} {
		repeats := rounds
		if lane == "whole" {
			repeats = 6
		}
		var wall, cpu time.Duration
		var got int
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		for i := 0; i < repeats; i++ {
			parts, j := ma2788Parts, (i*7)%36
			if long {
				parts, j = ma2797Parts, i%2
			}
			key := fmt.Sprintf("wide%02d", j)
			if long {
				key = fmt.Sprintf("long%d", j)
			}
			want := corpus[j*parts*ma2788Piece : (j+1)*parts*ma2788Piece]
			req, p, r := mustAuthTestRequest("GET", "/audit/"+key, nil)
			code := http.StatusOK
			if lane == "range" {
				n := 4096
				if i%8 == 7 {
					n = 98308
				}
				at := (i*79229 + 17) % (len(want) - n)
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", at, at+n-1))
				want, code = want[at:at+n], http.StatusPartialContent
			}
			signTestRequest(t, req, signer, p, r, nil, time.Now(), nil)
			rec := httptest.NewRecorder()
			c, t0 := df72CPU(), time.Now()
			srv.ServeHTTP(rec, req)
			wall += time.Since(t0)
			cpu += df72CPU() - c
			if rec.Code != code || !bytes.Equal(rec.Body.Bytes(), want) {
				t.Fatal("byte check", i, lane, rec.Code, code)
			}
			got += len(want)
		}
		runtime.ReadMemStats(&b)
		t.Logf("MA2797 shape=%s lane=%s arm=%s pair=%s requests=%d bytes=%d wall=%d cpu=%d alloc=%d", os.Getenv("MA2797_SHAPE"), lane, os.Getenv("MA2797_LAYOUT"), os.Getenv("MA2797_PAIR"), repeats, got, wall.Nanoseconds(), cpu.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
	}
}
