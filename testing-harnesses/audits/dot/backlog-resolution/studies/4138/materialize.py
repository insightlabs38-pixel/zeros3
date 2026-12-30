import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
rep('exceptions                 []fastaViewException\n\tclosed                     bool','exceptions                 []fastaViewException\n\tclosed, ownsTree           bool')
a=s.index('func (s *Store) FileTreeOpenFASTARecord(')
b=s.index('\n\tif rd.root.Commitment() != root',a)
prefix=s[a:b]
header, body=prefix.split(' {\n',1)
check=body[:body.index('\trd, e := s.FileTreeOpenReader')]
rep(prefix,header+''' {
	if gen == 0 || root == ([32]byte{}) || coreWireSHA == ([32]byte{}) || canonicalSHA == ([32]byte{}) || originalSHA == ([32]byte{}) || lim.RecordBytes <= 0 || lim.EncodedBytes <= 0 || lim.MaxExceptions < 0 {
		return nil, fmt.Errorf("FASTA view: explicit identities and bounds")
	}
	if (casePath == "") != (caseWireSHA == ([32]byte{})) {
		return nil, fmt.Errorf("FASTA view: case identity")
	}
	rd, e := s.FileTreeOpenReader(id, gen)
	if e != nil {
		return nil, e
	}
	v, e = fileTreeOpenFASTARecordPinned(ctx, rd, corePath, casePath, root, coreWireSHA, caseWireSHA, canonicalSHA, originalSHA, lim, true)
	if e != nil {
		rd.Close()
	}
	return v, e
}

// The caller holds the root for the lifetime of a borrowed record view.
// Standalone views own their root; file views close children before the root.
func fileTreeOpenFASTARecordPinned(ctx context.Context, rd *FileTreeReader, corePath, casePath string, root, coreWireSHA, caseWireSHA, canonicalSHA, originalSHA [32]byte, lim FASTARecordViewLimits, ownsTree bool) (v *FASTARecordView, err error) {
'''+check.replace('gen == 0 || ',''))
rep('v = &FASTARecordView{tree: rd, core: core, root: root, coreSHA: canonicalSHA, originalSHA: originalSHA}', 'v = &FASTARecordView{tree: rd, core: core, root: root, coreSHA: canonicalSHA, originalSHA: originalSHA, ownsTree: ownsTree}')
rep('v.closed = true\n\treturn v.tree.Close()\n}', '''v.closed = true
	if v.ownsTree {
		return v.tree.Close()
	}
	return nil
}''')
rep('s.FileTreeOpenFASTARecord(ctx, id, gen, r.CorePath, r.CasePath, root, r.CoreWireSHA, r.CaseWireSHA, r.CanonicalSHA, r.OriginalSHA, l)', 'fileTreeOpenFASTARecordPinned(ctx, rd, r.CorePath, r.CasePath, root, r.CoreWireSHA, r.CaseWireSHA, r.CanonicalSHA, r.OriginalSHA, l, false)')
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
