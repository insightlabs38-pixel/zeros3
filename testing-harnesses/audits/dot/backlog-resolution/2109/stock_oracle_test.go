package main

import (
	"io"
	"sort"
	"sync"
	"sync/atomic"
)

func (d *authDeltaBody) stockPrefetchFrames2109(lo, hi int) {
	type job struct {
		i   int
		buf []byte
		p   *xdProg
		err error
	}
	var jobs []job
	for k := sort.SearchInts(d.pf, lo); k < len(d.pf) && d.pf[k] <= hi && len(jobs) < 8; k++ {
		i := d.pf[k]
		f := d.hdr.frames[i]
		if d.frames[i] != nil || d.c.pc != nil && d.c.pc.has(xdProgKey{d.progKey(), int32(i), 0}) {
			continue
		}
		if d.c.fp != nil && d.c.fp.hasFrame(authFrameKey{d.progKey(), int32(i), d.c.proof}) {
			continue // deep verify (DF97): decoded (or being decoded) for the pass already
		}
		buf := make([]byte, f.plen)
		if _, err := d.blob.ReadAt(buf, f.poff); err != nil && !(err == io.EOF && int64(len(buf)) == f.plen) {
			return
		}
		jobs = append(jobs, job{i: i, buf: buf})
	}
	if len(jobs) < 2 {
		return
	}
	var next atomic.Int32
	work := func() {
		for k := int(next.Add(1)) - 1; k < len(jobs); k = int(next.Add(1)) - 1 {
			j := &jobs[k]
			j.p, j.err = xdLowerFrame(&d.hdr, j.i, j.buf, nil)
		}
	}
	var wg sync.WaitGroup
	for k := 1; k < len(jobs) && blockDecodeHelper(); k++ {
		wg.Go(func() {
			defer func() { <-blockDecodeHelpers }()
			work()
		})
	}
	work()
	wg.Wait()
	for _, j := range jobs {
		if j.err != nil {
			continue
		}
		d.noteFrame(j.i)
		if fp := d.c.fp; fp != nil {
			j.p, _ = fp.loadFrame(authFrameKey{d.progKey(), int32(j.i), d.c.proof}, func() (*xdProg, error) { return j.p, nil })
		} else if d.c.pc != nil { // its sighting, or its admission
			d.c.pc.loadAs(xdProgKey{d.progKey(), int32(j.i), 0}, d.c.pcScan, d.c.tag, d.c.pcGen, d.c.agen, func() (*xdProg, error) { return j.p, nil })
		}
		d.keepFrame(j.i, j.p)
	}
}

func (d *authDeltaBody) stockReadAt2109(p []byte, off int64) (int, error) {
	n := 0
	for n < len(p) && off < d.hdr.size {
		fi := sort.Search(len(d.hdr.frames), func(i int) bool { return d.hdr.frames[i].tpos > off }) - 1
		f := d.hdr.frames[fi]
		q := p[n : n+int(min(int64(len(p)-n), f.tpos+f.span-off))]
		if d.frames[fi] == nil {
			end := off + int64(len(p)-n)
			last := sort.Search(len(d.hdr.frames), func(i int) bool { return d.hdr.frames[i].tpos >= end }) - 1
			if p := d.c.planner(); p != nil {
				var ws []remoteWant
				for i := fi; i <= last; i++ {
					if d.frames[i] == nil {
						ws = d.planFrame(ws, i)
					}
				}
				p.start(ws, p.window(), d.c.sparse)
			}
			d.stockPrefetchFrames2109(fi, last)
		}
		if f.mode == 0 && f.plen >= authRawSparseMin && d.c.ranged && d.c.sparse && d.frames[fi] == nil {
			k, err := d.execRaw(fi, q, off)
			n += k
			off += int64(k)
			if err != nil {
				return n, err
			}
			continue
		}
		pr, err := d.loadFrame(fi)
		if err != nil {
			return n, err
		}
		d.c.planRun(pr, d.bases, off, off+int64(len(q)))
		k, err := d.x.run(pr, d.bases, q, off)
		n += k
		off += int64(k)
		if err != nil {
			return n, err
		}
	}
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
