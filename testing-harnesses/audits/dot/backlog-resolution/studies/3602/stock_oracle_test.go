package main

import "io"

// One bounded metadata read window. A failed speculative read never replaces
// the original exact requested read result; permanently disable on fill error.
type narMetaWindow3600 struct {
	r               io.ReaderAt
	base, end, at   int64
	buf             []byte
	valid, disabled bool
	fallback        int
}

func (w *narMetaWindow3600) ReadAt(p []byte, off int64) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if w.disabled || off < w.base || off > w.end || int64(len(p)) > w.end-off || len(p) > cap(w.buf) {
		return w.r.ReadAt(p, off)
	}
	done := 0
	for done < len(p) {
		pos := off + int64(done)
		if !w.valid || pos < w.at || pos >= w.at+int64(len(w.buf)) {
			page := int64(cap(w.buf))
			at := w.base + (pos-w.base)/page*page
			n := min(page, w.end-at)
			w.buf = w.buf[:n]
			got, e := w.r.ReadAt(w.buf, at)
			if e != nil || int64(got) != n {
				w.disabled = true
				w.valid = false
				w.fallback++
				k, e := w.r.ReadAt(p[done:], pos)
				return done + k, e
			}
			w.at = at
			w.valid = true
		}
		n := copy(p[done:], w.buf[pos-w.at:])
		done += n
	}
	return done, nil
}
