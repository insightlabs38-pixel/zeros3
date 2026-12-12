package main
import(
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "syscall"
 "testing"
)

func TestLR585LargerAuthorityRetentionHoldout(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 old,oldT,oldR:=agWanted,agTargetBytes,agCompactLive
 defer func(){agWanted,agTargetBytes,agCompactLive=old,oldT,oldR}()
 for _,target:=range []int64{32<<10,64<<10}{
 for _,stripe:=range []bool{false,true}{
  for _,threshold:=range []float64{.75,.55,.35}{
   t.Run(fmt.Sprintf("%d/%v/%.2f",target,stripe,threshold),func(t *testing.T){
    agWanted,agTargetBytes,agCompactLive=true,target,threshold
    l:=newAuthLab(t);defer l.close()
    s:=l.s
    type exp struct{k string; sha [32]byte}
    var overdue []exp
    var copied,reclaimed int64
    for cycle:=range 10{
     var expires []exp
     for i:=range 128{
      name:=fmt.Sprintf("c%02d/%02d",cycle,i)
      l.put(name,b5Text(uint64(6000+cycle*128+i),16<<10+(i%3)*4096))
      m:=l.man(name);sum,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
      mustOK(t,s.authEnsurePin(&authObj{sha:sum,man:m,bucket:"b",key:name}))
      keep:=(stripe&&i%4==0)||(!stripe&&i>=96)
      if !keep{expires=append(expires,exp{name,sum})}
     }
     if len(overdue)>0{
      shas:=make([][32]byte,0,len(overdue))
      for _,v:=range overdue{
       mustOK(t,s.DeleteObject("b",v.k));delete(l.want,v.k);shas=append(shas,v.sha)
      }
      zero:=0
      plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e)
      mustOK(t,s.ApplyHistoryPrune(&plan))
      mustOK(t,s.authRetireMany(shas,true))
     }
     overdue=expires
     rep,e:=s.agCompact(false);mustOK(t,e)
     copied+=rep.BytesCopied;reclaimed+=rep.BytesReclaimed
     list,e:=os.ReadDir(s.agDir());mustOK(t,e)
     var blocks,logical int64;var groups int
     for _,ent:=range list{
      if !strings.HasSuffix(ent.Name(),agSuffix){continue}
      st,e:=os.Stat(filepath.Join(s.agDir(),ent.Name()));mustOK(t,e)
      sys,ok:=st.Sys().(*syscall.Stat_t)
      if !ok{t.Fatal("native allocated block count unavailable")}
      blocks+=sys.Blocks*512;logical+=st.Size();groups++
     }
     if groups==0||blocks==0{t.Fatal("group fixture not exercised")}
     t.Logf("LR585 row target=%d stripe=%v threshold=%.2f cycle=%d groups=%d physical=%d logical=%d live=%d copied=%d copy_total=%d reclaimed=%d current=%d",target,stripe,threshold,cycle,groups,blocks,logical,rep.LiveBytes,rep.BytesCopied,copied,reclaimed,len(l.want))
    }
    l.close();l.open()
    l.exact("every surviving object after maintenance and reopen")
    l.verifyOK("final native authority groups")
   })
  }
 }
}
}
