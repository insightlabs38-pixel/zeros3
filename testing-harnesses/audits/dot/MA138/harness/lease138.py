#!/usr/bin/env python3
"""Extend resident-credit screen with optional amortized lease lane."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b,1)
rep("slots chan struct{}\n}", """slots chan struct{}
	lease bool
	limit int32
	used atomic.Int32
}""")
rep("slots: make(chan struct{}, n)}","slots: make(chan struct{}, n), limit: int32(n)}")
rep('if w.resident == nil {\n\t\tw.free =','if w.resident == nil || w.resident.lease {\n\t\tw.free =')
rep('if w.resident != nil {\n\t\treturn w.takeResidentBuffer()','if w.resident != nil && !w.resident.lease {\n\t\treturn w.takeResidentBuffer()')
rep('if w.borrowed < packWriteBufs {\n\t\tw.borrowed++','if w.borrowed < packWriteBufs && (w.resident == nil || w.resident.tryLease()) {\n\t\tw.borrowed++')
rep('func (w *packWriter) returnExtra','''func (r *packResidentCredits) tryLease() bool {
	for n := r.used.Load(); n < r.limit; n = r.used.Load() {
		if r.used.CompareAndSwap(n, n+1) { return true }
	}
	return false
}

// Lease only on ring growth, unlike per-buffer credit returns. At flush all
// queued buffers are complete; keep current as the single private span.
func (w *packWriter) giveLeases() {
	if w.resident != nil && w.resident.lease && w.borrowed > 1 {
		for len(w.free) > 0 { packWBufPool.Put(<-w.free) }
		w.resident.used.Add(-int32(w.borrowed-1))
		w.borrowed = 1
	}
}

func (w *packWriter) returnExtra''')
rep('w.pend.Wait()\n\t\tw.syncing.Wait()\n\t}', 'w.pend.Wait()\n\t\tw.syncing.Wait()\n\t\tw.giveLeases()\n\t}')
rep('w.syncExit.Wait()\n\t\tw.pend.Wait()\n\t\tfor len(w.free)', 'w.syncExit.Wait()\n\t\tw.pend.Wait()\n\t\tw.giveLeases()\n\t\tfor len(w.free)')
Path(sys.argv[2]).write_text(s)
