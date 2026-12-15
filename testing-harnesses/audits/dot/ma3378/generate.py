from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
before='''	var unique []syncChunkDescriptor
	for _, d := range w.unique {
		if w.liveHolder(d.SHA256) {
			unique = append(unique, d)
		}
	}
	missing, err := negotiateBulkMissing(cfg, caps, unique)'''
after='''	w.retainLiveUnique()
	missing, err := negotiateBulkMissing(cfg, caps, w.unique)'''
assert s.count(before)==1
s=s.replace(before,after)
p=s.index('// planDirSyncWindow captures')
s=s[:p]+'''// retainLiveUnique compacts the scan-owned descriptor roster before handoff
// to transfer. A descriptor still present in an alternate file stays in
// its original position. The same ordered subset drives both stages.
func (w *dirSyncWindow) retainLiveUnique() {
    live := w.unique[:0]
    for i,d := range w.unique {
        if w.liveHolder(d.SHA256) {
            if len(live) != i {
                w.unique[len(live)] = d
            }
            live = live[:len(live)+1]
        }
    }
    clear(w.unique[len(live):])
    w.unique = live
}

'''+s[p:]
b.write_text(s)
