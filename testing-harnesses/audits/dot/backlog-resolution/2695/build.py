from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''type Store struct {
	bundles *bundleView'''
b='''type Store struct {
	listTimeBusy atomic.Bool // at most one parallel ordinary LIST timestamp prepass per store
	bundles *bundleView'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	// This page uses each verified manifest only for its timestamp. Reuse
	// bounded decode scratch without changing DF123's descriptor lifetime.
	h := &packHandles{fds: &srv.store.fds, scratch: true}'''
b='''	// Large pages may collect timestamps in parallel without admitting the
	// manifests to the serving cache. Each worker owns its bounded scratch;
	// the XML writer still checks errors and emits rows in namespace order.
	if times := srv.store.tryListTimes(&page); times != nil {
		writeListPage(w, bucket, prefix, delimiter, continuationToken, encodingType, maxKeys, &page, first, func(i int) (time.Time, error) {
			return times[i].at, times[i].err
		})
		return
	}
	// This page uses each verified manifest only for its timestamp. Reuse
	// bounded decode scratch without changing DF123's descriptor lifetime.
	h := &packHandles{fds: &srv.store.fds, scratch: true}'''
assert s.count(a)==1;s=s.replace(a,b)
a='''// listFirst is where a listing began at the client's word, and which of the two operations it is.'''
b='''type listTimeResult struct {
	at time.Time
	err error
}

// tryListTimes is a bounded foreground prepass for an ordinary large LIST.
// Small pages, a single CPU, and concurrent listings use the original
// per-row path. No manifest cache insertion, weaker proof or stored schema.
func (s *Store) tryListTimes(page *listObjectsV2Page) []listTimeResult {
	workers := min(4, runtime.GOMAXPROCS(0))
	if workers < 2 || len(page.contents) < 512 || !s.listTimeBusy.CompareAndSwap(false, true) {
		return nil
	}
	defer s.listTimeBusy.Store(false)
	out := make([]listTimeResult, len(page.contents))
	parallelForState(len(out), workers, 8, func() *packHandles { return &packHandles{fds: &s.fds, scratch: true} }, (*packHandles).close,
		func(h *packHandles, i int) {
			at, err := s.manifestCreatedAt(page.contents[i].entry, h)
			out[i] = listTimeResult{at, err}
			if cap(h.buf)+cap(h.out) > 256<<10 {
				h.buf, h.out = nil, nil
			}
		})
	return out
}

'''+a
assert s.count(a)==1;s=s.replace(a,b);p.write_text(s)
