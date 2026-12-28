from pathlib import Path
import difflib
base=Path('/workspace/scratch/59970b1bf780/zs-2618-src/zeros3.go').read_text()
s=base
def replace(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old));s=s.replace(old,new,1)
replace('var slot **decodedCatalogPages\n\tif reuse {','var slot **decodedCatalogPages\n\tvar summary *snapSummaryMemo\n\tif o.summaryOnly {summary=&snapSummaryMemo{}}\n\tif reuse {')
replace('s.readSnapshotCatalogEntryAs(id, filepath.Join(dir, name), full == nil || full(id), o.cats, notePage, checked, slot, &scratch, o.summaryOnly)','s.readSnapshotCatalogEntryAsMemo(id, filepath.Join(dir, name), full == nil || full(id), o.cats, notePage, checked, slot, &scratch, summary, o.summaryOnly)')
sig='func (s *Store) readSnapshotCatalogEntryAs(id, path string, full, cats bool, notePage func([32]byte), checked map[[32]byte]bool, slot **decodedCatalogPages, scratch *[]byte, summaryOnly ...bool) (e snapshotCatalogEntry, detail string, rerr, derr error) {'
new=sig+'\nreturn s.readSnapshotCatalogEntryAsMemo(id,path,full,cats,notePage,checked,slot,scratch,nil,summaryOnly...)\n}\n\n'+sig.replace('readSnapshotCatalogEntryAs','readSnapshotCatalogEntryAsMemo',1).replace('summaryOnly ...bool','summary *snapSummaryMemo, summaryOnly ...bool')
replace(sig,new)
replace('err = s.snapRows(c, func(string, *snapRow) error { return nil })\n\t\t\tif err != nil', 'if summary != nil {err=summary.check(s,c)}else{err = s.snapRows(c, func(string, *snapRow) error { return nil })}\n\t\t\tif err != nil')
replace('// snapDescriptor is the catalog as a descriptor.',Path('studies/2624/summary.go.part').read_text()+'\n// snapDescriptor is the catalog as a descriptor.')
Path('studies/2624/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
