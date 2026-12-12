from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type reachOpts struct');z=s.index('// maintMark is',a);q=s[a:z]
old='obs  rootObserver'
assert q.count(old)==1
q=q.replace(old,old+'\n ma2215Observer func(rootScope,string,string,*reachManifest,[]chunkRef)')
s=s[:a]+q+s[z:]
a=s.index('want := func(scope rootScope');z=s.index('mergeSteps :=',a);q=s[a:z]
assert q.count('if obs != nil {')==2
q=q.replace('if obs != nil {','if o.ma2215Observer!=nil{o.ma2215Observer(scope,bucket,key,m,refs)}\n if obs != nil {')
s=s[:a]+q+s[z:]
a=s.index('func (s *Store) remoteOffload(');z=s.index('// errOffloadShared defers',a);q=s[a:z]
x=q.index('rr, err := s.computeReachabilityObserved(false, func(')
y=q.index('\n\tif err != nil {',x)
q=q[:x]+'''mode:=ma2215Mode.Load()
 observe:=func(scope rootScope,bucket,key string,m *reachManifest, refs []chunkRef){
  var root string
  add:=func(sum [32]byte){
   loc,ok:=st.lookup(sum)
   if !ok||st.packs[loc.pack].tier!=tierCold{return}
   set:=owners[loc.pack]
   if set==nil {set=map[string]struct{}{};owners[loc.pack]=set}
   if len(set)<=remoteCohortKeys{
    if root==""{root=fmt.Sprint(scope)+"\\x00"+bucket+"\\x00"+key}
    set[root]=struct{}{}
   }
  }
  if m!=nil {
   for i:=range m.ends {add([32]byte(m.sums[i*32:i*32+32]))}
  } else {
   for _,c:=range refs{if sum,e:=decodeHexSHA256(c.SHA256);e==nil{add(sum)}}
  }
 }
 var rr reachabilityResult
 var err error
 if mode&2!=0 {
  rr,err=s.reachabilityScanOpts(reachOpts{ma2215Observer:observe})
  if err==nil&&mode&1==0{rr.materializeChunkMaps()}
 }else{
  oldObs:=func(scope rootScope,bucket,key string,refs []chunkRef){
   observe(scope,bucket,key,nil,refs)
  }
  if mode&1!=0{rr,err=s.reachabilityScan(false,oldObs)}else{rr,err=s.computeReachabilityObserved(false,oldObs)}
 }'''+q[y:]
# rs, err already exists in this scope; only rr is newly declared.
q=q.replace('var rr reachabilityResult\n var err error','var rr reachabilityResult')
old='for _, u := range s.packUsages(rr.live()) {'
assert q.count(old)==1
q=q.replace(old,'''var usages []packUsage
 if mode&1==0{usages=s.packUsages(rr.live())}else{usages=s.packUsagesLive(rr.liveSet())}
 for _,u:=range usages {''')
old='groups := planRemoteObjects(cands, opt)'
assert q.count(old)==1
q=q.replace(old,old+'''
 if ma2215Trace!=nil {
  for _,g:=range groups{
   ids:=make([]string,0,len(g))
   for _,x:=range g {ids=append(ids,x.info.id+"="+x.cohort)}
   ma2215Trace=append(ma2215Trace,strings.Join(ids,"/"))
  }
 }''')
p.write_text(s[:a]+'''var ma2215Mode atomic.Int32
var ma2215Trace []string

'''+q+s[z:])
