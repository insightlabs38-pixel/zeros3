from pathlib import Path
p=Path(__file__).resolve().parent
q=p/'src/zeros3.go'
s=q.read_text()
a=s.index('func (s *Store) remoteOffload(opt RemoteOffloadOptions)')
b=s.index('// errOffloadShared',a)
r=s[a:b]
def one(x,y):
 global r
 assert r.count(x)==1,x
 r=r.replace(x,y,1)
one('owners := map[int32]map[string]struct{}{}','owners := map[int32]offloadOwnerSet{}')
a1=r.index('			set := owners[loc.pack]')
b1=r.index('\n		}',a1)
r=r[:a1]+'''   owner:=owners[loc.pack]
   if owner.more!=nil {
    if len(owner.more)<=remoteCohortKeys{owner.more[root]=struct{}{}}
   }else if owner.first==""{
    owner.first=root
    owners[loc.pack]=owner
   }else if owner.first!=root{
    owner.more=map[string]struct{}{owner.first:{},root:{}}
    owners[loc.pack]=owner
   }'''+r[b1:]
one('remoteCohort(owners[int32(i)], opt.ignoreCohorts)','owners[int32(i)].cohort(opt.ignoreCohorts)')
pos=s.index('func planRemoteObjects')
pfx='''type offloadOwnerSet struct{
 first string
 more map[string]struct{}
}
func(o offloadOwnerSet)cohort(ignore bool)string{
 if o.more!=nil||o.first==""||ignore{return remoteCohort(o.more,ignore)}
 h:=sha256.New()
 h.Write([]byte(o.first))
 h.Write([]byte{0xff})
 return hex.EncodeToString(h.Sum(nil))
}

'''
# Keep the existing documentation attached to the grouping function.
i=s.rindex('// planRemoteObjects',0,pos)
q.write_text(s[:i]+pfx+s[i:a]+r+s[b:])
t=(p.parent/'ma1255/receipt_test.go').read_text().replace('ma1255','ma1258').replace('MA1255OrdinaryCohorts','MA1258OrdinaryCohorts')
t=t.replace(' "slices"\n','').replace(' "runtime"\n','').replace(' "sync/atomic"\n','')
x=t.index('type ma1258Owner')
y=t.index('func TestMA1258OrdinaryCohorts',x)
t=t[:x]+'''func TestMA1258CohortIDs(t *testing.T){
 for _,n:=range []int{0,1,2,3,64,65,66}{
  legacy:=map[string]struct{}{}
  var got offloadOwnerSet
  for i:=range n{
   root:=fmt.Sprintf("current\\x00b\\x00key-%04d",n-i)
   legacy[root]=struct{}{}
   if n==1{got.first=root}else{
    if got.more==nil{got.more=map[string]struct{}{}}
    got.more[root]=struct{}{}
   }
  }
  for _,ignore:=range []bool{false,true}{
   if got.cohort(ignore)!=remoteCohort(legacy,ignore){t.Fatal("cohort differs",n,ignore)}
  }
 }
}
'''+t[y:]
t=t.replace(';ma1258Observe=nil','')
x=t.index('  var stamps []string')
y=t.index('  o.Apply=true',x)
t=t[:x]+'''  baseline,e:=s.remoteOffload(o);mustOK(t,e)
  if baseline.Packs<48||baseline.Bundles<1{t.Fatal("wide fixture did not exercise bundle membership",baseline)}
  want,e:=json.Marshal(baseline);mustOK(t,e)
  second,e:=s.remoteOffload(o);mustOK(t,e)
  got,e:=json.Marshal(second);mustOK(t,e)
  if !bytes.Equal(want,got){t.Fatal("dry report changed")}
'''+t[y:]
t=t.replace('o.Apply=true;ma1258Use.Store(true)','o.Apply=true').replace('old.Packs','baseline.Packs').replace('old.Bundles','baseline.Bundles')
t=t.replace('  deep,e:=s.Verify(true);','  t.Logf("aliases=%d packs=%d groups=%d exact_signed=3",aliases,app.Packs,app.Bundles)\n  deep,e:=s.Verify(true);')
(p/'src/ma1258_test.go').write_text(t)
