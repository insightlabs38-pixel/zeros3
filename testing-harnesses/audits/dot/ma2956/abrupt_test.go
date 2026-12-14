package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestMA2956Child(t *testing.T) {
	root := os.Getenv("MA2956_FIXTURE_ROOT")
	if root == "" {
		t.Skip("dedicated process-death helper")
	}
	ma2955Bounded.Store(true)
	ma2956Direct.Store(true)
	s, e := OpenStore(root)
	mustOK(t, e)
	phase := os.Getenv("MA2956_PHASE")
	want := 64
	if phase == hookAGSynced {
		want = 2
	}
	count := 0
	testHook = func(k string) {
		if k == phase {
			count++
		}
		if count == want {
			fmt.Printf("MA2956 abrupt phase=%s count=%d\n", phase, count)
			os.Exit(78)
		}
	}
	_, e = s.agCompact(true)
	t.Fatalf("abrupt control missed %s (%d): %v", phase, count, e)
}

func TestMA2956AbruptRegroup(t *testing.T) {
	ma2955Bounded.Store(true)
	ma2956Direct.Store(false)
	t.Cleanup(func() { ma2955Bounded.Store(false) })
	const n = 768
	tmp, e := os.MkdirTemp(filepath.Join("..", "tmp"), "abrupt-regroup-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(tmp)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(tmp, &fs))
	if fs.Type != 0xef53 || agTargetBytes != 1<<20 || !agWanted {
		t.Fatal("needs native ext4 default groups")
	}
	root := filepath.Join(tmp, "actual")
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("audit"))
	shared := genRandomBytes(294800, 128)
	repeated := bytes.Repeat(shared, 96)
	sharedID, e := s.casWrite(shared)
	mustOK(t, e)
	key := func(i int) string { return fmt.Sprintf("objects/%06d", i) }
	raw := func(i int) []byte { return append(genRandomBytes(int64(2948100+i), 128), repeated...) }
	ids := make([][32]byte, n)
	for i := range n {
		b := raw(i)
		_, e := s.PutObject("audit", key(i), b, "application/octet-stream", nil)
		mustOK(t, e)
		id, e := s.casWrite(b[:128])
		mustOK(t, e)
		ps := []authPiece{{SHA: id, Len: 128}}
		for j := 0; j < 96; j++ {
			ps = append(ps, authPiece{SHA: sharedID, Len: 128})
		}
		r := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Form: authFormPin, Gen: 1, Pieces: ps}
		ids[i] = r.SHA
		if i == 0 {
			mustOK(t, s.authPublish(r))
			mustOK(t, s.authRetireMany([][32]byte{r.SHA}, false))
		}
		blob, e := r.marshal()
		mustOK(t, e)
		f := s.authPath(r.SHA)
		mustOK(t, os.MkdirAll(filepath.Dir(f), 0755))
		mustOK(t, os.WriteFile(f, blob, 0644))
	}
	s.sealSegments()
	mustOK(t, s.Close())
	authdir := s.authDir()
	seed := filepath.Join(tmp, "seed")
	mustOK(t, os.CopyFS(seed, os.DirFS(authdir)))
	restore := func() { mustOK(t, os.RemoveAll(authdir)); mustOK(t, os.CopyFS(authdir, os.DirFS(seed))) }
	compare := func(v *Store) {
		for i, id := range ids {
			r, e := v.authLoad(id)
			mustOK(t, e)
			if i == 0 && r != nil {
				t.Fatal("ordinary retired record resurfaced")
			}
			if i != 0 && (r == nil || len(r.Pieces) != 97 || r.SHA != id) {
				t.Fatal("missing equivalent legacy or grouped source", i)
			}
		}
		svr, signer := newTestServerAndSignerFor(t, v)
		for j := range 24 {
			i := (j * 331) % n
			req, p, q := mustAuthTestRequest("GET", "/audit/"+key(i), nil)
			req.Header.Set("Range", "bytes=109-182")
			signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
			dst := httptest.NewRecorder()
			svr.ServeHTTP(dst, req)
			if dst.Code != http.StatusPartialContent || !bytes.Equal(dst.Body.Bytes(), raw(i)[109:183]) {
				t.Fatal("signed body after abrupt reopen differed", i)
			}
		}
	}
	v, e := OpenStore(root)
	mustOK(t, e)
	_, e = v.agCompact(true)
	mustOK(t, e)
	base := hashTree(t, v.agDir())
	mustOK(t, v.Close())
	for _, phase := range []string{hookAGBeforeFileDel, hookAGSynced} {
		restore()
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestMA2956Child$", "-test.timeout=120s")
		cmd.Env = append(os.Environ(), "MA2956_FIXTURE_ROOT="+root, "MA2956_PHASE="+phase)
		log, e := cmd.CombinedOutput()
		var exit *exec.ExitError
		if !errors.As(e, &exit) || exit.ExitCode() != 78 || !bytes.Contains(log, []byte("MA2956 abrupt phase="+phase)) {
			t.Fatalf("expected actual process death at %s: %v %s", phase, e, log)
		}
		v, e := OpenStore(root)
		mustOK(t, e)
		left, e := v.authLegacyFiles()
		mustOK(t, e)
		if len(left) == 0 || len(left) >= n {
			t.Fatal("did not exercise a mixed durable re-open", phase, len(left))
		}
		compare(v)
		_, e = v.agCompact(true)
		mustOK(t, e)
		mustOK(t, v.Close())
		ma2955Bounded.Store(true)
		ma2956Direct.Store(true)
		v, e = OpenStore(root)
		mustOK(t, e)
		compare(v)
		files, e := v.authLegacyFiles()
		mustOK(t, e)
		if len(files) != 0 || hashTree(t, v.agDir()) != base {
			t.Fatal("after resumed migration final group bytes changed", phase, len(files))
		}
		mustOK(t, v.Close())
		t.Logf("MA2956 exact phase=%s legacy-at-reopen=%d", phase, len(left))
	}
	t.Log("MA2956 abrupt complete signed=96")
}
