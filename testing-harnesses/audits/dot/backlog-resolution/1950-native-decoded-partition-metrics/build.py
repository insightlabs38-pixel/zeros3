import pathlib,sys,difflib,subprocess,os
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text();o=s
def one(a,b):
 global o
 assert o.count(a)==1,(a[:120],o.count(a));o=o.replace(a,b,1)
src=(d.parent/'1933/regression_test.go').read_text()
a=src.index('func decodedTableBounds1933(');z=src.index('func TestBacklogReference',a)
helper=src[a:z].replace('decodedTableBounds1933','tableDecodedBounds').replace('body []byte','open func(off,n int64)io.ReadCloser')
old='f, e := pqChunkFacts(bufio.NewReaderSize(bytes.NewReader(body[q.off:q.off+q.size]), 64<<10), q.size, q.codec, q.values, &leaf.t, false)'
new='rd:=open(q.off,q.size)\n f,e:=pqChunkFacts(bufio.NewReaderSize(rd,64<<10),q.size,q.codec,q.values,&leaf.t,false)\n closeErr:=rd.Close()\n if e==nil{e=closeErr}'
assert helper.count(old)==1;helper=helper.replace(old,new)
helper+='''
// Only a missing partition proof needs to decode pages on the table path.
// For deep verification, check synthesized/claimed partition statistics only
// when the manifest actually contains metrics that the footer lacks.
func tableMissingPartitionLeaves(mt *tableMatch,spec *iceSpec,claimed *tableFile) []int {
    wanted:=map[int]bool{}
    for _,f:=range spec.Fields {if f.Transform!="void"{wanted[f.Source]=true}}
    var leaves []int
    for c,id:=range mt.field {
        if !wanted[id]||mt.repeated[c]||c.leaf<0||c.leaf>=len(mt.file.stats){continue}
        s:=mt.file.stats[c.leaf]
        if s.nulls>=0&&(s.nulls==s.values||s.lo!=nil&&s.hi!=nil){continue}
        if claimed!=nil {
            _,nulls:=iceCountOf(claimed.nulls,id)
            if !nulls&&iceBoundOf(claimed.lower,id)==nil&&iceBoundOf(claimed.upper,id)==nil{continue}
        }
        leaves=append(leaves,c.leaf)
    }
    slices.Sort(leaves)
    return slices.Compact(leaves)
}
func tableFillDecodedPartitionStats(p *pqInfo,leaves []int,read func(off,n int64)([]byte,error),open func(off,n int64)io.ReadCloser) error {
    if len(leaves)==0{return nil}
    meta,e:=pqReadMeta(p.size,read,0);if e!=nil{return e}
    if e=meta.check();e!=nil{return e}
    if len(meta.selLeaves())!=len(p.leaves){return tableErr("decoded partition schema changed")}
    for _,i:=range leaves{
        x,yes,e:=tableDecodedBounds(meta,p,i,open)
        if e!=nil {
            if errors.Is(e,errFacts)||errors.Is(e,repPQErrUnsupported){continue}
            return e
        }
        if !yes{continue}
        old:=p.stats[i]
        if old.values!=x.values || old.nulls>=0&&old.nulls!=x.nulls {return tableErr("decoded partition values contradict footer")}
        t:=p.leaves[i].typ
        if old.lo!=nil&&x.lo!=nil&&t.compare(old.lo,x.lo)>0||old.hi!=nil&&x.hi!=nil&&t.compare(old.hi,x.hi)<0{return tableErr("decoded partition bounds contradict footer")}
        x.size=old.size
        p.stats[i]=x
    }
    return nil
}
func (e *tableEdit) decodePartitionSources(src tableSource,mt *tableMatch,spec *iceSpec)error{
    // Explicit partition trust is an operational tradeoff. Keep it cheap;
    // this path fills proof only for normal untrusted additions.
    if src.add.Trust||src.add.part!=nil{return nil}
    leaves:=tableMissingPartitionLeaves(mt,spec,nil)
    if len(leaves)==0{return nil}
    held:=e.v.s.rootSources();defer held.held.close()
    in,_,err:=held.held.open(&src.from)
    if err!=nil{return err}
    if in.size!=mt.file.size{return tableErr("partition source size changed")}
    read:=func(off,n int64)([]byte,error){
        b:=make([]byte,n);r:=in.open(off,n);defer r.Close();_,e:=io.ReadFull(r,b);return b,e
    }
    return tableFillDecodedPartitionStats(mt.file,leaves,read,in.open)
}

'''
anchor='// partition finds the one value of each field'
one(anchor,helper+anchor)
one('''\t\tf := tableFile{status: tableAdded, format: "PARQUET"}
\t\texact := matches[i].fill(&f)''','''\t\tf := tableFile{status: tableAdded, format: "PARQUET"}
        if err:=e.decodePartitionSources(src[i],matches[i],spec);err!=nil{return where(i,err)}
\t\texact := matches[i].fill(&f)''')
# Deep checker re-derives missing claimed partition statistics, preserving old
# footer checking for everything else. Reuse already open immutable tree file.
a=o.index('func (v *tableView) footer(');z=o.index('// ---- carrying out a change',a);f=o[a:z]
old='p, err := pqRead(h.Info.Size, func(off, n int64) ([]byte, error) {'
assert f.count(old)==1;f=f.replace(old,'read := func(off, n int64) ([]byte, error) {')
old='\t\treturn b, nil\n\t})\n\tif err != nil {'
assert f.count(old)==1;f=f.replace(old,'\t\treturn b, nil\n\t}\n p,err:=pqRead(h.Info.Size,read)\n\tif err != nil {')
old='\tvar x tableFile\n\texact := mt.fill(&x)'
assert f.count(old)==1;f=f.replace(old,'''    leaves:=tableMissingPartitionLeaves(mt,spec,f)
    if len(leaves)>0 {
        in:=h.composeInput()
        if err:=tableFillDecodedPartitionStats(p,leaves,read,in.open);err!=nil{return err}
    }
\tvar x tableFile
\texact := mt.fill(&x)''')
o=o[:a]+f+o[z:]
o=subprocess.run([os.environ.get('GOFMT','gofmt')],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
