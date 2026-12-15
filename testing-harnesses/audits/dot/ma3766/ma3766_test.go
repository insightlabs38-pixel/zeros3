package main

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

type ma3766Root struct {
	p   *repRoot
	sig repFileSignature
}

func TestMA3766Concurrent(t *testing.T) {
	const n = 32
	const rounds = 1024
	c := newRepReadCache(96 << 10)
	var state [n]atomic.Pointer[ma3766Root]
	var wrong atomic.Bool
	var hits atomic.Int64
	name := func(i int) string { return fmt.Sprintf("root-%04d", i) }
	newRoot := func(i, j int) *ma3766Root {
		return &ma3766Root{&repRoot{ManifestUUID: name(i)}, repFileSignature{ino: uint64(1 + i + n*j), mtime: int64(j)}}
	}
	for i := range state {
		q := newRoot(i, 0)
		c.putRoot(q.p, 0, q.sig)
		state[i].Store(q)
	}
	start, stop := make(chan struct{}), make(chan struct{})
	var readers, writers sync.WaitGroup
	changed, observed := make(chan struct{}), make(chan struct{})
	var once sync.Once
	for k := 0; k < 6; k++ {
		k := k
		readers.Go(func() {
			<-start
			for seq := k; ; seq++ {
				select {
				case <-changed:
					once.Do(func() {
						q := state[4].Load()
						if p := c.getRoot(q.p.ManifestUUID, q.sig); p != nil && p != q.p {
							wrong.Store(true)
						}
						close(observed)
					})
				default:
				}
				select {
				case <-stop:
					return
				default:
				}
				i := (seq*17 + (seq >> 4)) % n
				q := state[i].Load()
				if p := c.getRoot(q.p.ManifestUUID, q.sig); p != nil {
					hits.Add(1)
					if p != q.p {
						wrong.Store(true)
					}
				}
				if seq&127 == 0 {
					runtime.Gosched()
				}
			}
		})
	}
	for lane := 0; lane < 4; lane++ {
		lane := lane
		writers.Go(func() {
			<-start
			for j := 1; j <= rounds; j++ {
				i := lane + j%8*4
				q := newRoot(i, j)
				if j%3 == 0 {
					c.dropRoot(q.p.ManifestUUID)
				}
				c.putRoot(q.p, 0, q.sig)
				state[i].Store(q)
				if lane == 0 && j == 1 {
					close(changed)
					<-observed
				}
			}
		})
	}
	for lane := 0; lane < 2; lane++ {
		lane := lane
		writers.Go(func() {
			<-start
			for j := 0; j < rounds; j++ {
				key := fmt.Sprintf("pressure-%d-%03d", lane, j%112)
				c.putRoot(&repRoot{ManifestUUID: key}, 0, repFileSignature{ino: uint64(j + 1)})
				if j&7 == 0 {
					c.dropRoot(key)
				}
			}
		})
	}
	close(start)
	writers.Wait()
	close(stop)
	readers.Wait()
	if wrong.Load() || hits.Load() == 0 {
		t.Fatal("stale incarnation or inactive concurrent read control")
	}
	for i := range state {
		q := state[i].Load()
		c.putRoot(q.p, 0, q.sig)
	}
	for i := range state {
		q := state[i].Load()
		if c.getRoot(q.p.ManifestUUID, q.sig) != q.p {
			t.Fatal("latest root unavailable after quiescence")
		}
	}
	var charged int64
	activeTickets := make(map[string]int)
	for k, x := range c.roots {
		if k == "" {
			t.Fatal("root-key identity changed")
		}
		charged += x.cost
	}
	for _, k := range c.order {
		if x, ok := c.roots[k.uuid]; ok && x.ticket == binary.LittleEndian.Uint64(k.id[:8]) {
			activeTickets[k.uuid]++
		}
	}
	for k := range c.roots {
		if activeTickets[k] != 1 {
			t.Fatal("live root did not have one exact order ticket")
		}
	}
	if charged != c.cost || charged > c.max || len(c.order) > 2*len(c.roots)+256 {
		t.Fatal("accounting or bounded retired ticket witness differed")
	}
	t.Logf("MA3766 exact: %d concurrent exact hits, %d live roots, %d retained tickets", hits.Load(), len(c.roots), len(c.order))
}
