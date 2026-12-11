from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'lr478/src/zeros3.go').read_text()
flag='var lr478ReuseRanks atomic.Bool'
assert s.count(flag)==1
s=s.replace(flag,flag+'\nvar lr479Decorate atomic.Bool')
a=s.index('if comp!=nil && comp.lr473Manifest!=nil && t==tierHot && len(batch)>=128')
b=s.index('if workers := maintWorkers();',a)
old=s[a:b]
a='group:=make([]compactCandidate,0,len(batch))'
assert old.count(a)==1
new=old.replace(a,a+'''
        if lr479Decorate.Load(){
          order:=make([]uint64,0,len(batch)/2)
          kinds:=make([]byte,len(batch))
          for i,c:=range batch{
             rank:=comp.lr478Rank(c.sum)
             if rank!=0{
                order=append(order,uint64(rank)<<32|uint64(uint32(i)))
                kinds[i]=1
             }else if comp.lr473Manifest(c.sum){kinds[i]=2}
          }
          slices.Sort(order)
          for _,r:=range order{group=append(group,batch[uint32(r)])}
          for i,k:=range kinds{if k==2{group=append(group,batch[i])}}
          for i,k:=range kinds{if k==0{group=append(group,batch[i])}}
          batch=group
        }else{
''')
j=new.index('batch=group',new.index('}else{')+1)+len('batch=group')
new=new[:j]+'\n        }'+new[j:]
a=s.index(old)
s=s[:a]+new+s[a+len(old):]
(p/'src/zeros3.go').write_text(s)
t=(q/'lr478/src/lr478_rank_stage_test.go').read_text().replace('LR478','LR479')
t=t.replace('lr478ReuseRanks.Store(projected)','lr478ReuseRanks.Store(true)\n lr479Decorate.Store(projected)')
t=t.replace('defer lr478ReuseRanks.Store(false)','defer lr478ReuseRanks.Store(false)\n defer lr479Decorate.Store(false)')
t=t.replace('reuse=%t','decorate=%t')
(p/'src/lr479_rank_stage_test.go').write_text(t)
