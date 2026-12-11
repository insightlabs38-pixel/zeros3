package bodytest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type noticed struct {
	*Stream
	entered chan struct{}
	once    sync.Once
}

func (n *noticed) Read(p []byte) (int, error) {
	n.once.Do(func() { close(n.entered) })
	return n.Stream.Read(p)
}
func TestLocalTransportCancelsBlockedBody(t *testing.T) {
	for _, bridged := range []bool{false, true} {
		t.Run(fmt.Sprint(bridged), func(t *testing.T) {
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				w.WriteHeader(http.StatusNoContent)
			}))
			defer origin.Close()
			tr := &http.Transport{DisableKeepAlives: true}
			defer tr.CloseIdleConnections()
			client := &http.Client{Transport: tr}
			source := &blocked{in: make(chan struct{}), out: make(chan struct{})}
			defer func() {
				select {
				case <-source.out:
				default:
					close(source.out)
				}
			}()
			body := &noticed{Stream: NewStream(source, 0, 2*ScratchBytes), entered: make(chan struct{})}
			defer body.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if bridged {
				stop := context.AfterFunc(ctx, func() { body.Close() })
				defer stop()
			}
			req, e := http.NewRequestWithContext(ctx, http.MethodPut, origin.URL, body)
			if e != nil {
				t.Fatal(e)
			}
			req.ContentLength = 2 * ScratchBytes
			done := make(chan struct{})
			var got error
			go func() {
				resp, e := client.Do(req)
				if resp != nil {
					resp.Body.Close()
				}
				got = e
				close(done)
			}()
			wait(t, body.entered)
			wait(t, source.in)
			cancel()
			returned := true
			if !bridged {
				select {
				case <-done:
				case <-time.After(30 * time.Millisecond):
					returned = false
				}
				body.Close()
			}
			wait(t, done)
			t.Logf("bridge=%t returned_before_manual_close=%t", bridged, returned)
			if !errors.Is(got, context.Canceled) {
				t.Fatal("expected cancellation", got)
			}
			select {
			case <-body.Drained():
				t.Fatal("source released before ReadAt")
			default:
			}
			close(source.out)
			wait(t, body.Drained())
		})
	}
}
