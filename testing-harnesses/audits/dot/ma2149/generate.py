from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agReadSeal(');b=s.index('// agScan lists',a)
q=s[a:b]
old='''p = p[k:]
	prev := int64(agHeaderLen)'''
assert q.count(old)==1
q=q.replace(old,'''p = p[k:]
    if ma2149Mode.Load()!=0 && cnt<=uint64(agTargetBytes/(agFrameOver+32)) && cnt<=uint64(len(p))/35 {
        ents = make([]agEnt,0,int(cnt))
    }
	prev := int64(agHeaderLen)''')
p.write_text(s[:a]+q+s[b:]+'\nvar ma2149Mode atomic.Int32\n')
