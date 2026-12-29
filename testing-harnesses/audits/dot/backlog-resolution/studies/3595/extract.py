import pathlib,sys,hashlib
p=pathlib.Path(sys.argv[1]);raw=p.read_bytes();assert hashlib.sha256(raw).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
s=raw.decode();a=s.index('const (\n\trcProbBits = 11');b=s.index('// lzrcDecode decodes src',a);c=s.index('func rcLit(');d=s.index('// ---- range encoder',c)
head='package main\nimport("fmt";"errors";"math/bits")\nvar errChunkCorrupt=errors.New("corrupt")\nconst patchMaxDict=64<<20\n'
print(head+s[a:b]+s[c:d])
