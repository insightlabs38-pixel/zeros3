package main

import (
	"reflect"
	"sync"
	"testing"
)

func TestBacklogRemote262Concurrent(t *testing.T) {
	remoteReadIndexes.Lock()
	oldM, oldOrder, oldUsed := remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used
	remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	remoteReadIndexes.Unlock()
	oldLimit := remoteReadIndexCacheBytes
	defer func() {
		remoteReadIndexCacheBytes = oldLimit
		remoteReadIndexes.Lock()
		defer remoteReadIndexes.Unlock()
		remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = oldM, oldOrder, oldUsed
	}()
	f := remote262Fixtures(t, 64)
	var total int64
	for _, x := range f {
		total += x.idx.bytes
	}
	remoteReadIndexCacheBytes = total / 4
	remoteReadIndexes.Lock()
	remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	remoteReadIndexes.Unlock()
	var wg sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 1024 {
				x := f[(i/8+worker*13)%len(f)]
				got := x.body.readIndex(x.key.path)
				if got == nil || !reflect.DeepEqual(got, x.idx) {
					t.Errorf("exact native cache data worker=%d", worker)
					return
				}
			}
		}()
	}
	wg.Wait()
	remoteReadIndexes.Lock()
	defer remoteReadIndexes.Unlock()
	seen := map[remoteReadIndexKey]bool{}
	var used int64
	for _, k := range remoteReadIndexes.order {
		if seen[k] || remoteReadIndexes.m[k] == nil {
			t.Fatal("native LRU order membership")
		}
		seen[k] = true
		used += remoteReadIndexes.m[k].bytes
	}
	if len(seen) != len(remoteReadIndexes.m) || used != remoteReadIndexes.used || used > remoteReadIndexCacheBytes && len(seen) > 1 {
		t.Fatal("native LRU final accounting")
	}
}
