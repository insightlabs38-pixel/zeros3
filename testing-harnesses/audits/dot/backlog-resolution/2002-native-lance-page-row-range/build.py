from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent
base=Path('/tmp/zs-resume/studies/1991/final/zeros3.go');s=base.read_text();o=s
def rep(a,b):
 global o
 assert o.count(a)==1,(a[:100],o.count(a));o=o.replace(a,b,1)
# Use stable source anchors only; build is intentionally deferred until exact predecessor qualification.
rep('func lancePlanProjection(ctx context.Context, r io.ReaderAt, size int64, src ComposeSource, names []string, ids []int32) (*lanceProjPlan, error) {',(d/'rows-core.txt').read_text()+'\nfunc lancePlanProjection(ctx context.Context, r io.ReaderAt, size int64, src ComposeSource, names []string, ids []int32, cut *lanceProjRows) (*lanceProjPlan, error) {')
rep('schema, yes, e := lanceProjOne(desc, 1, 2)','var total uint64\n if cut!=nil { rows,ok,err:=lanceProjOne(desc,2,0);if err!=nil||!ok||cut.lo>=cut.hi||cut.hi>rows.v{return nil,fmt.Errorf("invalid Lance row interval")};total=rows.v }\n schema, yes, e := lanceProjOne(desc, 1, 2)')
rep('b, e = p.remap(b, a, false)','if cut!=nil { b,e=p.remapRows(b,a,total,cut,maj!=0||minor!=3) } else { b,e=p.remap(b,a,false) }')
rep('descriptor = lanceProjBytes(descriptor, 1, schemaOut)\n\t\t} else {','descriptor = lanceProjBytes(descriptor, 1, schemaOut)\n\t\t} else if f.f==2&&cut!=nil { descriptor=binary.AppendUvarint(descriptor,2<<3);descriptor=binary.AppendUvarint(descriptor,cut.hi-cut.lo) } else {')
a='func (s *Store) LanceProject(ctx context.Context, tree string, gen uint64, source string, names []string, ids []int32, dest, output string) (LanceProjectionResult, error) {'
rep(a,a+'\nreturn s.lanceProjectCut(ctx,tree,gen,source,names,ids,dest,output,nil)\n}\nfunc(s *Store) LanceProjectRows(ctx context.Context,tree string,gen uint64,source string,names []string,ids []int32,lo,hi uint64,dest,output string)(LanceProjectionResult,error){return s.lanceProjectCut(ctx,tree,gen,source,names,ids,dest,output,&lanceProjRows{lo,hi})}\nfunc(s *Store) lanceProjectCut(ctx context.Context,tree string,gen uint64,source string,names []string,ids []int32,dest,output string,cut *lanceProjRows)(LanceProjectionResult,error){')
rep('lancePlanProjection(ctx, f, f.Info.Size, src, names, ids)','lancePlanProjection(ctx, f, f.Info.Size, src, names, ids,cut)')
rep('out := f.String("output", "projection.lance", "destination path")','out := f.String("output", "projection.lance", "destination path")\nlo:=f.Int64("row-start",-1,"inclusive page-aligned row");hi:=f.Int64("row-end",-1,"exclusive page-aligned row")')
rep('x, e := s.LanceProject(context.Background(), f.Arg(0), *gen, f.Arg(1), names, ids, f.Arg(2), *out)','var x LanceProjectionResult\nif *lo<0&&*hi<0{x,e=s.LanceProject(context.Background(), f.Arg(0), *gen, f.Arg(1), names, ids, f.Arg(2), *out)}else{if *lo<0||*hi<0{fail(fmt.Errorf("both row endpoints are required"))};x,e=s.LanceProjectRows(context.Background(),f.Arg(0),*gen,f.Arg(1),names,ids,uint64(*lo),uint64(*hi),f.Arg(2),*out)}')
# Update the new command help string only where present.
o=o.replace('[-output FILE] SOURCE FILE DEST|new','[-output FILE] [-row-start N -row-end N] SOURCE FILE DEST|new')
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
