from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (r *rawSampler) savingOf(')
j=s.index('// benefit is u\'s expected',i)
p=s[i:j]
old='if ma4170Enabled.Load(){return r.ma4170SavingOf(u,es,limit)}'
assert p.count(old)==1
p=p.replace(old,'')
old='''es = slices.DeleteFunc(es, func(e packEntry) bool { return isPackDict(e.codec) || !r.live.has(e.sha) })
	var total int64
 for _,e:=range es{total+=int64(e.logical)}'''
# The untouched stock function remains independently callable.
assert p.count(old)==1
p=p.replace(old,'''var total int64
    es=slices.DeleteFunc(es,func(e packEntry)bool{
        if isPackDict(e.codec)||!r.live.has(e.sha){return true}
        total+=int64(e.logical)
        return false
    })''')
b.write_text(s[:i]+p+s[j:])
