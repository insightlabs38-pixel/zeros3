from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1201/src/zeros3.go').read_text().replace('ma1201','ma1207')
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('mode==4||mode==5||mode==6','mode>=4')
one('if mode==6{slots/=2}','if mode>=6{slots/=2}')
x='''case 3,4,5,6:
    head,tail:=first+(slots+1)/2,last-slots/2
    ma1207Skipped.Add(bytes-slots*remotePageBytes)
    admit=func(idx int64)bool{return idx<head||idx>tail}'''
one(x,x+'''
   case 7,8:
    k:=int64(3);if mode==8{k=5}
    n:=last-first+1
    var islands [5][2]int64
    for i:=int64(0);i<k;i++{
      lo,hi:=first+i*n/k,first+(i+1)*n/k
      take:=min(hi-lo,slots/k+int64(0));if i<slots%k&&take<hi-lo{take++}
      start:=lo+(hi-lo-take)/2
      if i==0{start=lo};if i==k-1{start=hi-take}
      islands[i]=[2]int64{start,start+take}
    }
    ma1207Skipped.Add(bytes-slots*remotePageBytes)
    admit=func(idx int64)bool{for _,r:=range islands[:k]{if r[0]<=idx&&idx<r[1]{return true}};return false}''')
(p/'src/zeros3.go').write_text(s)
