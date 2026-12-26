import pathlib,sys,difflib
base=pathlib.Path(sys.argv[1]);final=pathlib.Path(sys.argv[2]);d=pathlib.Path(sys.argv[3]);s=base.read_text();f=final.read_text()
def part(x):
 a=x.index('func (w *patchMade) append(');z=x.index('\n// run writes the patch',a);return a,z,x[a:z]
a,z,old=part(s);_,_,direct=part(f)
direct=direct.replace('func (w *patchMade) append(', 'func (w *patchMade) appendPackedDirect(',1)
new=old.replace('out []byte, plain bool, begun *[3]bool) []byte {','out []byte, plain bool, begun *[3]bool) []byte {\n\tif len(w.xz[0])+len(w.xz[1])+len(w.xz[2]) >= 8<<10 {\n\t\treturn w.appendPackedDirect(out, plain, begun)\n\t}',1)+ '\n'+direct
out=s[:a]+new+s[z:];(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
(d/'stock_oracle_test.go').write_text('package main\nimport("encoding/binary")\n'+old.replace('func (w *patchMade) append(', 'func (w *patchMade) stockAppend1854(',1))
