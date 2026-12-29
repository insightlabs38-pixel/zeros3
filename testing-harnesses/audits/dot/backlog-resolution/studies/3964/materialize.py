from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
a=old.index('// ParquetALPVectorLimits bounds')
x=old[a:]
start=x.index('func (s *Store) FileTreeReadParquetALPVectors(')
head=x[:start];f=x[start:]
# Extract unchanged validation and shared resource opening from existing function.
validation=f[f.index('l.MaxFooter <= 0'):f.index(' {\n\t\treturn fail(fmt.Errorf("invalid ALP selection/budget"))')]
opening=f[f.index('\tr, e := s.FileTreeOpenReader'):f.index('\tif group >= len(p.RowGroups)')]
suffix=f[f.index('\tif group >= len(p.RowGroups)'):]
assert suffix.count('out.WireRead = l.MaxWireRead - rd.left')==1
suffix=suffix.replace('out.WireRead = l.MaxWireRead - rd.left','out.WireRead = before - rd.left')
assert suffix.count('root, footer := r.root.Commitment(), sha256.Sum256(p.Raw)')==1
suffix=suffix.replace('\troot, footer := r.root.Commitment(), sha256.Sum256(p.Raw)\n','')
# Preserve existing API's validation and aggregate wire count exactly.
wrapper=f[:f.index('\tif group >= len(p.RowGroups)')].replace('\tvar out ParquetALPVectorBatchInfo\n','')+'''
 result,e:=pqALPReadPage(ctx,r,rd,p,path,group,column,page,vectors,l,r.root.Commitment(),sha256.Sum256(p.Raw))
 if e!=nil{return fail(e)}
 result.WireRead=l.MaxWireRead-rd.left
 return result,nil
}
'''
# Old per-page helper already expects e in scope and no mutable shared parser state.
helper='''func pqALPReadPage(ctx context.Context,r *FileTreeReader,rd *pqALPReadBudget,p *repPQFile,path string,group,column,page int,vectors []int,l ParquetALPVectorLimits,root,footer [32]byte)(ParquetALPVectorBatchInfo,error){
 var out ParquetALPVectorBatchInfo
 fail:=func(e error)(ParquetALPVectorBatchInfo,error){return ParquetALPVectorBatchInfo{},e}
 before:=rd.left
 var e error
'''+suffix
newapi='''

// ParquetALPPageSelection is one distinct page and its ordered vector ordinals.
// Group is a row-group index; returned row indices remain relative to that group.
type ParquetALPPageSelection struct{
 Group,Column,Page int
 Vectors []int
}

// ParquetALPSelectionInfo returns page batches in request order.
// WireRead counts the shared footer once and all requested page work. Each page's
// WireRead excludes the shared footer. No partial result is returned on failure.
type ParquetALPSelectionInfo struct{
 Pages []ParquetALPVectorBatchInfo
 WireRead int64
}

// FileTreeReadParquetALPSelection reads distinct pages from one immutable file,
// sharing the opened root and parsed footer. MaxWireRead and MaxDecodedBytes
// are aggregate bounds; MaxPages bounds selection length. Per-page validation
// and physical/decoded offset semantics are identical to the single-page API.
func (s *Store) FileTreeReadParquetALPSelection(ctx context.Context,tree string,generation uint64,path string,requests []ParquetALPPageSelection,l ParquetALPVectorLimits)(ParquetALPSelectionInfo,error){
 var out ParquetALPSelectionInfo
 fail:=func(e error)(ParquetALPSelectionInfo,error){return ParquetALPSelectionInfo{},e}
 if len(requests)==0||len(requests)>l.MaxPages||'''+validation+'''{return fail(fmt.Errorf("invalid ALP selection/budget"))}
 seen:=make(map[[3]int]bool,len(requests))
 totalVectors:=0
 for _,q:=range requests{
  if q.Group<0||q.Column<0||q.Page<0||len(q.Vectors)==0||len(q.Vectors)>l.MaxDecodedBytes/4-totalVectors{return fail(fmt.Errorf("invalid ALP selection/budget"))}
  totalVectors+=len(q.Vectors)
  k:=[3]int{q.Group,q.Column,q.Page}
  if seen[k]{return fail(fmt.Errorf("duplicate ALP page"))};seen[k]=true
 }
'''+opening+'''
 root,footer:=r.root.Commitment(),sha256.Sum256(p.Raw)
 out.Pages=make([]ParquetALPVectorBatchInfo,0,len(requests))
 left:=l.MaxDecodedBytes
 for _,q:=range requests{
  pageLimits:=l;pageLimits.MaxDecodedBytes=left
  v,e:=pqALPReadPage(ctx,r,rd,p,path,q.Group,q.Column,q.Page,q.Vectors,pageLimits,root,footer)
  if e!=nil{return fail(e)}
  for _,vec:=range v.Vectors{left-=len(vec.Values)}
  if left<0{return fail(fmt.Errorf("ALP selection decoded budget"))}
  out.Pages=append(out.Pages,v)
 }
 if e:=ctx.Err();e!=nil{return fail(e)}
 out.WireRead=l.MaxWireRead-rd.left
 return out,nil
}
'''
part=subprocess.check_output(['gofmt'],input=('package main\n'+head+wrapper+helper+newapi).encode()).decode().split('package main\n',1)[1]
new=old[:a]+part.strip('\n')+'\n'
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
