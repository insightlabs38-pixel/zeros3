import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
x='type ExtFSView struct {';assert s.count(x)==1;s=s.replace(x,x+'\n uuid [16]byte',1)
x='v.checksum = v.ro&0x400 != 0';assert s.count(x)==1;s=s.replace(x,'copy(v.uuid[:],b[104:120]);'+x,1)
s+='\n'+p.joinpath('delta.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
