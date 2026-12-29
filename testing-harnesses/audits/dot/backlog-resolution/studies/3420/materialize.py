import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('v.inc&^uint32(0x22c2) != 0','v.inc&^uint32(0xa2c2)!=0')
one('flags&^uint32(0x80000) != 0','flags&^uint32(0x10080000)!=0||flags&0x10000000!=0&&(v.inc&0x8000==0||flags&0x80000!=0||kind==0xa000)')
one('func (v *ExtFSView) mapRange(r ExtFSNode, lo, hi int64, fn func(k, n, p int64, zero bool) error) error {','func(v *ExtFSView)mapRange(r ExtFSNode,lo,hi int64,fn func(k,n,p int64,zero bool)error)error{\n if r.Flags&0x10000000!=0{return extBad("inline bytes have no physical data block mapping")}')
one('q := p[:take]\n\tclear(q)\n\tacl :=','q:=p[:take];clear(q)\n if r.Flags&0x10000000!=0{a,b,e:=v.inlineRegions(r);if e!=nil{return 0,e};data:=append(append([]byte(nil),a...),b...);copy(q,data[off:off+take]);if take<int64(len(p)){return int(take),io.EOF};return int(take),nil}\n acl:=')
one('if r.Mode&0xf000 != 0x4000 || r.Size <= 0 || r.Size%v.block != 0 {','if r.Mode&0xf000==0x4000&&r.Flags&0x10000000!=0{return v.listInlineDir(r,fn)}\n if r.Mode&0xf000!=0x4000||r.Size<=0||r.Size%v.block!=0{')
one('func (v *ExtFSView) Xattrs(n uint32) ([]FileTreeXattr, error) {\n\tr, e := v.Inode(n)\n\tif e != nil {\n\t\treturn nil, e\n\t}\n\tb := r.raw','func(v *ExtFSView)Xattrs(n uint32)([]FileTreeXattr,error){r,e:=v.Inode(n);if e!=nil{return nil,e};return v.xattrsNode(r,false)}\n func(v *ExtFSView)xattrsNode(r ExtFSNode,internal bool)([]FileTreeXattr,error){\n b:=r.raw;var e error')
one('out := map[string][]byte{}\n\tparse := func','out:=map[string][]byte{};hasInline:=false\n parse:=func')
one('name := prefix + raw\n\t\t\tif _, exists := out[name]; exists {','name:=prefix+raw\n if name=="system.data"{if r.Flags&0x10000000==0||external{return extBad("invalid inline system.data placement")};hasInline=true}\n if _,exists:=out[name];exists{')
one('names := make([]string, 0, len(out))\n\tfor name := range out {','if r.Flags&0x10000000!=0&&!hasInline{return nil,extBad("missing inline system.data")};if !internal{delete(out,"system.data")}\n names:=make([]string,0,len(out));for name:=range out{')
s+='\n'+p.joinpath('inline.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
