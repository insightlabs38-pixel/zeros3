from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'ma1291/src/ma1291_test.go').read_text().replace('ma1291','ma1294').replace('MA1291ProjectedPrune','MA1294ProjectedPruneDirect')
t=t.replace('"bytes"','"archive/tar"\n "compress/gzip"\n "io"\n "os"\n "bytes"')
g=(p.parent/'ma1291/project.go.txt').read_text()
a='func ma1291Project(payload []byte,strs []string,bucket,key string,keep *int,cutoff *time.Time)(list []historyPruneVersion, count int, ordered bool, err error){'
assert g.count(a)==1
g=g.replace(a,'''func ma1294Direct(dst []historyPruneVersion,payload []byte,strs []string,bucket string,key []byte,keep *int,cutoff *time.Time)(list []historyPruneVersion, count int, ordered bool, err error){
 list=dst
 start:=len(dst)
 var keyStr string
''')
g=g.replace('v:=historyPruneVersion{Bucket:bucket,Key:key,','if keyStr==""{keyStr=string(key)}\n    v:=historyPruneVersion{Bucket:bucket,Key:keyStr,')
g=g.replace('if !ordered{return nil,int(n),false,nil}','if !ordered{clear(list[start:]);return list[:start],int(n),false,nil}')
assert 'Key:keyStr' in g and 'clear(list[start:])' in g
a='func (s *Store) ma1294Plan'
i=t.index(a)
t=t[:i]+g+'\n'+t[i:]
a='if mode == 3 && view.from < 0 && gen != nil {'
assert t.count(a)==1
t=t.replace(a,'''if mode==4 && view.from<0 && gen!=nil {
     before:=len(res.Versions)
     next,n,ordered,e:=ma1294Direct(res.Versions,view.payload,gen.strs,opt.Bucket,view.key[len(opt.Bucket)+1:],opt.KeepLast,cutoff)
     if e!=nil{return base,s.nsFailed(e)}
     res.Versions=next
     if ordered {
       res.KeysMatched++;res.HistoricalExamined+=n
       for _,row:=range next[before:]{res.SelectedLogicalBytes+=row.Size}
       continue
     }
   }
   '''+a)
a='r, err = s.ma1294Plan(lane.o, mode+1)'
assert t.count(a)==1
t=t.replace(a,'r, err = s.ma1294Plan(lane.o, mode+2)')
a='func TestMA1294ProjectedPruneDirect'
i=t.index(a)
t=t[:i]+'''func ma1294Names(t *testing.T,n int)[]string{
 f,e:=os.Open("../../lr430/inputs/curl-8.14.1.tar.gz");mustOK(t,e);defer f.Close()
 z,e:=gzip.NewReader(f);mustOK(t,e);defer z.Close()
 tarReader:=tar.NewReader(z)
 names:=make([]string,0,n)
 for len(names)<n {
   h,e:=tarReader.Next()
   if e==io.EOF{break}
   mustOK(t,e)
   if h.Typeflag==tar.TypeReg{
      names=append(names,fmt.Sprintf("tenant-%02d/%s",len(names)%4,h.Name))
   }
 }
 if len(names)!=n{t.Fatal("not enough real names",len(names),n)}
 return names
}
func ma1294Mixed(t *testing.T,keys []string)(string,*Store){
 root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 for i,key:=range keys{
    for j:=0;j<2+(i%9);j++{
      _,e=s.PutObject("b",key,[]byte(fmt.Sprintf("metadata holdout %d/%d",i,j)),"text/plain",nil)
      mustOK(t,e)
    }
 }
 return root,s
}
'''+t[i:]
a='{"wide", 512, 3}, {"deep", 56, 20}'
assert t.count(a)==1
t=t.replace(a,a+',{"curl-names",256,10}')
a='root, s := pruneFixture(t, keys, dist.versions)'
assert t.count(a)==1
t=t.replace(a,'''var root string
 var s *Store
 if dist.name=="curl-names"{keys=ma1294Names(t,dist.keys);root,s=ma1294Mixed(t,keys)}else{root,s=pruneFixture(t,keys,dist.versions)}''')
(p/'src/ma1294_test.go').write_text(t)
