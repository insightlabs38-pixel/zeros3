// relay forwards TCP with a one-way delay and a shared rate limit per direction: relay LISTEN TARGET RTT_MS MBIT
package main

import (
	"io"
	"net"
	"os"
	"strconv"
	"sync"
	"time"
)

type pipe struct { // one direction of the link, shared by all connections
	mu   sync.Mutex
	free time.Time
	nsPB float64
}

func (p *pipe) slot(n int) time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()
	if now := time.Now(); p.free.Before(now) {
		p.free = now
	}
	p.free = p.free.Add(time.Duration(float64(n) * p.nsPB))
	return p.free
}

func forward(dst, src net.Conn, p *pipe, delay time.Duration) {
	type part struct {
		b  []byte
		at time.Time
	}
	ch := make(chan part, 4096)
	go func() {
		defer close(ch)
		for {
			b := make([]byte, 16<<10)
			n, err := src.Read(b)
			if n > 0 {
				at := p.slot(n)
				time.Sleep(time.Until(at.Add(-20 * time.Millisecond))) // a queue of 20 ms, then the sender waits
				ch <- part{b[:n], at.Add(delay)}
			}
			if err != nil {
				return
			}
		}
	}()
	for x := range ch {
		time.Sleep(time.Until(x.at))
		if _, err := dst.Write(x.b); err != nil {
			io.Copy(io.Discard, src)
			break
		}
	}
	dst.(*net.TCPConn).CloseWrite()
}

func main() {
	rtt, _ := strconv.ParseFloat(os.Args[3], 64)
	mbit, _ := strconv.ParseFloat(os.Args[4], 64)
	l, err := net.Listen("tcp", os.Args[1])
	if err != nil {
		panic(err)
	}
	up, down := &pipe{nsPB: 8000 / mbit}, &pipe{nsPB: 8000 / mbit}
	d := time.Duration(rtt / 2 * float64(time.Millisecond))
	for {
		c, err := l.Accept()
		if err != nil {
			panic(err)
		}
		go func() {
			t, err := net.Dial("tcp", os.Args[2])
			if err != nil {
				c.Close()
				return
			}
			go forward(t, c, up, d)
			forward(c, t, down, d)
			c.Close()
			t.Close()
		}()
	}
}
