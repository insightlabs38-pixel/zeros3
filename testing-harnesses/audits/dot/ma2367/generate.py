from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// maintSelectPacks picks');z=s.index('// maintFitSpace defers',a);q=s[a:z]
before='\tfor _, u := range s.maintPackUsages(st, live) {'
after='''    // A verified placement mark can release obsolete negative offload
    // hints at no additional locator scan. The actual offload still runs
    // its own authoritative scan. Under maintMu, mark the subset still
    // carrying metadata across all tiers (the hints are keyed by ID).
    refreshOffload := opt.Placement && rep.LiveSetOK && len(s.offloadKept) != 0
    if refreshOffload {
        for id := range s.offloadKept {s.offloadKept[id]=false}
    }
	for _, u := range s.maintPackUsages(st, live) {
        if refreshOffload && u.LiveManifestRecords != 0 {
            if _, held:=s.offloadKept[u.ID]; held {s.offloadKept[u.ID]=true}
        }'''
assert q.count(before)==1
q=q.replace(before,after)
before='\tif rawOn {\n\t\tsel = append(sel,'
after='''    if refreshOffload {
        maps.DeleteFunc(s.offloadKept, func(_ string, live bool) bool {return !live})
    }
	if rawOn {
		sel = append(sel,'''
assert q.count(before)==1
p.write_text(s[:a]+q.replace(before,after)+s[z:])
