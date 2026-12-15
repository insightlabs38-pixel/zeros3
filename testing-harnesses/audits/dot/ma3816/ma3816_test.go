package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

var ma3816Mode int

func TestMA3816RemoteIndexLRU(t *testing.T) {
	defer func() { ma3816Mode = 0 }()
	body := make([]byte, remoteReadIndexHeader+remoteReadIndexEntry+2*sha256.Size)
	copy(body, remoteReadIndexMagic)
	body[4] = remoteReadIndexVersion
	body[5] = remoteRawBlockLog
	binary.LittleEndian.PutUint32(body[8:12], 1)
	binary.LittleEndian.PutUint64(body[remoteReadIndexHeader:], packHeaderSize)
	body[remoteReadIndexHeader+8] = remoteReadRaw
	binary.LittleEndian.PutUint32(body[remoteReadIndexHeader+12:], 2*sha256.Size)
	for i := remoteReadIndexHeader + remoteReadIndexEntry; i < len(body); i++ {
		body[i] = byte(i)
	}
	sha := fmt.Sprintf("%x", sha256.Sum256(body))
	b := &remoteBody{side: remoteSidecar{ReadIndexBytes: int64(len(body)), ReadIndexSHA256: sha}}
	c := &remoteReadIndexes
	for _, count := range []int{32, 1024} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			dir := t.TempDir()
			paths := make([]string, count)
			orig := make([]remoteReadIndexKey, count)
			in := append(make([]byte, packHeaderSize), body...)
			for i := range paths {
				path := filepath.Join(dir, fmt.Sprintf("stub-%d", i))
				paths[i] = path
				mustOK(t, os.WriteFile(path, in, 0600))
				orig[i] = remoteReadIndexKey{path, sha}
				if ix := b.readIndex(path); ix == nil {
					t.Fatal("cold stub didn't verify")
				}
			}
			defer func() {
				c.Lock()
				for _, k := range orig {
					if ix := c.m[k]; ix != nil {
						c.used -= ix.bytes
						delete(c.m, k)
					}
				}
				c.order = slices.DeleteFunc(c.order, func(k remoteReadIndexKey) bool { return filepath.Dir(k.path) == dir })
				c.Unlock()
			}()
			c.Lock()
			prefix := slices.Clone(c.order[:len(c.order)-count])
			c.Unlock()
			reset := func() {
				c.Lock()
				c.order = append(c.order[:0], prefix...)
				c.order = append(c.order, orig...)
				c.Unlock()
			}
			read := func(id int) bool {
				x := b.readIndex(paths[id])
				if x == nil {
					return false
				}
				q, ok := x.find(packHeaderSize)
				return ok && q.kind == remoteReadRaw && bytes.Equal(q.data, body[remoteReadIndexHeader+remoteReadIndexEntry:])
			}
			for _, shape := range []string{"mru", "alternating-tail", "uniform", "bursts"} {
				steps := 4096
				if testRace {
					steps = 512
				}
				trace := make([]int, steps)
				seq := uint64(0xda50 + count)
				for i := range trace {
					seq = seq*2862933555777941757 + 3037000493
					switch shape {
					case "mru":
						trace[i] = count - 1
					case "alternating-tail":
						trace[i] = count - 1 - i%2
					case "uniform":
						trace[i] = int(seq>>32) % count
					default:
						trace[i] = (i / 31 * 591311) % count
					}
				}
				order := slices.Clone(orig)
				for _, i := range trace {
					key := orig[i]
					j := slices.Index(order, key)
					order = append(slices.Delete(order, j, j+1), key)
				}
				rounds := 5
				if testRace {
					rounds = 1
				}
				for j := range rounds {
					for i := range 3 {
						mode := (j + i) % 3
						ma3816Mode = mode
						reset()
						start := time.Now()
						for _, i := range trace {
							if !read(i) {
								t.Fatal("cached stub payload changed")
							}
						}
						elapsed := time.Since(start).Nanoseconds()
						c.Lock()
						same := slices.Equal(c.order[len(prefix):], order)
						c.Unlock()
						if !same {
							t.Fatal("LRU order changed")
						}
						t.Logf("MA3816 price n=%d shape=%s mode=%d round=%d ops=%d ns=%d", count, shape, mode, j, steps, elapsed)
					}
				}
			}
			ma3816Mode = 1
			var wg sync.WaitGroup
			for range 8 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for range 128 {
						if !read(count - 1) {
							t.Error("concurrent exact hit changed")
						}
					}
				}()
			}
			wg.Wait()
			t.Logf("MA3816 exact: %d verified stubs, ordered profiles and concurrent immutable hits", count)
		})
	}
}
