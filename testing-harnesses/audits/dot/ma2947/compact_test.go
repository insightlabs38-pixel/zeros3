package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestMA2947ClosureFootprint(t *testing.T) {
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "closure-proof-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 || !agWanted {
		t.Fatal("requires real ext4 and native group layout")
	}
	s, e := OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("audit"))
	var puts []struct {
		name string
		data []byte
	}
	put := func(name string, body []byte) {
		_, e := s.PutObject("audit", name, body, "application/octet-stream", nil)
		mustOK(t, e)
		puts = append(puts, struct {
			name string
			data []byte
		}{name, body})
	}
	archive := os.Getenv("MA2777_ARCHIVES")
	if archive == "" {
		t.Fatal("missing pinned real archive directory")
	}
	for _, v := range []string{"3.8.7", "3.8.8", "3.8.9"} {
		b, e := os.ReadFile(filepath.Join(archive, "libarchive-"+v+".tar.gz"))
		mustOK(t, e)
		put("release/"+v, b)
	}
	s.sealSegments()
	r, e := s.AuthorityMigrate(AuthPolicy{MinSaving: .01, MaxDepth: 2, Apply: true, AllowRep: true, AllowDelta: true, Order: "oldest"})
	mustOK(t, e)
	t.Logf("MA2947 release-migration objects=%d admitted=%d", r.Objects, r.Admitted)
	base := genRandomBytes(294700, 120000)
	prev := base
	for i := range 3 {
		next := bytes.Clone(prev)
		next[42000+173*i] ^= byte(i + 1)
		df82Delta(t, s, prev, next)
		put(fmt.Sprintf("chain/%d", i+1), next)
		prev = next
	}
	x, y := genRandomBytes(294773, 128), genRandomBytes(294799, 128)
	xh, e := s.casWrite(x)
	mustOK(t, e)
	yh, e := s.casWrite(y)
	mustOK(t, e)
	body := append(bytes.Clone(x), bytes.Repeat(y, 96)...)
	put("repeat/references", body)
	pieces := []authPiece{{SHA: xh, Len: 128}}
	for j := 0; j < 96; j++ {
		pieces = append(pieces, authPiece{SHA: yh, Len: 128})
	}
	mustOK(t, s.authPublish(&authRecord{SHA: sha256.Sum256(body), Form: authFormPin, Size: int64(len(body)), Gen: 1, Pieces: pieces}))
	s.sealSegments()
	srv, signer := newTestServerAndSignerFor(t, s)
	for _, obj := range puts {
		c, _, e := s.HeadObject("audit", obj.name)
		mustOK(t, e)
		m, e := s.readVerifiedManifest(c.manifestUUID, c.manifestSHA256)
		mustOK(t, e)
		sha, e := decodeHexSHA256(m.ObjectSHA256)
		mustOK(t, e)
		rec, e := s.authLoad(sha)
		mustOK(t, e)
		if rec == nil {
			t.Logf("MA2947 object=%s authority=none", obj.name)
		} else {
			handled, e := s.authAvailable(m)
			mustOK(t, e)
			if !handled {
				t.Fatal("published body unexpectedly fell back", obj.name)
			}
			var rr reachabilityResult
			a := s.newAuthReachScratch(&rr)
			var list []chunkRef
			depth, e := a.mark(sha, func(xs []chunkRef) { list = append(list, xs...) }, map[[32]byte]bool{}, 1)
			mustOK(t, e)
			set := map[chunkRef]bool{}
			var consecutive int
			for i, c := range list {
				if i > 0 && c == list[i-1] {
					consecutive++
				}
				set[c] = true
			}
			if obj.name == "repeat/references" && (len(list) != 97 || len(set) != 2 || consecutive != 95) {
				t.Fatal("wrong real multiref control", list)
			}
			t.Logf("MA2947 object=%s form=%d depth=%d components=%d distinct=%d consecutive_duplicates=%d", obj.name, rec.Form, depth, len(list), len(set), consecutive)
		}
		for j := range 12 {
			n := len(obj.data)
			i := (j*5021 + 73) % (n - 512)
			req, path, q := mustAuthTestRequest("GET", "/audit/"+obj.name, nil)
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", i, i+511))
			signTestRequest(t, req, signer, path, q, nil, time.Now(), nil)
			dst := httptest.NewRecorder()
			srv.ServeHTTP(dst, req)
			if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), obj.data[i:i+512]) {
				t.Fatal("signed closure source differs", obj.name, j, dst.Code)
			}
		}
	}
	t.Log("MA2947 complete signed=84")
}
