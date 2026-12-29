from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
a=old.index('func VerifyFileTreeRangeProof(');b=old.index('\ntype ftRangeProof struct',a);h=old[a:b]
i=h.index('\tif gen == 0');j=h.index('\tout := make([]FileTreeProofResult')
signature=h[:i]
parser='func ftOpenProofEnvelope(tree string,gen uint64,commit [32]byte,prefix,wire []byte,maxWire int64)(*ftRangeProof,error){\n'+h[i:j]+'return p,nil\n}\n'
api=signature+'p,e:=ftOpenProofEnvelope(tree,gen,commit,prefix,wire,maxWire);if e!=nil{return nil,e}\n'+h[j:]
s=old[:a]+api+'\n'+parser+'\n'+p.joinpath('metadata.go.txt').read_text()+'\n'+old[b:]
a=s.index('// FileTreeProofRange is an ordered');b=s.index('func (r *FileTreeReader) Stat(',a)
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
new=s[:a]+part+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
