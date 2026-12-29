from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
a=old.index('// ParquetALPVectorLimits bounds')
x=old[a:]
def repl(a,b):
 global x
 assert x.count(a)==1,(a,x.count(a))
 x=x.replace(a,b)
repl('r.root.Commitment(), sha256.Sum256(p.Raw))','r.root.Commitment(), sha256.Sum256(p.Raw),nil)')
repl('root, footer [32]byte) (ParquetALPVectorBatchInfo, error)','root, footer [32]byte, prepared *pqALPPreparedPage) (ParquetALPVectorBatchInfo, error)')
s=x.index('\tif group >= len(p.RowGroups) || column >= len(p.Columns) {')
e=x.index('\tstart, end := pg.PayloadOff(), pg.End()',s)
oldblock=x[s:e]
newblock=''' rg,c,spec,width,e:=pqALPColumnProfile(p,group,column)
 if e!=nil{return fail(e)}
 if prepared==nil{
  var one pqALPPreparedPage
  e=pqALPScanColumn(rd,p,rg,c,spec,l,func(ordinal int)bool{return ordinal==page},func(_ int,pg repPQPage,base int64){one=pqALPPreparedPage{Page:pg,RowBase:base,Found:true}})
  if e!=nil{return fail(e)}
  prepared=&one
 }
 if !prepared.Found{return fail(fmt.Errorf("ALP selected page/row count"))}
 pg,rowBase:=&prepared.Page,prepared.RowBase
'''
assert x.count(oldblock)==1;x=x.replace(oldblock,newblock)
anchor='func pqALPReadPage('
helpers=r'''
type pqALPPreparedPage struct{
 Page repPQPage
 RowBase int64
 Found bool
 HeaderWire int64
}

func pqALPColumnProfile(p *repPQFile,group,column int)(rg *repPQRowGroup,c *repPQChunk,spec repPQColumn,width int,e error){
 if group<0||column<0||group>=len(p.RowGroups)||column>=len(p.Columns){e=fmt.Errorf("ALP rowgroup/column");return}
 rg=&p.RowGroups[group];c=&rg.Chunks[column];spec=p.Columns[column]
 switch spec.Phys{case 4:width=4;case 5:width=8}
 if width==0||spec.MaxDef<0||spec.MaxDef>1||spec.MaxRep!=0||(c.Codec!=repPQCodecNone&&c.Codec!=repPQCodecZstd)||c.NumValues!=rg.NumRows{e=fmt.Errorf("unsupported ALP column profile")}
 return
}

// Every header in this column is still traversed and every row counted.
// Only descriptors of requested pages are retained, never a new authority.
func pqALPScanColumn(rd *pqALPReadBudget,p *repPQFile,rg *repPQRowGroup,c *repPQChunk,spec repPQColumn,l ParquetALPVectorLimits,want func(int)bool,take func(int,repPQPage,int64))error{
 var rows int64
 ordinal:=0
 e:=p.Pages(rd,c,func(pg *repPQPage,_ []byte)error{
  if pg.Type!=repPQPageData||pg.NumValues<0||int(pg.NumValues)>l.MaxPageValues||int64(pg.NumValues)>rg.NumRows-rows{return fmt.Errorf("unsupported flat ALP page geometry")}
  if want(ordinal){
   if pg.Enc!=10||(c.Codec==repPQCodecNone&&pg.Comp!=pg.Uncomp)||(spec.MaxDef==1&&pg.DefEnc!=repPQEncRLE){return fmt.Errorf("unsupported selected ALP page")}
   take(ordinal,*pg,rows)
  }
  rows+=int64(pg.NumValues);ordinal++;return nil
 })
 if e!=nil{return e}
 if rows!=rg.NumRows{return fmt.Errorf("ALP selected page/row count")}
 return nil
}

'''
assert x.count(anchor)==1;x=x.replace(anchor,helpers+anchor)
repl('WireRead excludes the shared footer. No partial result is returned on failure.','WireRead excludes the shared footer. The first request in each column chunk accounts for its one validated header traversal. No partial result is returned on failure.')
repl('sharing the opened root and parsed footer. MaxWireRead and MaxDecodedBytes','sharing the opened root, parsed footer and one validated header traversal per selected column chunk. MaxWireRead and MaxDecodedBytes')
repl('root, footer := r.root.Commitment(), sha256.Sum256(p.Raw)\n\tout.Pages', '''root, footer := r.root.Commitment(), sha256.Sum256(p.Raw)
 groups:=map[[2]int][]int{}
 var order [][2]int
 for i,q:=range requests{
  k:=[2]int{q.Group,q.Column}
  if _,ok:=groups[k];!ok{order=append(order,k)}
  groups[k]=append(groups[k],i)
 }
 prepared:=make([]pqALPPreparedPage,len(requests))
 for _,k:=range order{
  rg,c,spec,_,e:=pqALPColumnProfile(p,k[0],k[1])
  if e!=nil{return fail(e)}
  slots:=make(map[int]int,len(groups[k]))
  for _,i:=range groups[k]{slots[requests[i].Page]=i}
  before:=rd.left
  e=pqALPScanColumn(rd,p,rg,c,spec,l,func(ordinal int)bool{_,ok:=slots[ordinal];return ok},
  func(ordinal int,pg repPQPage,base int64){i:=slots[ordinal];prepared[i]=pqALPPreparedPage{Page:pg,RowBase:base,Found:true}})
  if e!=nil{return fail(e)}
  for _,i:=range groups[k]{if !prepared[i].Found{return fail(fmt.Errorf("ALP selected page/row count"))}}
  prepared[groups[k][0]].HeaderWire=before-rd.left
 }
 out.Pages''')
repl('for _, q := range requests {\n\t\tpageLimits := l','for i, q := range requests {\n\t\tpageLimits := l')
repl('q.Vectors, pageLimits, root, footer)','q.Vectors, pageLimits, root, footer,&prepared[i])')
repl('out.Pages = append(out.Pages, v)','v.WireRead+=prepared[i].HeaderWire\n out.Pages = append(out.Pages, v)')
part=subprocess.check_output(['gofmt'],input=('package main\n'+x).encode()).decode().split('package main\n',1)[1]
new=old[:a]+part.strip('\n')+'\n'
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
