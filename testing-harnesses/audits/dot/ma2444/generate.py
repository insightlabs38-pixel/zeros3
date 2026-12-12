from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
u=Path(sys.argv[2]).read_text()
a=u.index('func ma2439Cmp(');b=u.index('func ma2439Group(',a)
helpers=u[a:b]
a=b;b=u.index('func TestMA2439BoundedGroupedCursor',a)
x=u[a:b];z=x.index('now:=min(limit+1,len(rows))')
body='func ma2444CapturedGroups(rows []*multipartUpload,prefix,delim,key string,limit int)(p listMultipartUploadsPage){\n '+x[z:]
assert body.count('return\n}')==1
helpers='type ma2437Unit struct{k string;u *multipartUpload;group bool}\n'+helpers+body+'\nvar ma2444GroupMode atomic.Bool\nvar ma2444GroupSelections atomic.Uint64\n'
a=s.index('func (s *Store) ListMultipartUploads(');b=s.index('// multipartETag',a);x=s[a:b]
assert x.count('cp := prefix + remainder[:idx+len(delimiter)]')==1
x=x.replace('cp := prefix + remainder[:idx+len(delimiter)]','cp := up.key[:len(prefix)+idx+len(delimiter)]')
where='\ts.mu.Unlock()\n\tslices.SortFunc(out,'
assert x.count(where)==1
x=x.replace(where,'''	s.mu.Unlock()
	if ma2444GroupMode.Load() && delimiter != "" && maxUploads <= 1000 && len(out) >= 4096 && len(out) > 4*(maxUploads+1) {
		ma2444GroupSelections.Add(1)
		return ma2444CapturedGroups(out,prefix,delimiter,keyMarker,maxUploads),nil
	}
	slices.SortFunc(out,''')
p.write_text(s[:a]+helpers+x+s[b:])
