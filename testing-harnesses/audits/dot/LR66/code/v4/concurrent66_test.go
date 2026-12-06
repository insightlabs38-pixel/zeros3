package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestLR66ConcurrentSigned(t *testing.T) {
	root := os.Getenv("LR66_STORE")
	if root == "" {
		t.Skip("set LR66_STORE")
	}
	raw, e := os.ReadFile(filepath.Join(root, "index.json"))
	if e != nil {
		t.Fatal(e)
	}
	var all []item66
	if e = json.Unmarshal(raw, &all); e != nil {
		t.Fatal(e)
	}
	var choice item66
	for _, it := range all {
		if it.Bytes > choice.Bytes {
			choice = it
		}
	}
	d, e := os.ReadFile(filepath.Join(root, "expected", choice.Key))
	if e != nil || choice.Bytes != len(d) {
		t.Fatal(e)
	}
	s, e := OpenStore(filepath.Join(root, "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	serv := httptest.NewServer(NewServer(s, creds, defaultRegion))
	defer serv.Close()
	client := serv.Client()
	client.Timeout = 30 * time.Second
	sum := sha256.Sum256(nil)
	empty := hex.EncodeToString(sum[:])
	read := func(lo, hi int) error {
		r, e := http.NewRequest(http.MethodGet, serv.URL+"/lr66/"+choice.Key, nil)
		if e != nil {
			return e
		}
		r.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, hi))
		if e = signSigV4Request(r, creds, defaultRegion, empty, time.Now()); e != nil {
			return e
		}
		resp, e := client.Do(r)
		if e != nil {
			return e
		}
		b, e := io.ReadAll(resp.Body)
		resp.Body.Close()
		h := fmt.Sprintf("bytes %d-%d/%d", lo, hi, len(d))
		if e != nil || resp.StatusCode != http.StatusPartialContent || resp.Header.Get("Content-Range") != h || !bytes.Equal(b, d[lo:hi+1]) {
			return fmt.Errorf("concurrent range [%d:%d] status=%d header=%s err=%v", lo, hi, resp.StatusCode, resp.Header.Get("Content-Range"), e)
		}
		return nil
	}
	const clients = 8
	for i := range 28 {
		frame := choice.Starts[(i*19)%len(choice.Starts)]
		errs := make([]error, clients)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for j := range clients {
			wg.Add(1)
			go func(j int) {
				defer wg.Done()
				<-start
				lo := min(len(d)-1, frame+17*j)
				hi := min(len(d)-1, lo+65535-(j%3)*4096)
				errs[j] = read(lo, hi)
			}(j)
		}
		close(start)
		wg.Wait()
		for _, e := range errs {
			if e != nil {
				t.Fatal(e)
			}
		}
	}
	st := s.xdprogs.stats()
	if st.Bytes > st.Budget || st.Hits+st.Misses == 0 || lr66AltN.Load() == 0 {
		t.Fatalf("concurrent compact path not exercised: %+v alt=%d", st, lr66AltN.Load())
	}
	t.Logf("concurrent66\t%d signed reads\t%d hits\t%d misses\t%d waits\t%d alternate builds", 28*clients, st.Hits, st.Misses, st.Waits, lr66AltN.Load())
}
