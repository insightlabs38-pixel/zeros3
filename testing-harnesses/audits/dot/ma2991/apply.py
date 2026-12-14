from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m="var ma2990Order atomic.Int32"
assert s.count(m)==1
s=s.replace(m,m+"\nvar ma2991Choices atomic.Int64",1)
old="""	var order []uint32
	if len(manList) > 1 && len(manList) < 1<<31 {
		st := s.packSnap()"""
new="""	var order []uint32
	st := s.packSnap()
	schedule := true
	if mode==2 {
		schedule=false
		eligible:=len(manList)>=768 && len(st.packs)>packHandleSlots && remoteBodyCount.Load()==0
		for _,level:=range st.levels{if level.run!=nil{eligible=false;break}}
		if eligible {
			const width=64
			gains:=0
			for sample:=0;sample<4;sample++ {
				start:=(len(manList)-width)*sample/3
				var cache [packHandleSlots]int32
				next,miss,positive:=0,0,0
				for _,k:=range manList[start:start+width]{
					loc,ok:=st.lookup(k.sha)
					if !ok {continue}
					positive++
					tag:=loc.pack+1
					if slices.Contains(cache[:],tag){continue}
					miss++
					cache[next]=tag
					next=(next+1)%len(cache)
				}
				if positive>=width/2 && 3*miss>=positive { gains++ }
			}
			schedule=gains>=2
		}
		if schedule {ma2991Choices.Add(1);mode=1}
	}
	if schedule && len(manList)>1 && len(manList)<1<<31 {"""
assert s.count(old)==1
Path(sys.argv[2]).write_text(s.replace(old,new,1))
