//go:build ignore

// relay LISTEN TARGET CONTROL MBIT MS: DF178's relay with a delay of MS each way. At most MBIT each way (0: no limit); counts. CONTROL
// answers GET /reset and GET /count with bytes down, bytes up and connections.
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
var delay time.Duration

func (p *pipe) copy(dst, src net.Conn, limit bool) {
	defer src.Close()
	type part struct {
		b   []byte
		due time.Time
	}
	way := make(chan part, 4096)
	defer close(way)
	go func() {
		defer dst.Close()
		for p := range way {
			time.Sleep(time.Until(p.due))
			if _, err := dst.Write(p.b); err != nil {
				src.Close()
				for range way {
				}
				return
			}
		}
	}()
	for {
		b := make([]byte, 16<<10)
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
			way <- part{b[:n], time.Now().Add(delay)}
		}
		if err != nil {
			return
		}
	}
}

func main() {
	mbit, _ := strconv.ParseFloat(os.Args[4], 64)
	ms, _ := strconv.Atoi(os.Args[5])
	delay = time.Duration(ms) * time.Millisecond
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
