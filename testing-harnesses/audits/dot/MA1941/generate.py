from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
head='type authSimilarityRun struct {'
assert s.count(head)==1
s=s.replace(head,head+'\n ma1941Max []uint32\n ma1941Occupied []uint64',1)
i=s.index('var errAuthSimilarityRun')
s=s[:i]+'var ma1941Build bool // controlled by isolated native replay only\n\n'+s[i:]
a=s.index('func openAuthSimilarityRun(');b=s.index('// lookup bounds reads',a)
v=s[a:b]
old='var prev uint32'
assert v.count(old)==1
v=v.replace(old,'''if ma1941Build && layout.prefix>=12{
   r.ma1941Max=make([]uint32,256)
   r.ma1941Occupied=make([]uint64,(1<<layout.prefix)/64)
  }
  var prev uint32''',1)
old='var lastFeature uint64'
assert v.count(old)==1
v=v.replace(old,'var bucketMax uint32\n '+old,1)
old='r.highestID = max(r.highestID, id)\n\t\t}\n\t}'
assert v.count(old)==1
v=v.replace(old,'''bucketMax=max(bucketMax,id)
  }
  r.highestID=max(r.highestID,bucketMax)
  if bucketMax!=0 && r.ma1941Max!=nil{
   group:=bucket>>(layout.prefix-8)
   r.ma1941Max[group]=max(r.ma1941Max[group],bucketMax)
   r.ma1941Occupied[bucket>>6]|=uint64(1)<<uint(bucket&63)
  }
 }''')
s=s[:a]+v+s[b:]
a=s.index('func (q *authSimilarityQuery) postingWindow(')
b=s.index('// authSoftLimit',a)
v=s[a:b]
v=v.replace('postingWindow(feature uint64, limit int)','ma1941Window(feature uint64, limit, mode int)',1)
old="""if len(best) == scanLimit && run.highestID <= best[0] {
			continue
		}"""
assert v.count(old)==1
v=v.replace(old,old+'''
  if mode!=0 && run.ma1941Max!=nil{
   upper:=run.ma1941Max[feature>>56]
   if mode&1!=0&&(upper==0||len(best)==scanLimit&&upper<=best[0]){continue}
   if mode&2!=0{
    bucket:=feature>>(64-run.prefix)
    if run.ma1941Occupied[bucket>>6]&(uint64(1)<<(bucket&63))==0{continue}
   }
  }
''',1)
s=s[:b]+v+s[b:]
p.write_text(s)
