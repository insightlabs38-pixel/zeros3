package main

import (
	"context"
	"fmt"
)

func (r *remoteStore) ma298StockReadAt(key string, size int64, p []byte, off int64, cached bool) error {
	if len(p) == 0 {
		return nil
	}
	if off < 0 || off+int64(len(p)) > size {
		return fmt.Errorf("remote: read %d+%d outside %s", off, len(p), key)
	}
	if !cached || remoteCacheBytes <= 0 {
		for done := int64(0); done < int64(len(p)); {
			n := min(int64(len(p))-done, remoteMaxGetBytes)
			if err := r.getInto(context.Background(), key, size, off+done, [][]byte{p[done : done+n]}, nil); err != nil {
				return err
			}
			done += n
		}
		return nil
	}
	first, last := off/remotePageBytes, (off+int64(len(p))-1)/remotePageBytes
	pages, owned := r.ma298StockAcquire(key, first, last)
	if len(owned) > 0 {
		r.fill(key, size, pages, owned, first)
	}
	for _, pg := range pages {
		<-pg.ready
		if pg.err != nil {
			return pg.err
		}
		start := pg.k.idx * remotePageBytes
		lo, hi := max(off, start), min(off+int64(len(p)), start+int64(len(pg.data)))
		copy(p[lo-off:hi-off], pg.data[lo-start:hi-start])
	}
	return nil
}

func (r *remoteStore) ma298StockAcquire(key string, first, last int64) ([]*remotePage, []int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ma298StockAcquireLocked(key, first, last)
}

func (r *remoteStore) ma298StockAcquireLocked(key string, first, last int64) ([]*remotePage, []int64) {
	pages := make([]*remotePage, 0, last-first+1)
	var owned []int64
	for i := first; i <= last; i++ {
		k := remotePageKey{key, i}
		if p := r.pages[k]; p != nil {
			if p.prev != nil {
				r.lruUnlink(p)
				r.lruFront(p)
				r.stats.PageHits.Add(1)
			} else {
				r.stats.Waits.Add(1)
			}
			pages = append(pages, p)
			continue
		}
		p := &remotePage{k: k, ready: make(chan struct{})}
		r.pages[k] = p
		pages = append(pages, p)
		owned = append(owned, i)
		r.stats.PageMisses.Add(1)
	}
	return pages, owned
}
