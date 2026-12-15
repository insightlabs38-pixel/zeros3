from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3622/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func ma3622CollectOwnedHistory(');j=s.index('// buildPruneFrames',i)
v=s[i:j]
def rep(old,new):
    global v
    assert v.count(old)==1,old
    v=v.replace(old,new,1)
rep('keys := slices.Sorted(maps.Keys(snap))','''mode:=ma3642PlanMode
	lazy:=mode>=2
	if mode==3&&keepLast!=nil{
		count:=0
		protect:=true
		for _,h:=range snap {
			if len(h)>*keepLast{protect=false;break}
			count+=len(h)
		}
		if protect{
			res.KeysMatched=len(snap)
			res.HistoricalExamined=count
			res.HistoricalRetained=count
			res.Versions=make([]historyPruneVersion,0)
			return res
		}
	}
	keys := slices.Sorted(maps.Keys(snap))''')
rep('reuse:=ma3622ReuseOwnedHeaders','reuse:=mode==1')
rep('if !reuse { selected=make([][]*historyVersionEntry,len(keys)) }','if !reuse&&!lazy { selected=make([][]*historyVersionEntry,len(keys)) }')
rep('if reuse {snap[key]=pick} else {selected[i]=pick}', '''if reuse {snap[key]=pick} else if !lazy{selected[i]=pick}else if len(pick)>0{
			if selected==nil{selected=make([][]*historyVersionEntry,len(keys))}
			selected[i]=pick
		}''')
rep('res.Versions = make([]historyPruneVersion, 0, total)','''res.Versions = make([]historyPruneVersion, 0, total)
	if lazy&&total==0{
		res.HistoricalRetained=res.HistoricalExamined
		return res
	}''')
s=s[:i]+'var ma3642PlanMode int\n\n'+v+s[j:]
b.write_text(s)
