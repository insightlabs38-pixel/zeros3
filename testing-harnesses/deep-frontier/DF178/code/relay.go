//go:build ignore

// relay LISTEN TARGET CONTROL MBIT: passes connections on at no more than MBIT each way (0: no limit) and counts. CONTROL answers
// GET /reset?cut=N (after N bytes to the client all connections break and new ones are refused; 0: never) and GET /count.
package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

type pipe struct {
	n    atomic.Int64
	mu   sync.Mutex
	next time.Time
	rate float64 // bytes per second
}

var down, up pipe
var cut, conns atomic.Int64

func (p *pipe) copy(dst, src net.Conn, limit bool) {
	defer dst.Close()
	defer src.Close()
	b := make([]byte, 64<<10)
	for {
		n, err := src.Read(b)
		if n > 0 {
			if total := p.n.Add(int64(n)); limit && cut.Load() > 0 && total > cut.Load() {
				return
			}
			if p.rate > 0 {
				p.mu.Lock()
				now := time.Now()
				if p.next.Before(now.Add(-2 * time.Millisecond)) {
					p.next = now.Add(-2 * time.Millisecond)
				}
				p.next = p.next.Add(time.Duration(float64(n) / p.rate * 1e9))
				d := p.next.Sub(now)
				p.mu.Unlock()
				if d > 500*time.Microsecond {
					time.Sleep(d)
				}
			}
			if _, err := dst.Write(b[:n]); err != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

func main() {
	mbit, _ := strconv.ParseFloat(os.Args[4], 64)
	down.rate, up.rate = mbit*1e6/8, mbit*1e6/8
	go http.ListenAndServe(os.Args[3], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/reset" {
			c, _ := strconv.ParseInt(r.URL.Query().Get("cut"), 10, 64)
			cut.Store(c)
			down.n.Store(0)
			up.n.Store(0)
			conns.Store(0)
		}
		fmt.Fprint(w, down.n.Load(), " ", up.n.Load(), " ", conns.Load())
	}))
	l, err := net.Listen("tcp", os.Args[1])
	if err != nil {
		panic(err)
	}
	for {
		c, err := l.Accept()
		if err != nil {
			panic(err)
		}
		if cut.Load() > 0 && down.n.Load() > cut.Load() {
			c.Close()
			continue
		}
		conns.Add(1)
		s, err := net.Dial("tcp", os.Args[2])
		if err != nil {
			c.Close()
			continue
		}
		go down.copy(c, s, true)
		go up.copy(s, c, false)
	}
}

