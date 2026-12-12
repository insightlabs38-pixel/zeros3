from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func (r *remoteStore) readAtCtx(ctx context.Context, key string, size int64, p []byte, off int64, cached bool) error {'
assert s.count(a)==1
b='''var ma2047DemandTrace atomic.Pointer[func(string,int64,int64,int)]
'''+a+'''
 if trace:=ma2047DemandTrace.Load();trace!=nil&&cached&&len(p)>0{(*trace)(key,size,off,len(p))}
'''
p.write_text(s.replace(a,b,1))
