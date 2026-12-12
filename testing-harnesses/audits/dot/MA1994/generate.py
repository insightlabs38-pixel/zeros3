from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func (r *remoteStore) readAtCtx(ctx context.Context, key string, size int64, p []byte, off int64, cached bool) error {'
assert s.count(a)==1
s=s.replace(a,'''var ma1994DemandTrace atomic.Pointer[func(*remoteStore,string,int64,int,bool)]
'''+a+'''
	if sample := ma1994DemandTrace.Load(); sample != nil {
		(*sample)(r,key,off,len(p),cached)
	}
''',1)
p.write_text(s)
