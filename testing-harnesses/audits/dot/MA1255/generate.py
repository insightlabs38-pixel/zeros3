from pathlib import Path
p=Path(__file__).resolve().parent
f=p/'src/zeros3.go'
s=f.read_text()
a=s.index('func (s *Store) remoteOffload(opt RemoteOffloadOptions)')
b=s.index('// errOffloadShared',a)
r=s[a:b]
def one(x,y):
 global r
 assert r.count(x)==1,x
 r=r.replace(x,y,1)
one('owners := map[int32]map[string]struct{}{}','''owners := map[int32]map[string]struct{}{}
  altOwners := map[int32]ma1255Owner{}
  alt:=ma1255Use.Load()''')
one('			set := owners[loc.pack]', '''   if alt{
     owner:=altOwners[loc.pack]
     if owner.many!=nil{
      if len(owner.many)<=remoteCohortKeys{owner.many[root]=struct{}{}}
     }else if owner.first==""{
      owner.first=root;altOwners[loc.pack]=owner
     }else if owner.first!=root{
      owner.many=map[string]struct{}{owner.first:{},root:{}};altOwners[loc.pack]=owner
     }
     return
   }
			set := owners[loc.pack]''')
one('cands = append(cands, offloadMember{info: p, mod: fi.ModTime(), cohort: remoteCohort(owners[int32(i)], opt.ignoreCohorts)})','''  cohort:=""
  if alt {
   o:=altOwners[int32(i)]
   if o.many!=nil || o.first==""{
    cohort=remoteCohort(o.many,opt.ignoreCohorts)
   }else if !opt.ignoreCohorts{
    h:=sha256.New()
    h.Write([]byte(o.first));h.Write([]byte{0xff})
    cohort=hex.EncodeToString(h.Sum(nil))
   }
  }else{cohort=remoteCohort(owners[int32(i)],opt.ignoreCohorts)}
  cands=append(cands,offloadMember{info:p,mod:fi.ModTime(),cohort:cohort})''')
one('groups := planRemoteObjects(cands, opt)','''groups := planRemoteObjects(cands, opt)
 if ma1255Observe!=nil{ma1255Observe(groups,owners,altOwners)}''')
f.write_text(s[:a]+r+s[b:])
