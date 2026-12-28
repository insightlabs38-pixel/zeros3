from pathlib import Path
import sys,difflib
p=Path('studies/3233');s=Path(sys.argv[1]).read_text()
a=s.index('func ipcPlanSourceNative(');b=s.index('// ArrowIPCStreamSource is',a);old=s[a:b]
sig='func ipcPlanSourceNative(r io.ReaderAt, size int64, l ipcLimitsNative) (ipcPlanNative, error) {'
assert old.count(sig)==1
new=old.replace(sig,sig+'\n return ipcWalkSourceNative(r,size,l,nil)\n}\n\nfunc ipcWalkSourceNative(r io.ReaderAt,size int64,l ipcLimitsNative,visit func(ipcFrameNative,int,int64,bool)error)(ipcPlanNative,error){')
new=new.replace('state := map[int64]int64{}','state := map[int64]int64{}\n recordIndex:=0')
new=new.replace('out.messages++\n\t\tswitch g.kind {','out.messages++\n var rowThis int64;var delta bool\n\t\tswitch g.kind {')
new=new.replace('if d == 1 {\n\t\t\t\told, ok := state[id]','if d == 1 {\n delta=true\n\t\t\t\told, ok := state[id]')
new=new.replace('out.rows += n','out.rows += n\n rowThis=n')
new=new.replace('at = g.end\n\t\tout.bodyEnd = at','if visit!=nil{if e:=visit(g,recordIndex,rowThis,delta);e!=nil{return fail(e)}};if g.kind==3{recordIndex++}\n at = g.end\n\t\tout.bodyEnd = at')
assert 'visit(g,recordIndex,rowThis,delta)' in new and 'delta=true' in new
s2=s[:a]+new+s[b:]+'\n'+p.joinpath('public.go.txt').read_text()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),s2.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
