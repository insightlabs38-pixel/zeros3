package main

import (
	"bytes"
	"cmp"
	"context"
	"io"
	"os"
	"slices"
	"sync"
)

type ma2017RecallMember struct {
	pack packInfo
	side remoteSidecar
}
type ma2017RecallWindow struct{ lo, hi int64 }
type ma2017RecallGroup struct {
	members []ma2017RecallMember
	windows []ma2017RecallWindow
}

func planMA2017RecallGroup(m []ma2017RecallMember, size int64) []ma2017RecallWindow {
	// Groups consisting of a lone pack or huge numbers of entries use stock.
	if len(m) < 2 || len(m) > 4096 || size < 64<<10 {
		return nil
	}
	slices.SortFunc(m, func(a, b ma2017RecallMember) int { return cmp.Compare(a.side.Offset, b.side.Offset) })
	var want, fetch, prev, singles int64
	var windows []ma2017RecallWindow
	for _, member := range m {
		side := member.side
		if side.Offset < prev || side.Offset < 0 || side.Size <= side.IndexOffset || side.IndexOffset <= packHeaderSize ||
			side.ObjectSize != m[0].side.ObjectSize || side.ObjectSHA256 != m[0].side.ObjectSHA256 || side.Offset > side.ObjectSize-side.Size {
			return nil
		}
		lo, hi := side.Offset+packHeaderSize, side.Offset+side.IndexOffset
		n := hi - lo
		singles += 1 + (n-1)/size
		if singles > 4096 {
			return nil
		}
		want += n
		prev = side.Offset + side.Size
		for lo < hi {
			if len(windows) > 0 {
				w := &windows[len(windows)-1]
				if lo-w.hi <= 4<<10 && lo-w.lo < size {
					end := min(hi, w.lo+size)
					fetch += end - w.hi
					w.hi, lo = end, end
					continue
				}
			}
			end := lo + min(hi-lo, size)
			windows = append(windows, ma2017RecallWindow{lo, end})
			fetch += end - lo
			lo = end
		}
	}
	if int64(len(windows)) >= singles || fetch-want > want/100 {
		return nil
	}
	return windows
}

type ma2017RecallSlot struct {
	win  ma2017RecallWindow
	data []byte
	err  error
	done chan struct{}
}
type ma2017RecallCursor struct {
	st         *remoteStore
	side       remoteSidecar
	ctx        context.Context
	cancel     context.CancelFunc
	wins       []ma2017RecallWindow
	head, next int
	slots      []ma2017RecallSlot
	wg         sync.WaitGroup
}

func (c *ma2017RecallCursor) start(i int) {
	slot := &c.slots[i]
	slot.win = c.wins[c.next]
	c.next++
	slot.done = make(chan struct{})
	c.wg.Go(func() {
		defer close(slot.done)
		slot.err = c.st.readAtCtx(c.ctx, c.side.Key, c.side.ObjectSize, slot.data[:slot.win.hi-slot.win.lo], slot.win.lo, false)
	})
}
func (c *ma2017RecallCursor) read(p []byte, off int64) (int, error) {
	for c.head < len(c.wins) {
		i := c.head % len(c.slots)
		w := &c.slots[i]
		<-w.done
		if w.err != nil {
			return 0, w.err
		}
		if off < w.win.lo {
			return 0, io.ErrUnexpectedEOF
		}
		if off < w.win.hi {
			return copy(p, w.data[off-w.win.lo:w.win.hi-w.win.lo]), nil
		}
		c.head++
		if c.next < len(c.wins) {
			c.start(i)
		}
	}
	return 0, io.ErrUnexpectedEOF
}

type ma2017RecallPayload struct {
	cursor   *ma2017RecallCursor
	off, end int64
}

func (r *ma2017RecallPayload) Read(p []byte) (int, error) {
	if r.off >= r.end {
		return 0, io.EOF
	}
	n, err := r.cursor.read(p[:min(int64(len(p)), r.end-r.off)], r.off)
	r.off += int64(n)
	return n, err
}

type ma2017RecallInput struct {
	io.Reader
	io.Closer
}

func openMA2017RecallInput(p ma2017RecallMember, c *ma2017RecallCursor) (io.ReadCloser, error) {
	f, err := os.Open(p.pack.path)
	if err != nil {
		return nil, err
	}
	var stub [packHeaderSize]byte
	if _, err = f.ReadAt(stub[:], 0); err != nil {
		f.Close()
		return nil, err
	}
	h, err := stubPackHeader(stub[:])
	if err != nil {
		f.Close()
		return nil, err
	}
	b := p.side
	pay := &ma2017RecallPayload{cursor: c, off: b.Offset + packHeaderSize, end: b.Offset + b.IndexOffset}
	idx := io.NewSectionReader(f, b.IndexOffset, b.Size-b.IndexOffset)
	return &ma2017RecallInput{Reader: io.MultiReader(bytes.NewReader(h[:]), pay, idx), Closer: f}, nil
}
