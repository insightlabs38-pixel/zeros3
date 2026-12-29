import pathlib,sys,subprocess,difflib,re
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
def sub(s,pattern,replacement):
 s,n=re.subn(pattern,lambda m:replacement,s,count=1);assert n==1,pattern;return s
s=sub(old,r'legacyLZ4\s+bool','legacyLZ4, modernLZ4 bool')
s=sub(s,r'v.incompat&\^uint32\(4\) != 0','v.incompat&^uint32(5) != 0')
s=sub(s,r'v.legacyLZ4 = erofs16\(b, 84\) != 0','v.legacyLZ4 = erofs16(b,84)!=0 && v.incompat==0\n v.modernLZ4=erofs16(b,84)!=0 && v.incompat==1\n if v.incompat&1!=0&&!v.modernLZ4{return nil,erofsBad("unsupported compact compression profile")}')
s=sub(s,r'layout != 0 && layout != 1 && layout != 2 && layout != 4','layout != 0 && layout != 1 && layout != 2 && layout != 3 && layout != 4 || layout == 3 && !v.modernLZ4')
s=sub(s,r'if n.Layout == 1 \{\s*return v.readLegacyAt\(n, p, off\)\s*\}','if n.Layout==1{return v.readLegacyAt(n,p,off)}\n if n.Layout==3{return v.readCompactAt(n,p,off)}')
s=sub(s,r'func erofsLegacyLZ4\(raw, dst \[\]byte\) error \{','func erofsLegacyLZ4(raw,dst []byte)error{return erofsLZ4Target(raw,dst,false)}\nfunc erofsLZ4Target(raw,dst []byte,exact bool)error{')
s=sub(s,r'if token&15 != 0 \{\s*return erofsBad\("LZ4 final literal token"\)\s*\}','if token&15!=0 || exact&&ip!=len(raw){return erofsBad("LZ4 final literal token or encoded extent")}')
s+='\n'+p.joinpath('compact.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
