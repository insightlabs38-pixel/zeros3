from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func applySnapshotDelta(')
j=s.index('\nfunc deltaManifestDiff(',i)
a,x,b=s[:i],s[i:j],s[j:]
x='var ma223Bulk bool\n\n'+x
x=x.replace('entries := base.Entries','entries := base.Entries\n\tbulk := ma223Bulk && len(entries) >= 8192 && len(p.Edits) <= len(entries)/32',1)
old='''		for len(entries) != 0 && entries[0].Key < e.Key {
			d.Entries = append(d.Entries, entries[0])
			entries = entries[1:]
		}'''
new='''		if bulk {
			i := 0
			for i < min(8,len(entries)) && entries[i].Key < e.Key {i++}
			if i == 8 && i < len(entries) && entries[i].Key < e.Key {
				i += sort.Search(len(entries)-i,func(j int)bool{return entries[i+j].Key>=e.Key})
			}
			d.Entries = append(d.Entries,entries[:i]...)
			entries = entries[i:]
		} else {
			for len(entries) != 0 && entries[0].Key < e.Key {
				d.Entries = append(d.Entries, entries[0])
				entries = entries[1:]
			}
		}'''
assert x.count(old)==1
x=x.replace(old,new)
Path(sys.argv[2]).write_text(a+x+b)
