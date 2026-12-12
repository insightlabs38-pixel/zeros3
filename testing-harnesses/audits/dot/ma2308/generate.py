from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func coverPackDict(');b=s.index('\nconst (',a); f=s[a:b]
new=f.replace('func coverPackDict(','''var ma2308Mode atomic.Int32
var ma2308Distinct atomic.Int64
var ma2308Grows atomic.Int64
var ma2308Slots atomic.Int64

func ma2308Cover(''')
x=new.index('\tfreq := make(');y=new.index('\n\tdict := make',x)
new=new[:x]+''' if budget>packDictMaxBytes || n>1<<17{return coverPackDict(recs,budget)}
 // Same 20-bit key as the dense representation, with frequency and
 // previous-record/segment counts sharing one packed slot. Sizing for
 // total input bounds occupancy even when every key is different.
 occupancyBound:=2*n
 if ma2308Mode.Load()==2 {occupancyBound=n+(n+1)/2}
 tableSize:=1<<bits.Len(uint(occupancyBound-1))
 tab:=make([]uint64,tableSize)
 used:=0
 ma2308Slots.Add(int64(len(tab)))
 mask:=len(tab)-1
 slot:=func(h uint32)*uint64{
  key:=uint64(h+1)<<32
  j:=int(h)&mask
  for tab[j]!=0&&tab[j]&0xffffffff00000000!=key{j=(j+1)&mask}
  return &tab[j]
 }
  buf:=make([]byte,0,n)
 for ri,r:=range recs{
  for i:=0;i+d<=len(r);i++{
   h:=hash(r[i:])
   q:=slot(h)
   if *q==0{
    *q=uint64(h+1)<<32
    used++
   }
   if uint16(*q>>16)!=uint16(ri+1){
    *q=(*q&0xffffffff00000000)|uint64(ri+1)<<16|uint64(uint16(*q)+1)
   }
  }
  buf=append(buf,r...)
 }
 ma2308Distinct.Add(int64(used))
 for i:=range tab{tab[i]&=0xffffffff0000ffff}
'''+new[y:]
x=new.index('\t\t\tfor i := lo;');y=new.index('\n\t\t\tif at < 0',x)
new=new[:x]+'''   for i:=lo;i+d<=hi;i++{
    q:=slot(hash(buf[i:]))
    if *q!=0 {
     if uint16(*q>>16)==0{score+=uint64(uint16(*q))}
     *q+=1<<16
    }
    if i-lo>=k-d+1{
     o:=slot(hash(buf[i-(k-d+1):]))
     if *o!=0{
      *o-=1<<16
      if uint16(*o>>16)==0{score-=uint64(uint16(*o))}
     }
    }
    if i-lo>=k-d && score>best{best,at=score,i-(k-d)}
   }
   for i:=max(lo,hi-k);i+d<=hi;i++{q:=slot(hash(buf[i:]));if *q!=0{*q&=0xffffffff0000ffff}}
'''+new[y:]
assert 'freq[hash(s[i:])] = 0' in new
new=new.replace('freq[hash(s[i:])] = 0','*slot(hash(s[i:])) &= 0xffffffffffff0000')
s=s[:b]+'\n'+new+s[b:]
needle='data := coverPackDict(sample(train, smallContextSample), smallContextBytes)'
assert s.count(needle)==1
s=s.replace(needle,'''cover:=coverPackDict
 if arm:=ma2308Mode.Load();arm==1||arm==2{cover=ma2308Cover}
 data:=cover(sample(train,smallContextSample),smallContextBytes)''')
p.write_text(s)
