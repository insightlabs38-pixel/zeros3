package bodytest

import (
	"io"
	"sync"
)

// Attempt uses exactly one bounded cursor. Its owner retains the underlying
// immutable source until Drained closes; Close never releases that source.
type Attempt struct {
	reader         *io.SectionReader
	read           sync.Mutex
	state          sync.Mutex
	active, closed bool
	drained        chan struct{}
}

func NewAttempt(source io.ReaderAt, off, n int64) *Attempt {
	return &Attempt{reader: io.NewSectionReader(source, off, n), drained: make(chan struct{})}
}
func (a *Attempt) Drained() <-chan struct{} { return a.drained }
func (a *Attempt) Read(p []byte) (n int, e error) {
	a.read.Lock()
	defer a.read.Unlock()
	a.state.Lock()
	if a.closed {
		a.state.Unlock()
		return 0, io.ErrClosedPipe
	}
	a.active = true
	a.state.Unlock()
	defer func() {
		a.state.Lock()
		a.active = false
		if a.closed {
			close(a.drained)
		}
		a.state.Unlock()
	}()
	return a.reader.Read(p)
}
func (a *Attempt) Close() error {
	a.state.Lock()
	if !a.closed {
		a.closed = true
		if !a.active {
			close(a.drained)
		}
	}
	a.state.Unlock()
	return nil
}
