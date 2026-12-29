import pathlib,sys,subprocess,difflib,re
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
def sub(s,pattern,replacement):
 s,n=re.subn(pattern,lambda m:replacement,s,count=1);assert n==1,pattern;return s
s=sub(old,r'type EROFSView struct \{','type EROFSView struct {\n legacyLZ4 bool')
s=sub(s,r'\|\| erofs16\(b, 84\) != 0','')
s=sub(s,r'v.root = uint64\(erofs16\(b, 14\)\)','v.legacyLZ4 = erofs16(b,84)!=0\n if v.legacyLZ4&&(v.block!=4096||v.incompat!=0){return nil,erofsBad("unsupported legacy compression profile")}\n v.root = uint64(erofs16(b,14))')
s=sub(s,r'layout != 0 && layout != 2 && layout != 4','layout != 0 && layout != 1 && layout != 2 && layout != 4 || layout == 1 && !v.legacyLZ4')
s=sub(s,r'func \(v \*EROFSView\) readNodeAt\(n EROFSNode, p \[\]byte, off int64\) \(int, error\) \{','func(v *EROFSView)readNodeAt(n EROFSNode,p []byte,off int64)(int,error){if n.Layout==1{return v.readLegacyAt(n,p,off)}')
s+='\n'+p.joinpath('legacy.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
