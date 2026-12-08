from pathlib import Path
from sys import argv
support=Path(argv[2]).read_text()
s=Path(argv[1]).read_text().replace('MA680','MA693')
s=s.replace('"encoding/hex"','"encoding/hex"\n"crypto/sha256"\n"encoding/binary"\n"io"\n"sync/atomic"\n"syscall"')
s=s.replace('func TestMA693ObservedPlanKeyLifetime','func TestMA693PackedNativeLifecycle')
s=s.replace('if len(beforeKeys) == 0 {','loose := os.Getenv("MA693_PACK")!="packed"\n var active map[string]bool\n if len(beforeKeys) == 0 {')
a='\tmustOK(t, s.Close())'
assert s.count(a)==1
s=s.replace(a,'''var packed int64
 var moves []int
 if !loose {
  read,exists,_,_,close,bytes,_:=newTestPlanPack693(t,cacheRoot,"migrated")
  packed=bytes
  defer close()
  active=make(map[string]bool,len(beforeKeys))
  for _,k:=range beforeKeys {active[k]=true}
  testPlanEntry682=func(p string)([]byte,error){
   if active[filepath.Base(p)] { return read(p) }
   return os.ReadFile(p)
  }
  testPlanExist692=func(p string)bool{
   if active[filepath.Base(p)] && exists(p) {return true}
   _,err:=os.Stat(p);return err==nil
  }
  testPlanTouch692=true
  testPlanFinish693=func(complete bool, used map[string]bool){
   if !complete {return}
   n:=0
   for k:=range active {if !used[k] {delete(active,k);n++}}
   moves=append(moves,n)
  }
  defer func(){testPlanEntry682=nil;testPlanExist692=nil;testPlanTouch692=false;testPlanFinish693=nil}()
 }
 scoped:=pol
 scoped.Bucket="b"
 preScope,e:=s.AuthorityOptimize(t.Context(),scoped)
 mustOK(t,e)
 if len(moves)!=0 {t.Fatal("scoped optimizer mutated unrelated packed membership")}
 if preScope.Reuse==nil || preScope.Reuse.Skipped!=0 {t.Fatal("scope budget control")}
 mustOK(t, s.Close())''')
s=s.replace('after, e := os.ReadDir(cacheRoot)','''warm,e:=s.AuthorityOptimize(t.Context(),pol);mustOK(t,e)
 wr,e:=json.Marshal(warm.Planned);mustOK(t,e)
 if !bytes.Equal(wr,a){t.Fatal("warm plan differs")}
 if warm.Reuse==nil || warm.Reuse.Written!=0 || warm.Reuse.Skipped!=0 || warm.Reuse.OptionMisses!=0 {t.Fatalf("nonwarm repeat %+v",warm.Reuse)}
 if !loose && (len(moves)!=2 || moves[1]!=0) {t.Fatalf("packed liveness failed to converge %v",moves)}
 after, e := os.ReadDir(cacheRoot)''')
s=s.replace('var retained []string','''for k:=range active {have[k]=true}
 final:=make([]string,0,len(have)); for k:=range have {final=append(final,k)}
 slices.Sort(final)
 mustOK(t,os.WriteFile(filepath.Join(out,"final.txt"),[]byte(strings.Join(final,"\\n")+"\\n"),0600))
 t.Logf("MA693 mode=%s plan_sha=%x final_keys=%d final_sha=%x packed_bytes=%d removals=%v scoped=%+v after=%+v warm=%+v",os.Getenv("MA693_PACK"),sha256.Sum256(a),len(final),sha256.Sum256([]byte(strings.Join(final,"\\n"))),packed,moves,preScope.Reuse,newPlan.Reuse,warm.Reuse)
 var retained []string''')
b=support.index('func newTestPlanPack692(')
Path(argv[3]).write_text(s+'\n'+support[b:].replace('newTestPlanPack692','newTestPlanPack693'))
