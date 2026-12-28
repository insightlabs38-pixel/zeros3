import pathlib,difflib,sys,subprocess
p=pathlib.Path(__file__).parent;base=pathlib.Path(sys.argv[1]);old=base.read_text();s=old
a='func pqArrowSubsetGeo(v, old, next []byte) ([]byte, error) {'
b='''func pqArrowSubsetGeo(v,old,next []byte)([]byte,error){return pqArrowReplaceSchemaMetadata(v,old,next,"geo")}
func pqArrowReplaceSchemaMetadata(v, old, next []byte,keyName string) ([]byte, error) {'''
assert s.count(a)==1;s=s.replace(a,b)
a='if !bytes.Equal(key, []byte("geo")) {';assert s.count(a)==1;s=s.replace(a,'if !bytes.Equal(key, []byte(keyName)) {')
# Replace Geo-specific errors within generic helper only.
a=s.index('func pqArrowReplaceSchemaMetadata');b=s.index('func pqUpdateRowSubsetGeo',a)
part=s[a:b].replace('unrecognized embedded Arrow GeoParquet schema','unrecognized embedded Arrow schema metadata').replace('inconsistent embedded Arrow GeoParquet metadata','inconsistent embedded Arrow schema metadata');s=s[:a]+part+s[b:]
a='''\tif groups == nil {
\t\tfor i := range all {
\t\t\tgroups = append(groups, i)
\t\t}
\t}

\tzero := 0'''
b='''\tif groups == nil {
\t\tfor i := range all {
\t\t\tgroups = append(groups, i)
\t\t}
\t}
    var pandasPlan *pqPandasProjection
    unchangedRows:=len(groups)==len(all); seenGroups:=map[int]bool{}
    for i,g:=range groups{if g<0||g>=len(all)||seenGroups[g]{return refuse("invalid or duplicate row group %d",g)};seenGroups[g]=true;unchangedRows=unchangedRows&&i==g}
    renamedIndex:=false;for name,to:=range m.rename{renamedIndex=renamedIndex||to!=""&&to!=name}
    if len(kept)==len(names)&&!unchangedRows&&!renamedIndex{
        var e error;pandasPlan,e=pqPlanPandasRows(meta,all,groups,names);if e!=nil{return nil,0,e}
    }

\tzero := 0'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\tif meta.index(5) >= 0 {
\t\tvar kvs []*tcFields'''
b='''    if pandasPlan!=nil{
        if e:=pandasPlan.materialize(meta,newGroups,newSchema,len(kept),&total,literal);e!=nil{return nil,0,e}
        if e:=pandasPlan.update();e!=nil{return nil,0,e}
    }
\tif meta.index(5) >= 0 {
\t\tvar kvs []*tcFields'''
assert s.count(a)==1;s=s.replace(a,b)
s+='\n'+p.joinpath('pandas.go.txt').read_text()+'\n'+p.joinpath('arrow.go.txt').read_text()
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'
s=subprocess.check_output([gofmt],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
