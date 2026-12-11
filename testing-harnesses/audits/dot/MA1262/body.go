package bodytest

import (
	"io"
	"sync"
)

const ScratchBytes = 64 << 10

type reply struct {
	n int
	e error
}
type Stream struct {
	shutdown, done, release chan struct{}
	blocks                  chan reply
	once                    sync.Once
	read                    sync.Mutex
	buf                     []byte
	pending                 []byte
	ending                  error
}

func NewStream(source io.ReaderAt, off, n int64) *Stream {
	x := &Stream{shutdown: make(chan struct{}), done: make(chan struct{}), release: make(chan struct{}), blocks: make(chan reply), buf: make([]byte, ScratchBytes)}
	go x.produce(io.NewSectionReader(source, off, n))
	return x
}
func (x *Stream) produce(r *io.SectionReader) {
	defer close(x.done)
	defer close(x.blocks)
	for {
		select {
		case <-x.shutdown:
			return
		default:
		}
		n, e := r.Read(x.buf)
		if n == 0 && e == nil {
			e = io.ErrNoProgress
		}
		select {
		case x.blocks <- reply{n, e}:
		case <-x.shutdown:
			return
		}
		if n > 0 {
			select {
			case <-x.release:
			case <-x.shutdown:
				return
			}
		}
		if e != nil {
			return
		}
	}
}
func (x *Stream) Drained() <-chan struct{} { return x.done }
func (x *Stream) Close() error             { x.once.Do(func() { close(x.shutdown) }); return nil }
func (x *Stream) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	x.read.Lock()
	defer x.read.Unlock()
	select {
	case <-x.shutdown:
		return 0, io.ErrClosedPipe
	default:
	}
	if len(x.pending) == 0 {
		if x.ending != nil {
			return 0, x.ending
		}
		select {
		case <-x.shutdown:
			return 0, io.ErrClosedPipe
		case back, ok := <-x.blocks:
			if !ok {
				return 0, io.EOF
			}
			x.pending = x.buf[:back.n]
			x.ending = back.e
			if len(x.pending) == 0 {
				return 0, x.ending
			}
		}
	}
	n := copy(p, x.pending)
	x.pending = x.pending[n:]
	if len(x.pending) == 0 {
		select {
		case x.release <- struct{}{}:
		case <-x.shutdown:
		}
	}
	return n, nil
}
