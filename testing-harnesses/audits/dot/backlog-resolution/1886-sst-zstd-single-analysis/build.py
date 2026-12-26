import pathlib,sys,difflib
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text()
a=s.index('func repSSEncode(');z=s.index('// Port source: zeros3-z3/sstz3/encode.go\n// restartInterval',a)
old=s[a:z]
new=old.replace('} else {\n\t\t\tdec, cmds, err = repSSDecodeBlock(rb, lim)\n\t\t}', '} else if rb.Comp() == repSSCompZstd {\n\t\t\tdec, bl.Zstd, err = repSSanalyzeZstdBlock(rb.Payload, lim)\n\t\t} else {\n\t\t\tdec, cmds, err = repSSDecodeBlock(rb, lim)\n\t\t}').replace('\n\t\tif rb.Comp() == repSSCompZstd {\n\t\t\t_, bl.Zstd, err = repSSanalyzeZstdBlock(rb.Payload, lim)\n\t\t\tif err != nil {\n\t\t\t\treturn nil, repSSSizes{}, st, err\n\t\t\t}\n\t\t}', '')
assert old!=new and new.count('repSSanalyzeZstdBlock(')==1
out=s[:a]+new+s[z:]
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
(d/'stock_oracle_test.go').write_text('package main\nimport("bytes";"crypto/sha256";"encoding/binary";"io")\n'+old.replace('func repSSEncode(','func stockSSEncode1886('))
