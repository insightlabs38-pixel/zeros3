package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"
)

func TestMA3173RetainedPointCut(t *testing.T) {
	srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
	defer closeFn()
	const key = "Audit/retained-object"
	var versions []*objectEntry
	for i := 0; i < 97; i++ {
		obj, err := srv.store.PutObject("b", key, genRandomBytes(int64(8609+i), 1173+i), "application/octet-stream", map[string]string{"version": fmt.Sprint(i)})
		mustOK(t, err)
		versions = append(versions, obj)
	}
	history, _, err := srv.store.ListVersions("b", key)
	mustOK(t, err)
	if len(history) != len(versions)-1 || history[45].manifestUUID != versions[45].manifestUUID {
		t.Fatal("historical fixture identity changed")
	}
	retainedID := history[45].versionID

	mustOK(t, srv.store.nsConsolidate(true))
	type reply struct {
		code int
		b    []byte
		err  error
	}
	read := func(bucket, version string) reply {
		q := url.Values{"bucket": {bucket}, "key": {key}, "retained-version": {version}}
		resp, b, err := cfg.signAndDo(context.Background(), http.MethodGet, zeros3SyncObjectPath+"?"+q.Encode(), nil, nil)
		if err != nil {
			return reply{err: err}
		}
		return reply{code: resp.StatusCode, b: b}
	}
	defer func() { ma3173PinRead.Store(false) }()
	for _, pin := range []bool{false, true} {
		ma3173PinRead.Store(false)
		reference := read("b", retainedID)
		mustOK(t, reference.err)
		if reference.code != 200 {
			t.Fatal("historical control unavailable", reference.code, string(reference.b))
		}
		var desc syncObjectDescriptor
		mustOK(t, json.Unmarshal(reference.b, &desc))
		if desc.ETag != versions[45].etag || desc.Size != versions[45].size {
			t.Fatal("wrong historical version")
		}
		ma3173PinRead.Store(pin)
		ready, resume := make(chan struct{}), make(chan struct{})
		var once sync.Once
		ma3173BeforeRead = func(s *Store) {
			once.Do(func() { close(ready); <-resume })
		}
		result := make(chan reply, 1)
		go func() { result <- read("b", retainedID) }()
		select {
		case <-ready:
		case <-time.After(4 * time.Second):
			close(resume)
			<-result
			ma3173BeforeRead = nil
			t.Fatal("persisted lookup was not exercised")
		}
		gotLock := srv.store.mu.TryLock()
		if gotLock {
			srv.store.mu.Unlock()
		}
		if gotLock != pin {
			close(resume)
			<-result
			ma3173BeforeRead = nil
			t.Fatal("wrong lookup lock placement", pin, gotLock)
		}
		if pin {
			writeDone := make(chan error, 1)
			go func() {
				_, e := srv.store.PutObject("b", key, []byte("new version while old body is pinned"), "text/plain", nil)
				if e == nil {
					e = srv.store.nsConsolidate(true)
				}
				writeDone <- e
			}()
			select {
			case err := <-writeDone:
				if err != nil {
					close(resume)
					<-result
					ma3173BeforeRead = nil
					t.Fatal(err)
				}
			case <-time.After(4 * time.Second):
				close(resume)
				<-result
				<-writeDone
				ma3173BeforeRead = nil
				t.Fatal("writer or generation retirement blocked")
			}
		}
		close(resume)
		got := <-result
		ma3173BeforeRead = nil
		mustOK(t, got.err)
		if got.code != reference.code || !bytes.Equal(got.b, reference.b) {
			t.Fatal("signed historical reply changed", pin, got.code)
		}
		missing := read("b", newUUIDv7())
		mustOK(t, missing.err)
		absent := read("absent", retainedID)
		mustOK(t, absent.err)
		if missing.code != 404 || !bytes.Contains(missing.b, []byte("NoSuchVersion")) || absent.code != 404 || !bytes.Contains(absent.b, []byte("NoSuchBucket")) {
			t.Fatal("absent lookup changed")
		}
		t.Logf("MA3173 exact signed historic snapshot pin=%t lock_free=%t", pin, gotLock)
	}
}
