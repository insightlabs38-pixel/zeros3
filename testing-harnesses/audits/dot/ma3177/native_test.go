package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"testing"
)

func TestMA3177ConcurrentRetainedVersions(t *testing.T) {
	srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
	defer closeFn()
	const key = "audit/concurrent-versions"
	for i := 0; i < 130; i++ {
		_, e := srv.store.PutObject("b", key, genRandomBytes(int64(9102+i), 1024+i), "text/plain", map[string]string{"ordinal": fmt.Sprint(i)})
		mustOK(t, e)
	}
	history, _, e := srv.store.ListVersions("b", key)
	mustOK(t, e)
	if len(history) != 129 {
		t.Fatal("retained version fixture incomplete")
	}
	mustOK(t, srv.store.nsConsolidate(true))
	read := func(id string) ([]byte, error) {
		q := url.Values{"bucket": {"b"}, "key": {key}, "retained-version": {id}}
		resp, b, e := cfg.signAndDo(context.Background(), http.MethodGet, zeros3SyncObjectPath+"?"+q.Encode(), nil, nil)
		if e == nil && resp.StatusCode != 200 {
			e = fmt.Errorf("retained read status %d", resp.StatusCode)
		}
		return b, e
	}
	versions := []int{0, 1, 32, 65, 128}
	originals := make([][]byte, len(versions))
	for i, n := range versions {
		originals[i], e = read(history[n].versionID)
		mustOK(t, e)
	}
	var group sync.WaitGroup
	start := make(chan struct{})
	results := make(chan error, 7)
	for w := 0; w < 6; w++ {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			for j := 0; j < 8; j++ {
				for i, n := range versions {
					got, e := read(history[n].versionID)
					if e != nil || !bytes.Equal(got, originals[i]) {
						results <- fmt.Errorf("historical descriptor changed for %d: %v", n, e)
						return
					}
				}
			}
		}()
	}
	group.Add(1)
	last := []byte("new visible body, old versions remain pinned")
	go func() {
		defer group.Done()
		<-start
		for i := 0; i < 12; i++ {
			body := genRandomBytes(int64(8117+i), 2048+i)
			if i == 11 {
				body = last
			}
			_, err := srv.store.PutObject("b", key, body, "text/plain", nil)
			if err == nil && i%3 == 0 {
				err = srv.store.nsConsolidate(true)
			}
			if err != nil {
				results <- err
				return
			}
		}
	}()
	close(start)
	group.Wait()
	close(results)
	for err := range results {
		mustOK(t, err)
	}
	_, current, err := srv.store.GetObject("b", key)
	mustOK(t, err)
	if !bytes.Equal(current, last) {
		t.Fatal("new current body differs")
	}
	t.Log("MA3177 exact retained signed replies=240 same_key_writes=12 consolidations=4")
}
