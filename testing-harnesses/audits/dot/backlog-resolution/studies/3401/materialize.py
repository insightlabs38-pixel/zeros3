import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('type ExtFSView struct {','type ExtFSView struct {\n hashSeed [4]uint32\n hashFlags uint32\n routeCache map[uint32]*extRoutePlan')
one('v.checksum = v.ro&0x400 != 0','v.checksum=v.ro&0x400!=0\n for i:=range v.hashSeed{v.hashSeed[i]=extLE32(b,0xec+4*i)};v.hashFlags=extLE32(b,0x160)')
one('found := false\n\t\tvar next ExtFSNode\n\t\tif e = v.ListDir','if v.owner!=nil&&node.Flags&0x1000!=0{next,found,e:=v.lookupHTree(node,name);if e!=nil{return ExtFSNode{},e};if !found{return ExtFSNode{},os.ErrNotExist};node=next;continue}\n found:=false\n var next ExtFSNode\n if e=v.ListDir')
one('func (v *ExtFSView) listHTree(r ExtFSNode, fn func(ExtFSEntry) error) error {','func(v *ExtFSView)listHTree(r ExtFSNode,fn func(ExtFSEntry)error)error{return v.listHTreeProof(r,fn,nil)}\n func(v *ExtFSView)listHTreeProof(r ExtFSNode,fn func(ExtFSEntry)error,proof *extRouteProof)error{')
start=s.index('\tleaf := func(b []byte) error {',s.index('func(v *ExtFSView)listHTreeProof'))
end=s.index('\n\twalk = func',start)
leaf=s[start:end].replace('\tleaf := func(b []byte) error {','func(v *ExtFSView)extHTreeLeaf(r ExtFSNode,b []byte,match string,fn func(ExtFSEntry)error)error{',1)
leaf=leaf.replace('\n\t\t\t\tx, e := v.Inode(n)','\n if match!=""&&string(name)!=match{at+=rec;continue}\n x,e:=v.Inode(n)',1)
s=s[:start]+s[end:]
one('var walk func([]byte, int, int) error\n\n\twalk = func(b []byte, off, depth int) error {','if proof!=nil{proof.version=root[28];if proof.version<=2&&v.hashFlags&3==2{proof.version+=3}else if proof.version<=2&&v.hashFlags&3!=1{proof.disable()};if proof.version>5{proof.disable()}}\n var walk func([]byte,int,int,uint64,uint64)error\n walk=func(b []byte,off,depth int,lower,upper uint64)error{')
one('hv := uint32(0)\n\t\t\tif i > 0 {\n\t\t\t\thv = extLE32(b, at)\n\t\t\t\tif hv < prev {','hv:=uint32(0)\n if i>0{hv=extLE32(b,at)\n if hv<prev{')
one('prev = hv\n\t\t\tk := int64(extLE32(b, at+4))','prev=hv\n lo:=uint64(hv);if i==0{lo=lower};hi:=upper;if i+1<count{hi=uint64(extLE32(b,at+8))};if proof!=nil&&(lo<lower||hi>upper||lo>hi){proof.disable()}\n k:=int64(extLE32(b,at+4))')
one('if e = walk(z, 8, depth-1); e != nil {','if e=walk(z,8,depth-1,lo,hi);e!=nil{')
one('} else if e = leaf(z); e != nil {\n\t\t\t\treturn e\n\t\t\t}', '}else{if proof!=nil{proof.leaf(lo,hi,k)};if e=v.extHTreeLeaf(r,z,"",func(x ExtFSEntry)error{if proof!=nil{proof.name(x,lo,hi)};return fn(x)});e!=nil{return e}}')
one('if e = walk(root, 32, int(root[30])); e != nil {','if e=walk(root,32,int(root[30]),0,1<<32);e!=nil{')
s+='\n'+leaf+'\n'+p.joinpath('route.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
