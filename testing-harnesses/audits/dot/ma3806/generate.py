from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]); s=a.read_text()
lo=s.index('type carRep struct')
hi=s.index('// encodeCAR analyses',lo)
p=s[lo:hi]
def once(x,y):
 global p
 assert p.count(x)==1,x
 p=p.replace(x,y)
once('\tidxMemo []byte','\tidxMemo []byte\n\tma3806Fence []int64\n\tma3806Payload int64')
once('func (rep *carRep) payloadSize() int64 {','''func (rep *carRep) payloadSize() int64 {
 if rep.ma3806Payload!=0 {return rep.ma3806Payload}''')
x='''	for i := uint64(0); i < n; i++ {
		var r carRef'''
once(x,''' var maRelative int64
 if ma3806Mode&2!=0 && n>=1024 {rep.ma3806Fence=make([]int64,0,(n+63)/64)}
'''+x)
once('''		rep.refs = append(rep.refs, r)
	}
	if p != len(b)''','''      if rep.ma3806Fence!=nil {
        if i%64==0 {rep.ma3806Fence=append(rep.ma3806Fence,maRelative)}
        maRelative+=rep.sectionLen(&r)
      }
      rep.refs=append(rep.refs,r)
   }
   if rep.ma3806Fence!=nil {rep.ma3806Payload=int64(len(binary.AppendUvarint(nil,uint64(len(rep.header))))+len(rep.header))+maRelative}
   if p != len(b)''')
once('int64(len(rep.indexBytes))+1024','int64(len(rep.indexBytes))+1024+8*int64(cap(rep.ma3806Fence))')
lo2=p.index('func carReadRange(')
q=p[lo2:]
p=p[:lo2]
assert q.count('idx = rep.indexBytesOrRebuilt()')==1
q=q.replace('idx = rep.indexBytesOrRebuilt()','if ma3806Mode&1==0 {idx = rep.indexBytesOrRebuilt()}')
x='''	var buf []byte
	for i := range rep.refs {'''
assert q.count(x)==1
q=q.replace(x,''' var buf []byte
 start:=0
 if off>=pos && len(rep.ma3806Fence)>0 {
   want:=off-pos
   j:=sort.Search(len(rep.ma3806Fence),func(i int)bool{return rep.ma3806Fence[i]>want})-1
   if j>=0 {pos+=rep.ma3806Fence[j];start=j*64}
 }
 for i:=start;i<len(rep.refs);i++ {''')
x='''		if err := emit(idx); err != nil {
			return err
		}'''
assert q.count(x)==1
q=q.replace(x,'''        if ma3806Mode&1==0 || pos<end {
          if ma3806Mode&1!=0 {idx=rep.indexBytesOrRebuilt()}
          if err:=emit(idx);err!=nil{return err}
        }''')
b.write_text(s[:lo]+p+q+s[hi:])
