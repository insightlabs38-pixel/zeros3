package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func ok4544(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

func TestMA4544VerifiedColdIndexWork(t *testing.T) {
	p, e := os.MkdirTemp(os.Getenv("MA4544_ROOT"), "offload-index-lab-")
	ok4544(t, e)
	defer os.RemoveAll(p)
	s, e := OpenStore(p)
	ok4544(t, e)
	defer s.Close()
	build, e := s.newPackBuilder(tierHot, nil, 800)
	ok4544(t, e)
	defer build.Abort()
	for i := 0; i < 768; i++ {
		data := make([]byte, 64<<10)
		for j := range data {
			data[j] = byte(j*61 + j/11 + i*3)
		}
		binary.LittleEndian.PutUint32(data[:4], uint32(i))
		build.addEncoded(sha256.Sum256(data), len(data), data, packCodecRaw)
	}
	path, entries, e := build.Finish()
	ok4544(t, e)
	defer os.Remove(path)
	f, e := os.Open(path)
	ok4544(t, e)
	defer f.Close()
	st, e := f.Stat()
	ok4544(t, e)
	wire, e := buildRemoteReadIndex(f, st.Size(), hex.EncodeToString(build.sum[:]), 0)
	ok4544(t, e)
	want, e := parseRemoteReadIndex(wire)
	ok4544(t, e)
	if len(want.entries) != len(entries) || len(wire) < 100_000 {
		t.Fatal("not a real large index", len(want.entries), len(wire), len(entries))
	}
	var head [packHeaderSize]byte
	_, e = f.ReadAt(head[:], 0)
	ok4544(t, e)
	through := filepath.Join(p, "validated.stub")
	b := &remoteBody{side: remoteSidecar{ReadIndexBytes: int64(len(wire)), ReadIndexSHA256: fmt.Sprintf("%x", sha256.Sum256(wire))}}
	ok4544(t, os.WriteFile(through, append(head[:], wire...), 0600))
	c := &remoteReadIndexes
	var loads atomic.Int64
	const n = 24
	for _, delayed := range []bool{false, true} {
		reset := func() {
			c.Lock()
			k := remoteReadIndexKey{path: through, sha: b.side.ReadIndexSHA256}
			if r := c.m[k]; r != nil {
				c.used -= r.bytes
				delete(c.m, k)
			}
			keep := c.order[:0]
			for _, x := range c.order {
				if x != k {
					keep = append(keep, x)
				}
			}
			clear(c.order[len(keep):])
			c.order = keep
			c.Unlock()
		}
		reset()
		defer reset()
		loads.Store(0)
		ma4544Observed = func(remoteReadIndexKey) {
			loads.Add(1)
			if delayed {
				time.Sleep(4 * time.Millisecond)
			}
		}
		start := make(chan struct{})
		errc := make(chan error, n)
		var g sync.WaitGroup
		for i := 0; i < n; i++ {
			g.Add(1)
			go func() {
				defer g.Done()
				<-start
				got := b.readIndex(through)
				if got == nil || got.bytes != want.bytes || !reflect.DeepEqual(got.entries, want.entries) {
					errc <- fmt.Errorf("verified index differs")
				}
			}()
		}
		close(start)
		g.Wait()
		close(errc)
		for e := range errc {
			ok4544(t, e)
		}
		before := loads.Load()
		if got := b.readIndex(through); got == nil || loads.Load() != before || before < 1 || before > n {
			t.Fatal("cold/warm count", before, loads.Load())
		}
		ma4544Observed = nil
		entryBytes := reflect.TypeFor[remoteReadEntry]().Size() * uintptr(cap(want.entries))
		t.Logf("MA4544 delayed=%t pack_records=%d wire=%d entry_slice=%d cold_loads=%d source_bytes=%d", delayed, len(entries), len(wire), entryBytes, before, before*int64(len(wire)))
	}
}
