package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestBacklogRemoteUnnamed2406(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	remote, e := OpenStore(t.TempDir())
	must(e)
	defer remote.Close()
	must(remote.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2406", SecretAccessKey: "OwnedLocalRemoteReference"}
	var heads, other atomic.Int64
	srv := NewServer(remote, cred, "us-east-1")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "HEAD" {
			heads.Add(1)
		} else {
			other.Add(1)
		}
		srv.ServeHTTP(w, r)
	}))
	defer server.Close()
	t.Setenv("ZEROS3_REMOTE_DISK_CACHE_MIB", "0")
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("source"))
	payload := raw[:2<<20]
	_, e = s.PutObject("source", "body", payload, "application/octet-stream", nil)
	must(e)
	s.sealSegments()
	must(s.Close())
	_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	must(e)
	must(RemoteInit(root, remoteConfig{Endpoint: server.URL, Bucket: "remote-packs", Prefix: "unnamed2406", Region: "us-east-1"}))
	s, e = OpenStore(root)
	must(e)
	o := DefaultRemoteOffloadOptions()
	o.Apply = true
	st, e := s.remoteOffload(o)
	must(e)
	if st.Packs == 0 || !s.hasRemoteBodies() {
		t.Fatal("actual producer")
	}
	must(s.Close())
	paths := storeSidecars(root)
	if len(paths) == 0 {
		t.Fatal("actual sidecar")
	}
	names := map[string]bool{}
	for _, p := range paths {
		side, e := readRemoteSidecar(filepath.Join(root, p))
		must(e)
		names[side.Key] = true
	}
	p := paths[0]
	file := filepath.Join(root, p)
	original, e := os.ReadFile(file)
	must(e)
	compare := func(label string, all, unknown bool) {
		var old, new mendReport
		old.ask(p)
		new.ask(p)
		beforeH, beforeO := heads.Load(), other.Load()
		stockAskRemote2406(root, &old, all)
		hOld := heads.Load() - beforeH
		beforeH = heads.Load()
		askRemote(root, &new, all)
		hNew := heads.Load() - beforeH
		if old.Remote == nil || new.Remote == nil || hOld != hNew || other.Load() != beforeO {
			t.Fatal("presence requests unchanged", label, hOld, hNew)
		}
		a, b := old.Remote, new.Remote
		if a.Objects != b.Objects || a.Present != b.Present || len(a.Missing) != len(b.Missing) || len(a.Unavailable) != len(b.Unavailable) {
			t.Fatal("named report changed", label, a, b)
		}
		if unknown {
			if len(a.Unnamed) != 0 || len(b.Unnamed) != 1 || !strings.HasPrefix(b.Unnamed[0], p+": ") {
				t.Fatal("unknown explicit", label, a, b)
			}
		} else if len(b.Unnamed) != 0 || b.Present == 0 {
			t.Fatal("healthy", label, b)
		}
		if !all && unknown && hNew != 0 {
			t.Fatal("unknown path must not cause a remote request", hNew)
		}
		t.Logf("label=%s all=%v actual_heads_stock=%d actual_heads_new=%d named=%d present=%d unnamed=%d", label, all, hOld, hNew, b.Objects, b.Present, len(b.Unnamed))
	}
	compare("healthy", false, false)
	compare("healthy-all", true, false)
	must(os.WriteFile(file, []byte("unreadable local receipt"), 0600))
	compare("unreadable", false, true)
	compare("unreadable-all", true, true)
	must(os.Remove(file))
	compare("missing", false, true)
	// All-discovery omits an absent path in stock; it may not have a report if
	// this owned store had only one sidecar. The corrected union still reports it.
	var old, new mendReport
	old.ask(p)
	new.ask(p)
	beforeH := heads.Load()
	stockAskRemote2406(root, &old, true)
	hOld := heads.Load() - beforeH
	beforeH = heads.Load()
	askRemote(root, &new, true)
	hNew := heads.Load() - beforeH
	if hOld != hNew || new.Remote == nil || len(new.Remote.Unnamed) != 1 || !strings.HasPrefix(new.Remote.Unnamed[0], p+": ") {
		t.Fatal("all explicitly missing", hOld, hNew, new.Remote)
	}
	t.Logf("label=missing-all named=%d unnamed=%d heads=%d unique_original=%d", new.Remote.Objects, len(new.Remote.Unnamed), hNew, len(names))
	must(os.WriteFile(file, original, 0600))
	s, e = OpenStore(root)
	must(e)
	_, got, e := s.GetObject("source", "body")
	must(e)
	if !bytes.Equal(got, payload) {
		t.Fatal("exact original remote content")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
