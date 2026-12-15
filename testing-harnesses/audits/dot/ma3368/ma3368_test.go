package main

import(
 "bytes"
 "slices"
 "testing"
)

func TestMA3368ProtectedPublishedPoint(t *testing.T){
 dir,s:=pruneFixture(t,[]string{"point"},512)
 expected:=pruneHistoryIDs(t,s,"b","point")
 mustOK(t,s.nsConsolidate(true))
 mustOK(t,s.Close())
 s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
 if s.ns.gen==nil||!s.ns.gen.meta.Published{t.Fatal("missing published history table")}
 opts:=historyPruneOptions{Bucket:"b",Key:"point",KeepLast:pruneKeep(512)}
 got:=mustPrunePlan(t,s,opts)
 if got.KeysMatched!=1||got.HistoricalExamined!=512||got.HistoricalSelected!=0{t.Fatal("protected point",got)}
 retained,n,e:=s.histPrunePoint(nsKey("b","point"),opts.KeepLast);mustOK(t,e)
 if retained!=nil||n!=512{t.Fatal("point fast path materialized protected rows",n,len(retained))}
 if !slices.Equal(pruneHistoryIDs(t,s,"b","point"),expected){t.Fatal("ordinary point readback changed")}
 opts.KeepLast=pruneKeep(511)
 got=mustPrunePlan(t,s,opts)
 if got.HistoricalSelected!=1||got.Versions[0].VersionID!=expected[0]{t.Fatal("eligible point disappeared")}
 if !bytes.Equal(df50Served(t,s,"point"),[]byte("point generation 512")){t.Fatal("point changed current bytes")}
 t.Log("MA3368 exact published protected counts, selected row and existing point reader")
}

func TestMA3368OverlayPointPrecedence(t *testing.T){
 _,s:=pruneFixture(t,[]string{"hot","tomb"},5);defer s.Close()
 mustOK(t,s.nsConsolidate(true))
 mustPutObject(t,s,"b","hot",[]byte("new visible hot value"),"text/plain",nil)
 s.mu.Lock();s.histSet("b","tomb",nil);s.mu.Unlock() // isolated tombstone control
 for _,x:=range []struct{key string;k,want int}{{"hot",6,0},{"hot",5,1},{"tomb",0,0},{"absent",1,0}}{
    p:=mustPrunePlan(t,s,historyPruneOptions{Bucket:"b",Key:x.key,KeepLast:pruneKeep(x.k)})
    if p.HistoricalSelected!=x.want{t.Fatal("overlay selection changed",x.key,x.k,p.HistoricalSelected)}
    if x.key!="hot"&&p.HistoricalExamined!=0{t.Fatal("older table overrode absence/tombstone",x.key)}
 }
 if !bytes.Equal(df50Served(t,s,"hot"),[]byte("new visible hot value")){t.Fatal("current hot bytes changed")}
 t.Log("MA3368 exact overlay option, absent row and published-row tombstone precedence")
}
