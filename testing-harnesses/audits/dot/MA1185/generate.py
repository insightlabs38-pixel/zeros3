from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1184/src/zeros3.go').read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('type reachOpts struct {','''type ma1185RootView func(scope rootScope,bucket,key string,m *reachManifest,refs []chunkRef)
type reachOpts struct {
 ma1185Obs ma1185RootView''')
one('''if obs != nil {
				obs(scope, bucket, key, m.chunkRefs())
			}''','''if obs!=nil{obs(scope,bucket,key,m.chunkRefs())}
 if o.ma1185Obs!=nil{o.ma1185Obs(scope,bucket,key,m,nil)}''')
one('''if obs != nil {
			obs(scope, bucket, key, refs)
		}''','''if obs!=nil{obs(scope,bucket,key,refs)}
 if o.ma1185Obs!=nil{o.ma1185Obs(scope,bucket,key,nil,refs)}''')
a=s.index('func (s *Store) remoteOffload(');b=s.index('\n}',a)+2
f=s[a:b]
x=f.index('observe :=');y=f.index('\n\tif err != nil {', x)
old=f[x:y]
assert 's.reachabilityScan(false, observe)' in old
new='''var rr reachabilityResult
 if !ma1185On.Load(){
 '''+old.replace('rr, err := s.reachabilityScan(false, observe)','rr, err = s.reachabilityScan(false, observe)',1)+'''
 }else{
 rr,err=s.reachabilityScanOpts(reachOpts{ma1185Obs:func(scope rootScope,bucket,key string,m *reachManifest,refs []chunkRef){
  root:=fmt.Sprint(scope)+"\\x00"+bucket+"\\x00"+key
  own:=func(sum [32]byte){
   loc,ok:=st.lookup(sum)
   if !ok||st.packs[loc.pack].tier!=tierCold{return}
   set:=owners[loc.pack]
   if set==nil{set=map[string]struct{}{};owners[loc.pack]=set}
   if len(set)<=remoteCohortKeys{set[root]=struct{}{}}
  }
  if m!=nil{
   for i:=range m.ends{own([32]byte(m.sums[i*32:i*32+32]))}
  }else{
   for _,ref:=range refs{if sum,e:=decodeHexSHA256(ref.SHA256);e==nil{own(sum)}}
  }
 }})
 }'''
s=s[:a]+f[:x]+new+f[y:]+s[b:]
(p/'src/zeros3.go').write_text(s)
