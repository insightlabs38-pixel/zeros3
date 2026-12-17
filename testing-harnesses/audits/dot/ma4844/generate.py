from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q="""		d.Entries = append(d.Entries, snapshotEntryV1{Key: string(key), ManifestUUID: entry.manifestUUID,"""
assert s.count(q)==1
s=s.replace(q,"""		if i.rows >= 4096 && i.rows <= 32768 {
			mode := pagedGrowthMA4844.Load()
			var size int
			switch {
			case mode == 1 && len(d.Entries) == 1024:
				size = int(i.rows)
			case mode == 2 && len(d.Entries) >= 1024 && len(d.Entries) == cap(d.Entries):
				size = min(3*len(d.Entries),int(i.rows))
			}
			if size > cap(d.Entries) {
				rows := make([]snapshotEntryV1,len(d.Entries),size)
				copy(rows,d.Entries)
				d.Entries=rows
			}
		}
"""+q)
assert '"sync/atomic"' in s
s+="\nvar pagedGrowthMA4844 atomic.Int32\n"
b.write_text(s)
