package main

import (
	"net/http"
	"testing"
	"time"
)

type lr20SlowSink struct {
	lr20Sink
	writes int
}

func (w *lr20SlowSink) Write(p []byte) (int, error) {
	w.writes++
	// Enforce actual backpressure with the slice still live in Write,
	// including enough time to run the producer on a different thread.
	time.Sleep(80 * time.Microsecond)
	return w.lr20Sink.Write(p)
}
func TestLR20SlowSignedOwner(t *testing.T) {
	c := lr20Cases[len(lr20Cases)-1]
	s, server, signer, p := lr20Server(t, c)
	request, want, status := lr20Request(t, c, "http://127.0.0.1", signer, p)
	request.RequestURI = request.URL.RequestURI()
	before := s.rep.reads.Load()
	sink := &lr20SlowSink{lr20Sink: lr20Sink{check: lr20Check{want: want}}}
	server.ServeHTTP(sink, request)
	if sink.status != http.StatusOK || sink.status != status || sink.writes < 100 || sink.check.bad || sink.check.at != len(want) || s.rep.reads.Load() != before+1 {
		t.Fatalf("slow signed stream: status=%d writes=%d verified=%d of %d", sink.status, sink.writes, sink.check.at, len(want))
	}
}
