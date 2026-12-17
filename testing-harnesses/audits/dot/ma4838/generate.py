from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q="""		d.Entries = append(d.Entries, snapshotEntryV1{Key: string(key), ManifestUUID: entry.manifestUUID,"""
assert s.count(q) == 1
s=s.replace(q,"""		if reserveVerifiedRowsMA4838 && len(d.Entries) == 1024 && i.rows >= 4096 && i.rows <= 32768 {
			// Reserve once only after the ordinary ordered walker has
			// authenticated and accepted a useful prefix. The final
			// counts and portable identity are still checked below.
			entries := make([]snapshotEntryV1, len(d.Entries), int(i.rows))
			copy(entries, d.Entries)
			d.Entries = entries
		}
"""+q)
s+="\nvar reserveVerifiedRowsMA4838 bool\n"
b.write_text(s)
