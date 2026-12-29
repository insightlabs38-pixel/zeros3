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

type narMetaSlot3610 struct {
	at    int64
	age   uint64
	buf   []byte
	valid bool
}
type narMetaWindowLRU3610 struct {
	r               io.ReaderAt
	base, end, page int64
	slots           []narMetaSlot3610
	clock           uint64
	disabled        bool
	fallback        int
}

func newNarMetaWindowLRU3610(r io.ReaderAt, base, end int64, page, slots int) *narMetaWindowLRU3610 {
	w := &narMetaWindowLRU3610{r: r, base: base, end: end, page: int64(page), slots: make([]narMetaSlot3610, slots)}
	for i := range w.slots {
		w.slots[i].buf = make([]byte, page)
	}
	return w
}
func (w *narMetaWindowLRU3610) ReadAt(p []byte, off int64) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if w.disabled || off < w.base || off > w.end || int64(len(p)) > w.end-off || int64(len(p)) > w.page {
		return w.r.ReadAt(p, off)
	}
	done := 0
	for done < len(p) {
		pos := off + int64(done)
		hit := -1
		victim := 0
		for i := range w.slots {
			s := &w.slots[i]
			if s.valid && pos >= s.at && pos < s.at+int64(len(s.buf)) {
				hit = i
				break
			}
			if !s.valid || w.slots[victim].valid && s.age < w.slots[victim].age {
				victim = i
			}
		}
		if hit < 0 {
			hit = victim
			s := &w.slots[hit]
			at := w.base + (pos-w.base)/w.page*w.page
			n := min(w.page, w.end-at)
			s.buf = s.buf[:n]
			got, e := w.r.ReadAt(s.buf, at)
			if e != nil || int64(got) != n {
				w.disabled = true
				w.fallback++
				k, e := w.r.ReadAt(p[done:], pos)
				return done + k, e
			}
			s.at = at
			s.valid = true
		}
		s := &w.slots[hit]
		w.clock++
		s.age = w.clock
		n := copy(p[done:], s.buf[pos-s.at:])
		done += n
	}
	return done, nil
}
