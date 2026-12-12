from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// remoteOffload uploads');z=s.index('var planned int64',a)
q=s[a:z]
def repl(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a))
 q=q.replace(a,b)
repl('// remoteOffload uploads','''var ma2349Mode atomic.Uint32
var ma2349Capture atomic.Bool
var ma2349LastPlan []string

type ma2349Roots struct {
 one string
 many map[string]struct{}
}
func (r ma2349Roots) size() int {
 if r.many!=nil{return len(r.many)}
 if r.one!=""{return 1}
 return 0
}
func (r ma2349Roots) add(key string)(ma2349Roots,bool){
 if r.many==nil {
  if r.one=="" {r.one=key;return r,true}
  if r.one==key {return r,false}
  r.many=map[string]struct{}{r.one:{},key:{}}
  r.one=""
  return r,true
 }
 r.many[key]=struct{}{}
 return r,false // map allocation is already linked in the parent
}
func (r ma2349Roots) cohort(ignore bool)string{
 if r.many!=nil||r.one==""||ignore{return remoteCohort(r.many,ignore)}
 h:=sha256.New()
 io.WriteString(h,r.one)
 h.Write([]byte{0xff})
 return hex.EncodeToString(h.Sum(nil))
}

// remoteOffload uploads''')
repl('owners := map[int32]map[string]struct{}{}','''mode:=ma2349Mode.Load()
 lazy:=mode==1||mode==4
 inline:=mode==3||mode==4
 owners := map[int32]map[string]struct{}{}
 var smallOwners map[int32]ma2349Roots
 if inline{smallOwners=map[int32]ma2349Roots{}}''')
repl('root := fmt.Sprint(scope) + "\\x00" + bucket + "\\x00" + key','''root:=""
  if !lazy{root=fmt.Sprint(scope)+"\\x00"+bucket+"\\x00"+key}''')
a1=q.index('\t\t\tset := owners[loc.pack]')
z1=q.index('\n\t\t}\n\t})',a1)
q=q[:a1]+'''   if inline{
    v:=smallOwners[loc.pack]
    if v.size()>remoteCohortKeys{continue}
    if root==""{root=fmt.Sprint(scope)+"\\x00"+bucket+"\\x00"+key}
    if out,changed:=v.add(root);changed{smallOwners[loc.pack]=out}
    continue
   }
   set:=owners[loc.pack]
   if len(set)>remoteCohortKeys{continue}
   if root==""{root=fmt.Sprint(scope)+"\\x00"+bucket+"\\x00"+key}
   if set==nil{set=map[string]struct{}{};owners[loc.pack]=set}
   set[root]=struct{}{}'''+q[z1:]
repl('cands = append(cands, offloadMember{info: p, mod: fi.ModTime(), cohort: remoteCohort(owners[int32(i)], opt.ignoreCohorts)})','''cohort:=""
   if inline{cohort=smallOwners[int32(i)].cohort(opt.ignoreCohorts)}else{cohort=remoteCohort(owners[int32(i)],opt.ignoreCohorts)}
   cands=append(cands,offloadMember{info:p,mod:fi.ModTime(),cohort:cohort})''')
repl('groups := planRemoteObjects(cands, opt)','''groups := planRemoteObjects(cands, opt)
 if ma2349Capture.Load(){
  ma2349LastPlan=ma2349LastPlan[:0]
  for _,g:=range groups{
   ma2349LastPlan=append(ma2349LastPlan,"GROUP")
   for _,m:=range g{ma2349LastPlan=append(ma2349LastPlan,m.info.id+":"+m.cohort)}
  }
 }
 ''')
p.write_text(s[:a]+q+s[z:])
