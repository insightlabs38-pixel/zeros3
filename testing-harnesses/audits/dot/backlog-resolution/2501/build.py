import pathlib,hashlib,difflib
p=pathlib.Path(__file__).parent;src=p.parent/'2437/final/zeros3.go';b=src.read_bytes();assert hashlib.sha256(b).hexdigest()=='d89535b8d1d1b2e5480afa0ba8939555bd321b9ff63efaa93a24a976bb25f027';s=b.decode();a=s
def rep(old,new):
 global s
 assert s.count(old)==1,(old[:100],s.count(old));s=s.replace(old,new,1)
rep('func openBundles(names []string, verify bool) (_ *Store, err error) {\n\tv := newBundleView()', 'func openBundles(names []string, verify bool) (_ *Store, err error) {\n\tnames, err = recallGroupSources(names)\n\tif err != nil { return nil, err }\n\tv := newBundleView()')
rep('  recall -job DIR [ROOT...] [-lost N] [-geometry tape|disk|MOUNT_S,SEEK_S,MBPS] MEDIUM...','  recall -job DIR [ROOT...] [-lost N|SET:N] [-geometry tape|disk|MOUNT_S,SEEK_S,MBPS] MEDIUM...')
rep('         others. DIR is then read as the media would be. -plan without -job:', '         others. Multiple dependent sets create a verified group in a new DIR; use -lost SET:N for a particular set.\n         With groups -lost N applies to every set. DIR is read as the media would be. -plan without -job:')
rep('\t\tvar lost []int\n\t\tf.Func("lost", "", func(x string) error {\n\t\t\tn, err := strconv.Atoi(x)', '\t\tvar lost []int\n\t\tscopedLost := map[string][]int{}\n\t\tf.Func("lost", "", func(x string) error {\n\t\t\tif id,num,ok:=strings.Cut(x,":");ok { if !recallGroupID(id){return errors.New("want full set SHA-256:medium")};n,err:=strconv.Atoi(num);if err==nil{scopedLost[id]=append(scopedLost[id],n)};return err }\n\t\t\tn, err := strconv.Atoi(x)')
rep('st, err := runRecall(*job, roots, whole, lost, f.Args(), geo, *plan)','st, err := runRecallWithLoss(*job, roots, whole, lost, scopedLost, f.Args(), geo, *plan)')
rep('\t\tvar roots []archiveRoot // a recall gives what it recalled (section 15n3)\n\t\tfor _, n := range f.Args() {','\t\troots, err := recallGroupRoots(f.Args()) // a recall gives what it recalled\n\t\tfail(err)\n\t\tfor _, n := range f.Args() {')
# scoped online import, only new group behavior
rep('\tvar roots []archiveRoot\n\tif len(scopes) > 0 {\n\t\tif roots, err = from.archiveSelect(false, nil, scopes); err != nil {\n\t\t\treturn res, err\n\t\t}\n\t}\n\treturn restoreRoots(cfg, from, roots)', '\troots, err := recallGroupRoots(names)\n\tif err != nil {return res,err}\n\tif len(scopes) > 0 {\n\t\tif roots, err = from.archiveSelect(false, nil, scopes); err != nil {\n\t\t\treturn res, err\n\t\t}\n\t}\n\treturn restoreRoots(cfg, from, roots)')
# Add group response fields without changing prior single-set wire identity.
anchor='type RecallStatus struct {\n';rep(anchor,anchor+'\tGroup string `json:"group,omitempty"`\n\tSets []RecallStatus `json:"sets,omitempty"`\n')
old='func runRecall(dir string, roots []archiveRoot, whole []string, lost []int, media []string, geo mediaGeometry, planOnly bool) (st RecallStatus, err error) {\n\tsets, rest, err := openMedia(media)'
new='''func runRecall(dir string, roots []archiveRoot, whole []string, lost []int, media []string, geo mediaGeometry, planOnly bool) (st RecallStatus, err error) {
 return runRecallWithLoss(dir,roots,whole,lost,nil,media,geo,planOnly)
}
func runRecallWithLoss(dir string, roots []archiveRoot, whole []string, lost []int, scoped map[string][]int, media []string, geo mediaGeometry, planOnly bool) (st RecallStatus, err error) {
 sets, rest, err := openMedia(media)''';rep(old,new)
anchor='\tvar job RecallJob\n\tvar given *mediaSet\n\texists := dir != "" && isRecallJob(dir)';rep(anchor,'\tif dir != "" && isRecallGroup(dir) || len(sets)>1 && (dir=="" || !isRecallJob(dir)) { return runRecallGroup(dir,roots,whole,lost,scoped,media,sets,geo,planOnly) }\n'+anchor)
start=s.index('\tfor _, j := range lost {',s.index('func runRecallWithLoss('));end=s.index('\n// stageColumn copies',start);oldbody=s[start:end]
s=s[:start]+'''\tfor id,columns:= range scoped {if id!=job.Set{return st,fmt.Errorf("archive: loss declared for unrelated set %s",id)};lost=append(lost,columns...)}
	return runRecallJob(dir,job,lost,given,geo,planOnly,exists)
}

func runRecallJob(dir string,job RecallJob,lost []int,given *mediaSet,geo mediaGeometry,planOnly,exists bool)(st RecallStatus,err error){
'''+oldbody+s[end:]
# Reuse exact ordinary durable bootstrap writer.
start=s.index('\tif !planOnly && !exists {',s.index('func runRecallJob('));end=s.index('\n\tif !planOnly {',start);block=s[start:end];assert block.startswith('\tif !planOnly && !exists {')
inner=block[len('\tif !planOnly && !exists {\n'):-len('\n\t}')];inner=inner.replace('return st, err','return err')
helper='func writeRecallBootstrap(dir string,given *mediaSet) error {\n'+inner+'\n\treturn nil\n}\n\n'
s=s[:start]+'''\tif !planOnly && !exists {if err := writeRecallBootstrap(dir,given);err!=nil{return st,err}}'''+s[end:]
anchor='// stageColumn copies';idx=s.index(anchor);s=s[:idx]+helper+(p/'group.go.part').read_text()+s[idx:]
(p/'native.patch').write_text(''.join(difflib.unified_diff(a.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
