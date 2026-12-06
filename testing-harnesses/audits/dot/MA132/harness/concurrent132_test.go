package main

import (
	"bytes"
	"sync"
	"testing"
)

func TestMA132Concurrent(t *testing.T) {
	dir := t.TempDir()
	c := openRemoteDiskCache(dir, 64<<20, &remoteStats{})
	name := remoteDiskName("fixture", "bundle", "identity")
	page := int(remotePageBytes)
	input := func(i int) []byte { return bytes.Repeat([]byte{byte(i), byte(i * 17)}, page/2-i%3) }
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 16 {
				i := 16*w + j
				data := input(i)
				c.put(name, int64(i), data)
				got, ok := c.get(name, int64(i), len(data))
				if !ok || !bytes.Equal(got, data) {
					t.Errorf("cache slot %d did not preserve distinct writer data", i)
				}
			}
		}()
	}
	wg.Wait()
	c.close()
	fresh := openRemoteDiskCache(dir, 64<<20, &remoteStats{})
	defer fresh.close()
	for i := range 128 {
		data := input(i)
		got, ok := fresh.get(name, int64(i), len(data))
		if !ok || !bytes.Equal(got, data) {
			t.Fatal("reopen", i, ok)
		}
	}
}
