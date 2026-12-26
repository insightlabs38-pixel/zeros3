import pathlib,sys,difflib
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text();a=s.index('func repSNReplay(');z=s.index('// Port source: zeros3-z3/thriftcompactz3/compact.go',a);old=s[a:z]
x='\t\t\tfor k := pos; k < end; k++ {\n\t\t\t\tif child[k] != child[k-int(c.Off)] {\n\t\t\t\t\treturn fmt.Errorf("%w: command %d copy differs from the child at %d", repSNErrMismatch, i, k)\n\t\t\t\t}\n\t\t\t}'
target='\t\t\tif !bytes.Equal(child[pos:end], child[pos-int(c.Off):end-int(c.Off)]) {\n'+''.join('\t'+l+'\n' for l in x.splitlines())+'\t\t\t}'
assert old.count(x)==1
new=old.replace(x,target)
(d/'standalone'/'fast_test.go').write_text('package main\nimport("bytes";"encoding/binary";"fmt";"io")\n'+new.replace('func repSNReplay(', 'func fastReplay1898(',1))
# Native patch only if this independently measured reference supports it.
out=s[:a]+new+s[z:];(d/'candidate-reference.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
