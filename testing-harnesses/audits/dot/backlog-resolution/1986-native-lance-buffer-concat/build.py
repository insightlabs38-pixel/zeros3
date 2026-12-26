from pathlib import Path
import subprocess,difflib
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text()
a='func (b *repBuilder) encodeKind(k repKind, src io.ReaderAt, size int64) (*repObject, error) {'
assert s.count(a)==1
o=s.replace(a,(d/'implementation.txt').read_text()+'\n'+a,1)
a='\tswitch k {\n\tcase repAnalyzeELF:'
assert o.count(a)==1;o=o.replace(a,'\tswitch k {\n\tcase repAnalyzeLance:\n\t\treturn b.encodeLancePieces(src,size)\n\tcase repAnalyzeELF:',1)
a='\t\t\tif magic == repSSblockBasedMagic || magic == repSSpebbleMagic {'
assert o.count(a)==1;o=o.replace(a,'\t\t\tif string(tail[4:])=="LANC"{if _,ok:=lancePieceFooterAt(src,size);ok{return repAnalyzeLance,true}}\n'+a,1)
a='repKindSplice: "splice", repKindSource: "source"'
assert o.count(a)==1;o=o.replace(a,a+', repAnalyzeLance: "lance"',1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout;(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
