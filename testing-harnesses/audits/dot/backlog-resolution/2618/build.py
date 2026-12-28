from pathlib import Path
import difflib
base=Path('/tmp/zs-base235/zeros3.go').read_text()
s=base
def replace(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old))
 s=s.replace(old,new,1)
replace('cats bool // DF182: a catalog is answered from its root, for full too; its nodes are checked where the volumes\' roots are','cats bool // DF182: a catalog is answered from its root, for full too; its nodes are checked where the volumes\' roots are\n\tsummaryOnly bool // complete native catalog validation without descriptor materialization, only for the summary list')
replace('full == nil || full(id), o.cats, notePage, checked, slot, &scratch)','full == nil || full(id), o.cats, notePage, checked, slot, &scratch, o.summaryOnly)')
replace('scratch *[]byte) (e snapshotCatalogEntry, detail string, rerr, derr error) {\n\tconst limit = maxSnapshotPayload','scratch *[]byte, summaryOnly ...bool) (e snapshotCatalogEntry, detail string, rerr, derr error) {\n\tconst limit = maxSnapshotPayload')
old='''	if cats && isSnapCatalog(data) {
'''
new='''	if !full && !cats && len(summaryOnly) != 0 && summaryOnly[0] && isSnapCatalog(data) {
		// The ordinary list is not a root-only show. Walk and validate the
		// exact native descriptor tree as snapDescriptor does, but the caller
		// only needs the verified catalog's summary, not portable row strings.
		fireTestHook(hookSnapshotCatalogDecode)
		c, err := s.snapCatalogOf("", data)
		if err == nil {
			err = s.snapRows(c, func(string, *snapRow) error { return nil })
			if err != nil && !errors.Is(err, errSnapshotCorrupt) {
				err = fmt.Errorf("%w: %w", errSnapshotCorrupt, err)
			}
		}
		if err != nil {
			return e, err.Error(), nil, err
		}
		if c.id != id {
			return e, "descriptor's snapshot_id does not match its own file name", nil, errSnapshotCorrupt
		}
		m := &snapshotMemo{frame: c.commit, fp: c.commit, summary: c.summary(), cat: c}
		s.snapMemoPut(id, m)
		return snapshotCatalogEntry{id: id, memo: s.snapMemoStamp(id, m, stamp)}, "", nil, nil
	}
'''+old
replace(old,new)
replace('valid, issues := s.scanSnapshotCatalogWithPageReuse(func(string) bool { return false }, nil, true)','valid, issues := s.scanSnapshotCatalogOpts(snapScanOpts{full: func(string) bool { return false }, reuse: true, summaryOnly: true})')
Path('studies/2618/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
