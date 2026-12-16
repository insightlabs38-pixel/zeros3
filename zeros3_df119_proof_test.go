package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

// DF119 B: the remote half of verify and restore is a full read of every
// object an artifact names, hashed against the SHA-256 its sidecars record.
// Provider metadata is never evidence: skewed or multipart-style
// Last-Modified/ETag do not fail a correct artifact, and a same-size change,
// a replacement served with its old metadata, a missing object or a registry
// that no longer lists the backup fail verify and every restore mode, leaving
// no destination, no staging and the artifact unchanged. LIST is not used.

// df119Relay forwards one request and lets mut rewrite the response headers
// and body (the whole body is buffered: test objects are small).
func df119Relay(w http.ResponseWriter, q *http.Request, to string, mut func(http.Header, []byte) []byte) {
	req, err := http.NewRequest(q.Method, to+q.URL.RequestURI(), q.Body)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	req.Header = q.Header.Clone()
	req.Host = q.Host
	req.ContentLength = q.ContentLength
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		w.WriteHeader(502)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		w.WriteHeader(502)
		return
	}
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusPartialContent {
		body = mut(resp.Header, body)
	}
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	w.WriteHeader(resp.StatusCode)
	w.Write(body)
}

// df119Tree lists every path under dir with its size and digest.
func df119Tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if d.IsDir() {
			out[rel] = "dir"
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[rel] = sha256Hex(b)
		return nil
	})
	mustOK(t, err)
	return out
}

