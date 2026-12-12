from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// maintSelectPacks picks');z=s.index('// maintFitSpace defers',a);q=s[a:z]
q='var ma2364Refresh atomic.Bool\n\n'+q
before='\tfor _, u := range s.maintPackUsages(st, live) {'
after='''    // Only a complete placement mark may release a cached negative hint.
    // Count every tier because the cache keys packs by ID, not by placement.
    // The actual offload still performs its own full verified scan.
    var heldMetadata map[string]bool
    if ma2364Refresh.Load() && opt.Placement && rep.LiveSetOK && len(s.offloadKept) != 0 {
        heldMetadata=map[string]bool{}
    }
	for _, u := range s.maintPackUsages(st, live) {
        if heldMetadata!=nil && u.LiveManifestRecords!=0 && s.offloadKept[u.ID] {
            heldMetadata[u.ID]=true
        }'''
assert q.count(before)==1
q=q.replace(before,after)
before='\tif rawOn {\n\t\tsel = append(sel,'
after='''    if heldMetadata!=nil {s.offloadKept=heldMetadata}
	if rawOn {
		sel = append(sel,'''
assert q.count(before)==1
p.write_text(s[:a]+q.replace(before,after)+s[z:])
