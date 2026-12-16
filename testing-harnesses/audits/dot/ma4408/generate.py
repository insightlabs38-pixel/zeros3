from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) remoteCleanSelect(');j=s.index('\n}',i)+3
old=s[i:j]
stock=old.replace('remoteCleanSelect(', 'ma4396RemoteCleanStock(').replace('now := time.Now()', 'now := ma4396Now').replace('os.Stat(p.path)', 'ma4396Stat(p.path)')
start=old.index('\ttype object');stop=old.index('\n\treturn out',start)
g='''	type object struct {
		size, live int64
		age time.Duration
		first int32
		rest []int32
	}
	var objs []object
	byKey:=map[string]int{}
	members:=0
	now:=ma4396Now
	for i,p:=range st.packs {
		b:=remoteBodyAt(p.path)
		if b==nil || st.isGone(uint32(i)){continue}
		pos,ok:=byKey[b.side.Key]
		if !ok{
			pos=len(objs)
			byKey[b.side.Key]=pos
			objs=append(objs,object{size:b.side.ObjectSize,age:-1,first:int32(i)})
		}else{
			objs[pos].rest=append(objs[pos].rest,int32(i))
		}
		o:=&objs[pos]
		o.live+=b.side.Size
		members++
		age:=time.Duration(0)
		if fi,err:=ma4396Stat(p.path);err==nil{age=max(now.Sub(fi.ModTime()),0)}
		if o.age<0||age<o.age{o.age=age}
	}
	if members==0{return nil}
	for _,u:=range usages{
		if b:=remoteBodyAt(st.packs[u.idx].path);b!=nil{
			if pos,ok:=byKey[b.side.Key];ok{
				objs[pos].live+=u.livePhysical()-b.side.Size
			}
		}
	}
	out:=make(map[int32]bool,members)
	for _,o:=range objs{
		cl:=c.clean(o.size,o.live,o.age)
		if cl{rep.RemoteCleanObjects++}
		out[o.first]=cl
		for _,m:=range o.rest{out[m]=cl}
	}'''
candidate=old[:start]+g+old[stop:]
b.write_text(s[:i]+candidate+'\n\n'+stock+s[j:])
