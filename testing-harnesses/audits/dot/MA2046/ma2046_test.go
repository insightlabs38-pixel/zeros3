package main

import (
	"fmt"
	"os"
	"sync"
	"testing"
)

func TestMA2046ColdStoresIndependentAndPrimaryShared(t *testing.T) {
	root := os.Getenv("MA2046_EXT4")
	if root == "" {
		t.Fatal("explicit scratch required")
	}
	previous := remoteDiskCacheBytes
	defer func() { remoteDiskCacheBytes = previous }()
	r := newDF22Remote(t)
	var dirs []string
	var payload []map[string][]byte
	remoteDiskCacheBytes = 0
	for i := range 2 {
		d, p := auditExt4Setup(t, r, fmt.Sprintf("gate-root-%d", i), 8, 0, root)
		dirs = append(dirs, d)
		payload = append(payload, p)
		closeRemoteStore(d)
	}
	remoteDiskCacheBytes = 4 << 20
	var prior [2]*remoteStore
	for wave := range 2 {
		var wg sync.WaitGroup
		start := make(chan struct{})
		var stores [2][16]*remoteStore
		errors := make(chan error, 32)
		for i, d := range dirs {
			for j := range 16 {
				wg.Go(func() {
					<-start
					v, e := remoteStoreFor(d)
					if e != nil {
						errors <- e
						return
					}
					stores[i][j] = v
				})
			}
		}
		close(start)
		wg.Wait()
		close(errors)
		for e := range errors {
			t.Fatal(e)
		}
		for i, d := range dirs {
			current := stores[i][0]
			if current == nil || current.disk == nil || current == prior[i] {
				t.Fatal("lost new cold store")
			}
			for _, v := range stores[i] {
				if v != current {
					t.Fatal("one root returned different live clients")
				}
			}
			if i > 0 && current == stores[0][0] {
				t.Fatal("different roots share client")
			}
			s, e := OpenStore(d)
			if e != nil {
				t.Fatal(e)
			}
			df22ReadAll(t, s, payload[i])
			df80Idle(t, current)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			closeRemoteStore(d)
			current.disk.mu.Lock()
			closed := current.disk.closed
			current.disk.mu.Unlock()
			if !closed {
				t.Fatal("discarded disk handle cache still open")
			}
			prior[i] = current
		}
		t.Logf("MA2046 cold wave %d: two distinct live roots, one client each, exact signed reads", wave)
	}
}
