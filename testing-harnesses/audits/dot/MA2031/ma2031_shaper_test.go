package main
import ("io";"net/http";"sync";"sync/atomic";"time")
type ma2031Shaper struct {
	mu   sync.Mutex
	next time.Time
	rate atomic.Int64
	sent atomic.Int64
}
type ma2031Writer struct {
	http.ResponseWriter
	s *ma2031Shaper
}

func (w *ma2031Writer) Write(p []byte) (int, error) {
	rate := w.s.rate.Load()
	if rate <= 0 {
		n, e := w.ResponseWriter.Write(p)
		w.s.sent.Add(int64(n))
		return n, e
	}
	n := 0
	for len(p) > 0 {
		k := min(32<<10, len(p))
		now := time.Now()
		w.s.mu.Lock()
		if now.After(w.s.next) {
			w.s.next = now
		}
		finish := w.s.next.Add(time.Duration(int64(k) * int64(time.Second) / rate))
		w.s.next = finish
		w.s.mu.Unlock()
		if delay := time.Until(finish); delay > 0 {
			time.Sleep(delay)
		}
		done, e := w.ResponseWriter.Write(p[:k])
		n += done
		w.s.sent.Add(int64(done))
		if e != nil {
			return n, e
		}
		if done != k {
			return n, io.ErrShortWrite
		}
		p = p[k:]
	}
	return n, nil
}
