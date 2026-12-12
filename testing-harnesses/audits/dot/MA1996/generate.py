from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='func (r *remoteStore) readAtCtx(ctx context.Context, key string, size int64, p []byte, off int64, cached bool) error {'
assert s.count(a)==1
b='var ma1996ReadChoice atomic.Pointer[func(*remoteStore,string,int64,int,bool)bool]\n\n'+a+'''
	if pick:=ma1996ReadChoice.Load();pick!=nil {
		cached=(*pick)(r,key,off,len(p),cached)
	}
'''
p.write_text(s.replace(a,b,1))
