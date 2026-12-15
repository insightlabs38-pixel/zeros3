"""Return before sorting a copy only when KeepLast protects the whole slice."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q="""func selectPruneVersions(entries []*historyVersionEntry, keepLast *int, cutoff *time.Time) []*historyVersionEntry {
	sorted := append([]*historyVersionEntry(nil), entries...)"""
assert s.count(q)==1
b.write_text(s.replace(q,q.replace("	sorted :=", """	if keepLast != nil && *keepLast >= len(entries) {
		return nil // the cutoff may remove fewer eligible rows, never add any
	}
	sorted :=""")))
