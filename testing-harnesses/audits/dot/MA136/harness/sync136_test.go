package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"runtime"
	"testing"
)

func TestMA136ManyPartialFlushes(t *testing.T) {
	f, e := os.CreateTemp(t.TempDir(), "periodic*")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	w := newPackWriter(f)
	defer w.close()
	src := bytes.Repeat([]byte{41}, packWriteBufBytes-7)
	truth := sha256.New()
	for i := int64(0); i < packEarlySyncBytes/int64(len(src))+1; i++ {
		truth.Write(src)
		w.Write(src)
		if err := w.Flush(); err != nil {
			t.Fatal(err)
		}
	}
	got := w.Sum()
	if !bytes.Equal(got[:], truth.Sum(nil)) {
		t.Fatal("partial write history not hashed")
	}
	if runtime.GOMAXPROCS(0) > 1 && !ingestAblate.syncWrite && !ingestAblate.noEarlySync && (!w.async || w.syncMark < packEarlySyncBytes) {
		t.Fatal("early-sync progress lost on repeated partial flushes", w.async, w.syncMark)
	}
}
