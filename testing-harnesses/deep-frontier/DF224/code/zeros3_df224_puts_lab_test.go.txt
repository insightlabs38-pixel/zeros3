//go:build df224puts

package main

// DF224 lab: PUTs of this build against the pin's, by the same driver; this file names nothing new, so it is copied to the
// pin's tree as it is. go test -tags df224puts -run '^TestDF224LabPuts$' -count=1 -v .

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// PUTs through a server: this build against itself and against the pin, by the same driver (copy this test to the pin's
// tree; it names nothing new). DF224_PUTS=n.
func TestDF224LabPuts(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	srv := NewServer(s, Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}, "us-east-1")
	ts := httptest.NewServer(srv)
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Region: "us-east-1", Creds: Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}}
	if resp, _, err := cfg.signAndDo(context.Background(), "PUT", "/b", nil, nil); err != nil || resp.StatusCode != 200 {
		t.Fatal(err)
	}
	body := bytes.Repeat([]byte("y"), 1024)
	n := 4000
	var wg sync.WaitGroup
	t0 := time.Now()
	for w := range 8 {
		wg.Go(func() {
			for i := w; i < n; i += 8 {
				resp, _, err := cfg.signAndDo(context.Background(), "PUT", fmt.Sprintf("/b/k%05d", i), body, nil)
				if err != nil || resp.StatusCode != 200 {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Wait()
	fmt.Printf("puts %d in %.1f ms\n", n, float64(time.Since(t0).Microseconds())/1000)
}
