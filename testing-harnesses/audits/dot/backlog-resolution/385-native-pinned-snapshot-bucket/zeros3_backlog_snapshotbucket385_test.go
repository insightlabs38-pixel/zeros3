package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func bv385Put(s *Store, k string, b []byte) error {
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
	if e != nil {
		return e
	}
	_, e = s.commitIngested("src", k, ing, "application/octet-stream", nil, putCondition{})
	return e
}
func bv385Snapshot(t *testing.T, s *Store) string {
	t.Helper()
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "src"}
	var e error
	d.Entries, e = s.captureSnapshotEntries("src", "")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	return d.SnapshotID
}
func bv385Path(k string) string {
	parts := strings.Split(k, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return "/view/" + strings.Join(parts, "/")
}
func bv385Disk(t *testing.T, dir string) int64 {
	t.Helper()
	var n int64
	e := filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		st, e := d.Info()
		if e != nil {
			return e
		}
		n += st.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return n
}
func TestBacklogSnapshotBucket385(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	cldr, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	elf, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("src"); e != nil {
		t.Fatal(e)
	}
	a := map[string][]byte{"folder/a": cldr[1<<20 : 2<<20], "folder/b": elf[1<<20 : 2<<20], "folder/β space": cldr[2<<20 : 2<<20+4096], "empty": {}}
	for k, b := range a {
		if e = bv385Put(s, k, b); e != nil {
			t.Fatal(e)
		}
	}
	first := bv385Snapshot(t, s)
	b := map[string][]byte{"folder/b": elf[2<<20 : 3<<20], "folder/β space": a["folder/β space"], "empty": {}, "new": cldr[3<<20 : 4<<20]}
	if e = s.DeleteObject("src", "folder/a"); e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"folder/b", "new"} {
		if e = bv385Put(s, k, b[k]); e != nil {
			t.Fatal(e)
		}
	}
	second := bv385Snapshot(t, s)
	dir := t.TempDir()
	base, delta := filepath.Join(dir, "base"), filepath.Join(dir, "delta")
	f, e := os.Create(base)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.exportBundle(first, f, true); e != nil {
		t.Fatal(e)
	}
	f.Close()
	f, e = os.Create(delta)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.exportDelta(first, second, f, true); e != nil {
		t.Fatal(e)
	}
	f.Close()
	shaBefore := map[string][32]byte{}
	for _, p := range []string{base, delta} {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		shaBefore[p] = sha256.Sum256(b)
	}
	creds := Credentials{"owned-test-projection", "local-generated-test-key-only"}
	for _, x := range []struct {
		id      string
		want    map[string][]byte
		missing string
	}{{first, a, "new"}, {second, b, "folder/a"}} {
		srv, finish, e := OpenBundleSnapshotServer([]string{delta, base}, x.id, "view", creds, "us-east-1")
		if e != nil {
			t.Fatal(e)
		}
		scratch := srv.store.root
		ts := httptest.NewServer(srv)
		cfg := syncClientConfig{Endpoint: ts.URL, Creds: creds, Region: "us-east-1"}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		call := func(method, path string, body []byte, headers map[string]string) (int, []byte, map[string][]string) {
			t.Helper()
			r, b, e := cfg.signAndDo(ctx, method, path, body, headers)
			if e != nil {
				t.Fatal(e)
			}
			return r.StatusCode, b, r.Header
		}
		st, body, _ := call("GET", "/", nil, nil)
		var buckets listAllMyBucketsResult
		if e = xml.Unmarshal(body, &buckets); e != nil || st != 200 || len(buckets.Buckets) != 1 || buckets.Buckets[0].Name != "view" {
			t.Fatal(st, e, buckets)
		}
		var keys []string
		token := ""
		for {
			path := "/view?list-type=2&max-keys=1"
			if token != "" {
				path += "&continuation-token=" + url.QueryEscape(token)
			}
			st, body, _ = call("GET", path, nil, nil)
			var list listBucketResult
			if e = xml.Unmarshal(body, &list); e != nil || st != 200 || list.Name != "view" {
				t.Fatal(st, e, list)
			}
			for _, q := range list.Contents {
				keys = append(keys, q.Key)
				if int64(len(x.want[q.Key])) != q.Size {
					t.Fatal("list size")
				}
			}
			if !list.IsTruncated {
				break
			}
			token = list.NextContinuationToken
			if token == "" {
				t.Fatal("missing pagination token")
			}
		}
		var expect []string
		for k := range x.want {
			expect = append(expect, k)
		}
		slices.Sort(expect)
		if !slices.Equal(keys, expect) {
			t.Fatal("snapshot list", keys, expect)
		}
		st, body, _ = call("GET", "/view?list-type=2&delimiter=%2F", nil, nil)
		var lists listBucketResult
		if e = xml.Unmarshal(body, &lists); e != nil || st != 200 || len(lists.CommonPrefixes) != 1 || lists.CommonPrefixes[0].Prefix != "folder/" {
			t.Fatal(st, e, lists)
		}
		// Concurrent actual native authenticated GET/HEAD/range on exact pinned roots.
		var wg sync.WaitGroup
		errs := make(chan error, len(x.want))
		for k, want := range x.want {
			wg.Add(1)
			go func(k string, want []byte) {
				defer wg.Done()
				resp, got, e := cfg.signAndDo(ctx, "GET", bv385Path(k), nil, nil)
				if e != nil || resp.StatusCode != 200 || !bytes.Equal(got, want) {
					errs <- fmt.Errorf("get %s: %v", k, e)
					return
				}
				etag := resp.Header.Get("ETag")
				resp, _, e = cfg.signAndDo(ctx, "HEAD", bv385Path(k), nil, nil)
				if e != nil || resp.StatusCode != 200 || resp.Header.Get("Content-Length") != fmt.Sprint(len(want)) || resp.Header.Get("ETag") != etag {
					errs <- fmt.Errorf("head %s: %v", k, e)
					return
				}
				if len(want) >= 1000 {
					resp, got, e = cfg.signAndDo(ctx, "GET", bv385Path(k), nil, map[string]string{"Range": "bytes=100-999", "If-Match": etag})
					if e != nil || resp.StatusCode != 206 || !bytes.Equal(got, want[100:1000]) {
						errs <- fmt.Errorf("range %s: %v", k, e)
						return
					}
				}
			}(k, want)
		}
		wg.Wait()
		close(errs)
		for e := range errs {
			t.Fatal(e)
		}
		if st, _, _ = call("GET", bv385Path(x.missing), nil, nil); st != 404 {
			t.Fatal("other snapshot object exposed", st)
		}
		if st, _, _ = call("GET", "/src?list-type=2", nil, nil); st != 404 {
			t.Fatal("wrong alias", st)
		}
		if st, _, _ = call("PUT", bv385Path("new-write"), []byte("not applied"), nil); st != 403 {
			t.Fatal("write not refused", st)
		}
		if st, _, _ = call("DELETE", bv385Path("empty"), nil, nil); st != 403 {
			t.Fatal("delete not refused", st)
		}
		if st, _, _ = call("GET", "/_zeros3/v1/volume/list", nil, nil); st != 501 {
			t.Fatal("native extensions not isolated", st)
		}
		if st, body, _ = call("GET", bv385Path("empty"), nil, nil); st != 200 || len(body) != 0 {
			t.Fatal("read-only empty object", st)
		}
		t.Logf("snapshot=%s exact_projected_objects=%d scratch_physical=%d native_source_bundle_files=%d no_payload_restore=true", x.id, len(x.want), bv385Disk(t, scratch), len(srv.store.bundles.files))
		cancel()
		ts.Close()
		if e = finish(); e != nil {
			t.Fatal(e)
		}
		if e = finish(); e != nil {
			t.Fatal(e)
		}
		if _, e = os.Stat(scratch); !os.IsNotExist(e) {
			t.Fatal("scratch state retained", e)
		}
	}
	for p, want := range shaBefore {
		b, e := os.ReadFile(p)
		if e != nil || sha256.Sum256(b) != want {
			t.Fatal("native input changed", e)
		}
	}
	check, e := s.Verify(true)
	if e != nil || !check.OK() {
		t.Fatal(e, check.Issues)
	}
}