func TestDF119RemoteProofFaults(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "df119/proof", 6, 0)
	var rule atomic.Pointer[func(http.ResponseWriter, *http.Request) bool]
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if f := rule.Load(); f != nil && *f != nil && (*f)(w, q) {
			return
		}
		df38Forward(w, q, r.url)
	}))
	defer proxy.Close()
	df38Repoint(t, dir, proxy.URL)
	root := t.TempDir()
	art := filepath.Join(root, "a")
	b := df38Backup(t, dir, art)
	objs, err := imageRemoteInventory(filepath.Join(art, backupImageDir))
	mustOK(t, err)
	keys := slices.Sorted(maps.Keys(objs))
	if len(keys) < 2 {
		t.Fatalf("artifact names %d remote objects", len(keys))
	}
	target := keys[len(keys)/2]
	isTarget := func(q *http.Request) bool { return strings.HasSuffix(q.URL.Path, "/"+target) }
	isPayload := func(q *http.Request) bool {
		for _, k := range keys {
			if strings.HasSuffix(q.URL.Path, "/"+k) {
				return true
			}
		}
		return false
	}
	set := func(f func(http.ResponseWriter, *http.Request) bool) { rule.Store(&f) }
	before := df119Tree(t, art)
	n := 0
	restore := func(mode string) (string, error) {
		n++
		dest := filepath.Join(root, "r", mode, strings.Repeat("x", n))
		_, err := RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dest, Mode: mode, PreviousOwnerStopped: true})
		return dest, err
	}
	pass := func(name string) {
		t.Helper()
		if v, err := RemoteBackupVerify(art, true); err != nil || v.VerifiedBytes == 0 {
			t.Fatalf("%s: verify: %+v %v", name, v, err)
		}
		dest, err := restore(remoteRoleReader)
		if err != nil {
			t.Fatalf("%s: reader restore: %v", name, err)
		}
		df38Read(t, dest, bodies)
	}
	fail := func(name, want string, modes ...string) {
		t.Helper()
		if v, err := RemoteBackupVerify(art, true); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: verify accepted or wrong error: %+v %v", name, v, err)
		}
		for _, mode := range modes {
			dest, err := restore(mode)
			if err == nil {
				t.Fatalf("%s: %s restore accepted", name, mode)
			}
			if _, serr := os.Lstat(dest); !os.IsNotExist(serr) {
				t.Fatalf("%s: %s restore left %s (%v)", name, mode, dest, err)
			}
			if m, _ := filepath.Glob(dest + ".restoring-*"); len(m) != 0 {
				t.Fatalf("%s: %s restore left staging %v", name, mode, m)
			}
		}
		if after := df119Tree(t, art); !maps.Equal(after, before) {
			t.Fatalf("%s: the artifact changed", name)
		}
	}

	// Metadata says nothing: skewed clocks and multipart-style ETags on every
	// payload response, bytes intact.
	for _, c := range []struct{ name, lm, etag string }{
		{"past-multipart", "Mon, 01 Jan 1990 00:00:00 GMT", `"00000000000000000000000000000000-7"`},
		{"future-multipart", "Sat, 01 Jan 2101 00:00:00 GMT", `"ffffffffffffffffffffffffffffffff-10000"`},
	} {
		set(func(w http.ResponseWriter, q *http.Request) bool {
			if !isPayload(q) {
				return false
			}
			df119Relay(w, q, r.url, func(h http.Header, body []byte) []byte {
				h.Set("Last-Modified", c.lm)
				h.Set("Etag", c.etag)
				return body
			})
			return true
		})
		pass(c.name)
	}

	// LIST is not part of the proof: refusing it changes nothing.
	set(func(w http.ResponseWriter, q *http.Request) bool {
		if q.URL.Query().Get("list-type") == "" {
			return false
		}
		w.WriteHeader(http.StatusForbidden)
		return true
	})
	pass("list-refused")

	// Same size, one byte changed, original ETag/Last-Modified/length.
	set(func(w http.ResponseWriter, q *http.Request) bool {
		if !isTarget(q) {
			return false
		}
		df119Relay(w, q, r.url, func(h http.Header, body []byte) []byte {
			// The object's middle byte, wherever a ranged response puts it:
			// a persistent change, not a transient one a refetch would miss.
			at, start := objs[target].entry.Size/2, int64(0)
			if cr := h.Get("Content-Range"); cr != "" {
				fmt.Sscanf(cr, "bytes %d-", &start)
			}
			if i := at - start; i >= 0 && i < int64(len(body)) {
				body = bytes.Clone(body)
				body[i] ^= 1
			}
			return body
		})
		return true
	})
	fail("same-size-flip", "SHA-256", remoteRoleReader, "local")
	set(nil)
	pass("flip-healed")

	// A real replacement at the provider (another same-size body), served with
	// the metadata the original had.
	rs, err := remoteStoreFor(dir)
	mustOK(t, err)
	ctx := context.Background()
	var orig bytes.Buffer
	mustOK(t, rs.stream(ctx, target, objs[target].entry.Size, func() io.Writer { orig.Reset(); return &orig }))
	// The original headers, from one forwarded GET.
	var oldHdr http.Header
	set(func(w http.ResponseWriter, q *http.Request) bool {
		if !isTarget(q) {
			return false
		}
		df119Relay(w, q, r.url, func(h http.Header, body []byte) []byte {
			oldHdr = h.Clone()
			return body
		})
		return true
	})
	var sink bytes.Buffer
	mustOK(t, rs.stream(ctx, target, objs[target].entry.Size, func() io.Writer { sink.Reset(); return &sink }))
	if oldHdr == nil || oldHdr.Get("Etag") == "" {
		t.Fatalf("no original headers for %s", target)
	}
	repl := bytes.Clone(orig.Bytes())
	for i := range repl {
		repl[i] = ^repl[i]
	}
	set(nil)
	_, err = rs.put(ctx, target, "", repl)
	mustOK(t, err)
	set(func(w http.ResponseWriter, q *http.Request) bool {
		if !isTarget(q) {
			return false
		}
		df119Relay(w, q, r.url, func(h http.Header, body []byte) []byte {
			for _, k := range []string{"Etag", "Last-Modified", "Content-Length"} {
				h.Set(k, oldHdr.Get(k))
			}
			return body
		})
		return true
	})
	fail("replaced-old-metadata", "SHA-256", remoteRoleReader, "local")
	set(nil)
	_, err = rs.put(ctx, target, "", orig.Bytes())
	mustOK(t, err)
	pass("original-put-back")

	// Missing object.
	set(func(w http.ResponseWriter, q *http.Request) bool {
		if !isTarget(q) {
			return false
		}
		w.WriteHeader(http.StatusNotFound)
		return true
	})
	fail("missing", target, remoteRoleReader, "local")
	set(nil)
	pass("missing-healed")

	// A registry that no longer lists the backup: the proof is bound to the
	// registered root, not to bytes that happen to remain.
	if _, err := RemoteBackupRelease(dir, b.Backup, true); err != nil {
		t.Fatal(err)
	}
	// A local restore recalls and hashes every object but needs no registry
	// (unchanged DF38 contract); only reader and owner depend on protection.
	fail("released", "no longer lists", remoteRoleReader)
}
