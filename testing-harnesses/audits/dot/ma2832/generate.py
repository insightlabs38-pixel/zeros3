#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
i=s.index('func (r *retireSet) hide(')
j=s.index('\n}\n',i)+3
f=s[i:j]
o='''	r.mu.Lock()
	defer r.mu.Unlock()
	var idx []int32'''
n='''	r.mu.Lock()
	defer r.mu.Unlock()
	if ma2832Mode!="stock" && len(r.m)==0 {
		return st
	}
	if ma2832Mode=="pending" && len(r.m)<=64 {
		swapped:=false
		for _,e:=range r.m {
			if e!=nil && e.swapped {swapped=true;break}
		}
		if !swapped {return st}
	}
	var idx []int32'''
assert f.count(o)==1
f=f.replace(o,n,1)+'\n\nvar ma2832Mode = os.Getenv("MA2832_MODE")\n'
Path(b).write_text(s[:i]+f+s[j:])
