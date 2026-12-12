from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2217/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('type reachOpts struct');z=s.index('// maintMark is',a);q=s[a:z]
old='obs  rootObserver'
assert q.count(old)==1
q=q.replace(old,old+'''
 // manifestObserver receives the same ordered, validated root stream as
 // obs, but can consume the decoded binary digests without hex conversion.
 manifestObserver func(rootScope,string,string,*reachManifest,[]chunkRef)''')
s=s[:a]+q+s[z:]
a=s.index('func (s *Store) reachabilityScanOpts(');z=s.index('want := func(scope rootScope',a);q=s[a:z]
assert q.count('if obs != nil {')==3
q=q.replace('if obs != nil {','if obs != nil || o.manifestObserver != nil {')
s=s[:a]+q+s[z:]
a=s.index('want := func(scope rootScope');z=s.index('mergeSteps :=',a);q=s[a:z]
needle='\tif obs != nil {'
assert q.count(needle)==2
q=q.replace(needle,'\tif o.manifestObserver != nil {o.manifestObserver(scope,bucket,key,m,refs)}\n'+needle)
s=s[:a]+q+s[z:]
a=s.index('func (s *Store) remoteOffload(');z=s.index('// errOffloadShared defers',a);q=s[a:z]
x=q.index('rr, err := s.reachabilityScan(false, func(');y=q.index('\n\tif err != nil {',x)
q=q[:x]+'''rr, err := s.reachabilityScanOpts(reachOpts{manifestObserver: func(scope rootScope,bucket,key string,m *reachManifest,refs []chunkRef){
  root:=fmt.Sprint(scope)+"\\x00"+bucket+"\\x00"+key
  add:=func(sum [32]byte){
   loc,ok:=st.lookup(sum)
   if !ok||st.packs[loc.pack].tier!=tierCold{return}
   set:=owners[loc.pack]
   if set==nil{set=map[string]struct{}{};owners[loc.pack]=set}
   if len(set)<=remoteCohortKeys {set[root]=struct{}{}}
  }
  if m!=nil {
   for i:=range m.ends {add([32]byte(m.sums[i*32:i*32+32]))}
  }else{
   for _,c:=range refs{if sum,err:=decodeHexSHA256(c.SHA256);err==nil{add(sum)}}
  }
 }})'''+q[y:]
p.write_text(s[:a]+q+s[z:])
