from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
needle="\tafter func()"
if needle not in s:
    needle="\tafter func()"
assert s.count(needle)==1
s=s.replace(needle,needle+"\n build func(*Store,string,int,func())(ma3230Arena,bool)")
old='''		a, ok := ma3227New(v.s, "b", baseBudget, v.after)
		var frozen ma3230Arena
		if ok {
			frozen, ok = ma3230Freeze(a, baseBudget)
		}'''
assert s.count(old)==1
s=s.replace(old,'''        var frozen ma3230Arena
        var ok bool
        if v.build!=nil {
            frozen,ok=v.build(v.s,"b",baseBudget,v.after)
        }else{
            var a ma3224Arena
            a,ok=ma3227New(v.s,"b",baseBudget,v.after)
            if ok{frozen,ok=ma3230Freeze(a,baseBudget)}
        }''')
b.write_text(s)
