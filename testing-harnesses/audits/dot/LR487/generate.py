from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'lr485/src/zeros3.go').read_text()
a='var lr485ByteTiles atomic.Bool'
assert s.count(a)==1
s=s.replace(a,a+'\nvar lr487ArenaMode atomic.Int32')
a='''   codec byte
 }
 encode:=func(i int,hold bool)(entry,error){'''
b='''   codec byte
   area int
 }
 mode:=lr487ArenaMode.Load()
 var arena []byte
 if mode>0{arena=make([]byte,0,16<<10)}
 encode:=func(i int,hold bool)(entry,error){'''
assert s.count(a)==1
s=s.replace(a,b)
a='''   if hold{data=bytes.Clone(data)}
   return entry{i,logical,data,codec},nil'''
b='''   area:=-1
   if hold{
      if mode==0 {data=bytes.Clone(data)}else if mode==1||(!ok&&codec!=packCodecRaw){
        area=len(arena)
        arena=append(arena,data...)
        data=arena[area:len(arena):len(arena)]
      }
   }
   return entry{i,logical,data,codec,area},nil'''
assert s.count(a)==1
s=s.replace(a,b)
a='''   m,err:=encode(i,true)'''
assert s.count(a)==1
s=s.replace(a,'''   previous:=len(arena)
   m,err:=encode(i,true)''')
a='''      if err:=flush();err!=nil||b.limitHit{return err}
   }
   manifests=append(manifests,m)'''
b='''      if err:=flush();err!=nil||b.limitHit{return err}
      if mode>0&&previous>0 {
        copy(arena,arena[previous:])
        arena=arena[:len(arena)-previous]
        relocate:=func(e *entry){
           if e.area<0{return}
           n:=len(e.payload)
           e.area-=previous
           e.payload=arena[e.area:e.area+n:e.area+n]
        }
        relocate(&m)
        if hasBody{relocate(&body)}
      }
   }
   manifests=append(manifests,m)'''
assert s.count(a)==1
s=s.replace(a,b)
(p/'src/zeros3.go').write_text(s)
