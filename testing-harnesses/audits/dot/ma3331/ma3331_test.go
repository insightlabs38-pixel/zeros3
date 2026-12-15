package main

import (
    "bytes"
    "encoding/binary"
    "slices"
    "testing"
)
func ma3331ID(i int)(x [32]byte){binary.LittleEndian.PutUint64(x[:],uint64(i));return}
func TestMA3331PurgeWitnessMatrix(t *testing.T){
    for _,n:=range []int{0,1,7,16,512,32768}{
        alloc:=make([]historyVersionEntry,n)
        kept:=make([]*historyVersionEntry,n)
        live:=map[[32]byte]bool{ma3331ID(50000):true}
        for i:=range kept{
            alloc[i].manifestSHA256=ma3331ID(i/3+1)
            kept[i]=&alloc[i]
            live[alloc[i].manifestSHA256]=true
        }
        for _,x:=range [][][32]byte{
            {ma3331ID(0)},{ma3331ID(1)},{ma3331ID(50000)},{ma3331ID(70000)},
            {ma3331ID(1),ma3331ID(1),ma3331ID(2),ma3331ID(70000),ma3331ID(0),ma3331ID(50000),ma3331ID(70000)},
        }{
            var want [][32]byte
            for _,id:=range x{if id==([32]byte{})||!live[id]{want=append(want,id)}}
            sub:=slices.Clone(x)
            if got:=filterSmallRetiredHistory(kept,sub,ma3331ID(50000));!slices.Equal(want,got){
                t.Fatal("retirement order, alias or zero sentinel changed",n,x,want,got)
            }
        }
    }
    t.Log("MA3331 exact 30 retirement choices with aliased survivors, repeated and zero sentinels")
}
func TestMA3331RealWideSparsePrune(t *testing.T){
    dir,s:=pruneFixture(t,[]string{"key"},160)
    before:=pruneHistoryIDs(t,s,"b","key")
    if len(before)!=160{t.Fatal("missing native history",len(before))}
    plan:=mustPrunePlan(t,s,historyPruneOptions{Bucket:"b",Key:"key",KeepLast:new(156)})
    if plan.HistoricalSelected!=4{t.Fatal("missing sparse fixture")}
    if err:=s.ApplyHistoryPrune(&plan);err!=nil{t.Fatal(err)}
    if plan.VersionsPruned!=4||!slices.Equal(pruneHistoryIDs(t,s,"b","key"),before[4:]){
        t.Fatal("changed survivor order in sparse frame")
    }
    mustOK(t,s.Close())
    got,e:=OpenStore(dir)
    mustOK(t,e)
    defer got.Close()
    if !slices.Equal(pruneHistoryIDs(t,got,"b","key"),before[4:])||!bytes.Equal(df50Served(t,got,"key"),[]byte("key generation 160")){
        t.Fatal("reopen did not preserve exact archive or current data")
    }
    t.Log("MA3331 exact native sparse retirement and reopened current/history data")
}
