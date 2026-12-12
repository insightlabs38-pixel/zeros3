from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2220/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) remoteOffload(');z=s.index('// errOffloadShared defers',a);q=s[a:z]
needle='owners := map[int32]map[string]struct{}{}'
assert q.count(needle)==1
q=q.replace(needle,'''var owners map[int32]map[string]struct{}
 var compact map[int32]ma2222Set
 if ma2222Compact.Load(){compact=map[int32]ma2222Set{}}else{owners=map[int32]map[string]struct{}{}}''')
old='''set:=owners[loc.pack]
   if set==nil{set=map[string]struct{}{};owners[loc.pack]=set}
   if len(set)<=remoteCohortKeys {set[root]=struct{}{}}'''
assert q.count(old)==1
q=q.replace(old,'''if compact!=nil{
    set:=compact[loc.pack]
    if !set.shared {
     if set.first=="" {
      set.first=root
      compact[loc.pack]=set
     }else if root!=set.first {
      if set.more==nil {
       set.more=map[string]struct{}{set.first:{},root:{}}
       compact[loc.pack]=set
      }else{
       set.more[root]=struct{}{}
       if len(set.more)>remoteCohortKeys{compact[loc.pack]=ma2222Set{shared:true}}
      }
     }
    }
    return
   }
   '''+old)
old='cands = append(cands, offloadMember{info: p, mod: fi.ModTime(), cohort: remoteCohort(owners[int32(i)], opt.ignoreCohorts)})'
assert q.count(old)==1
q=q.replace(old,'''var cohort string
  if compact!=nil {
   x:=compact[int32(i)]
   switch {
   case opt.ignoreCohorts:
   case x.shared:cohort="shared"
   case x.more!=nil||x.first=="":cohort=remoteCohort(x.more,false)
   default:
    h:=sha256.New()
    h.Write([]byte(x.first))
    h.Write([]byte{0xff})
    cohort=hex.EncodeToString(h.Sum(nil))
   }
  }else{cohort=remoteCohort(owners[int32(i)],opt.ignoreCohorts)}
  cands=append(cands,offloadMember{info:p,mod:fi.ModTime(),cohort:cohort})''')
needle='root:=fmt.Sprint(scope)+"\\x00"+bucket+"\\x00"+key'
assert q.count(needle)==1
q=q.replace(needle,'''var root string
  if ma2222Shortcut.Load(){
   if prevRoot!=""&&scope==prevScope&&bucket==prevBucket&&key==prevKey{
    ma2222RootReuses.Add(1);root=prevRoot
   }else{
    root=scope.String()+"\\x00"+bucket+"\\x00"+key
    prevScope,prevBucket,prevKey,prevRoot=scope,bucket,key,root
   }
  }else{root=fmt.Sprint(scope)+"\\x00"+bucket+"\\x00"+key}''')
needle='rr, err := s.reachabilityScanOpts'
assert q.count(needle)==1
q=q.replace(needle,'var prevScope rootScope\n var prevBucket,prevKey,prevRoot string\n '+needle)
p.write_text(s[:a]+'''type ma2222Set struct {first string;more map[string]struct{};shared bool}
var ma2222Compact,ma2222Shortcut atomic.Bool
var ma2222RootReuses atomic.Int64

'''+q+s[z:])
