import pathlib,difflib,sys,subprocess
p=pathlib.Path(__file__).parent;base=pathlib.Path(sys.argv[1]);old=base.read_text();s=old
a='func pqPlanPandasRows(meta *tcFields, all []*tcFields, groups []int, names []string) (*pqPandasProjection, error) {'
b='func pqPlanPandasRows(meta *tcFields, all []*tcFields, groups []int, names,reserved []string) (*pqPandasProjection, error) {'
assert s.count(a)==1;s=s.replace(a,b)
a='if name == "" || slices.Contains(names, name) {';assert s.count(a)==1;s=s.replace(a,'if name == "" || slices.Contains(names, name)||slices.Contains(reserved,name) {')
a='for i := 1; slices.Contains(names, name); i++ {';assert s.count(a)==1;s=s.replace(a,'for i := 1; slices.Contains(names, name)||slices.Contains(reserved,name); i++ {')
a='''\tif len(kept) == len(names) && !unchangedRows && !renamedIndex {
\t\tvar e error
\t\tpandasPlan, e = pqPlanPandasRows(meta, all, groups, names)'''
b='''    shownNames:=make([]string,0,len(kept));shownSeen:=map[string]bool{}
    for _,i:=range kept{name:=names[i];to:=m.rename[name];if to==""{to=name};if shownSeen[to]{return refuse("duplicate projected column %q",to)};shownSeen[to]=true;shownNames=append(shownNames,to)}
\tif len(kept)>0 && !unchangedRows {
\t\tvar e error
\t\tpandasPlan, e = pqPlanPandasRows(meta, all, groups, names,shownNames)'''
assert s.count(a)==1;s=s.replace(a,b)
a=s.index('\n\tif meta.index(5) >= 0 {',s.index('func (m *pqMeta) project'))
b=s.index('\n\tfoot := tcAppendFields(nil, meta)',a)
oldblock=s[a:b];assert 'pqArrowSchema' in oldblock and 'pqGeo(v, columns)'in oldblock
s=s[:a]+'''
    if len(kept)!=len(names)||renamedIndex{
        materialized:="";if pandasPlan!=nil{materialized=pandasPlan.name}
        if e:=pqProjectColumnMetadata(meta,newGroups,have,schema,names,kept,m.rename,materialized,len(groups)!=len(all));e!=nil{return nil,0,e}
    }
'''+s[b:]
s+='\n'+p.joinpath('arrow-edit.go.txt').read_text()+'\n'+p.joinpath('column.go.txt').read_text()
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';s=subprocess.check_output([gofmt],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
