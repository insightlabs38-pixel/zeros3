import pathlib,sys,difflib,subprocess
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a));s=s.replace(a,b)
rep('''type CaptureApply struct {
 Of     string'''.replace('\n ', '\n\t'),'''type CaptureApply struct {
 ObjectCompare string `json:"object_compare,omitempty"` // exact version (default), or semantic identical re-put
 Of     string'''.replace('\n ', '\n\t'))
a='func (s *Store) mergeRows(base, ours, theirs []snapshotEntryV1, take string, x *MemberMerge) (out []snapshotEntryV1, err error) {'
rep(a,a+'''
 return s.mergeRowsWith(base, ours, theirs, take, false, x)
}

// mergeRowsWith optionally considers an independently verified identical re-put
// equivalent to the base. Exact version comparison remains the default.
func (s *Store) mergeRowsWith(base, ours, theirs []snapshotEntryV1, take string, semantic bool, x *MemberMerge) (out []snapshotEntryV1, err error) {''')
a='''\t\t\tswitch take {
\t\t\tcase "ours":
\t\t\t\tx.Own++
\t\t\tcase "theirs":
\t\t\t\tuse = t'''
b='''\t\t\t// Only the explicitly selected policy may ignore a re-put of the
\t\t\t// base. A missing side is a deletion, never a same-object match.
\t\t\t// All manifest identity, type, metadata and ETag checks are retained.
\t\t\tif semantic && b != nil {
\t\t\t\tif t != nil {
\t\t\t\t\tsame, err := s.sameObject(t,b)
\t\t\t\t\tif err != nil {return nil,fmt.Errorf("%q: %w",key,err)}
\t\t\t\t\tif same {x.Own++;break}
\t\t\t\t}
\t\t\t\tif o != nil {
\t\t\t\t\tsame, err := s.sameObject(o,b)
\t\t\t\t\tif err != nil {return nil,fmt.Errorf("%q: %w",key,err)}
\t\t\t\t\tif same {use=t;x.Taken++;break}
\t\t\t\t}
\t\t\t}
'''+a
rep(a,b)
a='func (s *Store) mergeMember(base, ours, theirs *captureSide, j int, take string) (*mergedMember, error) {'
rep(a,a+'''
 return s.mergeMemberWith(base, ours, theirs, j, take, false)
}

func (s *Store) mergeMemberWith(base, ours, theirs *captureSide, j int, take string, semantic bool) (*mergedMember, error) {''')
rep('s.mergeRows(base.rows(b), rows, theirs.rows(j), take, &x.MemberMerge)','s.mergeRowsWith(base.rows(b), rows, theirs.rows(j), take, semantic, &x.MemberMerge)')
rep('''func (s *Store) CaptureApply(ctx context.Context, req CaptureRequest, limit int) (*CaptureApplied, error) {
 q := req.Apply'''.replace('\n ','\n\t'),'''func (s *Store) CaptureApply(ctx context.Context, req CaptureRequest, limit int) (*CaptureApplied, error) {
 q := req.Apply
 if q == nil {return nil,workspaceErr("an apply request is required")}
 if q.ObjectCompare != "" && q.ObjectCompare != "exact" && q.ObjectCompare != "semantic" {
  return nil,workspaceErr("object comparison must be exact or semantic, not %q",q.ObjectCompare)
 }'''.replace('\n ','\n\t'))
rep('s.mergeMember(base, ours, theirs, j, q.Take[theirs.members[j].Name])','s.mergeMemberWith(base, ours, theirs, j, q.Take[theirs.members[j].Name], q.ObjectCompare == "semantic")')
rep('''  apply [-plan] [-take M=ours|theirs]... [-expect-generation N] W[@N]   into the application it came from, all at once
  update [-plan] [-take M=ours|theirs]... W   bring what changed in the application since into W''','''  apply [-plan] [-take M=ours|theirs]... [-expect-generation N] [-object-compare exact|semantic] W[@N]
                                 into the application it came from, all at once
  update [-plan] [-take M=ours|theirs]... [-object-compare exact|semantic] W
                                 bring what changed in the application since into W
  Object comparison is exact by default; semantic ignores re-puts whose content, type, metadata and ETag are identical.''')
rep('''\tf.Var(&take, "take", "")
\tsince, expect := f.Uint64("since", 0, ""), f.Uint64("expect-generation", 0, "")''','''\tf.Var(&take, "take", "")
\tobjectCompare := f.String("object-compare", "exact", "")
\tsince, expect := f.Uint64("since", 0, ""), f.Uint64("expect-generation", 0, "")''')
rep('''CaptureApply{Of: f.Arg(0), Expect: *expect, Take: takes, DryRun: *plan}''','''CaptureApply{Of: f.Arg(0), Expect: *expect, Take: takes, DryRun: *plan, ObjectCompare: *objectCompare}''')
s=subprocess.run(['gofmt'],input=s.encode(),stdout=subprocess.PIPE,check=True).stdout.decode()
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
