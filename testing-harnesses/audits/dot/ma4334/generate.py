from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text();a=s.index('func partitionAuthoritySources(');z=s.index('// authReplLookahead',a);f=s[a:z]
x='\twidth := min(src.MaxBatchObjects, maxNativeBatchObjects)'
assert f.count(x)==1
f=f.replace(x,'''	mode:=ma4334Mode.Load()
	width := min(src.MaxBatchObjects, maxNativeBatchObjects)
	var arena []xmlContent
	var selected []uint64
	lo,hi,plainCount:=0,len(objects),0
	if mode&4!=0 && len(objects)>0 {selected=make([]uint64,(len(objects)+63)/64)}
	if mode&1!=0 && len(objects)>0 {arena=make([]xmlContent,len(objects))}
	var reuse []nativeBatchObject
	if mode&2!=0 && len(objects)>0 {reuse=make([]nativeBatchObject,min(width,len(objects)))}
''')
x='\t\trequest := make([]nativeBatchObject, n)'
assert f.count(x)==1
f=f.replace(x,'''		var request []nativeBatchObject
		if reuse==nil {request=make([]nativeBatchObject,n)} else {request=reuse[:n]}
''')
f=f.replace('plain = append(plain, obj)','if selected!=nil {idx:=start+i;selected[idx/64]|=1<<uint(idx%64);plainCount++} else if arena==nil {plain=append(plain,obj)} else {arena[lo]=obj;lo++}')
f=f.replace('authority = append(authority, obj)','if selected==nil {if arena==nil {authority=append(authority,obj)} else {hi--;arena[hi]=obj}}')
f=f.replace('\treturn authority, plain','''	if selected!=nil {
		if plainCount>0 {plain=make([]xmlContent,0,plainCount)}
		if plainCount<len(objects){authority=make([]xmlContent,0,len(objects)-plainCount)}
		for i,obj:=range objects{
			if selected[i/64]&(1<<uint(i%64))!=0 {plain=append(plain,obj)} else {authority=append(authority,obj)}
		}
	}
	if arena!=nil {
		if hi!=lo {panic("partition accounting")}
		if lo>0 {plain=arena[:lo:lo]}
		if hi<len(arena) {authority=arena[hi:len(arena):len(arena)];slices.Reverse(authority)}
	}
	return authority, plain''')
assert f.count('arena[lo]')==1 and f.count('arena[hi]')==1
q.write_text(s[:a]+f+s[z:])
