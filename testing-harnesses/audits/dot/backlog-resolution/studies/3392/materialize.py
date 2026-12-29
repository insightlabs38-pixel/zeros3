import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('flags&^uint32(0x80000) != 0','flags&^uint32(0x81000)!=0||flags&0x1000!=0&&kind!=0x4000')
one('if r.Mode&0xf000 != 0x4000 || r.Size <= 0 || r.Size%v.block != 0 {','if r.Mode&0xf000 != 0x4000 || r.Size <= 0 || r.Size%v.block != 0 {')
one('b := make([]byte, v.block)\n\tdot, dotdot := false, false','if r.Flags&0x1000!=0{return v.listHTree(r,fn)}\n b:=make([]byte,v.block);dot,dotdot:=false,false')
one('int(extLE16(b, at+4)), int(b[at+6]), b[at+7]','extDirRecLen(b,at+4,v.block),int(b[at+6]),b[at+7]')
s+='\n'+p.joinpath('htree.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
