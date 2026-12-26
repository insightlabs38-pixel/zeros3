import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2]);a=s.index('func repCLEncodeAt(');z=s.index('\n// Port source: zeros3-z3/pez3/pez3.go',a+20)
v=s[a:z].replace('func repCLEncodeAt(','func traceCLEncode1892(').replace('repIXNewSortedRefSpool(cfg.TempDir, maxReferences, 256<<20)','traceSortedNew1892(cfg.TempDir,maxReferences,256<<20)')
assert v.count('traceSortedNew1892')==1
(d/'stock_oracle_test.go').write_text('package main\nimport("encoding/binary";"fmt";"io";"sort")\n'+v)
