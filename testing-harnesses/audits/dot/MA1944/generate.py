from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (r *authSimilarityRun) lookupNewestScratch(')
b=s.index('func (r *authSimilarityRun) ma1937StockRead(',a)
v=s[a:b].replace('lookupNewestScratch(', 'ma1944Lookup(',1)
old='''ids = ids[max(0, len(ids)-limit):]
	if borrowed {
		return ids, nil
	}
	return slices.Clone(ids), nil'''
assert v.count(old)==1
v=v.replace(old,'''startID:=max(0,len(ids)-limit)
 if borrowed {return scratch.matches[startID:len(ids)],nil}
 owned:=make([]uint32,len(ids)-startID)
 copy(owned,ids[startID:])
 return owned,nil''',1)
s=s[:b]+v+s[b:]
for old,newname in (('postingWindow','ma1944Window'),('ma1940Reuse','ma1944Reuse')):
 a=s.index(f'func (q *authSimilarityQuery) {old}(')
 b=s.index('\n}',a)+2
 v=s[a:b].replace(f'{old}(',f'{newname}(',1).replace('run.lookupNewestScratch(','run.ma1944Lookup(')
 s=s[:b]+'\n\n'+v+s[b:]
p.write_text(s)
