package main

import (
 "bytes"
 "errors"
 "fmt"
 "sync"
 "testing"
)

func TestLR773CompetingProofsAtOneCommittedCut(t *testing.T){
 const b="b"
 for _,profile:=range []string{"ungrouped","j2"}{
  t.Run(profile,func(t *testing.T){
   format:="";if profile=="j2"{format="j2"}
   t.Setenv("ZEROS3_JOURNAL_FORMAT",format)
   for _,shape:=range []string{"same_key","distinct_keys"}{
    t.Run(shape,func(t *testing.T){
     s,_:=newBucketStore(t)
     if (s.journal.group!=nil)!=(profile=="j2"){t.Fatal("wrong layout")}
     original:=lr769Cut(s.journal)
     const workers=8
     proofs:=make([]lr772Verified,workers)
     bodies:=make([][]byte,workers)
     for i:=range proofs{
      key:="target"
      if shape=="distinct_keys"{key=fmt.Sprintf("target/%02d",i)}
      proof,e:=lr772Proof(s,original,b,key,32<<10);mustOK(t,e)
      proofs[i]=proof
      bodies[i]=[]byte(fmt.Sprintf("unique contender %02d",i))
     }
     var wg sync.WaitGroup
     start:=make(chan struct{})
     result:=make([]error,workers)
     for i:=range proofs{
      wg.Go(func(){<-start;_,result[i]=lr772Publish(s,proofs[i],bodies[i],32<<10)})
     }
     close(start);wg.Wait()
     wins,conflict:=0,0
     for i,e:=range result{
      if errors.Is(e,lr772ErrConflict){conflict++;continue}
      mustOK(t,e);wins++
      key:=proofs[i].key
      _,v,e:=s.GetObject(b,key);mustOK(t,e)
      if !bytes.Equal(v,bodies[i])||df88Versions(s,key)!=1{t.Fatal("incorrect winner or history",key,i)}
     }
     if got:=lr769Cut(s.journal).seq-original.seq;int(got)!=wins{t.Fatalf("durable appends %d accepted %d",got,wins)}
     t.Logf("LR773 profile=%s shape=%s workers=%d accepted=%d conflicts=%d",profile,shape,workers,wins,conflict)
     if shape=="same_key" && (wins!=1||conflict!=workers-1) || shape=="distinct_keys" && wins!=workers {
      t.Fatal("unexpected guarded group behavior")
     }
    })
   }
  })
 }
}
