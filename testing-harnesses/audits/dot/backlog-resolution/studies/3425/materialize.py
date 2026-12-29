import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('LogicalBytes, DataMapped, HoleBytes, NamedBytes, CopiedBytes, VerifiedBytes int64','LogicalBytes,DataMapped,InlineBytes,HoleBytes,NamedBytes,CopiedBytes,VerifiedBytes int64')
one('if n.Size > 0 {\n\t\t\t\t\tif e := v.mapRange(n, 0, (n.Size+v.block-1)/v.block,','if n.Size>0&&n.Flags&0x10000000!=0{b:=make([]byte,n.Size);if _,e:=v.readNodeAt(n,b,0);e!=nil{return e};got,e:=h.WriteAt(b,0);if e!=nil||int64(got)!=n.Size{return cmp.Or(e,io.ErrShortWrite)};res.InlineBytes+=n.Size\n }else if n.Size>0{if e:=v.mapRange(n,0,(n.Size+v.block-1)/v.block,')
one('res.HoleBytes = res.LogicalBytes - res.DataMapped','res.HoleBytes=res.LogicalBytes-res.DataMapped-res.InlineBytes')
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
