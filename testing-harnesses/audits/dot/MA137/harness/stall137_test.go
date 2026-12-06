package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"testing"
	"time"
)

func TestMA137Backpressure(t *testing.T) {
	reader, writer, e := os.Pipe()
	if e != nil {
		t.Fatal(e)
	}
	defer reader.Close()
	defer writer.Close()
	size := 3 << 20
	payload := bytes.Repeat([]byte{64}, size)
	expected := sha256.Sum256(payload)
	w := newPackWriter(writer)
	type result struct {
		err      error
		digest   [32]byte
		retained int
	}
	done := make(chan result, 1)
	go func() {
		w.Write(payload)
		e := w.Flush()
		out := result{e, w.Sum(), len(w.free) + 1}
		w.close()
		writer.Close()
		done <- out
	}()
	// Consume a positive prefix, but do not drain the pipe until we have
	// observed that producer completion requires continued consumer progress.
	first := make([]byte, 16<<10)
	if _, e := io.ReadFull(reader, first); e != nil || !bytes.Equal(first, payload[:len(first)]) {
		t.Fatal("pipe prefix", e)
	}
	select {
	case <-done:
		t.Fatal("3 MiB completed before pipe drain")
	default:
	}
	hash := sha256.New()
	hash.Write(first)
	n, e := io.Copy(hash, reader)
	if e != nil || n != int64(size-len(first)) || !bytes.Equal(hash.Sum(nil), expected[:]) {
		t.Fatal("pipe stream", n, e)
	}
	select {
	case x := <-done:
		if x.err != nil || x.digest != expected || x.retained > packWriteBufs {
			t.Fatal("pipeline completion", x.err, x.retained)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("writer not released")
	}
}
